package appshell

import (
	"bytes"
	"context"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/icons"
)

const (
	navlistBrandMarker  = "BRAND-MARKER"
	navlistFooterMarker = "FOOTER-MARKER"
	navlistBadgeMarker  = "BADGE-MARKER"
)

func navlistMarker(text string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, text); err != nil {
			return errorfamily.NewRejection("navlist.write", "navlist test write failed")
		}

		return nil
	})
}

func navlistRows() []ownRow {
	return []ownRow{
		{row: navRow{meta: PageMeta{Icon: icons.Home}, href: "/a", label: "Home"}},
		{row: navRow{meta: PageMeta{SectionLabel: "Docs"}, href: "/a", label: "Guide"}, nav: NavEntry{Section: "docs"}},
		{row: navRow{
			meta:  PageMeta{SectionLabel: "Docs", Active: true, Locked: true},
			href:  "/a",
			label: "History",
		}, badge: navlistMarker(navlistBadgeMarker)},
	}
}

func navlistProps() ownListProps {
	return ownListProps{
		ID:          "appshell-sidebar",
		Label:       "Primary",
		ContentID:   "appshell-content",
		NavWiring:   NavPlain,
		Orientation: ownListVertical,
		Brand:       navlistMarker(navlistBrandMarker),
		Footer:      navlistMarker(navlistFooterMarker),
		Rows:        navlistRows(),
	}
}

func navlistRender(t *testing.T, component templ.Component) string {
	t.Helper()

	var buffer bytes.Buffer
	if err := component.Render(context.Background(), &buffer); err != nil {
		t.Fatalf("render: %v", err)
	}

	return buffer.String()
}

func navlistAssertOrder(t *testing.T, out, first, second string) {
	t.Helper()

	firstAt, secondAt := strings.Index(out, first), strings.Index(out, second)
	if firstAt < 0 || secondAt < 0 || firstAt > secondAt {
		t.Errorf("%q must come before %q in:\n%s", first, second, out)
	}
}

func TestNavlistVertical(t *testing.T) {
	t.Parallel()

	out := navlistRender(t, ownList(navlistProps()))
	if !strings.Contains(out, `<aside id="appshell-sidebar" class=`) ||
		!strings.Contains(out, `aria-label="Primary">`) {
		t.Errorf("aside with id and label missing in:\n%s", out)
	}

	navlistAssertOrder(t, out, navlistBrandMarker, "<nav")
	if last, footer := strings.LastIndex(out, "</a>"), strings.Index(out, navlistFooterMarker); last > footer {
		t.Errorf("footer must follow the last link in:\n%s", out)
	}

	if count := strings.Count(out, `<details class="group" open>`); count != 1 {
		t.Errorf("<details open count = %d, want 1 in:\n%s", count, out)
	}

	if count := strings.Count(out, `aria-current="page"`); count != 1 {
		t.Errorf("aria-current count = %d, want 1 in:\n%s", count, out)
	}

	start := strings.Index(out, `aria-current="page"`)
	end := strings.Index(out[start:], "</a>") + start
	item := out[strings.LastIndex(out[:start], "<a"):end]
	if !strings.Contains(item, navlistBadgeMarker) || strings.Count(item, "<svg") != 1 {
		t.Errorf("active item must hold the lock icon and the badge, got:\n%s", item)
	}

	navlistAssertOrder(t, item, "History", navlistBadgeMarker)

	if strings.Contains(out, "hx-get") {
		t.Errorf("NavPlain must not render hx-get in:\n%s", out)
	}
}

func TestNavlistPartialSwap(t *testing.T) {
	t.Parallel()

	props := navlistProps()
	props.NavWiring = NavPartialSwap
	out := navlistRender(t, ownList(props))
	if count := strings.Count(out, `hx-get="/a"`); count != len(props.Rows) {
		t.Errorf("hx-get count = %d, want %d in:\n%s", count, len(props.Rows), out)
	}

	if !strings.Contains(out, `hx-target="#appshell-content"`) || !strings.Contains(out, `hx-swap="outerHTML"`) {
		t.Errorf("hx-target or hx-swap missing in:\n%s", out)
	}
}

