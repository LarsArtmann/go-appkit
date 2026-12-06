package appshell

import (
	"bytes"
	"context"
	"io"
	"strings"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/layout"
)

// marker returns a component that writes the given text, standing in for a slot component.
func marker(text string) templ.ComponentFunc {
	return func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, text); err != nil {
			return errorfamily.NewRejection("frame.write", "frame test write failed")
		}

		return nil
	}
}

func TestFrameRendersDocument(t *testing.T) {
	t.Parallel()
	base := layout.DefaultPageProps()
	base.Title = "Frame"
	base.HTMXVersion = ""
	buffer := &bytes.Buffer{}
	err := frame(frameProps{
		Base:   base,
		Shell:  layout.AppShellProps{Content: marker("main-content")},
		Banner: marker("[[banner]]"),
		Tail:   []templ.Component{marker("[[tail-a]]"), marker("[[tail-b]]")},
	}).Render(context.Background(), buffer)
	if err != nil {
		t.Fatalf("frame render failed: %v", err)
	}
	out := buffer.String()
	const doctypeHTML = "<!doctype html>"
	if len(out) < len(doctypeHTML) || !strings.EqualFold(out[:len(doctypeHTML)], doctypeHTML) {
		t.Errorf("output does not start with <!DOCTYPE html>: %.40s", out)
	}
	bannerAt := strings.Index(out, "[[banner]]")
	if bannerAt < 0 {
		t.Fatalf("banner marker missing from output")
	}
	contentAt := strings.LastIndex(out, "main-content")
	if contentAt < 0 {
		t.Fatalf("shell content marker missing from output")
	}
	if bannerAt > contentAt {
		t.Errorf("banner at %d renders after the shell content marker at %d", bannerAt, contentAt)
	}
	cssAt := strings.Index(out, "app.css")
	bodyAt := strings.Index(out, "<body")
	if cssAt < 0 || bodyAt < cssAt {
		t.Errorf("app.css at %d and body tag at %d missing or out of order", cssAt, bodyAt)
	}
	for _, name := range []string{"[[tail-a]]", "[[tail-b]]"} {
		if got := strings.Count(out, name); got != 1 {
			t.Errorf("tail marker %s rendered %d times, want exactly once", name, got)
		}
	}
	tailA := strings.Index(out, "[[tail-a]]")
	tailB := strings.Index(out, "[[tail-b]]")
	if tailA < bannerAt || tailB < tailA {
		t.Errorf("tail markers out of order: banner %d, tail-a %d, tail-b %d", bannerAt, tailA, tailB)
	}
}

func TestHeadAssetsRendersSlotsInOrder(t *testing.T) {
	t.Parallel()
	buffer := &bytes.Buffer{}
	err := headAssets(headAssetsProps{
		Datastar: marker("[[datastar]]"),
		Assets: []assetView{
			{asset: Asset{URL: "/a.js", Kind: AssetScript}},
			{asset: Asset{URL: "/b.js", Kind: AssetScript, Defer: true, Nonced: true}, nonce: "n1"},
			{asset: Asset{URL: "/c.css", Kind: AssetStylesheet}},
		},
		Extra: marker("[[extra]]"),
	}).Render(context.Background(), buffer)
	if err != nil {
		t.Fatalf("headAssets render failed: %v", err)
	}
	out := buffer.String()
	datastarAt := strings.Index(out, "[[datastar]]")
	scriptAAt := strings.Index(out, `src="/a.js"`)
	scriptBAt := strings.Index(out, `src="/b.js"`)
	relAt := strings.Index(out, `rel="stylesheet"`)
	linkAt := strings.Index(out, `href="/c.css"`)
	extraAt := strings.Index(out, "[[extra]]")
	if datastarAt < 0 || scriptAAt < 0 || scriptBAt < 0 || relAt < 0 || linkAt < 0 || extraAt < 0 {
		t.Fatalf("a slot is missing: datastar %d, script-a %d, script-b %d, rel %d, link %d, extra %d",
			datastarAt, scriptAAt, scriptBAt, relAt, linkAt, extraAt)
	}
	if datastarAt > scriptAAt || scriptAAt > scriptBAt || scriptBAt > relAt || relAt > linkAt || linkAt > extraAt {
		t.Errorf("slots out of order: datastar %d, script-a %d, script-b %d, rel %d, link %d, extra %d",
			datastarAt, scriptAAt, scriptBAt, relAt, linkAt, extraAt)
	}
	plainScript := out[scriptAAt:scriptBAt]
	if strings.Contains(plainScript, "defer") || strings.Contains(plainScript, "nonce") {
		t.Errorf("plain script tag carries defer or nonce: %q", plainScript)
	}
	deferredScript := out[scriptBAt:relAt]
	if !strings.Contains(deferredScript, "defer") || !strings.Contains(deferredScript, `nonce="n1"`) {
		t.Errorf("deferred script tag misses defer or nonce: %q", deferredScript)
	}
	if strings.Contains(out, `defer=""`) || strings.Contains(out, `nonce=""`) {
		t.Errorf("output contains an empty attribute: %q", out)
	}
}
