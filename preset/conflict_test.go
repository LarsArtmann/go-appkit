package preset_test

import (
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/realtime"
)

// The P7 conflict matrix (design note §5): every switch crossed with
// nil/absent, nil/env-on, nil/env-off, code-on+env-off, code-off+env-on,
// and nil/invalid. Boot-level rows with the cheapest deterministic
// observable per leg; deeper behavior (spans, 413, streaming) lives in the
// dedicated leg test files. All rows are serial — they mutate env.

type matrixRow struct {
	name     string
	env      map[string]string
	mutate   func(*preset.Config)
	wantErr  bool
	assert   func(t *testing.T, ts string)
	inactive func(t *testing.T, ts string)
}

func runMatrix(t *testing.T, rows []matrixRow) {
	t.Helper()

	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			for key, value := range row.env {
				t.Setenv(key, value)
			}

			cfg := testConfig()
			if row.mutate != nil {
				row.mutate(&cfg)
			}

			svc, err := preset.New(cfg)
			if row.wantErr {
				if err == nil {
					t.Fatal("New succeeded, want boot Rejection")
				}

				return
			}
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			ts := servePreset(t, svc)

			if row.assert != nil {
				row.assert(t, ts)
			}

			if row.inactive != nil {
				row.inactive(t, ts)
			}
		})
	}
}

// pretty404 asserts the errorpages catch-all answers unknown paths.
func pretty404(t *testing.T, ts string) {
	t.Helper()

	_, contentType, body := getNotFound(t, ts, "")

	if !strings.Contains(contentType, "text/html") {
		t.Errorf("unknown path Content-Type = %q, want the pretty HTML 404", contentType)
	}

	if strings.Contains(body, "404 page not found") {
		t.Error("stdlib 404 served — the errorpages leg is inactive")
	}
}

// plain404 asserts NO catch-all is mounted.
func plain404(t *testing.T, ts string) {
	t.Helper()

	_, _, body := getNotFound(t, ts, "")

	if !strings.Contains(body, "404 page not found") {
		t.Errorf("unknown path body %q — the catch-all is still mounted", body)
	}
}

// hstsPresent asserts the standard-profile production posture joined.
func hstsPresent(t *testing.T, ts string) {
	t.Helper()

	resp := getWithHeaders(t, ts+"/healthz")
	_, _ = io.Copy(io.Discard, resp.Body)
	defer func() { _ = resp.Body.Close() }()

	if resp.Header.Get("Strict-Transport-Security") == "" {
		t.Error("HSTS missing — the security leg is inactive")
	}
}

// hstsAbsent asserts no profile joined the stack.
func hstsAbsent(t *testing.T, ts string) {
	t.Helper()

	resp := getWithHeaders(t, ts+"/healthz")
	_, _ = io.Copy(io.Discard, resp.Body)
	defer func() { _ = resp.Body.Close() }()

	if resp.Header.Get("Strict-Transport-Security") != "" {
		t.Error("HSTS present — the security leg is active")
	}
}

//nolint:dupl // six-row grammar is uniform across legs by design (design note §5)
func TestConflictMatrix_ErrorPages(t *testing.T) {
	runMatrix(t, []matrixRow{
		{name: "absent-defaults-on", assert: pretty404},
		{name: "env-on", env: map[string]string{"APPKIT_ERRORPAGES": "on"}, assert: pretty404},
		{name: "env-off", env: map[string]string{"APPKIT_ERRORPAGES": "off"}, assert: plain404},
		{
			name: "code-on-env-off",
			env:  map[string]string{"APPKIT_ERRORPAGES": "off"},
			mutate: func(c *preset.Config) {
				c.ErrorPages = &preset.ErrorPagesConfig{Enabled: true}
			},
			assert: pretty404,
		},
		{
			name: "code-off-env-on",
			env:  map[string]string{"APPKIT_ERRORPAGES": "on"},
			mutate: func(c *preset.Config) {
				c.ErrorPages = &preset.ErrorPagesConfig{Enabled: false}
			},
			assert: plain404,
		},
		{name: "env-invalid", env: map[string]string{"APPKIT_ERRORPAGES": "banana"}, wantErr: true},
	})
}

