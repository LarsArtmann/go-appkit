package appshell

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/navigation"
	"github.com/larsartmann/templ-components/utils/wire"
)

const (
	lockGateName    = "lock-gate"
	lockVaultPath   = "/vault"
	lockOpenPath    = "/open"
	lockLinkHref    = "/sign-in"
	lockVaultID     = PageID("vault")
	lockBannerMark  = `<div data-lock-banner="hook">lock banner</div>`
	lockDocPrefix   = "<!doctype html>"
	lockRegionCard  = lockVaultRegion + `<section role="status" aria-label="` + lockedCardLabel + `"`
	lockVaultRegion = `<div id="` + defaultContentRegion + `" tabindex="-1" data-page="` + string(lockVaultID) + `">`
)

// lockComponent writes the given body, turning a write failure into a Rejection.
func lockComponent(body string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, body); err != nil {
			return errorfamily.NewRejection("lock.write", "lock fixture write failed")
		}

		return nil
	})
}

// lockRenders counts the calls of a fixture page's Render and answers a fixed body.
type lockRenders struct {
	calls atomic.Int64
	body  string
}

func (l *lockRenders) render(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
	l.calls.Add(1)

	return lockComponent(l.body), nil
}

func lockServe(h http.Handler, header map[string]string, target string) (*httptest.ResponseRecorder, *http.Request) {
	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, target, nil)
	for name, value := range header {
		request.Header.Set(name, value)
	}

	recorder := httptest.NewRecorder()
	h.ServeHTTP(recorder, request)

	return recorder, request
}

// lockShell builds the shell of the lock tests: the vault page and the sign-in link sit
// behind lockGateName, which locks every request outside the open page. The shell is
// mounted through MuxRouter. It returns the shell, the mux and the vault render counter.
func lockShell(t *testing.T, cfg Config) (*Shell, http.Handler, *lockRenders) {
	t.Helper()

	vault := &lockRenders{body: "<p>vault content</p>"}
	builder := New(cfg)
	builder.Gate(lockGateName, func(r *http.Request) Access {
		if strings.HasSuffix(r.URL.Path, lockOpenPath) {
			return AccessAllow
		}

		return AccessLock
	})
	builder.Page(Page{
		ID: lockVaultID, Pattern: "GET " + lockVaultPath, Title: "Vault", Requires: lockGateName,
		Nav: &NavEntry{Label: "Vault"}, Render: vault.render,
	})
	builder.Page(Page{
		ID: PageID("open"), Pattern: "GET " + lockOpenPath, Title: "Open", Requires: lockGateName,
		Nav: &NavEntry{Label: "Open"},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return lockComponent("<p>open content</p>"), nil
		},
	})
	builder.Link(Link{
		ID: PageID("sign-in"), Href: lockLinkHref, Title: "Sign in", Requires: lockGateName,
		Nav: &NavEntry{Label: "Sign in"},
	})

	shell, err := builder.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	mux := http.NewServeMux()
	if err := shell.Mount(MuxRouter(mux)); err != nil {
		t.Fatalf("mount: %v", err)
	}

	return shell, mux, vault
}

func TestLockAnswers(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		cfg    Config
		header map[string]string
		prefix string
		refuse []string
	}{
		{name: "document", prefix: lockDocPrefix, refuse: []string{"<p>vault content</p>"}},
		{
			name: "htmx partial", cfg: Config{NavWiring: NavBoost}, prefix: lockVaultRegion,
			header: map[string]string{wire.HeaderHXRequest: "true"}, refuse: []string{lockDocPrefix, scriptOpening},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			_, handler, vault := lockShell(t, tc.cfg)
			recorder, _ := lockServe(handler, tc.header, lockVaultPath)
			body := recorder.Body.String()

			if vault.calls.Load() != 0 || recorder.Code != statusOK {
				t.Fatalf("render %d or status %d wrong, body %.200s", vault.calls.Load(), recorder.Code, body)
			}
			if !strings.HasPrefix(body, tc.prefix) || !strings.Contains(body, lockRegionCard) ||
				!strings.Contains(body, lockedCardHeading) {
				t.Fatalf("body misses the locked card inside the region: %.200s", body)
			}
			for _, fragment := range tc.refuse {
				if strings.Contains(body, fragment) {
					t.Fatalf("body carries %q: %.200s", fragment, body)
				}
			}
		})
	}
}

