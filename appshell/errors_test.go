package appshell

import (
	"errors"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestErrorsContract(t *testing.T) {
	t.Parallel()

	t.Run("code family and status", errorsCheckCodeFamily)
	t.Run("invalid message", errorsCheckInvalidMessage)
	t.Run("route with cause", errorsCheckRouteCause)
	t.Run("route without cause", errorsCheckRouteNoCause)
	t.Run("partial script context", errorsCheckPartialScript)
	t.Run("problem line", errorsCheckProblemLine)
}

func errorsCheckCodeFamily(t *testing.T) {
	t.Helper()
	t.Parallel()

	sentinel := errors.New("sentinel")
	cases := []struct {
		name   string
		err    error
		code   string
		family errorfamily.Family
		status int
	}{
		{"invalid", invalidRejection([]string{"a"}), codeInvalid, errorfamily.Rejection, 400},
		{"route", routeRejection("GET /x", sentinel), codeRouteRejected, errorfamily.Rejection, 400},
		{"partial script", partialScriptError("home"), codePartialScript, errorfamily.Orchestration, 500},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := errorfamily.Code(tc.err); got != tc.code {
				t.Errorf("code = %q, want %q", got, tc.code)
			}
			if got := errorfamily.Classify(tc.err); got != tc.family {
				t.Errorf("family = %v, want %v", got, tc.family)
			}
			if got := errorfamily.HTTPStatus(tc.err); got != tc.status {
				t.Errorf("status = %d, want %d", got, tc.status)
			}
		})
	}
}

func errorsCheckInvalidMessage(t *testing.T) {
	t.Helper()
	t.Parallel()

	cases := []struct {
		name    string
		details []string
		want    string
	}{
		{"none", nil, "invalid shell configuration"},
		{"one", []string{"first"}, "invalid shell configuration:\n- first"},
		{"two", []string{"first", "second"}, "invalid shell configuration:\n- first\n- second"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var familyErr *errorfamily.Error
			if !errors.As(invalidRejection(tc.details), &familyErr) {
				t.Fatal("not an *errorfamily.Error")
			}
			if got := familyErr.Message(); got != tc.want {
				t.Errorf("message = %q, want %q", got, tc.want)
			}
		})
	}
}

func errorsCheckRouteCause(t *testing.T) {
	t.Helper()
	t.Parallel()

	sentinel := errors.New("sentinel")
	err := routeRejection("GET /x", sentinel)
	if !errors.Is(err, sentinel) {
		t.Error("cause not visible to errors.Is")
	}
	var familyErr *errorfamily.Error
	if !errors.As(err, &familyErr) {
		t.Fatal("not an *errorfamily.Error")
	}
	if got := familyErr.ContextValue("pattern"); got != "GET /x" {
		t.Errorf("pattern = %q", got)
	}
	if got := familyErr.Message(); got != `route "GET /x" was rejected by the router` {
		t.Errorf("message = %q", got)
	}
}

func errorsCheckRouteNoCause(t *testing.T) {
	t.Helper()
	t.Parallel()

	err := routeRejection("GET /x", nil)
	if err == nil {
		t.Fatal("nil error")
	}
	if got := err.Error(); got != `[rejection:appshell.route_rejected] route "GET /x" was rejected by the router` {
		t.Errorf("Error() = %q", got)
	}
}

func errorsCheckPartialScript(t *testing.T) {
	t.Helper()
	t.Parallel()

	var familyErr *errorfamily.Error
	if !errors.As(partialScriptError(PageID("home")), &familyErr) {
		t.Fatal("not an *errorfamily.Error")
	}
	if got := familyErr.ContextValue("page"); got != "home" {
		t.Errorf("page = %q", got)
	}
	if got := familyErr.Message(); got != "page home: a partial answer contains a script element" {
		t.Errorf("message = %q", got)
	}
}

func errorsCheckProblemLine(t *testing.T) {
	t.Helper()
	t.Parallel()

	cases := map[string]string{
		"page:home:missing": problemLine("page", "home", "missing"),
		"icon::missing":     problemLine("icon", "", "missing"),
	}
	want := map[string]string{"page:home:missing": "page: home: missing", "icon::missing": "icon: missing"}
	for name, got := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if got != want[name] {
				t.Errorf("= %q, want %q", got, want[name])
			}
		})
	}
}