//nolint:dupl // six-row grammar is uniform across legs by design (design note §5)
func TestConflictMatrix_Security(t *testing.T) {
	runMatrix(t, []matrixRow{
		{name: "absent-defaults-none", assert: hstsAbsent},
		{name: "env-none", env: map[string]string{"APPKIT_SECURITY": "none"}, assert: hstsAbsent},
		{name: "env-standard", env: map[string]string{"APPKIT_SECURITY": "standard"}, assert: hstsPresent},
		{
			name: "code-on-env-none",
			env:  map[string]string{"APPKIT_SECURITY": "none"},
			mutate: func(c *preset.Config) {
				c.Security = &preset.SecurityConfig{Enabled: true}
			},
			assert: hstsPresent,
		},
		{
			name: "code-off-env-standard",
			env:  map[string]string{"APPKIT_SECURITY": "standard"},
			mutate: func(c *preset.Config) {
				c.Security = &preset.SecurityConfig{Enabled: false}
			},
			assert: hstsAbsent,
		},
		{name: "env-invalid", env: map[string]string{"APPKIT_SECURITY": "maybe"}, wantErr: true},
	})
}

func TestConflictMatrix_Realtime(t *testing.T) {
	assignHub := func(c *preset.Config, hub **realtime.Hub) {
		c.Realtime = &preset.RealtimeConfig{Enabled: true, Hub: hub}
	}

	eventsMounted := func(t *testing.T, ts string) {
		t.Helper()

		resp := getWithHeaders(t, ts+"/events")
		_, _ = io.Copy(io.Discard, resp.Body)
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("/events = %d, want 200 (stream)", resp.StatusCode)
		}
	}

	eventsAbsent := func(t *testing.T, ts string) {
		t.Helper()

		resp := getWithHeaders(t, ts+"/events")
		_, _ = io.Copy(io.Discard, resp.Body)
		defer func() { _ = resp.Body.Close() }()

		if resp.StatusCode != http.StatusNotFound {
			t.Errorf("/events = %d, want 404 (leg inactive)", resp.StatusCode)
		}
	}

	var codeOnHub, codeOffHub *realtime.Hub

	runMatrix(t, []matrixRow{
		{name: "absent-defaults-off", assert: eventsAbsent},
		{name: "env-on", env: map[string]string{"APPKIT_REALTIME": "on"}, assert: eventsMounted},
		{name: "env-off", env: map[string]string{"APPKIT_REALTIME": "off"}, assert: eventsAbsent},
		{
			name: "code-on-env-off",
			env:  map[string]string{"APPKIT_REALTIME": "off"},
			mutate: func(c *preset.Config) {
				assignHub(c, &codeOnHub)
			},
			assert: eventsMounted,
		},
		{
			name: "code-off-env-on",
			env:  map[string]string{"APPKIT_REALTIME": "on"},
			mutate: func(c *preset.Config) {
				c.Realtime = &preset.RealtimeConfig{Enabled: false, Hub: &codeOffHub}
			},
			assert: eventsAbsent,
		},
		{name: "env-invalid", env: map[string]string{"APPKIT_REALTIME": "banana"}, wantErr: true},
	})

	if codeOnHub == nil {
		t.Error("Hub out-field not assigned on the code-enabled row")
	}

	if codeOffHub != nil {
		t.Error("Hub out-field assigned on the code-disabled row")
	}
}

func TestConflictMatrix_OTEL(t *testing.T) {
	boots := func(*testing.T, string) {}

	runMatrix(t, []matrixRow{
		{name: "absent-defaults-off", assert: boots},
		{name: "env-on", env: map[string]string{"APPKIT_OTEL": "on"}, assert: boots},
		{name: "env-off", env: map[string]string{"APPKIT_OTEL": "off"}, assert: boots},
		{
			name: "code-on-env-off",
			env:  map[string]string{"APPKIT_OTEL": "off"},
			mutate: func(c *preset.Config) {
				c.OTEL = &preset.OTELConfig{Enabled: true}
			},
			assert: boots,
		},
		{
			name: "code-off-env-on",
			env:  map[string]string{"APPKIT_OTEL": "on"},
			mutate: func(c *preset.Config) {
				c.OTEL = &preset.OTELConfig{Enabled: false}
			},
			assert: boots,
		},
		{name: "env-invalid", env: map[string]string{"APPKIT_OTEL": "banana"}, wantErr: true},
	})
}

