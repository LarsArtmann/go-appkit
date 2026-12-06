package appshell

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/utils/wire"
)

const (
	mountAnswered   = "answered by render"
	mountWrapHeader = "X-Mount-Wrap"
	mountStatus     = http.StatusServiceUnavailable
	mountOn         = "true"

	mountFrameStart    = "<!doctype html>"
	mountRegionElement = `<div id="appshell-content" tabindex="-1" data-page="public">`
	mountRegionAnswer  = mountRegionElement + "<p>content</p></div>"
	mountPageBody      = "<p>content</p>"
	mountSidebarTag    = `<aside id="appshell-content-sidebar"`
	mountSwapOOB       = `hx-swap-oob="true"`
)

func mountComponent(body string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, body); err != nil {
			return errorfamily.NewRejection("test.write", "write failed")
		}

		return nil
	})
}

func TestMountAnswers(t *testing.T) {
	t.Parallel()

	for _, tc := range []mountCase{
		{name: "document", code: http.StatusOK, prefix: mountFrameStart, want: []string{mountRegionAnswer}},
		{
			name: "htmx partial", header: map[string]string{wire.HeaderHXRequest: mountOn}, code: http.StatusOK,
			want: []string{mountPageBody}, refuse: []string{mountFrameStart, mountRegionElement, scriptOpening},
		},
		{
			name: "history restore", code: http.StatusOK, prefix: mountFrameStart,
			header: map[string]string{wire.HeaderHXRequest: mountOn, HeaderHistoryRestore: mountOn},
			want:   []string{mountRegionAnswer},
		},
		{
			name: "datastar", header: map[string]string{wire.HeaderDatastarRequest: mountOn}, code: http.StatusOK,
			want: []string{mountRegionAnswer}, refuse: []string{mountFrameStart, scriptOpening},
		},
		{
			name: "boosted partial", header: map[string]string{wire.HeaderHXRequest: mountOn},
			cfg:    Config{NavWiring: NavBoost},
			code:   http.StatusOK,
			want:   []string{mountRegionAnswer, mountSidebarTag, mountSwapOOB},
			refuse: []string{mountFrameStart, scriptOpening},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			recorder := mountServe(t, mountShell(t, tc.cfg, mountContent), "/public", tc.header)
			mountCheck(t, recorder, tc)

			if got := recorder.Header().Get("Content-Type"); got != htmlContentType {
				t.Fatalf("content type %q, want %q", got, htmlContentType)
			}
			if tc.header[wire.HeaderDatastarRequest] == "" {
				return
			}

			selector := recorder.Header().Get(wire.HeaderDatastarSelector)
			mode := recorder.Header().Get(wire.HeaderDatastarMode)
			if selector != selectorPrefix+defaultContentRegion || mode != datastarModeOuter {
				t.Fatalf("datastar headers selector %q mode %q", selector, mode)
			}
		})
	}
}

// mountFlushProbe wraps the real writer and records the first status, the body
// and the flushes that passed through it.
type mountFlushProbe struct {
	writer  http.ResponseWriter
	status  int
	body    strings.Builder
	flushed bool
}

func (m *mountFlushProbe) Header() http.Header { return m.writer.Header() }

func (m *mountFlushProbe) WriteHeader(status int) {
	if m.status == 0 {
		m.status = status
	}

	m.writer.WriteHeader(status)
}

func (m *mountFlushProbe) Flush() { m.flushed = true }

func (m *mountFlushProbe) Write(payload []byte) (int, error) {
	_, _ = m.body.Write(payload)

	return m.writer.Write(payload) //nolint:wrapcheck // a response writer's write error is forwarded unchanged
}

func TestMountRenderWrites(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		probe     mountCase
		body      string // the body the page writes itself, "" = nothing, so its component answers
		component bool   // the page returns a component instead of answering itself
	}{
		{
			name: "status and body mean answered",
			probe: mountCase{
				code: mountStatus, want: []string{mountAnswered}, refuse: []string{mountFrameStart},
			},
			body: mountAnswered,
		},
		{
			name: "status only keeps the frame",
			probe: mountCase{
				code: mountStatus, prefix: mountFrameStart,
				want: []string{mountRegionAnswer}, refuse: []string{mountAnswered},
			},
			component: true,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			mux := mountShell(t, Config{}, func(_ string, w http.ResponseWriter) (templ.Component, error) {
				w.WriteHeader(mountStatus)
				_ = http.NewResponseController(w).Flush()
				if tc.body != "" {
					_, _ = fmt.Fprint(w, tc.body)
				}
				if tc.component {
					return mountComponent(mountPageBody), nil
				}

				return nil, nil //nolint:nilnil // (nil, nil) is Page.Render's answered contract
			})
			probe := &mountFlushProbe{writer: httptest.NewRecorder(), status: 0, flushed: false}
			mux.ServeHTTP(probe, httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/public", nil))
			recorder, ok := probe.writer.(*httptest.ResponseRecorder)
			if !ok {
				t.Fatalf("probe writer is %T, want *httptest.ResponseRecorder", probe.writer)
			}

			mountCheck(t, recorder, tc.probe)
			if probe.status != mountStatus || !probe.flushed {
				t.Fatal("the response controller did not reach the probe writer")
			}
		})
	}
}

