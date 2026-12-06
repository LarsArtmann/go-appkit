package appshelltest

import (
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit/appshell"
)

const (
	appshelltestPartialParam    = "partial"
	appshelltestPartialQuery    = "?partial=1"
	appshelltestGroupSeparator  = "; "
	appshelltestScriptLabel     = "script element"
	appshelltestNotPartialLabel = "did not treat as a partial"
	appshelltestPlainPath       = "/plain"
)

func TestPartialsScriptFreeHonorsDetector(t *testing.T) {
	t.Parallel()

	query := appshell.ByQueryParam(appshelltestPartialParam)
	script := "<script>x</script>"
	tests := []struct {
		name         string
		cfg          appshell.Config
		pages        []*appshelltestPage
		paths        []string
		offenders    []string
		notInspected []string
	}{
		{
			name: "default detector inspects a plain path",
			pages: []*appshelltestPage{
				{id: "plain", pattern: appshelltestPlainPath, body: "<p>plain</p>", listed: true},
			},
		},
		{
			name: "query detector does not inspect a plain path",
			cfg:  appshell.Config{Partial: query},
			pages: []*appshelltestPage{
				{id: "plain", pattern: appshelltestPlainPath, body: "<p>plain</p>", listed: true},
			},
			notInspected: []string{appshelltestPlainPath},
		},
		{
			name:  "query detector inspects the path in its own form",
			cfg:   appshell.Config{Partial: query},
			pages: []*appshelltestPage{{id: "plain", pattern: appshelltestPlainPath, body: "<p>plain</p>"}},
			paths: []string{appshelltestPlainPath + appshelltestPartialQuery},
		},
		{
			name: "query detector catches a script under its own form",
			cfg:  appshell.Config{Partial: query},
			pages: []*appshelltestPage{
				{id: "plain", pattern: appshelltestPlainPath, body: "<p>plain</p>", listed: true},
				{id: "bad", pattern: appshelltestBadPath, body: script, answered: true},
			},
			paths:        []string{appshelltestBadPath + appshelltestPartialQuery},
			offenders:    []string{appshelltestBadPath + appshelltestPartialQuery},
			notInspected: []string{appshelltestPlainPath},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := PartialsScriptFree(appshelltestShell(t, tt.cfg, tt.pages, nil), tt.paths...)
			if len(tt.offenders) == 0 && len(tt.notInspected) == 0 {
				if err != nil {
					t.Fatalf("expected no error, got %v", err)
				}

				return
			}

			if err == nil {
				t.Fatalf("expected an error naming %v and %v, got nil", tt.offenders, tt.notInspected)
			}

			appshelltestAssertGroup(t, err.Error(), appshelltestScriptLabel, tt.offenders)
			appshelltestAssertGroup(t, err.Error(), appshelltestNotPartialLabel, tt.notInspected)
		})
	}
}

// appshelltestAssertGroup checks that the message segment carrying the label names exactly the expected paths.
func appshelltestAssertGroup(t *testing.T, message, label string, expected []string) {
	t.Helper()

	var group string
	for segment := range strings.SplitSeq(message, appshelltestGroupSeparator) {
		if strings.Contains(segment, label) {
			group = segment
		}
	}

	if len(expected) == 0 {
		if group != "" {
			t.Fatalf("expected no %q group, got %q", label, message)
		}

		return
	}

	if group == "" {
		t.Fatalf("expected a %q group, got %q", label, message)
	}

	for _, path := range expected {
		if !strings.Contains(group, path) {
			t.Fatalf("expected the %q group to name %s, got %q", label, path, message)
		}
	}
}
