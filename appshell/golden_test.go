package appshell

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var goldenUpdate = flag.Bool("update", false, "rewrite the golden files under testdata/golden")

const (
	goldenDir, goldenTraceFile    = "testdata/golden", "trace.txt"
	goldenFileMode, goldenDirMode = 0o600, 0o750
	goldenInlineScriptMarker      = "[inline script: %d bytes, sha256: %s]"
	goldenInlineScriptOpen        = "<script"
	goldenInlineScriptClose       = "</script>"

	// goldenInlineScriptLimit is the body length in bytes above which a golden document collapses a script body.
	goldenInlineScriptLimit = 16384
)

type goldenPolicy struct {
	runtimes    Runtimes
	wiring      NavWiring
	theme       ThemePolicy
	csp         CSPPosture
	mobile      MobileNav
	datastarSrc string
	htmxSrc     string
}

func goldenVary(base goldenPolicy, change func(*goldenPolicy)) goldenPolicy {
	change(&base)

	return base
}

func goldenNoncePosture(p *goldenPolicy) { p.csp = CSPNonce }

// goldenCollapse replaces the body of every script element whose body is longer than goldenInlineScriptLimit by a marker holding the byte count and the SHA-256 of the body, because the inlined runtime is tens of kilobytes per document: a hash pins it exactly while a dependency bump shows as a one-line change instead of a file-sized diff.
func goldenCollapse(doc string) string {
	var collapsed strings.Builder
	for rest := doc; ; {
		open := strings.Index(rest, goldenInlineScriptOpen)
		if open < 0 {
			collapsed.WriteString(rest)

			return collapsed.String()
		}
		tagEnd := strings.Index(rest[open:], ">")
		bodyEnd := strings.Index(rest[open:], goldenInlineScriptClose)
		if tagEnd < 0 || bodyEnd < 0 {
			collapsed.WriteString(rest)

			return collapsed.String()
		}
		collapsed.WriteString(rest[:open+tagEnd+1])
		collapsed.WriteString(goldenScriptBody(rest[open+tagEnd+1 : open+bodyEnd]))
		rest = rest[open+bodyEnd:]
	}
}

// goldenScriptBody returns a script body, or its inline script marker when the body is longer than goldenInlineScriptLimit.
func goldenScriptBody(body string) string {
	if len(body) <= goldenInlineScriptLimit {
		return body
	}

	sum := sha256.Sum256([]byte(body))

	return fmt.Sprintf(goldenInlineScriptMarker, len(body), hex.EncodeToString(sum[:]))
}

func goldenCheck(t *testing.T, name, got string) {
	t.Helper()
	path := filepath.Join(goldenDir, name)
	if *goldenUpdate {
		if err := os.MkdirAll(goldenDir, goldenDirMode); err != nil {
			t.Fatalf("mkdir %s: %v", goldenDir, err)
		}
		if err := os.WriteFile(path, []byte(got), goldenFileMode); err != nil {
			t.Fatalf("write %s: %v", path, err)
		}
		t.Logf("wrote %s", path)

		return
	}
	want, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v (run with -update to generate)", path, err)
	}
	if got == string(want) {
		return
	}
	gotLines, wantLines := strings.Split(got, "\n"), strings.Split(string(want), "\n")
	for i := range min(len(gotLines), len(wantLines)) {
		if gotLines[i] != wantLines[i] {
			t.Errorf("%s differs at line %d: got %.80s want %.80s", path, i+1, gotLines[i], wantLines[i])

			return
		}
	}
	t.Errorf("%s differs in length: got %d lines want %d", path, len(gotLines), len(wantLines))
}

func TestGoldenDocuments(t *testing.T) {
	t.Parallel()

	// The baseline builds. A single axis value that needs an inline script (htmx, both, the library theme
	// script, the drawer) sits on the nearest building baseline: the same with CSPNonce.
	base := goldenPolicy{RuntimesNone, NavPlain, ThemeCookie, CSPNoInline, MobileStrip, "/datastar.js", ""}
	nonce := goldenVary(base, goldenNoncePosture)
	htmxDrawer := goldenVary(nonce, func(p *goldenPolicy) { p.runtimes, p.mobile = RuntimesHTMX, MobileDrawer })
	bothRail := goldenVary(
		nonce,
		func(p *goldenPolicy) { p.runtimes, p.wiring, p.mobile = RuntimesBoth, NavPartialSwap, MobileRail },
	)
	preload := goldenVary(
		base,
		func(p *goldenPolicy) { p.runtimes, p.theme, p.htmxSrc = RuntimesHTMX, ThemePreload, goldenHTMXSrc },
	)
	tests := []struct {
		name   string
		policy goldenPolicy
	}{
		{"baseline.html", base},
		{"runtimes-htmx.html", goldenVary(nonce, func(p *goldenPolicy) { p.runtimes = RuntimesHTMX })},
		{"runtimes-datastar.html", goldenVary(base, func(p *goldenPolicy) { p.runtimes = RuntimesDatastar })},
		{"runtimes-both.html", goldenVary(nonce, func(p *goldenPolicy) { p.runtimes = RuntimesBoth })},
		{"wiring-boost.html", goldenVary(base, func(p *goldenPolicy) { p.wiring = NavBoost })},
		{"wiring-partial-swap.html", goldenVary(base, func(p *goldenPolicy) { p.wiring = NavPartialSwap })},
		{"theme-script.html", goldenVary(nonce, func(p *goldenPolicy) { p.theme = ThemeScript })},
		{"theme-preload.html", goldenVary(base, func(p *goldenPolicy) { p.theme = ThemePreload })},
		{"csp-nonce.html", nonce},
		{"mobile-drawer.html", goldenVary(nonce, func(p *goldenPolicy) { p.mobile = MobileDrawer })},
		{"mobile-rail.html", goldenVary(base, func(p *goldenPolicy) { p.mobile = MobileRail })},
		{"combo-htmx-nonce-drawer.html", htmxDrawer},
		{"combo-script-free-cookie-no-inline-strip.html", base},
		{"combo-both-partial-swap-nonce-rail.html", bothRail},
		{"combo-preload-htmx-no-inline-strip.html", preload},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			doc, err := goldenDocument(tt.policy)
			if err != nil {
				t.Fatalf("document: %v", err)
			}
			goldenCheck(t, tt.name, goldenCollapse(doc))
		})
	}
}
