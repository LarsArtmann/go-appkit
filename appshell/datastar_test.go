package appshell

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/utils/wire"
)

const (
	datastarOn        = "true"
	datastarPath      = "/datastar"
	datastarPageID    = PageID("datastar-home")
	datastarScriptSrc = "/static/datastar.js"
	datastarContent   = "datastar-content-marker"
	datastarSlot      = "datastar-slot-marker"
	datastarMainTag   = "<main"
)

// datastarComponent renders the given text and answers a write failure with a fixed family error.
func datastarComponent(body string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, body); err != nil {
			return errorfamily.NewRejection("test.datastar.write", "region write failed")
		}

		return nil
	})
}

// datastarRenderMarker is Page.Render of the test page: it returns the content marker component.
func datastarRenderMarker(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
	return datastarComponent(datastarContent), nil
}

// datastarShell builds a shell with RuntimesBoth, a fixed DatastarSrc, one page and one tail slot
// marker, and mounts it through MuxRouter. An empty region keeps the default content region id.
func datastarShell(
	t *testing.T,
	wiring NavWiring,
	region string,
	render func(http.ResponseWriter, *http.Request) (templ.Component, error),
) http.Handler {
	t.Helper()

	cfg := Config{NavWiring: wiring, ContentRegion: region, Runtimes: RuntimesBoth, DatastarSrc: datastarScriptSrc}
	b := New(cfg)
	b.Page(Page{
		ID:      datastarPageID,
		Pattern: "GET " + datastarPath,
		Title:   "Datastar",
		Render:  render,
	})
	b.Slot(SlotTail, SlotContribution{
		Order:  0,
		Assets: nil,
		Render: func(_ *http.Request) (templ.Component, error) { return datastarComponent(datastarSlot), nil },
	})

	shell, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	mux := http.NewServeMux()
	if err := shell.Mount(MuxRouter(mux)); err != nil {
		t.Fatalf("mount: %v", err)
	}

	return mux
}

// datastarServe issues a GET for the test page carrying the given headers and records the answer.
func datastarServe(t *testing.T, handler http.Handler, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, datastarPath, nil)
	for name, value := range header {
		request.Header.Set(name, value)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	return recorder
}

// datastarRegionOpen is the opening tag of the content region element for the given region id.
func datastarRegionOpen(contentID string) string {
	return `<div id="` + contentID + `" tabindex="-1" data-page="` + string(datastarPageID) + `">`
}

// datastarCheckFragment pins the Datastar fragment answer of the design note: status 200, an html
// content type, the selector and mode headers, and the region element around the content without
// frame, slots or script, with the out-of-band sidebar only under boosted navigation.
func datastarCheckFragment(t *testing.T, recorder *httptest.ResponseRecorder, boosted bool, contentID string) {
	t.Helper()

	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d, want %d, body %.300s", recorder.Code, http.StatusOK, recorder.Body.String())
	}

	if got := recorder.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("content type %q, want a text/html prefix", got)
	}

	if got := recorder.Header().Get(wire.HeaderDatastarSelector); got != selectorPrefix+contentID {
		t.Fatalf("selector %q, want %q", got, selectorPrefix+contentID)
	}

	if got := recorder.Header().Get(wire.HeaderDatastarMode); got != datastarModeOuter {
		t.Fatalf("mode %q, want %q", got, datastarModeOuter)
	}

	body := recorder.Body.String()
	if !strings.HasPrefix(body, datastarRegionOpen(contentID)) {
		t.Fatalf("body misses the region element: %.300s", body)
	}

	if !strings.Contains(body, datastarContent) {
		t.Fatalf("body misses the content marker: %.300s", body)
	}

	for _, frame := range []string{datastarMainTag, datastarSlot} {
		if strings.Contains(body, frame) {
			t.Fatalf("body carries %q: %.300s", frame, body)
		}
	}

	if strings.Contains(strings.ToLower(body), scriptOpening) {
		t.Fatalf("body carries a script: %.300s", body)
	}

	sidebarTag := `<aside id="` + contentID + "-sidebar"
	if !boosted {
		if strings.Contains(body, sidebarTag) {
			t.Fatalf("unboosted fragment carries the out-of-band sidebar: %.300s", body)
		}
		if !strings.HasSuffix(body, "</div>") {
			t.Fatalf("fragment does not end with the region close: %.300s", body)
		}

		return
	}

	regionEnd := strings.Index(body, "</div>")
	sidebar := strings.Index(body, sidebarTag)
	if regionEnd < 0 || sidebar <= regionEnd {
		t.Fatalf("sidebar at %d does not follow the region close at %d: %.300s", sidebar, regionEnd, body)
	}
}

