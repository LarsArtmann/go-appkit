package appshelltest

import (
	"context"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit/appshell"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	appshelltestHomePath    = "/"
	appshelltestCleanPath   = "/clean"
	appshelltestBadPath     = "/bad"
	appshelltestLinkPath    = "/elsewhere"
	appshelltestWriteFailed = "appshelltest.write_failed"
)

// appshelltestPage is one page of a test shell: what its content is and how often Render ran.
type appshelltestPage struct {
	id       appshell.PageID
	pattern  string
	body     string
	listed   bool
	answered bool // the page writes its body itself and returns (nil, nil)
	hits     atomic.Int64
}

// appshelltestLink is one link of a test shell.
type appshelltestLink struct {
	id   appshell.PageID
	href string
}

// appshelltestShell builds a shell with the given config, pages and links, or fails the test.
func appshelltestShell(
	t *testing.T,
	cfg appshell.Config,
	pages []*appshelltestPage,
	links []appshelltestLink,
) *appshell.Shell {
	t.Helper()

	builder := appshell.New(cfg)
	for _, page := range pages {
		decl := appshell.Page{ID: page.id, Pattern: "GET " + page.pattern, Title: string(page.id), Render: page.render}
		if page.listed {
			decl.Nav = &appshell.NavEntry{}
		}
		builder.Page(decl)
	}
	for _, link := range links {
		builder.Link(appshell.Link{ID: link.id, Href: link.href, Title: string(link.id), Nav: &appshell.NavEntry{}})
	}

	shell, err := builder.Build()
	if err != nil {
		t.Fatalf("build the shell: %v", err)
	}

	return shell
}

// render is the page's Render: it counts the call and answers with its body.
func (p *appshelltestPage) render(w http.ResponseWriter, _ *http.Request) (templ.Component, error) {
	p.hits.Add(1)

	if p.answered {
		_, _ = io.WriteString(w, p.body)

		return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
	}

	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		_, err := io.WriteString(w, p.body)
		if err != nil {
			return errorfamily.NewTransient(appshelltestWriteFailed, "appshelltest could not write the page body")
		}

		return nil
	}), nil
}

// appshelltestRecorder is a testing.TB that records what Fatal fails with instead of failing.
type appshelltestRecorder struct {
	testing.TB //nolint:embeddedstructfieldcheck // testing.TB has an unexported method, so only embedding satisfies it
	fatal      string
}

// Fatalf records the message and leaves the test without failing it.
func (r *appshelltestRecorder) Fatalf(format string, args ...any) {
	r.SkipNow()
}

func TestPartialsScriptFreePasses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		pages []*appshelltestPage
		links []appshelltestLink
		paths []string
	}{
		{
			name:  "a listed page",
			pages: []*appshelltestPage{{id: "home", pattern: appshelltestHomePath, body: "<p>home</p>", listed: true}},
		},
		{
			name: "an unlisted page given through paths",
			pages: []*appshelltestPage{
				{id: "home", pattern: appshelltestHomePath, body: "<p>home</p>", listed: true},
				{id: "detail", pattern: "/detail", body: "<p>detail</p>"},
			},
			paths: []string{"/detail"},
		},
		{
			name:  "a link the shell does not serve",
			pages: []*appshelltestPage{{id: "home", pattern: appshelltestHomePath, body: "<p>home</p>", listed: true}},
			links: []appshelltestLink{{id: "away", href: appshelltestLinkPath}},
		},
		{
			name:  "a page that answers itself",
			pages: []*appshelltestPage{{id: "own", pattern: "/own", body: "<p>own</p>", answered: true}},
			paths: []string{"/own"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			shell := appshelltestShell(t, appshell.Config{}, tt.pages, tt.links)

			if err := PartialsScriptFree(shell, tt.paths...); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			TestPartialsScriptFree(t, shell, tt.paths...)
		})
	}
}

func TestPartialsScriptFreeNamesOffender(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		body string
	}{
		{name: "lower case", body: "<p>x</p><script>alert(1)</script>"},
		{name: "upper case", body: "<p>x</p><SCRIPT>alert(1)</SCRIPT>"},
		{name: "mixed case", body: "<p>x</p><Script>alert(1)</Script>"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pages := []*appshelltestPage{
				{id: "clean", pattern: appshelltestCleanPath, body: "<p>clean</p>", listed: true},
				{id: "bad", pattern: appshelltestBadPath, body: tt.body, answered: true, listed: true},
			}
			err := PartialsScriptFree(appshelltestShell(t, appshell.Config{}, pages, nil))
			if err == nil {
				t.Fatal("expected an error naming the offending page, got nil")
			}

			if !strings.Contains(err.Error(), appshelltestBadPath) {
				t.Fatalf("expected the error to name %s, got %v", appshelltestBadPath, err)
			}

			if strings.Contains(err.Error(), appshelltestCleanPath) {
				t.Fatalf("expected the error not to name %s, got %v", appshelltestCleanPath, err)
			}
		})
	}
}

func TestPartialsScriptFreeRequestsOnce(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		paths []string
	}{
		{name: "listed twice through paths", paths: []string{appshelltestHomePath, appshelltestHomePath}},
		{name: "listed and given through paths", paths: []string{appshelltestHomePath}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			page := &appshelltestPage{id: "home", pattern: appshelltestHomePath, body: "<p>home</p>", listed: true}
			shell := appshelltestShell(t, appshell.Config{}, []*appshelltestPage{page}, nil)

			if err := PartialsScriptFree(shell, tt.paths...); err != nil {
				t.Fatalf("expected no error, got %v", err)
			}

			if page.hits.Load() != 1 {
				t.Fatalf("expected one request to %s, got %d", appshelltestHomePath, page.hits.Load())
			}
		})
	}
}

func TestPartialsScriptFreeTestFailsNamingPath(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		links []appshelltestLink
	}{
		{name: "without links"},
		{name: "with a link", links: []appshelltestLink{{id: "away", href: appshelltestLinkPath}}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			pages := []*appshelltestPage{
				{id: "bad", pattern: appshelltestBadPath, body: "<script>x</script>", answered: true},
			}
			recorder := &appshelltestRecorder{TB: t, fatal: ""}

			TestPartialsScriptFree(
				recorder,
				appshelltestShell(t, appshell.Config{}, pages, tt.links),
				appshelltestBadPath,
			)

			if !strings.Contains(recorder.fatal, appshelltestBadPath) {
				t.Fatalf("expected the failure to name %s, got %q", appshelltestBadPath, recorder.fatal)
			}
		})
	}
}
