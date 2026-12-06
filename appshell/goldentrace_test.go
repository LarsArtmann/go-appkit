package appshell

import (
	"maps"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var (
	goldenTagPattern  = regexp.MustCompile(`<([a-zA-Z][a-zA-Z0-9-]*)\b([^>]*)>`)
	goldenAttrPattern = regexp.MustCompile(`\s(?:href|aria-[\w-]+|hx-[\w-]+|id|nonce|rel|data-[\w-]+)="[^"]*"`)
)

const (
	goldenSidebarID             = `id="appshell-content-sidebar"`
	goldenMobileID              = `id="appshell-content-mobile-nav"`
	goldenInline, goldenRuntime = "inline", "runtime:"
)

func goldenBetween(text, start, end string) string {
	from := strings.Index(text, start)
	if from < 0 {
		return ""
	}
	if to := strings.Index(text[from+len(start):], end); to >= 0 {
		return text[from+len(start) : from+len(start)+to]
	}

	return ""
}

func goldenTag(text, marker string) string {
	at := strings.Index(text, marker)
	if at < 0 {
		return ""
	}
	if from, to := strings.LastIndex(text[:at+1], "<"), strings.Index(text[at:], ">"); from >= 0 && to >= 0 {
		return text[from : at+to+1]
	}

	return ""
}

func goldenInner(doc, tag string) string {
	return goldenBetween(doc, tag, "</"+strings.Fields(strings.TrimPrefix(tag, "<"))[0]+">")
}

func goldenAttr(tag, name string) string { return goldenBetween(tag, name+`="`, `"`) }

func goldenAttrs(tag string) string {
	matches := goldenAttrPattern.FindAllString(tag, -1)
	attrs := make([]string, 0, len(matches))
	for _, attr := range matches {
		attrs = append(attrs, strings.TrimSpace(attr))
	}
	sort.Strings(attrs)

	return strings.Join(attrs, " ")
}

func goldenTags(text, element string) []string {
	tags := []string{}
	for _, match := range goldenTagPattern.FindAllStringSubmatch(text, -1) {
		if match[1] == element {
			tags = append(tags, match[0])
		}
	}

	return tags
}

func goldenFlag(name, text, needle string) string {
	return name + "=" + strconv.FormatBool(strings.Contains(text, needle))
}

func goldenAbsent(name, text, needle string) string {
	return name + "=" + strconv.FormatBool(!strings.Contains(text, needle))
}

func goldenScriptMarker(tag, body string) string {
	marker, src := goldenInline, goldenAttr(tag, "src")
	switch {
	case strings.HasSuffix(src, "datastar.js"), strings.HasSuffix(src, "htmx.js"):
		marker = goldenRuntime + src
	case src == "/theme.js":
		marker = "extra:" + src
	case src != "":
		marker = "app:" + src
	case strings.Contains(body, "prefersDark"):
		marker = "theme-script"
	case strings.Contains(body, "htmx"):
		marker = goldenRuntime + "htmx-inline"
	}
	if goldenAttr(tag, "nonce") != "" {
		marker += "+nonce"
	}

	return marker
}

func goldenHead(doc string) string {
	head := goldenBetween(doc, "<head>", "</head>")
	scripts := make([]string, 0, strings.Count(head, "<script"))
	links := make([]string, 0, strings.Count(head, "<link"))
	for rest := head; strings.Contains(rest, "<script"); {
		tag := goldenTag(rest, "<script")
		scripts = append(scripts, goldenScriptMarker(tag, goldenBetween(rest, tag, "</script>")))
		rest = rest[strings.Index(rest, "</script>")+len("</script>"):]
	}
	for _, tag := range goldenTags(head, "link") {
		links = append(links, goldenAttr(tag, "rel")+"="+goldenAttr(tag, "href"))
	}
	joined := strings.Join(scripts, ",")
	markers := make([]string, 0, 3)
	markers = append(markers,
		goldenFlag("noindex", head, `content="noindex"`),
		goldenAbsent("no-inline-script", joined, goldenInline),
		goldenAbsent("no-runtime-script", joined, goldenRuntime),
	)

	return "scripts=[" + joined + "] links=[" + strings.Join(links, ",") + "] " + strings.Join(markers, " ")
}

func goldenItems(region string) string {
	tags := goldenTags(region, "a")
	items := make([]string, 0, len(tags))
	for _, tag := range tags {
		items = append(items, goldenAttrs(tag))
	}

	return strings.Join(items, " ; ")
}

func goldenSurface(doc string) string {
	surfaces := make([][3]string, 0, 3)
	surfaces = append(surfaces,
		[3]string{goldenMobileID, "drawer", "data-tc-overlay-trigger"},
		[3]string{"z-40 flex w-14", "rail", ""},
		[3]string{"overflow-x-auto border-b", "strip", ""},
	)
	for _, surface := range surfaces {
		tag := goldenTag(doc, surface[0])
		if tag == "" {
			continue
		}
		mobile := "mobile=" + surface[1] + "{" + goldenAttrs(tag) + "}"
		if surface[2] != "" {
			mobile += " trigger{" + goldenAttrs(goldenTag(doc, surface[2])) + "}"
		}

		return mobile + " items=[" + goldenItems(goldenInner(doc, tag)) + "]"
	}

	return "mobile=none"
}

// goldenTrace reduces a document to one line that names its scripts, links, body, title, navigation surfaces, slots and nonce count.
func goldenTrace(doc string) string {
	sidebar := "sidebar=none"
	if tag := goldenTag(doc, goldenSidebarID); tag != "" {
		inner := goldenInner(doc, tag)
		sidebar = "sidebar{" + goldenAttrs(tag) + "} badge=" + strconv.FormatBool(strings.Contains(inner, `"badge"`)) +
			" locked-rows=" + strconv.Itoa(strings.Count(inner, "ms-auto h-3.5 w-3.5")) + " items=[" + goldenItems(inner) + "]"
	}
	body := goldenTag(doc[strings.LastIndex(doc, "<body"):], "<body")

	return strings.Join([]string{
		goldenHead(doc),
		"body{" + goldenAttrs(body) + "}",
		"title=" + goldenBetween(doc, "<title>", "</title>"),
		goldenFlag("theme-toggle", doc, "data-theme-toggle"),
		sidebar,
		goldenSurface(doc),
		goldenFlag("footer-slot", doc, "golden-footer"),
		goldenFlag("tail-slot", doc, "golden-tail"),
		"nonces=" + strconv.Itoa(strings.Count(doc, `nonce="`)),
	}, " ")
}

func TestGoldenTrace(t *testing.T) {
	t.Parallel()

	combos := len(goldenRuntimes) * len(goldenWiring) * len(goldenThemes) * len(goldenPostures)
	lines := make([]string, 0, combos*len(goldenMobiles)*len(goldenSources))
	for _, runtimes := range slices.Sorted(maps.Keys(goldenRuntimes)) {
		for _, wiring := range slices.Sorted(maps.Keys(goldenWiring)) {
			for _, theme := range slices.Sorted(maps.Keys(goldenThemes)) {
				for _, csp := range slices.Sorted(maps.Keys(goldenPostures)) {
					for _, mobile := range slices.Sorted(maps.Keys(goldenMobiles)) {
						policy := goldenPolicy{
							goldenRuntimes[runtimes], goldenWiring[wiring], goldenThemes[theme],
							goldenPostures[csp], goldenMobiles[mobile], "", "",
						}
						names := []string{
							"runtimes=" + runtimes,
							"wiring=" + wiring,
							"theme=" + theme,
							"csp=" + csp,
							"mobile=" + mobile,
						}
						lines = append(lines, goldenTraceLines(policy, names...)...)
					}
				}
			}
		}
	}
	goldenCheck(t, goldenTraceFile, strings.Join(lines, "\n")+"\n")
}