// datastarCheckHTMX pins the htmx partial answer: no Datastar headers ever, and the inner
// content alone without the region element under a wiring that does not boost.
func datastarCheckHTMX(t *testing.T, recorder *httptest.ResponseRecorder, boosted bool) {
	t.Helper()

	for _, name := range []string{wire.HeaderDatastarSelector, wire.HeaderDatastarMode} {
		if got := recorder.Header().Get(name); got != "" {
			t.Fatalf("htmx partial carries %s: %q", name, got)
		}
	}

	body := recorder.Body.String()
	if !strings.Contains(body, datastarContent) {
		t.Fatalf("body misses the content marker: %.300s", body)
	}

	if !boosted && strings.Contains(body, datastarRegionOpen(defaultContentRegion)) {
		t.Fatalf("htmx partial carries the region element: %.300s", body)
	}
}

func TestDatastarFragment(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		wiring  NavWiring
		boosted bool
	}{
		{name: "plain links", wiring: NavPlain, boosted: false},
		{name: "boosted links", wiring: NavBoost, boosted: true},
		{name: "partial swap", wiring: NavPartialSwap, boosted: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mux := datastarShell(t, tc.wiring, "", datastarRenderMarker)
			fragment := datastarServe(t, mux, map[string]string{wire.HeaderDatastarRequest: datastarOn})
			datastarCheckFragment(t, fragment, tc.boosted, defaultContentRegion)

			custom := datastarShell(t, tc.wiring, "datastar-panel", datastarRenderMarker)
			renamed := datastarServe(t, custom, map[string]string{wire.HeaderDatastarRequest: datastarOn})
			datastarCheckFragment(t, renamed, tc.boosted, "datastar-panel")

			partial := datastarServe(t, mux, map[string]string{wire.HeaderHXRequest: datastarOn})
			datastarCheckHTMX(t, partial, tc.boosted)
		})
	}
}

func TestDatastarRenderStatus(t *testing.T) {
	t.Parallel()

	mux := datastarShell(t, NavPlain, "", func(w http.ResponseWriter, _ *http.Request) (templ.Component, error) {
		w.WriteHeader(http.StatusServiceUnavailable)

		return datastarComponent(datastarContent), nil
	})
	recorder := datastarServe(t, mux, map[string]string{wire.HeaderDatastarRequest: datastarOn})

	if recorder.Code != http.StatusServiceUnavailable {
		t.Fatalf(
			"status %d, want %d, body %.300s",
			recorder.Code,
			http.StatusServiceUnavailable,
			recorder.Body.String(),
		)
	}
}

func TestDatastarRenderError(t *testing.T) {
	t.Parallel()

	renderErr := errors.New("datastar render failed")
	mux := datastarShell(t, NavPlain, "", func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
		return nil, renderErr
	})
	recorder := datastarServe(t, mux, map[string]string{wire.HeaderDatastarRequest: datastarOn})

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"status %d, want %d, body %.300s",
			recorder.Code,
			http.StatusInternalServerError,
			recorder.Body.String(),
		)
	}

	body := recorder.Body.String()
	if strings.Contains(strings.ToLower(body), scriptOpening) {
		t.Fatalf("error fragment carries a script: %.300s", body)
	}

	if !strings.Contains(body, errorfamily.Transient.DefaultMessage()) {
		t.Fatalf("error fragment misses the built-in message: %.300s", body)
	}
}

func TestDatastarDocument(t *testing.T) {
	t.Parallel()

	t.Run("document loads the source once", func(t *testing.T) {
		t.Parallel()

		mux := datastarShell(t, NavPlain, "", datastarRenderMarker)
		recorder := datastarServe(t, mux, nil)
		body := recorder.Body.String()

		if got := strings.Count(body, datastarScriptSrc); got != 1 {
			t.Fatalf("datastar source appears %d times, want once: %.300s", got, body)
		}

		if strings.Contains(body, "cdn.") {
			t.Fatalf("document carries a CDN host: %.300s", body)
		}

		if !strings.Contains(body, datastarSlot) {
			t.Fatalf("document misses the slot marker: %.300s", body)
		}
	})

	t.Run("history restore stays a document", func(t *testing.T) {
		t.Parallel()

		mux := datastarShell(t, NavPlain, "", datastarRenderMarker)
		recorder := datastarServe(t, mux, map[string]string{
			wire.HeaderDatastarRequest: datastarOn,
			HeaderHistoryRestore:       datastarOn,
		})

		body := recorder.Body.String()
		if !strings.Contains(body, datastarMainTag) {
			t.Fatalf("history restore is not a document: %.300s", body)
		}
	})
}
