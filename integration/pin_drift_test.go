package integration_test

import (
	"os"
	"strings"
	"testing"
)

// The documented pin map: what this module MUST resolve for its E2E tests to
// mean what the docs say they mean. A red test here means a release train (or
// a hand edit) moved a pin without updating the documented contract — the
// 2026-09-17 drift class this guard exists for (SUPERB plan v4 C1).
//
// Scope: only contract-relevant pins are fixture-pinned. The go-appkit family
// entries enforce the LATEST-published charter (scripts/check-pin-drift.sh
// additionally asserts each equals the module's newest tag); the cross-repo
// entries (cqrs-htmx, go-sse, httputil) are the composition contracts named in
// AGENTS.md. Routine dependabot bumps of other deps deliberately do NOT touch
// this fixture.
//
// PIN PHILOSOPHY (USER GATE §g-1, decided 2026-09-17 by execution order:
// LATEST-published-only retained). This is the flip point if the philosophy
// ever changes: to ALSO mirror cqrs-htmx setup's older resolution, change the
// seven go-appkit entries to setup's versions and re-point
// scripts/check-pin-drift.sh check 2 at setup/go.mod instead of the newest
// family tag. Nothing else in this file or the script needs to change.
var documentedPins = map[string]string{
	"github.com/larsartmann/go-appkit":                      "v0.14.0",
	"github.com/larsartmann/go-appkit/appshell":             "v0.1.0",
	"github.com/larsartmann/go-appkit/cqrs":                 "v0.11.0",
	"github.com/larsartmann/go-appkit/docs":                 "v0.3.5",
	"github.com/larsartmann/go-appkit/errorpages":           "v0.1.4",
	"github.com/larsartmann/go-appkit/flightrecorder":       "v0.2.1",
	"github.com/larsartmann/go-appkit/flightrecorderhealth": "v0.1.8",
	"github.com/larsartmann/go-appkit/health":               "v0.4.0",
	"github.com/larsartmann/go-appkit/httpx":                "v0.3.0",
	"github.com/larsartmann/go-appkit/otel":                 "v0.4.1",
	"github.com/larsartmann/go-appkit/preset":               "v0.1.2",
	"github.com/larsartmann/go-appkit/realtime":             "v0.2.1",
	"github.com/larsartmann/go-appkit/security":             "v0.3.1",
	"github.com/larsartmann/go-appkit/systemd":              "v0.2.1",

	"github.com/larsartmann/cqrs-htmx/v4": "v4.19.1",
	// The 2026-11-06 hold on cqrs-htmx + go-sse is LIFTED (2026-11-28). Its
	// recorded unblock trigger is met: catalog v4.15.1 is migrated (requires
	// a-h/templ v0.3.1100, no templ.ResolveAttributeValue left in its
	// generated code) and this graph resolves templ-components v1.27.2, so the
	// pair bumped together with templ-components exactly as the trigger
	// prescribed. No held_pins entry remains in scripts/check-pin-drift.sh.
	"github.com/larsartmann/go-sse":         "v0.7.0",
	"github.com/larsartmann/go-sse/ssetest": "v0.5.0",
	"github.com/larsartmann/httputil":       "v1.9.1",

	// Composition-contract legs (T14, 2026-09-29): the third-party surfaces
	// the composition tests exercise. These are VERSION-LOCKED to the pins
	// the published family modules carry (go-health v0.10.0 = MVS-raised by
	// go-health-dashboard v0.13.3 — integration bumps the dashboard for the
	// templ v0.3.1100 line since health v0.3.2's dashboard v0.12.2 predates
	// it; appkit/health v0.3.2 itself still pairs go-health v0.8.1 and
	// predates WithVersion stamps, so the probe mounts stay version-less via
	// versionlessProbeRoutes — re-aligns when health's next train adopts
	// dashboard v0.13.x; go-flightrecorder v0.2.1 = otel v0.2.0's floor (the
	// upstream async-capture race fix) — frh/cqrs still pin v0.2.0 on their
	// trains, safe: they never combine Reset with async captures;
	// samber/do v2.1.0 = frh's pin) — deliberately NOT asserted against the
	// proxy LATEST by scripts/check-pin-drift.sh; re-align by hand when the
	// owning family module bumps them.
	//
	// 2026-12-08: the dependency sweep of that day raised integration's own
	// requires to the newest published tags of both surfaces, go-health v0.11.0
	// and go-flightrecorder v0.2.2. The published family modules still carry
	// v0.10.0 and v0.2.1 on their tags, so MVS takes integration's pair; every
	// other test of this module passes on it (hermetic suite, 2026-12-08).
	// Re-align again when a family tag carries newer ones.
	"github.com/larsartmann/go-flightrecorder": "v0.2.2",
	"github.com/larsartmann/go-health":         "v0.11.0",
	"github.com/samber/do/v2":                  "v2.1.0",
}

