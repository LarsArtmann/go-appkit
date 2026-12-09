package appshell

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

const (
	classInventoryDir        = "."
	classInventoryFile       = "appshell-classes.txt"
	classInventoryFileMode   = 0o644
	classInventoryRegenerate = "cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go test -run TestClassInventoryFreshness -count=1 -update ."

	classInventoryTemplSuffix     = ".templ"
	classInventoryGoSuffix        = ".go"
	classInventoryTestSuffix      = "_test.go"
	classInventoryGeneratedSuffix = "_templ.go"

	classInventoryHeader = `# appshell class inventory: GENERATED, do not edit.
# Regenerate: ` + classInventoryRegenerate + `
# Without -update, the same command fails on drift: regenerate and commit the file with the change that caused it.
# Purpose (templ-components ADR-0045 and ADR-0050): a tracked, environment-independent scan corpus of this package's sources for the synced stylesheet layout, so Tailwind sees every class appshell renders.
# Copy next to your app.css and add: @source "./appshell-classes.txt";
`
)

// TestClassInventoryFreshness guards appshell-classes.txt, the class inventory templ-components ADR-0045
// defines and its synced stylesheet layout (ADR-0050) delivers: appshell renders Tailwind classes in its own
// templates, so a consumer on that layout gets a partly unstyled shell under a passing `tc css check` whenever
// the file lags its sources. The test rebuilds the inventory from every .templ and .go source of the package
// directory, `*_test.go` and `*_templ.go` excluded, and byte-compares it with the committed file, so an
// edited source fails the suite until the file is regenerated with
// `cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go test -run TestClassInventoryFreshness -count=1 -update .`
// and committed with the change.
func TestClassInventoryFreshness(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir(classInventoryDir)
	if err != nil {
		t.Fatalf("read %s: %v", classInventoryDir, err)
	}

	names, err := classInventoryInputs(entries)
	if err != nil {
		t.Fatalf("%s would be empty: %v", classInventoryFile, err)
	}

	slices.Sort(names)

	got := classInventoryBuild(t, names)
	if *goldenUpdate {
		if err := os.WriteFile(classInventoryFile, got, classInventoryFileMode); err != nil {
			t.Fatalf("write %s: %v", classInventoryFile, err)
		}

		t.Logf("wrote %s from %d files", classInventoryFile, len(names))

		return
	}

	want, err := os.ReadFile(classInventoryFile)
	if err != nil {
		t.Fatalf(
			"read %s: %v (from the repository root, run `%s`, then commit the file)",
			classInventoryFile,
			err,
			classInventoryRegenerate,
		)
	}

	if !bytes.Equal(got, want) {
		t.Errorf(
			"%s is stale: the committed file and the package sources first differ at line %d. "+
				"From the repository root, run `%s` and commit the file with the change that caused the drift",
			classInventoryFile,
			classInventoryDiffLine(got, want),
			classInventoryRegenerate,
		)
	}
}

func classInventoryInputs(entries []os.DirEntry) ([]string, error) {
	names := make([]string, 0, len(entries))
	templates := 0
	for _, entry := range entries {
		name := entry.Name()
		template := strings.HasSuffix(name, classInventoryTemplSuffix)
		source := strings.HasSuffix(name, classInventoryGoSuffix)
		skipped := entry.IsDir() ||
			strings.HasSuffix(name, classInventoryTestSuffix) ||
			strings.HasSuffix(name, classInventoryGeneratedSuffix)
		switch {
		case skipped || (!template && !source):
			continue
		case template:
			templates++
		}

		names = append(names, name)
	}

	if templates == 0 {
		return nil, fmt.Errorf("the package directory yields no %s file", classInventoryTemplSuffix)
	}

	return names, nil
}

func classInventoryBuild(t *testing.T, names []string) []byte {
	t.Helper()

	var inventory strings.Builder
	inventory.WriteString(classInventoryHeader)
	for _, name := range names {
		source, err := os.ReadFile(name)
		if err != nil {
			t.Fatalf("read %s: %v", name, err)
		}

		inventory.WriteString("\n# ---- " + name + " ----\n")
		inventory.Write(source)
		if !bytes.HasSuffix(source, []byte("\n")) {
			inventory.WriteString("\n")
		}
	}

	return []byte(strings.TrimRight(inventory.String(), "\n") + "\n")
}

func classInventoryDiffLine(got, want []byte) int {
	gotLines, wantLines := bytes.Split(got, []byte("\n")), bytes.Split(want, []byte("\n"))
	for index := range min(len(gotLines), len(wantLines)) {
		if !bytes.Equal(gotLines[index], wantLines[index]) {
			return index + 1
		}
	}

	return min(len(gotLines), len(wantLines)) + 1
}
