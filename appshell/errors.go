package appshell

import (
	"fmt"
	"strings"

	errorfamily "github.com/larsartmann/go-error-family"
)

// Error codes of the shell. Build answers with codeInvalid, Shell.Mount and
// MuxRouter answer with codeRouteRejected, and a partial answer that carries a
// script element is reported with codePartialScript.
const (
	codeInvalid       = "appshell.invalid"
	codeRouteRejected = "appshell.route_rejected"
	codePartialScript = "appshell.partial_script"
)

const (
	invalidMessage      = "invalid shell configuration"
	detailPrefix        = "- "
	newline             = "\n"
	patternContextKey   = "pattern"
	pageContextKey      = "page"
	problemSeparator    = ": "
	routeRejectedFormat = "route %q was rejected by the router"
	partialScriptFormat = "page %s: a partial answer contains a script element"
)

// problemLine renders one problem of a Rejection as kind, subject and message.
// An empty subject leaves the middle part out.
func problemLine(kind, subject, message string) string {
	if subject == "" {
		return kind + problemSeparator + message
	}

	return kind + problemSeparator + subject + problemSeparator + message
}

// invalidRejection builds the Rejection Build returns. Every detail becomes
// its own line under the headline, so the caller sees all problems at once.
func invalidRejection(details []string) error {
	if len(details) == 0 {
		return errorfamily.NewRejection(codeInvalid, invalidMessage)
	}

	lines := make([]string, 0, len(details)+1)

	lines = append(lines, invalidMessage+":")
	for _, detail := range details {
		lines = append(lines, detailPrefix+detail)
	}

	return errorfamily.NewRejection(codeInvalid, strings.Join(lines, newline))
}

// routeRejection builds the Rejection Shell.Mount and MuxRouter return when the
// router refuses a pattern. The pattern is kept in the context under the key
// pattern, and a cause stays in the chain for errors.Is.
func routeRejection(pattern string, cause error) error {
	if cause == nil {
		return errorfamily.NewRejection(codeRouteRejected, fmt.Sprintf(routeRejectedFormat, pattern)).
			WithContext(patternContextKey, pattern)
	}

	return errorfamily.WrapRejectionf(cause, codeRouteRejected, routeRejectedFormat, pattern).
		WithContext(patternContextKey, pattern)
}

// partialScriptError builds the Orchestration error for a page whose partial
// answer contains a script element. The page is kept in the context.
func partialScriptError(pageID PageID) error {
	return errorfamily.Newf(errorfamily.Orchestration, codePartialScript, partialScriptFormat, pageID).
		WithContext(pageContextKey, string(pageID))
}
