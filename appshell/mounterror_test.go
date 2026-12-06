package appshell

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	mountGate       = "mount-gate"
	mountOwnCode    = "test.code"
	mountOwnMessage = "own rejection message"
	mountSummary    = "summary"
)

// mountCase is one request against the mounted shell, shared by both mount test files.
type mountCase struct {
	name   string
	path   string
	header map[string]string
	cfg    Config
	code   int
	prefix string
	want   []string
	refuse []string
}

// mountShell builds a shell with a public, a locked and a hidden page, every Render being render(path).
func mountShell(
	t *testing.T,
	cfg Config,
	render func(string, http.ResponseWriter) (templ.Component, error),
) http.Handler {
	t.Helper()

	b := New(cfg)
	b.Gate(mountGate, func(r *http.Request) Access {
		if strings.HasSuffix(r.URL.Path, "/hidden") {
			return AccessHide
		}

		return AccessLock
	})
	for _, path := range []string{"/public", "/locked", "/hidden"} {
		b.Page(mountPageFor(path, render))
	}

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

func mountPageFor(path string, render func(string, http.ResponseWriter) (templ.Component, error)) Page {
	requires := GateName("")
	if path != "/public" {
		requires = mountGate
	}

	return Page{
		ID: PageID(path[1:]), Pattern: "GET " + path, Title: path, Requires: requires,
		Render: func(w http.ResponseWriter, _ *http.Request) (templ.Component, error) { return render(path, w) },
	}
}

func mountContent(string, http.ResponseWriter) (templ.Component, error) {
	return mountComponent(mountPageBody), nil
}

func mountServe(t *testing.T, handler http.Handler, path string, header map[string]string) *httptest.ResponseRecorder {
	t.Helper()

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
	for name, value := range header {
		request.Header.Set(name, value)
	}

	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)

	return recorder
}

func mountCheck(t *testing.T, recorder *httptest.ResponseRecorder, tc mountCase) {
	t.Helper()

	body := recorder.Body.String()
	if recorder.Code != tc.code {
		t.Fatalf("status %d, want %d, body %.200s", recorder.Code, tc.code, body)
	}

	if tc.prefix != "" && !strings.HasPrefix(body, tc.prefix) {
		t.Fatalf("body misses the prefix %q: %.200s", tc.prefix, body)
	}

	for _, fragment := range tc.want {
		if !strings.Contains(body, fragment) {
			t.Fatalf("body misses %q: %.200s", fragment, body)
		}
	}

	for _, fragment := range tc.refuse {
		if strings.Contains(body, fragment) {
			t.Fatalf("body carries %q: %.200s", fragment, body)
		}
	}
}

func TestMountErrors(t *testing.T) {
	t.Parallel()

	renderErr := errors.New("render failed")
	plain := errorfamily.NewRejection(mountOwnCode, mountOwnMessage)

	for _, tc := range []struct {
		name    string
		err     error
		code    int
		message string
		hook    bool
	}{
		{name: "hook owns the response", err: renderErr, code: http.StatusTeapot, hook: true},
		{name: "rejection keeps its message", err: plain, code: http.StatusBadRequest, message: mountOwnMessage},
		{name: "server family answers generic", err: renderErr, code: http.StatusInternalServerError, message: errorfamily.Transient.DefaultMessage()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var got error
			cfg := Config{}
			if tc.hook {
				cfg.ErrorView = func(w http.ResponseWriter, _ *http.Request, err error) {
					got = err
					w.WriteHeader(tc.code)
				}
			}

			mux := mountShell(t, cfg, func(string, http.ResponseWriter) (templ.Component, error) { return nil, tc.err })
			recorder := mountServe(t, mux, "/public", nil)

			if tc.hook {
				if recorder.Code != tc.code || !errors.Is(got, renderErr) {
					t.Fatalf("status %d, hook got %v", recorder.Code, got)
				}

				return
			}

			if status, message := wireError(tc.err); status != tc.code || message != tc.message {
				t.Fatalf("wireError %d %q, want %d %q", status, message, tc.code, tc.message)
			}

			probe := mountCase{code: tc.code, prefix: mountFrameStart, want: []string{tc.message}}
			if tc.code == statusServerError {
				probe.refuse = []string{"render failed"}
			}

			mountCheck(t, recorder, probe)
		})
	}
}

func TestMountRouteRejection(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ name, first, second string }{
		{name: "bad pattern", first: "GET /b", second: "GET /a/{b"},
		{name: "duplicate pattern", first: "GET /a", second: "GET /a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			router := MuxRouter(http.NewServeMux())
			if err := router.Handle(tc.first, http.NotFoundHandler(), mountSummary); err != nil {
				t.Fatalf("first: %v", err)
			}

			err := router.Handle(tc.second, http.NotFoundHandler(), mountSummary)
			if errorfamily.Code(err) != codeRouteRejected || !strings.Contains(err.Error(), tc.second) {
				t.Fatalf("got %v", err)
			}
		})
	}
}

type mountFailingRouter struct{ err error }

func (m mountFailingRouter) Handle(string, http.Handler, string) error { return m.err }

func TestMountRouterError(t *testing.T) {
	t.Parallel()

	b := New(Config{})
	b.Page(mountPageFor("/public", mountContent))
	shell, err := b.Build()
	if err != nil {
		t.Fatal(err)
	}

	sentinel := errors.New("router refused")
	if err := shell.Mount(mountFailingRouter{err: sentinel}); !errors.Is(err, sentinel) {
		t.Fatalf("got %v", err)
	}
}
