package appkit

import (
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

const (
	skillName                 = "appshell"
	skillDescriptionIndicator = "description: >-"
	skillDescriptionIndent    = "  "
	maxDescriptionCharacters  = 1024
	skillFence                = "```"
	frontmatterFence          = "---"
)

var skillFrontmatterKeyPattern = regexp.MustCompile(
	`^(?:allowed-tools|compatibility|disable-model-invocation|license|metadata|user-invocable):(?: |$)`,
)

// TestSkill_FrontmatterIsLoadable pins the loader's rules for SKILL.md: the
// frontmatter opens and closes, the name matches the folder, the description
// stays a folded block within the 1024 characters the skill format allows,
// and the body carries no code fence, because a router routes and holds no
// code.
func TestSkill_FrontmatterIsLoadable(t *testing.T) {
	t.Parallel()

	skill := readSkillFile(t, skillPath)

	if !strings.HasPrefix(skill, frontmatterFence+"\n") {
		t.Fatalf("SKILL.md does not start with a %q line", frontmatterFence)
	}

	lines := strings.Split(skill, "\n")

	closingFence := slices.Index(lines[1:], frontmatterFence)
	if closingFence == -1 {
		t.Fatal("the frontmatter of SKILL.md never closes: no second --- line")
	}

	frontmatter := lines[1 : closingFence+1]
	body := strings.Join(lines[closingFence+2:], "\n")

	t.Run("name matches the folder", func(t *testing.T) {
		t.Parallel()

		nameLine := "name: " + skillName

		if !slices.Contains(frontmatter, nameLine) {
			t.Errorf("the frontmatter of SKILL.md carries no %q line, but the skill folder is %s", nameLine, skillName)
		}

		if folder := filepath.Base(filepath.Dir(skillPath)); folder != skillName {
			t.Errorf("the skill folder is %s, want %s", folder, skillName)
		}
	})

	t.Run("description block", func(t *testing.T) {
		t.Parallel()

		description := skillDescription(t, skill)

		if description == "" {
			t.Error("the description block of SKILL.md holds no line")

			return
		}

		if len(description) > maxDescriptionCharacters {
			t.Errorf(
				"the description of SKILL.md is %d characters, want at most %d",
				len(description),
				maxDescriptionCharacters,
			)
		}
	})

	t.Run("body without code", func(t *testing.T) {
		t.Parallel()

		if strings.TrimSpace(body) == "" {
			t.Error("the body of SKILL.md after the closing --- is empty")

			return
		}

		if strings.Contains(body, skillFence) {
			t.Error("the body of SKILL.md carries a code fence; a router routes, it holds no code")
		}
	})
}

// TestSkill_LinksItsReadme pins that SKILL.md names the README at least once,
// so the link guards can never pass on a skill that routes nowhere.
func TestSkill_LinksItsReadme(t *testing.T) {
	t.Parallel()

	linksReadme := false

	for _, link := range relativeLinks(t, skillPath, readSkillFile(t, skillPath)) {
		if filepath.Base(link.path) == "README.md" {
			linksReadme = true

			break
		}
	}

	if !linksReadme {
		t.Error("SKILL.md links no README.md: the router names no home for the library facts")
	}
}

// skillDescription returns the description as the loader folds it: the lines
// under the block-scalar indicator, joined by single spaces. It fails the
// test when the frontmatter has any other shape, because then the loader sees
// a different text or none at all.
func skillDescription(t *testing.T, skill string) string {
	t.Helper()

	lines := strings.Split(skill, "\n")

	start := slices.Index(lines, skillDescriptionIndicator)
	if start == -1 {
		t.Fatalf(
			"the frontmatter of SKILL.md has no %q line: a plain description ends at the first %q in its prose, "+
				"and the loader rejects the skill",
			skillDescriptionIndicator,
			": ",
		)
	}

	folded := []string{}
	end := start + 1

	for end < len(lines) {
		text, ok := strings.CutPrefix(lines[end], skillDescriptionIndent)
		if !ok {
			break
		}

		if text == "" || strings.TrimSpace(text) != text {
			t.Fatalf(
				"description line %q is not %q plus text without edge whitespace; YAML folds only that shape",
				lines[end],
				skillDescriptionIndent,
			)
		}

		folded = append(folded, text)
		end++
	}

	if end == len(lines) {
		t.Fatal("the description block reaches the end of the file: the frontmatter never closes")
	}

	if terminator := lines[end]; terminator != frontmatterFence &&
		!skillFrontmatterKeyPattern.MatchString(terminator) {
		t.Fatalf(
			"the description block ends at %q, want %q or another frontmatter key",
			terminator,
			frontmatterFence,
		)
	}

	return strings.Join(folded, " ")
}
