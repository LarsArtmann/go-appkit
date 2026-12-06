package appshell

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	errorfamily "github.com/larsartmann/go-error-family"
)

func TestShellPageMeta(t *testing.T) {
	t.Parallel()

	pageMeta := PageMeta{ID: "orders", Title: "Orders", Href: "/orders"}
	linkMeta := PageMeta{ID: "login", Title: "Login", Href: "/login"}
	shell := newShell(Config{}, shellTables{
		pages: map[PageID]*frozenPage{"orders": {page: Page{ID: "orders"}, meta: pageMeta}},
		metas: map[PageID]PageMeta{"orders": pageMeta, "login": linkMeta},
	})

	tests := []struct {
		name    string
		id      PageID
		want    PageMeta
		wantErr bool
	}{
		{name: "declared page", id: "orders", want: pageMeta},
		{name: "declared link", id: "login", want: linkMeta},
		{name: "unknown id", id: "nope", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := shell.PageMeta(tc.id)
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				if code := errorfamily.Code(err); code != codeInvalid {
					t.Errorf("code = %q, want %q", code, codeInvalid)
				}
				if !strings.Contains(err.Error(), unknownPageMessage) {
					t.Errorf("error %q does not name the problem", err)
				}
				if got != (PageMeta{}) {
					t.Errorf("meta = %+v, want the zero value", got)
				}

				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tc.want {
				t.Errorf("meta = %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestShellIsPartial(t *testing.T) {
	t.Parallel()

	always := PartialDetector(func(*http.Request) bool { return true })
	request := func(header string, value string) *http.Request {
		r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/orders", nil)
		if header != "" {
			r.Header.Set(header, value)
		}

		return r
	}

	tests := []struct {
		name string
		cfg  Config
		req  *http.Request
		want bool
	}{
		{name: "default detector htmx", cfg: Config{}, req: request("HX-Request", "true"), want: true},
		{name: "default detector plain", cfg: Config{}, req: request("", ""), want: false},
		{name: "custom detector", cfg: Config{Partial: always}, req: request("", ""), want: true},
		{
			name: "history restore",
			cfg:  Config{Partial: always},
			req:  request(HeaderHistoryRestore, "true"),
			want: false,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			shell := newShell(tc.cfg, shellTables{})
			if got := shell.IsPartial(tc.req); got != tc.want {
				t.Errorf("IsPartial = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestShellAccess(t *testing.T) {
	t.Parallel()

	fixed := func(verdict Access) Gate {
		return func(*http.Request) Access { return verdict }
	}
	shell := newShell(Config{}, shellTables{gates: map[GateName]Gate{
		"hide":  fixed(AccessHide),
		"lock":  fixed(AccessLock),
		"allow": fixed(AccessAllow),
		"odd":   fixed(Access(9)),
		"nil":   nil,
	}})
	r := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)

	tests := []struct {
		name     string
		requires GateName
		want     Access
	}{
		{name: "empty gate name", requires: "", want: AccessAllow},
		{name: "undeclared gate", requires: "missing", want: AccessHide},
		{name: "declared hide", requires: "hide", want: AccessHide},
		{name: "declared lock", requires: "lock", want: AccessLock},
		{name: "declared allow", requires: "allow", want: AccessAllow},
		{name: "out of range verdict", requires: "odd", want: AccessHide},
		{name: "nil gate", requires: "nil", want: AccessHide},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := shell.access(tc.requires, r); got != tc.want {
				t.Errorf("access = %v, want %v", got, tc.want)
			}
		})
	}
}
