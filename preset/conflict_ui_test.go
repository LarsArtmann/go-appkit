package preset_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/preset"
)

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
	// as a twin with NoDashboard set, which registers appkit's own /health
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
