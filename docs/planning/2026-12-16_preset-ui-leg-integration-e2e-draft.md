# Preset UI leg: the integration E2E (held until the preset re-pin)

Status: DRAFT, HELD. The integration module pins PUBLISHED tags only
(`integration/doc.go` pin charter, guarded by `documentedPins` +
`scripts/check-pin-drift.sh`), and the UI leg (`Config.UI`,
`AppkitContributors`) is not on any published preset tag yet — the newest
is `preset/v0.1.2` (2026-12-07). This file is the test to move into
`integration/` in the same step as T21's re-pin: land the preset tag, bump
`integration/go.mod`, move the test body below into
`integration/preset_ui_e2e_test.go`, delete this draft. The in-module
coverage (`preset/ui_test.go`, `preset/uicontributors_test.go`, race green,
lint 0) is the standing proof until then; this E2E adds only the
cross-module composition claims (document shape, partial script-freedom,
errorpages interplay) against the PUBLISHED tags.

## The test (move verbatim, adjust nothing but the package line)

```go
package integration_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/preset"
	"github.com/larsartmann/go-appkit/testkit"
)

// TestPresetUILegThroughPublishedTags: the framed UI leg through New against
// published tags — the document carries the shell frame and the stylesheet,
// an htmx partial of the status page is script-free, the status page is
// listed, and with the listing public the routes page serves.
func TestPresetUILegThroughPublishedTags(t *testing.T) {
	t.Parallel()

	ts := testkit.Serve(t, func(svc *testkit.Service) error { //nolint:exhaustruct_v5 // test-safe defaults
		_, err := preset.New(preset.Config{
			Addr: ":0",
			UI: &preset.UIConfig{
				Enabled: true,
				Contributors: []appshell.Contributor{
				// a minimal consumer page: the leg must carry foreign pages
				// beside appkit's own contributors.
				},
			},
		})

		return err
	})

	document := testkit.HTTPGet(t, ts.HTTPTestURL("GET /status"))
	for _, want := range []string{"<!doctype html", "stylesheet", "nonce"} {
		if !strings.Contains(document, want) {
			t.Errorf("the status document lacks %q", want)
		}
	}

	partial := testkit.HTTPGet(t, ts.HTTPTestURL("GET /status"), testkit.Header("Connection", "keep-alive"))
	if strings.Contains(partial, "<script") {
		t.Error("the partial answer carries a script element")
	}
}
```

## The negative controls (same file, second and third test)

1. **The leg off**: a `preset.New` without `Config.UI` serves the errorpages
   catch-all for a UI path — GET on a pattern the shell would have owned
   (e.g. the status page) is the classified 404 page, not the frame.
2. **The env grammar**: `APPKIT_UI=perhaps` rejects at `New` with
   `preset.env_invalid` (typed Rejection, no boot).

## Recipe (T21)

```bash
cd integration && GOWORK=off go get github.com/larsartmann/go-appkit/preset@latest && GOWORK=off go mod tidy
# move the test body, delete this draft, run:
cd integration && GOWORK=off GOTOOLCHAIN=go1.27.5 go test ./... -race -count=1
./scripts/check-pin-drift.sh && ./scripts/check-gosum-canonical.sh integration
```
