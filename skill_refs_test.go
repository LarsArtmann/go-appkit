package appkit

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode"
)

const skillPath = ".agents/skills/appshell/SKILL.md"

const (
	skillName                 = "appshell"
	skillReferencesDir        = "references"
	skillDescriptionIndicator = "description: >-"
	skillDescriptionIndent    = "  "
	maxDescriptionCharacters  = 1024
	skillFence                = "```"
	frontmatterFence          = "---"
)

var skillLinkPattern = regexp.MustCompile(`\]\(([^)]+)\)`)

var skillFrontmatterKeyPattern = regexp.MustCompile(
	`^(?:allowed-tools|compatibility|disable-model-invocation|license|metadata|user-invocable):(?: |$)`,
)

type markdownLink struct {
	file     string
	target   string
	path     string
	fragment string
}

// TestSkill_RelativeLinksResolve pins that every relative link in every
// markdown file of the skill opens a real file, resolved against the
// directory of the file that carries the link. The skill is a router: a link
// that lands nowhere is the whole skill lost.
func TestSkill_RelativeLinksResolve(t *testing.T) {
	t.Parallel()

	links := skillRelativeLinks(t)

	if len(links) == 0 {
		t.Fatal("the skill carries no relative link")
	}

	for _, link := range links {
		t.Run(link.target, func(t *testing.T) {
			t.Parallel()

			resolved := filepath.Join(filepath.Dir(link.file), link.path)

			if _, err := os.Stat(resolved); err != nil {
				t.Errorf(
					"skill file %s links %q, which resolves to %s, and that file does not exist: %v",
					link.file,
					link.target,
					resolved,
					err,
				)
			}
		})
	}
}

// TestSkill_LinkFragmentsHaveHeadings pins that a link with a fragment lands
// on a heading the target file really renders, under GitHub's anchor rule, so
// a renamed heading cannot strand a router step.
func TestSkill_LinkFragmentsHaveHeadings(t *testing.T) {
	t.Parallel()

	fragmentLinks := []markdownLink{}

	for _, link := range skillRelativeLinks(t) {
		if link.fragment != "" {
			fragmentLinks = append(fragmentLinks, link)
		}
	}

	if len(fragmentLinks) == 0 {
		t.Fatal("no relative link in the skill carries a fragment")
	}

	for _, link := range fragmentLinks {
		t.Run(link.target, func(t *testing.T) {
			t.Parallel()

			resolved := filepath.Join(filepath.Dir(link.file), link.path)

			body, err := os.ReadFile(resolved)
			if err != nil {
				t.Errorf(
					"skill file %s links %q, whose target %s cannot be read: %v",
					link.file,
					link.target,
					resolved,
					err,
				)

				return
			}

			if !strings.HasSuffix(link.path, ".md") {
				t.Errorf(
					"skill file %s links %q, which carries a fragment but is not markdown",
					link.file,
					link.target,
				)

				return
			}

			if !headingAnchors(t, string(body))[link.fragment] {
				t.Errorf(
					"skill file %s links %q: no heading in %s produces the fragment %q",
					link.file,
					link.target,
					resolved,
					link.fragment,
				)
			}
		})
	}
}

// TestSkill_InPageLinksHaveHeadings pins that every fragment-only link in
// SKILL.md names one of SKILL.md's own headings, so the router never points
// an agent into thin air inside its own page.
func TestSkill_InPageLinksHaveHeadings(t *testing.T) {
	t.Parallel()

	skill := readSkillFile(t, skillPath)

	anchors := headingAnchors(t, skill)

	fragments := []string{}

	for _, match := range skillLinkPattern.FindAllStringSubmatch(skill, -1) {
		fragment, ok := strings.CutPrefix(match[1], "#")
		if !ok {
			continue
		}

		fragments = append(fragments, fragment)
	}

	if len(fragments) == 0 {
		t.Fatal("SKILL.md carries no in-page link")
	}

	for _, fragment := range fragments {
		t.Run("#"+fragment, func(t *testing.T) {
			t.Parallel()

			if !anchors[fragment] {
				t.Errorf("SKILL.md links #%s, which none of its own headings produces", fragment)
			}
		})
	}
}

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

// readSkillFile reads one skill file or fails the test, so every guard stays
// one call from the bytes it pins.
func readSkillFile(t *testing.T, file string) string {
	t.Helper()

	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("read %s: %v", file, err)
	}

	return string(content)
}

// skillMarkdownFiles lists SKILL.md and, when they exist, every markdown file
// under the references folder, because every link guard walks the same table
// of files.
func skillMarkdownFiles(t *testing.T) []string {
	t.Helper()

	matches, err := filepath.Glob(filepath.Join(filepath.Dir(skillPath), skillReferencesDir, "*.md"))
	if err != nil {
		t.Fatalf("glob reference files of the skill: %v", err)
	}

	return append([]string{skillPath}, matches...)
}

// skillRelativeLinks collects the relative links of every skill markdown
// file, because every link guard walks the same table of links.
func skillRelativeLinks(t *testing.T) []markdownLink {
	t.Helper()

	files := skillMarkdownFiles(t)

	links := make([]markdownLink, 0, len(files))

	for _, file := range files {
		links = append(links, relativeLinks(t, file, readSkillFile(t, file))...)
	}

	return links
}

// relativeLinks extracts the links of one markdown file whose target is a
// relative path, split into path and fragment, so the guards can check the
// two independently.
func relativeLinks(t *testing.T, file, content string) []markdownLink {
	t.Helper()

	links := []markdownLink{}

	for _, match := range skillLinkPattern.FindAllStringSubmatch(content, -1) {
		target := match[1]

		if strings.HasPrefix(target, "http://") ||
			strings.HasPrefix(target, "https://") ||
			strings.HasPrefix(target, "#") {
			continue
		}

		path, fragment, _ := strings.Cut(target, "#")

		links = append(links, markdownLink{file: file, target: target, path: path, fragment: fragment})
	}

	return links
}

// headingAnchors returns the fragment every ATX heading in markdown produces,
// the way GitHub renders it: lower case, punctuation dropped, spaces to
// hyphens.
func headingAnchors(t *testing.T, markdown string) map[string]bool {
	t.Helper()

	anchors := map[string]bool{}
	inFence := false

	for line := range strings.SplitSeq(markdown, "\n") {
		if strings.HasPrefix(line, "```") {
			inFence = !inFence

			continue
		}

		if inFence {
			continue
		}

		text, ok := strings.CutPrefix(line, "#")
		for ok && strings.HasPrefix(text, "#") {
			text = strings.TrimPrefix(text, "#")
		}

		if !ok || !strings.HasPrefix(text, " ") {
			continue
		}

		var slug strings.Builder

		for _, char := range strings.TrimSpace(text) {
			switch {
			case unicode.IsLetter(char) || unicode.IsDigit(char):
				slug.WriteRune(unicode.ToLower(char))
			case char == '-' || char == '_':
				slug.WriteRune(char)
			case unicode.IsSpace(char):
				slug.WriteRune('-')
			}
		}

		anchors[slug.String()] = true
	}

	return anchors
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