// matrixPage is the consumer's page of the UI matrix: a Contributor that
// records one listed page. path is the page's pattern path and marker the
// text it renders, so a probe can tell the page from any other answer.
type matrixPage struct {
	path   string
	marker string
}

// Name is the owner Build attributes the page to.
func (page matrixPage) Name() string { return "matrix" }

// Mount records the page on the builder.
func (page matrixPage) Mount(b *appshell.Builder) {
	b.Page(appshell.Page{
		ID:      "matrix-page",
		Pattern: "GET " + page.path,
		Title:   "Matrix page",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>" + page.marker + "</p>"), nil
		},
	})
}

func TestConflictMatrix_UI(t *testing.T) {
	const (
		pagePath   = "/matrix-page"
		pageMarker = "matrix page content"

		// contentRegion is the id of the shell's content region: the frame
		// wraps a page's content in that element, a partial answer does not.
		contentRegion = `id="appshell-content"`
	)

	// A nil Config.UI carries no page, so a page reaches the leg through
	// code only.
	setUI := func(c *preset.Config, enabled bool) {
		c.UI = &preset.UIConfig{
			Enabled:      enabled,
			Contributors: []appshell.Contributor{matrixPage{path: pagePath, marker: pageMarker}},
		}
	}

	// pageInFrame asserts the consumer's page answers 200 as a document:
	// its content sits in the shell's content region.
	pageInFrame := func(t *testing.T, ts string) {
		t.Helper()

		status, body := getURL(t, ts+pagePath)

		if status != http.StatusOK {
			t.Errorf("%s = %d, want 200 (the consumer's page in the frame)", pagePath, status)
		}

		if !strings.Contains(body, pageMarker) || !strings.Contains(body, contentRegion) {
			t.Errorf("%s body is not the consumer's page in the frame — the UI leg is inactive", pagePath)
		}
	}

	// pagePathPretty404 asserts the consumer's page path answers the pretty
	// 404: the leg is off, the pattern never registered, and the error-pages
	// catch-all owns the path like any unknown one.
	pagePathPretty404 := func(t *testing.T, ts string) {
		t.Helper()

		pretty404(t, ts)

		status, body := getURL(t, ts+pagePath)

		if status != http.StatusNotFound || !strings.Contains(body, "Page not found") {
			t.Errorf("%s = %d, want the pretty 404 (leg inactive)", pagePath, status)
		}
	}

	rows := []matrixRow{
		{name: "absent-defaults-off", assert: pagePathPretty404},
		// A nil Config.UI carries no page: the switch alone turns the leg on
		// with nothing to serve, and New rejects (preset.ui_no_pages) instead
		// of booting an appless shell.
		{name: "env-on", env: map[string]string{"APPKIT_UI": "on"}, wantErr: true},
		{name: "env-off", env: map[string]string{"APPKIT_UI": "off"}, assert: pagePathPretty404},
		{
			name: "code-on-env-off",
			env:  map[string]string{"APPKIT_UI": "off"},
			mutate: func(c *preset.Config) {
				setUI(c, true)
			},
			assert: pageInFrame,
		},
		{
			name: "code-off-env-on",
			env:  map[string]string{"APPKIT_UI": "on"},
			mutate: func(c *preset.Config) {
				setUI(c, false)
			},
			assert: pagePathPretty404,
		},
		{name: "env-invalid", env: map[string]string{"APPKIT_UI": "banana"}, wantErr: true},
	}

	// Every row boots twice: with the dashboard on, which owns /health, and
	// as a twin with NoDashboard set, which registers core's own /health
	// family. The leg must hold under either register.
	twins := make([]matrixRow, 0, len(rows))

	for _, row := range rows {
		mutate := row.mutate

		row.name += "-no-dashboard"
		row.mutate = func(c *preset.Config) {
			if mutate != nil {
				mutate(c)
			}

			c.NoDashboard = true
		}

		twins = append(twins, row)
	}

	runMatrix(t, slices.Concat(rows, twins))
}