func TestNavlistPartialSwapLocalHref(t *testing.T) {
	t.Parallel()

	external := []string{"https://panel.example.com/", "//panel.example.com/x", "#top", "mailto:a@b.c"}
	orientations := map[string]ownListOrientation{
		"vertical":   ownListVertical,
		"horizontal": ownListHorizontal,
		"rail":       ownListRail,
	}
	for name, orientation := range orientations {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			rows := make([]ownRow, 1, 1+len(external))
			rows[0] = ownRow{row: navRow{href: "/items", label: "Items"}}
			for _, href := range external {
				rows = append(rows, ownRow{row: navRow{href: href, label: "Row " + href}})
			}

			props := navlistProps()
			props.Orientation, props.NavWiring, props.Rows = orientation, NavPartialSwap, rows
			out := navlistRender(t, ownList(props))

			local := navlistAnchor(t, out, `href="/items"`)
			for _, attr := range []string{`hx-get="/items"`, `hx-push-url="/items"`, `hx-target="#appshell-content"`, `hx-swap="outerHTML"`} {
				if !strings.Contains(local, attr) {
					t.Errorf("local row: %q missing in:\n%s", attr, local)
				}
			}

			for _, href := range external {
				anchor := navlistAnchor(t, out, `href="`+href+`"`)
				for _, attr := range []string{"hx-get", "hx-push-url", "hx-target", "hx-swap"} {
					if strings.Contains(anchor, attr) {
						t.Errorf("row %s must not carry %q in:\n%s", href, attr, anchor)
					}
				}
			}
		})
	}
}

// navlistAnchor returns the opening tag of the anchor whose href attribute is the given text.
func navlistAnchor(t *testing.T, out, hrefAttr string) string {
	t.Helper()

	hrefAt := strings.Index(out, hrefAttr)
	if hrefAt < 0 {
		t.Fatalf("%q missing in:\n%s", hrefAttr, out)
	}

	start := strings.LastIndex(out[:hrefAt], "<a")
	end := strings.Index(out[hrefAt:], ">")

	return out[start : hrefAt+end+1]
}

func TestNavlistHorizontal(t *testing.T) {
	t.Parallel()

	props := navlistProps()
	props.Orientation = ownListHorizontal
	out := navlistRender(t, ownList(props))
	if strings.Contains(out, "<aside") || strings.Contains(out, "<details") {
		t.Errorf("horizontal list must not render aside or details in:\n%s", out)
	}

	navlistAssertOrder(t, out, "Home", "Guide")
	navlistAssertOrder(t, out, "Guide", "History")
	if !strings.Contains(out, navlistBadgeMarker) {
		t.Errorf("badge marker missing in:\n%s", out)
	}
}

func TestNavlistRail(t *testing.T) {
	t.Parallel()

	props := navlistProps()
	props.Orientation = ownListRail
	out := navlistRender(t, ownList(props))
	if !strings.Contains(out, `aria-label="History"`) || strings.Contains(out, navlistBadgeMarker) {
		t.Errorf("rail must name History and drop the badge in:\n%s", out)
	}

	if !strings.Contains(out, `>H</span></a>`) {
		t.Errorf("row without an icon must show its glyph in:\n%s", out)
	}
}

func TestNavlistNoRows(t *testing.T) {
	t.Parallel()

	for _, orientation := range []ownListOrientation{ownListVertical, ownListHorizontal, ownListRail} {
		t.Run(strconv.FormatInt(int64(orientation), 10), func(t *testing.T) {
			t.Parallel()

			props := navlistProps()
			props.Orientation, props.Rows = orientation, nil
			out := navlistRender(t, ownList(props))
			if !strings.Contains(out, "<nav") || strings.Contains(out, "<a ") {
				t.Errorf("no rows must render an empty nav in:\n%s", out)
			}
		})
	}
}

func TestNavlistTriggerButton(t *testing.T) {
	t.Parallel()

	out := navlistRender(t, triggerButton("appshell-mobile-nav"))
	for _, want := range []string{
		`data-tc-overlay-trigger="appshell-mobile-nav"`,
		`aria-controls="appshell-mobile-nav"`,
		"Open navigation",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("%q missing in:\n%s", want, out)
		}
	}
}