func TestLockViewReplacesCard(t *testing.T) {
	t.Parallel()

	var calls atomic.Int64
	var gotMeta PageMeta
	var gotRequest *http.Request
	hook := func(meta PageMeta, r *http.Request) templ.Component {
		calls.Add(1)
		gotMeta = meta
		gotRequest = r

		return lockComponent(`<p data-lock-view="hook">custom lock view</p>`)
	}
	_, handler, vault := lockShell(t, Config{LockView: hook})
	recorder, request := lockServe(handler, nil, lockVaultPath)
	body := recorder.Body.String()

	if vault.calls.Load() != 0 || calls.Load() != 1 || recorder.Code != statusOK || gotRequest != request {
		t.Fatalf("render %d, hook %d, status %d, body %.200s", vault.calls.Load(), calls.Load(), recorder.Code, body)
	}
	if gotMeta.ID != lockVaultID || !gotMeta.Locked {
		t.Fatalf("lock view meta id %q locked %v, want %q and true", gotMeta.ID, gotMeta.Locked, lockVaultID)
	}
	if !strings.HasPrefix(body, lockDocPrefix) || !strings.Contains(body, `<p data-lock-view="hook">`) ||
		strings.Contains(body, lockedCardHeading) {
		t.Fatalf("body misses the hook's view or keeps the built-in card: %.200s", body)
	}
}

func lockCheckPartial(t *testing.T, bannerCalls int64, body string) {
	t.Helper()

	if bannerCalls != 0 || !strings.HasPrefix(body, lockVaultRegion) || !strings.Contains(body, lockRegionCard) {
		t.Fatalf("banner hook %d or partial misses the locked region: %.200s", bannerCalls, body)
	}
	if strings.Contains(body, lockDocPrefix) || strings.Contains(body, scriptOpening) ||
		strings.Contains(body, lockBannerMark) {
		t.Fatalf("partial carries a frame, a script or the banner: %.200s", body)
	}
}

func lockCheckAllowed(t *testing.T, bannerCalls int64, body string) {
	t.Helper()

	if bannerCalls != 0 || !strings.Contains(body, "<p>open content</p>") || strings.Contains(body, lockBannerMark) {
		t.Fatalf("allowed hook %d or content broken: %.200s", bannerCalls, body)
	}
}

func lockCheckDocument(t *testing.T, bannerCalls int64, body string) {
	t.Helper()

	if bannerCalls != 1 || strings.Count(body, lockBannerMark) != 1 {
		t.Fatalf("banner calls %d, markers %d, want one of each", bannerCalls, strings.Count(body, lockBannerMark))
	}
	if !strings.HasPrefix(body, lockDocPrefix) || !strings.Contains(body, lockRegionCard) {
		t.Fatalf("document misses the locked frame: %.200s", body)
	}

	main := strings.Index(body, `<main id="main-content"`)
	banner := strings.Index(body, lockBannerMark)
	region := strings.Index(body, lockRegionCard)
	if main < 0 || banner <= main || banner >= region {
		t.Fatalf("banner at %d, main at %d, region at %d", banner, main, region)
	}
}

func TestLockBannerPlacement(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		path    string
		header  map[string]string
		cfg     Config
		partial bool
	}{
		{name: "document", path: lockVaultPath},
		{
			name: "htmx partial", path: lockVaultPath, cfg: Config{NavWiring: NavBoost}, partial: true,
			header: map[string]string{wire.HeaderHXRequest: "true"},
		},
		{name: "allowed page", path: lockOpenPath},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var calls atomic.Int64
			cfg := tc.cfg
			cfg.LockBanner = func(*http.Request) templ.Component {
				calls.Add(1)

				return lockComponent(lockBannerMark)
			}
			_, handler, vault := lockShell(t, cfg)
			recorder, _ := lockServe(handler, tc.header, tc.path)
			body := recorder.Body.String()

			if recorder.Code != statusOK || vault.calls.Load() != 0 {
				t.Fatalf("status %d or render %d wrong, body %.200s", recorder.Code, vault.calls.Load(), body)
			}

			switch {
			case tc.partial:
				lockCheckPartial(t, calls.Load(), body)
			case tc.path == lockOpenPath:
				lockCheckAllowed(t, calls.Load(), body)
			default:
				lockCheckDocument(t, calls.Load(), body)
			}
		})
	}
}

func TestLockNavLists(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		rowID  PageID
		href   string
		locked bool
	}{
		{name: "locked page row", rowID: lockVaultID, href: lockVaultPath, locked: true},
		{name: "link behind the gate", rowID: PageID("sign-in"), href: lockLinkHref, locked: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			shell, _, _ := lockShell(t, Config{})
			request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, lockVaultPath, nil)
			rows := shell.rows(request)

			at := slices.IndexFunc(rows, func(row navRow) bool { return row.meta.ID == tc.rowID })
			if at < 0 {
				t.Fatalf("row %q is missing from %d rows", tc.rowID, len(rows))
			}
			if rows[at].meta.Locked != tc.locked || rows[at].href != tc.href {
				t.Fatalf("row %q locked %v href %q, want locked %v href %q",
					tc.rowID, rows[at].meta.Locked, rows[at].href, tc.locked, tc.href)
			}

			listed := slices.ContainsFunc(shell.Nav(request), func(item navigation.SidebarNavItem) bool {
				return item.Href == tc.href
			})
			if !listed {
				t.Fatalf("nav does not list %q", tc.href)
			}
		})
	}
}
