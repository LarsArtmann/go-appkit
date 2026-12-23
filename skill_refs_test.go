package appkit

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"unicode"
)

const skillPath = ".agents/skills/appshell/SKILL.md"

const skillReferencesDir = "references"

var skillLinkPattern = regexp.MustCompile(`\]\(([^)]+)\)`)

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
