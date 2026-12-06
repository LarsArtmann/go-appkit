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
	errorcontractOwn      = "errorcontract own message"
	errorcontractSecret   = "errorcontract secret cause text"
	errorcontractHookBody = "errorcontract hook body"
	errorcontractScript   = "<script>alert(1)</script>"
	errorcontractRegion   = `<div id="appshell-content" tabindex="-1" data-page="page">`
	errorcontractAlert    = `role="alert"`
	errorcontractDoctype  = "<!doctype html>"
	errorcontractCode     = "test.errorcontract"
)

type errorcontractCase struct {
	name    string
	err     error
	status  int
	message string
	library int
}

type errorcontractProbe struct {
	status int
	want   []string
	refuse []string
}

func errorcontractCases() []errorcontractCase {
	secret, code, own := errors.New(errorcontractSecret), errorcontractCode, errorcontractOwn
	client := func(name string, err error, family errorfamily.Family) errorcontractCase {
		return errorcontractCase{
			name: name, err: err, status: family.HTTPStatus(),
			message: errorcontractOwn, library: family.HTTPStatus(),
		}
	}
	server := func(name string, err error, family errorfamily.Family) errorcontractCase {
		return errorcontractCase{
			name: name, err: err, status: statusServerError,
			message: family.DefaultMessage(), library: family.HTTPStatus(),
		}
	}

	cases := make([]errorcontractCase, 0, 8)
	cases = append(cases,
		client("rejection", errorfamily.NewRejection(errorcontractCode, errorcontractOwn), errorfamily.Rejection),
		client("conflict", errorfamily.NewConflict(errorcontractCode, errorcontractOwn), errorfamily.Conflict),
		client("wrapped rejection", errorfamily.WrapRejection(secret, code, own), errorfamily.Rejection),
		server("plain error classifies as transient", secret, errorfamily.Transient),
	)
	for _, family := range []errorfamily.Family{
		errorfamily.Transient, errorfamily.Corruption, errorfamily.Infrastructure, errorfamily.Orchestration,
	} {
		wrapped := errorfamily.Wrap(secret, family, errorcontractCode, errorcontractSecret)
		cases = append(cases, server(family.String(), wrapped, family))
	}

	return cases
}

func errorcontractComponent(body string) templ.Component {
	return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, body); err != nil {
			return errorfamily.NewOrchestration("test.write", "write failed")
		}

		return nil
	})
}

func errorcontractBody() func(http.ResponseWriter, *http.Request) (templ.Component, error) {
	return func(http.ResponseWriter, *http.Request) (templ.Component, error) {
		return errorcontractComponent("errorcontract body"), nil
	}
}

func errorcontractHook(seen *error) Config {
	return Config{ErrorView: func(w http.ResponseWriter, _ *http.Request, err error) {
		*seen = err
		w.WriteHeader(http.StatusTeapot)
		_, _ = io.WriteString(w, errorcontractHookBody)
	}}
}

func errorcontractView(status int, message string, refuse ...string) errorcontractProbe {
	return errorcontractProbe{
		status: status, want: []string{errorcontractAlert, message}, refuse: refuse,
	}
}

func errorcontractHooked(refuse ...string) errorcontractProbe {
	return errorcontractProbe{status: http.StatusTeapot, want: []string{errorcontractHookBody}, refuse: refuse}
}

func errorcontractExpect(
	t *testing.T,
	cfg Config,
	runtime string,
	probe errorcontractProbe,
	render func(http.ResponseWriter, *http.Request) (templ.Component, error),
	slots ...SlotContribution,
) *httptest.ResponseRecorder {
	t.Helper()

	b := New(cfg)
	for _, contribution := range slots {
		b.Slot(SlotTail, contribution)
	}
	b.Page(Page{ID: "page", Pattern: "GET /page", Title: "Error contract", Render: render})

	shell, err := b.Build()
	if err != nil {
		t.Fatalf("build: %v", err)
	}

	mux := http.NewServeMux()
	_ = shell.Mount(MuxRouter(mux))

	request := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/page", nil)
	if runtime != "" {
		request.Header.Set(runtime, "true")
	}

	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, request)

	body := recorder.Body.String()
	if recorder.Code != probe.status {
		t.Fatalf("status %d, want %d, body %.200s", recorder.Code, probe.status, body)
	}

	for _, fragment := range probe.want {
		if !strings.Contains(body, fragment) {
			t.Fatalf("body misses %q: %.200s", fragment, body)
		}
	}

	for _, fragment := range probe.refuse {
		if strings.Contains(body, fragment) {
			t.Fatalf("body carries %q: %.200s", fragment, body)
		}
	}

	return recorder
}

func errorcontractSlot(err error, once bool) SlotContribution {
	calls := 0

	return SlotContribution{Render: func(*http.Request) (templ.Component, error) {
		return templ.ComponentFunc(func(context.Context, io.Writer) error {
			calls++
			if once && calls > 1 {
				return nil
			}

			return err
		}), nil
	}}
}

