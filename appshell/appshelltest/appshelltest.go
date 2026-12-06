// Package appshelltest holds test helpers an app uses to pin what its shell must hold on every page.
package appshelltest

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit/appshell"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/utils/wire"
)

const (
	codeMountFailed     = "appshelltest.mount_failed"
	codeScriptInPartial = "appshelltest.script_in_partial"
	codeNotAPartial     = "appshelltest.not_a_partial"

	documentPath      = "/"
	groupSeparator    = "; "
	headerValueTrue   = "true"
	scriptOpening     = "<script"
	pathSeparator     = ", "
	mountFailedFormat = "appshelltest could not mount the shell"
	scriptFormat      = "partial answers that contain a script element: %s"
	notPartialFormat  = "paths the partial detector did not treat as a partial, so their body was not inspected: %s"
)

// PartialsScriptFree mounts the shell on a fresh ServeMux, requests every destination it exposes
// as an htmx partial and returns an error naming every path whose answer contains a script element,
// which a per-request nonce could never let run. The destinations are the non-empty hrefs of
// Shell.Nav for a plain document request (the listed pages and links) followed by the paths
// argument, each once; a destination a gate hides or the navigation policy deselects is not in
// Shell.Nav, so the caller passes it through paths, as for any page the app did not list. A page
// whose Render writes its own body and returns (nil, nil) is still inspected, because the shell's
// own refusal only sees components. A path is inspected only when Shell.IsPartial says the
// request is a partial; otherwise it is reported as not inspected, and the caller passes the path
// in the form the detector recognizes (for example "/history?partial=1" under ByQueryParam) or
// checks Config.Partial.
func PartialsScriptFree(shell *appshell.Shell, paths ...string) error {
	mux := http.NewServeMux()
	if err := shell.Mount(appshell.MuxRouter(mux)); err != nil {
		return errorfamily.WrapRejectionf(err, codeMountFailed, mountFailedFormat)
	}

	document := httptest.NewRequestWithContext(context.Background(), http.MethodGet, documentPath, nil)

	offenders, notInspected := appshelltestProbe(shell, mux, appshelltestPaths(shell, document, paths))
	if len(offenders) == 0 && len(notInspected) == 0 {
		return nil
	}

	return appshelltestReport(offenders, notInspected)
}

// appshelltestProbe requests every path with the htmx runtime header. It returns the paths whose
// answer is a partial that contains a script element, and the paths the shell did not treat as partials.
func appshelltestProbe(shell *appshell.Shell, mux http.Handler, paths []string) ([]string, []string) {
	offenders := make([]string, 0, len(paths))

	notInspected := make([]string, 0, len(paths))
	for _, path := range paths {
		partial := httptest.NewRequestWithContext(context.Background(), http.MethodGet, path, nil)
		partial.Header.Set(wire.HeaderHXRequest, headerValueTrue)

		if !shell.IsPartial(partial) {
			notInspected = append(notInspected, path)

			continue
		}

		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, partial)

		if strings.Contains(strings.ToLower(recorder.Body.String()), scriptOpening) {
			offenders = append(offenders, path)
		}
	}

	return offenders, notInspected
}

// appshelltestReport builds one error naming the offenders and the paths that were not inspected, as two labeled groups.
func appshelltestReport(offenders, notInspected []string) error {
	segments := make([]string, 0, 2)

	for _, group := range []struct {
		format string
		paths  []string
	}{{scriptFormat, offenders}, {notPartialFormat, notInspected}} {
		if len(group.paths) > 0 {
			segments = append(segments, fmt.Sprintf(group.format, strings.Join(group.paths, pathSeparator)))
		}
	}

	return errorfamily.Newf(
		errorfamily.Orchestration,
		appshelltestCode(offenders),
		"%s",
		strings.Join(segments, groupSeparator),
	)
}

// appshelltestCode is the code of the report: the offender code when a script was found, the not-a-partial code otherwise.
func appshelltestCode(offenders []string) string {
	if len(offenders) > 0 {
		return codeScriptInPartial
	}

	return codeNotAPartial
}

// appshelltestPaths lists every destination to request: the navigation hrefs, then the paths argument, each once, in order.
func appshelltestPaths(shell *appshell.Shell, document *http.Request, paths []string) []string {
	all := make([]string, 0, len(paths)+len(shell.Nav(document)))
	for _, item := range shell.Nav(document) {
		all = append(all, item.Href)
	}

	all = append(all, paths...)

	unique := make([]string, 0, len(all))
	for _, path := range all {
		if path != "" && !slices.Contains(unique, path) {
			unique = append(unique, path)
		}
	}

	return unique
}

// TestPartialsScriptFree fails the test with the error PartialsScriptFree returns for the shell
// and the paths.
func TestPartialsScriptFree(tb testing.TB, shell *appshell.Shell, paths ...string) {
	tb.Helper()

	if err := PartialsScriptFree(shell, paths...); err != nil {
		tb.Fatalf("%v", err)
	}
}
