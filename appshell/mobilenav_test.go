package appshell

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	mobilenavTriggerMarker = "<mobilenav-trigger></mobilenav-trigger>"
	mobilenavBrandMarker   = "<mobilenav-brand></mobilenav-brand>"
	mobilenavListMarker    = "<mobilenav-list></mobilenav-list>"
	mobilenavFooterMarker  = "<mobilenav-footer></mobilenav-footer>"
	mobilenavDialogTitle   = "<h2 id=\"appshell-mobile-nav-title\" class=\"text-base font-semibold text-gray-900 dark:text-white\">Navigation</h2>"
)

func mobilenavMarker(html string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, html); err != nil {
			return errorfamily.NewRejection("mobilenav.write", "mobilenav test write failed")
		}

		return nil
	})
}

func mobilenavRenderMobile(t *testing.T, component templ.Component) string {
	t.Helper()

	var buffer bytes.Buffer
	if err := component.Render(context.Background(), &buffer); err != nil {
		t.Fatalf("render: %v", err)
	}

	return buffer.String()
}

func mobilenavAssertOrder(t *testing.T, html string, parts ...string) {
	t.Helper()

	last := -1
	for _, part := range parts {
		at := strings.Index(html[last+1:], part)
		if at < 0 {
			t.Fatalf("missing %q after %d in %s", part, last, html)
		}
		last += 1 + at
	}
}

func TestMobileDrawer(t *testing.T) {
	t.Parallel()

	t.Run("with trigger", func(t *testing.T) {
		t.Parallel()

		html := mobilenavRenderMobile(t, mobileDrawer(mobileDrawerProps{
			ID: "appshell-mobile-nav", Title: "Navigation", Nonce: "n-once",
			Trigger: mobilenavMarker(mobilenavTriggerMarker), Brand: mobilenavMarker(mobilenavBrandMarker),
			List: mobilenavMarker(mobilenavListMarker), Footer: mobilenavMarker(mobilenavFooterMarker),
		}))
		triggerAt := strings.Index(html, mobilenavTriggerMarker)
		dialogAt := strings.Index(html, "<dialog id=\"appshell-mobile-nav\"")
		if triggerAt < 0 || dialogAt < 0 || triggerAt > dialogAt {
			t.Fatalf("trigger not before dialog: %s", html)
		}
		mobilenavAssertOrder(t, html, mobilenavBrandMarker, mobilenavListMarker, mobilenavFooterMarker, "<script")
		for _, want := range []string{"data-side=\"left\"", "max-w-sm", mobilenavDialogTitle, "nonce=\"n-once\""} {
			if !strings.Contains(html, want) {
				t.Fatalf("missing %q in %s", want, html)
			}
		}
	})

	t.Run("without trigger and optional slots", func(t *testing.T) {
		t.Parallel()

		html := mobilenavRenderMobile(t, mobileDrawer(mobileDrawerProps{
			ID: "appshell-mobile-nav", List: mobilenavMarker(mobilenavListMarker),
		}))
		if !strings.HasPrefix(html, "<dialog") {
			t.Fatalf("not starting with dialog: %s", html)
		}
		for _, absent := range []string{mobilenavTriggerMarker, mobilenavBrandMarker, mobilenavFooterMarker, "Navigation", "aria-labelledby"} {
			if strings.Contains(html, absent) {
				t.Fatalf("unexpected %q in %s", absent, html)
			}
		}
		if !strings.Contains(html, mobilenavListMarker) {
			t.Fatalf("missing list in %s", html)
		}
	})
}

func TestMobileRailAndStrip(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		full    templ.Component
		bare    templ.Component
		prefix  string
		classes []string
	}{
		{
			name: "rail",
			full: mobileNav(mobileNavProps{
				Label: "Mobile navigation", Class: mobileRailClass, Brand: mobilenavMarker(mobilenavBrandMarker),
				List: mobilenavMarker(mobilenavListMarker), Footer: mobilenavMarker(mobilenavFooterMarker),
			}),
			bare:    mobileNav(mobileNavProps{List: mobilenavMarker(mobilenavListMarker)}),
			prefix:  "<nav aria-label=\"Mobile navigation\" class=\"lg:hidden print:hidden fixed",
			classes: []string{"inset-y-0 start-0 z-40 flex w-14 flex-col", "tc-sidebar-bg", "tc-sidebar-border"},
		},
		{
			name: "strip",
			full: mobileNav(mobileNavProps{
				Label: "Mobile navigation", Class: mobileStripClass, Brand: mobilenavMarker(mobilenavBrandMarker),
				List: mobilenavMarker(mobilenavListMarker), Footer: mobilenavMarker(mobilenavFooterMarker),
			}),
			bare:    mobileNav(mobileNavProps{List: mobilenavMarker(mobilenavListMarker)}),
			prefix:  "<nav aria-label=\"Mobile navigation\" class=\"lg:hidden print:hidden flex",
			classes: []string{"overflow-x-auto", "tc-header-bg", "tc-header-border"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name+" full", func(t *testing.T) {
			t.Parallel()

			html := mobilenavRenderMobile(t, tt.full)
			if !strings.HasPrefix(html, tt.prefix) {
				t.Fatalf("unexpected start: %s", html)
			}
			for _, want := range tt.classes {
				if !strings.Contains(html, want) {
					t.Fatalf("missing %q in %s", want, html)
				}
			}
			mobilenavAssertOrder(t, html, mobilenavBrandMarker, mobilenavListMarker, mobilenavFooterMarker)
		})

		t.Run(tt.name+" bare", func(t *testing.T) {
			t.Parallel()

			html := mobilenavRenderMobile(t, tt.bare)
			mobilenavAssertOrder(t, html, "<nav", mobilenavListMarker, "</nav>")
			if strings.Contains(html, mobilenavBrandMarker) || strings.Contains(html, mobilenavFooterMarker) {
				t.Fatalf("unexpected marker in %s", html)
			}
		})
	}
}