func TestErrorContractOnTheWire(t *testing.T) {
	t.Parallel()

	for _, tc := range errorcontractCases() {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			library := errorfamily.HTTPStatus(tc.err)
			if got, msg := wireError(tc.err); got != tc.status || msg != tc.message || library != tc.library {
				t.Fatalf("wireError %d %q, want %d %q (library %d)", got, msg, tc.status, tc.message, tc.library)
			}

			render := func(http.ResponseWriter, *http.Request) (templ.Component, error) { return nil, tc.err }
			document := errorcontractView(tc.status, tc.message, errorcontractSecret)
			document.want = append([]string{errorcontractDoctype, errorcontractRegion}, document.want...)
			errorcontractExpect(t, Config{}, "", document, render)

			refused := []string{errorcontractSecret, errorcontractDoctype, scriptOpening, errorcontractRegion}
			partial := errorcontractView(tc.status, tc.message, refused...)
			errorcontractExpect(t, Config{}, wire.HeaderHXRequest, partial, render)

			var seen error
			cfg := errorcontractHook(&seen)
			hooked := errorcontractHooked(errorcontractAlert, errorcontractDoctype)
			errorcontractExpect(t, cfg, "", hooked, render)
			errorcontractExpect(t, cfg, wire.HeaderHXRequest, hooked, render)

			if !errors.Is(seen, tc.err) {
				t.Fatalf("the hook received %v, want %v", seen, tc.err)
			}
		})
	}
}

func TestErrorContractFallback(t *testing.T) {
	t.Parallel()

	brand := templ.ComponentFunc(func(context.Context, io.Writer) error {
		return errorfamily.NewOrchestration(errorcontractCode, errorcontractSecret)
	})
	rejection := errorfamily.NewRejection(errorcontractCode, errorcontractOwn)
	fallback := errorfamily.Orchestration.DefaultMessage()
	page := func(http.ResponseWriter, *http.Request) (templ.Component, error) { return nil, rejection }

	for _, tc := range []struct {
		name   string
		cfg    Config
		render func(http.ResponseWriter, *http.Request) (templ.Component, error)
		slots  []SlotContribution
	}{
		{name: "brand fails on a page error", cfg: Config{Brand: brand}, render: page},
		{
			name: "tail slot fails on every render", render: errorcontractBody(),
			slots: []SlotContribution{errorcontractSlot(rejection, false)},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			probe := errorcontractView(statusServerError, fallback, errorcontractOwn, errorcontractSecret)
			probe.want = probe.want[1:]
			recorder := errorcontractExpect(t, tc.cfg, "", probe, tc.render, tc.slots...)
			if strings.Count(recorder.Body.String(), "\n") != 1 {
				t.Fatalf("the fallback is not one line: %q", recorder.Body.String())
			}
		})
	}
}

func TestErrorContractPartialScript(t *testing.T) {
	t.Parallel()

	scripted := func(http.ResponseWriter, *http.Request) (templ.Component, error) {
		return errorcontractComponent(errorcontractScript), nil
	}
	hidden := []string{scriptOpening, errorcontractDoctype}
	builtin := errorcontractView(statusServerError, errorfamily.Orchestration.DefaultMessage(), hidden...)
	errorcontractExpect(t, Config{}, wire.HeaderHXRequest, builtin, scripted)

	var seen error
	hooked := errorcontractHooked(hidden...)
	errorcontractExpect(t, errorcontractHook(&seen), wire.HeaderHXRequest, hooked, scripted)

	if errorfamily.Code(seen) != codePartialScript || errorfamily.Classify(seen) != errorfamily.Orchestration {
		t.Fatalf("the hook received %v", seen)
	}
}

func TestErrorContractSlotFails(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		err     error
		status  int
		message string
		code    string
	}{
		{
			name: "rejection keeps 400", err: errorfamily.NewRejection(errorcontractCode, errorcontractOwn),
			status: http.StatusBadRequest, message: errorcontractOwn, code: errorcontractCode,
		},
		{
			name: "plain error", err: errors.New(errorcontractSecret), status: statusServerError,
			message: errorfamily.Orchestration.DefaultMessage(), code: codeSlotRenderFailed,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			view := errorcontractView(tc.status, tc.message, errorcontractSecret)
			view.want = append([]string{errorcontractRegion}, view.want...)
			errorcontractExpect(t, Config{}, "", view, errorcontractBody(), errorcontractSlot(tc.err, true))

			var seen error
			always := errorcontractSlot(tc.err, false)
			hooked := errorcontractHooked()
			errorcontractExpect(t, errorcontractHook(&seen), "", hooked, errorcontractBody(), always)

			if !errors.Is(seen, tc.err) || errorfamily.Code(seen) != tc.code {
				t.Fatalf("the hook received %v, want code %s", seen, tc.code)
			}
		})
	}
}
