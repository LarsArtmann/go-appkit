package appshell

import (
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestLiteralHref(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		pattern string
		want    string
		ok      bool
	}{
		{"history", "GET /history", "/history", true},
		{"anchor root", "GET /{$}", "/", true},
		{"root", "GET /", "/", true},
		{"docs trailing slash", "GET /docs/", "/docs/", true},
		{"nested anchor", "GET /a/{$}", "/a/", true},
		{"parameter", "GET /items/{id}", "", false},
		{"wildcard", "GET /items/{id...}", "", false},
		{"post", "POST /items", "", false},
		{"no method", "/items", "", false},
		{"host", "GET example.com/x", "", false},
		{"brace inside", "GET /a/{b}/c", "", false},
		{"closing brace", "GET /a/}", "", false},
		{"empty", "", "", false},
		{"tab in path", "GET /a\tb", "", false},
		{"query in path", "GET /a?b=1", "", false},
		{"fragment in path", "GET /a#x", "", false},
		{"two spaces", "GET  /a", "", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			href, ok := literalHref(tc.pattern)
			if href != tc.want || ok != tc.ok {
				t.Fatalf("literalHref(%q) = %q, %v; want %q, %v", tc.pattern, href, ok, tc.want, tc.ok)
			}
		})
	}
}

func TestPatternProblems(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		pattern string
		wantNil bool
		want    []string
	}{
		{"empty", "", false, []string{"is empty"}},
		{"unclosed brace", "GET /a/{b", false, nil},
		{"double slash", "GET //a", false, nil},
		{"wildcard not last", "GET /a/{b...}/c", false, nil},
		{"whitespace", "GET /a b", false, []string{unlinkablePathProblem}},
		{"query", "GET /a?b=1", false, []string{unlinkablePathProblem}},
		{"fragment", "GET /a#x", false, []string{unlinkablePathProblem}},
		{"plain", "GET /x", true, nil},
		{"anchor", "GET /{$}", true, nil},
		{"post", "POST /x", true, nil},
		{"other method", "BOGUS /x", true, nil},
		{"host", "GET example.com/x", true, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := patternProblems(tc.pattern)
			if tc.wantNil {
				if got != nil {
					t.Fatalf("patternProblems(%q) = %q; want nil", tc.pattern, got)
				}

				return
			}
			if len(got) == 0 {
				t.Fatalf("patternProblems(%q) = nil; want %q", tc.pattern, tc.want)
			}
			for _, want := range tc.want {
				if !slices.Contains(got, want) {
					t.Fatalf("patternProblems(%q) = %q; want it to contain %q", tc.pattern, got, want)
				}
			}
			for _, reason := range got {
				if tc.pattern != "" && strings.Contains(reason, tc.pattern) {
					t.Fatalf("patternProblems(%q) reason %q repeats the pattern", tc.pattern, reason)
				}
			}
		})
	}
}

func TestPatternProblemsText(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name    string
		pattern string
		want    []string
	}{
		{"double slash", "GET //a", []string{"at offset 4: non-CONNECT pattern with unclean path can never match"}},
		{"query", "GET /a?b=1", []string{unlinkablePathProblem}},
		{"fragment", "GET /a#x", []string{unlinkablePathProblem}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := patternProblems(tc.pattern)
			if !slices.Equal(got, tc.want) {
				t.Fatalf("patternProblems(%q) = %q; want exactly %q", tc.pattern, got, tc.want)
			}
		})
	}
}

func TestCarryHref(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		href   string
		values url.Values
		params []string
		want   string
	}{
		{"repeated value", "/items", url.Values{"tag": {"a", "b"}}, []string{"tag"}, "/items?tag=a&tag=b"},
		{"existing query", "/items?x=1", url.Values{"tag": {"a"}}, []string{"tag"}, "/items?x=1&tag=a"},
		{"absent parameter", "/items?x=1", url.Values{"other": {"a"}}, []string{"tag"}, "/items?x=1"},
		{"declared order", "/items", url.Values{"z": {"1"}, "a": {"2"}}, []string{"z", "a"}, "/items?z=1&a=2"},
		{"escaped value", "/items", url.Values{"q": {"a b"}}, []string{"q"}, "/items?q=a+b"},
		{"empty params", "/items", url.Values{"q": {"a"}}, nil, "/items"},
		{"fragment", "/items#top", url.Values{"q": {"a"}}, []string{"q"}, "/items?q=a#top"},
		{"query and fragment", "/items?x=1#top", url.Values{"q": {"a"}}, []string{"q"}, "/items?x=1&q=a#top"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := carryHref(tc.href, tc.values, tc.params)
			if got != tc.want {
				t.Fatalf("carryHref(%q) = %q; want %q", tc.href, got, tc.want)
			}
		})
	}
}

func TestActiveAt(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name       string
		href       string
		alsoActive []string
		path       string
		want       bool
	}{
		{"exact", "/docs", nil, "/docs", true},
		{"request trailing slash", "/docs", nil, "/docs/", true},
		{"href trailing slash", "/docs/", nil, "/docs", true},
		{"root only root", "/", nil, "/x", false},
		{"root exact", "/", nil, "/", true},
		{"prefix segment", "/console", []string{"/console"}, "/console/x", true},
		{"prefix longer segment", "/console", []string{"/console"}, "/consolex", false},
		{"prefix trailing slash", "/home", []string{"/console/"}, "/console/x", true},
		{"href with query", "/items?x=1", nil, "/items", true},
		{"empty prefix", "/x", []string{""}, "/x", true},
		{"empty prefix only", "/x", []string{""}, "/y", false},
		{"empty href", "", []string{"/y"}, "/y", true},
		{"empty href no match", "", nil, "/y", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := activeAt(tc.href, tc.alsoActive, tc.path); got != tc.want {
				t.Fatalf("activeAt(%q, %q, %q) = %v; want %v", tc.href, tc.alsoActive, tc.path, got, tc.want)
			}
		})
	}
}