// documentedGoDirective pins the language version this module (and the rest of
// the repository, per AGENTS.md and go.work) is documented against. The
// accidental go 1.27.1 directive bump on 2026-09-17 broke every local
// workspace command; a deliberate toolchain bump must land here, in
// integration/go.mod, in go.work, and in AGENTS.md in the same change.
// 2026-09-28: integration joined the root/go.work/health 1.27.1 side of the
// unification (go mod tidy); 2026-09-29: all 11 modules unified at 1.27.1;
// 2026-10-12: floor-trained to 1.27.2 (cqrs-htmx v4.14.0 requires >=1.27.2;
// also clears GO-2026-6617) across all 12 go.mods + go.work.
// 2026-11-07: floor-trained to 1.27.4 (clears stdlib GO-2026-6859
// crypto/x509) across all 14 go.mods + go.work.
// 2026-11-22: owner set the published floor to major.minor `go 1.27` (root
// go.mod); this module's own directive stays 1.27.4 because `go mod tidy`
// forces it up to the highest go version in the dependency graph (published
// appkit tags); go.work rides the max member directive (Go rejects a lower
// workspace line, measured 2026-11-23).
const documentedGoDirective = "1.27.4"

func TestGoModPinsMatchDocumentedPins(t *testing.T) {
	t.Parallel()

	direct, _, _ := parseGoMod(t)

	for mod, want := range documentedPins {
		got, ok := direct[mod]

		if !ok {
			t.Errorf("go.mod no longer requires %s directly — update documentedPins", mod)

			continue
		}
		if got != want {
			t.Errorf("pin drift: %s resolved to %s, documented pin is %s (release train without the pin/doc bump?)",
				mod, got, want)
		}
	}

	for mod := range direct {
		if !strings.HasPrefix(mod, "github.com/larsartmann/go-appkit") {
			continue
		}
		if _, documented := documentedPins[mod]; !documented {
			t.Errorf("go.mod requires undocumented family module %s — add it to documentedPins", mod)
		}
	}
}

func TestGoModHasNoFilesystemReplaceDirectives(t *testing.T) {
	t.Parallel()

	_, _, hasReplace := parseGoMod(t)

	if hasReplace {
		t.Error("go.mod carries a replace directive — NEVER tag a module whose go.mod has one " +
			"(working-tree replaces are for cross-repo debugging only and must be removed before tagging)")
	}
}

func TestGoModGoDirectiveMatchesDocumentedToolchain(t *testing.T) {
	t.Parallel()

	_, goDirective, _ := parseGoMod(t)

	if goDirective != documentedGoDirective {
		t.Errorf("go directive is %s, documented toolchain is %s — a toolchain bump must update "+
			"integration/go.mod, go.work, root go.mod, and AGENTS.md together", goDirective, documentedGoDirective)
	}
}

// parseGoMod reads this module's go.mod (dependency-free: the module pins
// published tags and must not grow a golang.org/x/mod dependency just to read
// its own manifest) and returns its direct requires, go directive, and whether
// any replace directive exists.
func parseGoMod(t *testing.T) (map[string]string, string, bool) {
	t.Helper()

	data, err := os.ReadFile("go.mod")
	if err != nil {
		t.Fatalf("read go.mod: %v", err)
	}

	direct := make(map[string]string)
	goDirective := ""
	hasReplace := false
	inRequireBlock := false

	for line := range strings.SplitSeq(string(data), "\n") {
		l := strings.TrimSpace(line)

		switch {
		case strings.HasPrefix(l, "require ("):
			inRequireBlock = true
		case inRequireBlock && l == ")":
			inRequireBlock = false
		case strings.HasPrefix(l, "replace"):
			hasReplace = true
		case strings.HasPrefix(l, "go "):
			goDirective = strings.TrimSpace(strings.TrimPrefix(l, "go "))
		case inRequireBlock, strings.HasPrefix(l, "require "):
			fields := strings.Fields(l)

			if len(fields) >= 2 && !strings.Contains(l, "// indirect") {
				direct[fields[0]] = fields[1]
			}
		}
	}

	return direct, goDirective, hasReplace
}
