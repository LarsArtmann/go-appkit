package appshell

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestByRuntimeHeader(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		headers map[string]string
		want    bool
	}{
		{name: "htmx request", headers: map[string]string{"HX-Request": "true"}, want: true},
		{name: "datastar request", headers: map[string]string{"Datastar-Request": "true"}, want: true},
		{name: "neither runtime header", headers: nil, want: false},
		{name: "history restore header alone", headers: map[string]string{HeaderHistoryRestore: "true"}, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/pages/one", nil)
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			if got := ByRuntimeHeader(req); got != tt.want {
				t.Errorf("ByRuntimeHeader() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestByQueryParam(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		target   string
		detector string
		want     bool
	}{
		{name: "parameter present", target: "/pages/one?partial=true", detector: "partial", want: true},
		{name: "parameter present but empty", target: "/pages/one?partial=", detector: "partial", want: false},
		{name: "parameter absent", target: "/pages/one", detector: "partial", want: false},
		{name: "empty detector name", target: "/pages/one?partial=true", detector: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tt.target, nil)
			if got := ByQueryParam(tt.detector)(req); got != tt.want {
				t.Errorf("ByQueryParam(%q)() = %v, want %v", tt.detector, got, tt.want)
			}
		})
	}
}

func TestByURLPrefix(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		target string
		prefix string
		want   bool
	}{
		{name: "prefix matches", target: "/partials/list", prefix: "/partials", want: true},
		{name: "prefix does not match", target: "/pages/list", prefix: "/partials", want: false},
		{name: "empty prefix", target: "/pages/list", prefix: "", want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, tt.target, nil)
			if got := ByURLPrefix(tt.prefix)(req); got != tt.want {
				t.Errorf("ByURLPrefix(%q)() = %v, want %v", tt.prefix, got, tt.want)
			}
		})
	}
}

func TestNotSecFetchNavigate(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		mode  string
		setIt bool
		want  bool
	}{
		{name: "mode navigate", mode: "navigate", setIt: true, want: false},
		{name: "mode same-origin", mode: "same-origin", setIt: true, want: true},
		{name: "header absent", mode: "", setIt: false, want: true},
		{name: "different casing", mode: "Navigate", setIt: true, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/pages/one", nil)
			if tt.setIt {
				req.Header.Set("Sec-Fetch-Mode", tt.mode)
			}

			if got := NotSecFetchNavigate(req); got != tt.want {
				t.Errorf("NotSecFetchNavigate() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAny(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		detectors []PartialDetector
		want      bool
	}{
		{name: "none given", detectors: nil, want: false},
		{
			name:      "false then true",
			detectors: []PartialDetector{ByQueryParam("missing"), ByQueryParam("partial")},
			want:      true,
		},
		{name: "nil entry among others", detectors: []PartialDetector{nil, ByQueryParam("partial")}, want: true},
		{
			name:      "all false",
			detectors: []PartialDetector{ByQueryParam("missing"), ByQueryParam("also-missing")},
			want:      false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/pages/one?partial=true", nil)
			if got := Any(tt.detectors...)(req); got != tt.want {
				t.Errorf("Any()() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsHistoryRestore(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		header string
		want   bool
	}{
		{name: "header set", header: HeaderHistoryRestore, want: true},
		{name: "header absent", header: "", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/pages/one", nil)
			if tt.header != "" {
				req.Header.Set(tt.header, "true")
			}

			if got := isHistoryRestore(req); got != tt.want {
				t.Errorf("isHistoryRestore() = %v, want %v", got, tt.want)
			}
		})
	}
}