// mountWrapDouble is the Wrap middleware of the gate test. It marks the header and
// hands its recording writer down to the page instead of the one it received.
type mountWrapDouble struct {
	probe *mountFlushProbe
	calls atomic.Int64
}

func (m *mountWrapDouble) wrap(_ PageMeta, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		m.calls.Add(1)
		w.Header().Set(mountWrapHeader, mountOn)
		m.probe.writer = w
		next.ServeHTTP(m.probe, r)
	})
}

// mountCheckSeen asserts the first status and the body that passed through the
// Wrap writer: the prefix, the wanted and the refused fragments of the case.
func mountCheckSeen(t *testing.T, probe *mountFlushProbe, tc mountCase) {
	t.Helper()

	if probe.status != tc.code {
		t.Fatalf("the wrap writer saw status %d, want %d", probe.status, tc.code)
	}

	seen := probe.body.String()

	if tc.prefix != "" && !strings.HasPrefix(seen, tc.prefix) {
		t.Fatalf("the wrap writer missed the prefix %q: %.200s", tc.prefix, seen)
	}

	for _, fragment := range tc.want {
		if !strings.Contains(seen, fragment) {
			t.Fatalf("the wrap writer missed %q: %.200s", fragment, seen)
		}
	}

	for _, fragment := range tc.refuse {
		if strings.Contains(seen, fragment) {
			t.Fatalf("the wrap writer carried %q: %.200s", fragment, seen)
		}
	}
}

func TestMountWrapAndGates(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		probe   mountCase
		wrapped bool
		renders bool
		// calls is how often Wrap's handler ran; 0 means the page never reached Wrap.
		calls int64
	}{
		{
			probe: mountCase{
				name: "allowed", path: "/public", code: http.StatusOK, prefix: mountFrameStart,
				want: []string{mountRegionAnswer},
			},
			wrapped: true, renders: true, calls: 1,
		},
		{
			probe: mountCase{
				name: "locked", path: "/locked", code: http.StatusOK, prefix: mountFrameStart,
				want: []string{lockedCardHeading}, refuse: []string{mountPageBody},
			},
			wrapped: true, renders: false, calls: 1,
		},
		{
			probe: mountCase{
				name: "hidden", path: "/hidden", code: http.StatusNotFound,
				want: []string{"404 page not found"}, refuse: []string{mountFrameStart, mountPageBody},
			},
			wrapped: false, renders: false, calls: 0,
		},
	} {
		t.Run(tc.probe.name, func(t *testing.T) {
			t.Parallel()

			var ran atomic.Bool
			probe := &mountFlushProbe{status: 0, flushed: false}
			double := mountWrapDouble{probe: probe}
			mux := mountShell(
				t,
				Config{Wrap: double.wrap},
				func(path string, w http.ResponseWriter) (templ.Component, error) {
					if path == tc.probe.path {
						ran.Store(true)
					}

					return mountContent(path, w)
				},
			)
			recorder := mountServe(t, mux, tc.probe.path, nil)
			mountCheck(t, recorder, tc.probe)

			header := recorder.Header().Get(mountWrapHeader)
			if (header == mountOn) != tc.wrapped || ran.Load() != tc.renders {
				t.Fatalf("wrap header %q, render ran %v", header, ran.Load())
			}

			if double.calls.Load() != tc.calls {
				t.Fatalf("wrap ran %d times, want %d", double.calls.Load(), tc.calls)
			}

			if !tc.wrapped {
				if probe.body.String() != "" {
					t.Fatalf("the wrap writer saw a body: %.200s", probe.body.String())
				}

				return
			}

			seen := mountCase{
				code: tc.probe.code, prefix: tc.probe.prefix, want: tc.probe.want, refuse: tc.probe.refuse,
			}
			mountCheckSeen(t, probe, seen)
		})
	}
}
