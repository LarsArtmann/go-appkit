package appshell

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

const (
	getMethod     = "GET"
	pathAnchor    = "/{$}"
	pathSeparator = "/"

	queryMark     = "?"
	fragmentMark  = "#"
	pairSeparator = "&"
	pairGlue      = "="

	emptyPatternProblem   = "is empty"
	unlinkablePathProblem = "path contains whitespace, a query or a fragment"
)

// literalHref derives a navigation href from a literal GET pattern, dropping a trailing {$} anchor.
func literalHref(pattern string) (string, bool) {
	method, path, found := strings.Cut(pattern, " ")
	if !found || method != getMethod || !strings.HasPrefix(path, pathSeparator) {
		return "", false
	}

	if before, ok := strings.CutSuffix(path, pathAnchor); ok {
		path = before + pathSeparator
	}

	if containsUnlinkable(path) || strings.ContainsAny(path, "{}") {
		return "", false
	}

	return path, true
}

// patternProblems lists why a pattern cannot be a page pattern, relying on the standard mux for the grammar.
func patternProblems(pattern string) []string {
	if pattern == "" {
		return []string{emptyPatternProblem}
	}

	_, path, _ := strings.Cut(pattern, " ")

	var problems []string
	if containsUnlinkable(path) {
		problems = append(problems, unlinkablePathProblem)
	}

	if reason, rejected := muxRejection(pattern); rejected {
		problems = append(problems, reason)
	}

	return problems
}

func muxRejection(pattern string) (string, bool) {
	var (
		reason   string
		rejected bool
	)

	func() {
		defer func() {
			if value := recover(); value != nil {
				reason, rejected = withoutPattern(fmt.Sprint(value), pattern), true
			}
		}()

		http.NewServeMux().HandleFunc(pattern, func(http.ResponseWriter, *http.Request) {})
	}()

	return reason, rejected
}

func withoutPattern(reason, pattern string) string {
	quoted := fmt.Sprintf("%q", pattern)
	reason = strings.ReplaceAll(reason, quoted+": ", "")
	reason = strings.ReplaceAll(reason, quoted, "")
	reason = strings.TrimPrefix(reason, "parsing ")

	return strings.TrimSpace(reason)
}

func containsUnlinkable(path string) bool {
	for _, char := range path {
		if char <= ' ' || char == '?' || char == '#' {
			return true
		}
	}

	return false
}

// carryHref appends the carried parameters to the query of href, keeping every repeated value.
func carryHref(href string, values url.Values, params []string) string {
	var pairs []string

	for _, name := range params {
		for _, value := range values[name] {
			pairs = append(pairs, name+pairGlue+url.QueryEscape(value))
		}
	}

	if len(pairs) == 0 {
		return href
	}

	base, fragment, hasFragment := strings.Cut(href, fragmentMark)

	return base + querySeparatorFor(base) + strings.Join(pairs, pairSeparator) + fragmentSuffix(hasFragment, fragment)
}

func querySeparatorFor(base string) string {
	if strings.HasSuffix(base, queryMark) || strings.HasSuffix(base, pairSeparator) {
		return ""
	}

	if strings.Contains(base, queryMark) {
		return pairSeparator
	}

	return queryMark
}

func fragmentSuffix(hasFragment bool, fragment string) string {
	if !hasFragment {
		return ""
	}

	return fragmentMark + fragment
}

// activeAt reports whether the request path lights the row of href, ignoring the href's own query.
func activeAt(href string, alsoActive []string, path string) bool {
	if path == "" {
		return false
	}

	path = normalizeTrailingSlash(path)

	for _, prefix := range alsoActive {
		if prefix == "" {
			continue
		}

		prefix = normalizeTrailingSlash(prefix)
		if path == prefix || strings.HasPrefix(path, prefix+pathSeparator) {
			return true
		}
	}

	hrefPath, _, _ := strings.Cut(href, queryMark)

	hrefPath, _, _ = strings.Cut(hrefPath, fragmentMark)
	if hrefPath == "" {
		return false
	}

	return normalizeTrailingSlash(hrefPath) == path
}

func normalizeTrailingSlash(path string) string {
	if len(path) > len(pathSeparator) {
		return strings.TrimSuffix(path, pathSeparator)
	}

	return path
}
