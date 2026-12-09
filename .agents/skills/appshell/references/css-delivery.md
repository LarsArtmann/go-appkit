# Stylesheet delivery

How the stylesheet reaches the browser: step 3 of the path. The contract, the two ADRs and the
"never" list live in the README chapter [Stylesheets](../../../../appshell/README.md#stylesheets).
The library's own rule lives in the `templ-components` skill, consumer guide section
"Compiled-CSS artifact rule". Run every command inside the module that requires appshell.

## Which layout

A vendor tree in the repository, refreshed with `go mod vendor` before the CSS step, means the
vendored layout, the default. No vendor tree where CSS is compiled means the synced layout, the
fallback: a CSS-only sandbox, with no Go toolchain and no module cache. Until the release named
under "The lines", use the vendored layout and run `go mod vendor` ahead of the CSS step (ADR-0050).

## The lines

Every `@source` and `@import` path is relative to the entry file (`css/app.css`, one directory
below the `go.mod` that requires appshell), never to the directory a command runs in.

Vendored layout, after `go mod vendor` (the first two `@source` lines are yours):

```css
@import "tailwindcss" source(none);
@source "../internal/**/*.templ";
@source "../internal/**/*.go";
/* templ-components: the two lines ADR-0050 states. */
@source "../vendor/github.com/larsartmann/templ-components";
@import "../vendor/github.com/larsartmann/templ-components/layout/styles/templ-components.css";
/* appshell: this one line is what the module adds. */
@source "../vendor/github.com/larsartmann/go-appkit/appshell";
/* Class-based dark mode: the default theme toggle switches .dark on <html>. */
@custom-variant dark (&:where(.dark, .dark *));
```

Synced layout, after the sync of step 2 below (these three lines replace the three above):

```css
@source "./templ-components-classes.txt";
@import "./templ-components.css";
/* appshell: this one line is what the module adds. */
@source "./appshell-classes.txt";
```

`appshell-classes.txt` ships with appshell v0.1.1. Its line works only after the first templ-components
release past v1.28.0, which teaches `tc css sync` to copy it beside the entry, stamped, and
`tc css check` to verify it. Until then the sync does not copy it and the check passes without
it, so a synced build leaves the shell partly unstyled and the check does not say so. From that
release on, the check compares the copy's stamp, never its body, and a consumer pinned below
appshell v0.1.1 fails the synced-layout check with the `go get` that lifts the pin.

## The bump procedure

```bash
# 1. Pins: move templ-components and appshell together.
go get -u github.com/larsartmann/templ-components github.com/larsartmann/go-appkit/appshell
# 2. Carrier (vendored layout): refresh the tree, or it ships the previous version.
go mod vendor
# 2. Carrier (synced layout): `go get` updates the Go code only, so sync again.
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css sync
# 3. Recompile with the standalone binary.
tailwindcss -i css/app.css -o static/app.css --minify
# 4. Gate: the check, then the canary grep of the next section.
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check
grep -o -F '.min-h-48' static/app.css
```

The templ generator moves with those pins: [templ-toolchain.md](templ-toolchain.md) owns its
re-pin and drift leg. `GOFLAGS=-mod=mod` is part of each `tc` command: `cmd/tc` is never vendored.
`--dir DIR` names where the synced files live, `--css PATH` one entry to inspect instead of all.

## What the gate cannot see

**appshell's classes, until the release named above.** `tc css check` reads files and compiles
nothing, and in both layouts it passes without them. Grep the compiled file for a class only
appshell's templates use, that of the built-in locked card:

```bash
grep -o -F '.min-h-48' static/app.css
```

It prints `.min-h-48` when the classes reached the build and nothing when they did not. The run
of 2026-12-09 (appshell v0.1.0, templ-components v1.28.0, Tailwind v4.3.3) compiled 125894 bytes
without appshell and 126630 with a temporary `@source` of its module directory in the synced
layout, and 104524 without appshell's line and 105226 with it in the vendored one. The check
passed the synced entry that lacks the classes. On the vendored entry it printed
`[pass] a Tailwind entry scans the library sources (vendor/github.com/larsartmann/go-appkit/appshell)`.
It names appshell's directory because the check accepts any `@source` directory inside a vendor
tree that holds the library. A pass that names appshell's directory does not prove that the
templ-components `@source` line exists: read the entry and confirm both lines.

**A Tailwind minor that differs from the library's.** The library proves both layouts with the
standalone binary and pins the major in its flake, `pkgs.tailwindcss_4`. Your build may run another
minor. Read the version of your binary:

```bash
tailwindcss --help
```

The first line is the banner, `≈ tailwindcss v<version>`. Keep the major at 4. ADR-0050 measured
the vendor scan on 4.3.3, 4.3.4 and 4.3.5; on another version the canary grep is your proof.

## Serve and link the artifact

The frame links the stylesheet at `CSSPath` (`string`, a field of `layout.PageProps` in
templ-components v1.28.0). `layout.DefaultPageProps()` sets `CSSPath: "/app.css"`; `layout.Base` renders
`<link rel="stylesheet" href={ props.CSSPath }/>` unless the field is empty. `Config.PageProps`
runs last: set another path there, or `""` to drop the link. Embed the compiled file and serve it:

```go
//go:embed static/app.css
var appCSS []byte

// stylesheet serves the compiled file at /app.css. The path is fixed, so the
// browser revalidates every time: no-cache, with an ETag over the content.
func stylesheet(w http.ResponseWriter, r *http.Request) {
	sum := sha256.Sum256(appCSS)
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sum))
	http.ServeContent(w, r, "app.css", time.Time{}, bytes.NewReader(appCSS))
}
```

The block needs `bytes`, `crypto/sha256`, `fmt`, `net/http` and `time`, plus the blank import
`_ "embed"`, which the directive requires for a `[]byte` too. Register the handler function at
`GET /app.css` the way [Runtime and assets](../../../../appshell/README.md#runtime-and-assets)
registers the Datastar script (`HandleFunc` is the call for a bare handler function). The embed
path is relative to the Go file's directory; a missing file fails the build.

Caching: `immutable` is correct only on a fingerprinted URL, `/app.css?v=<hash of the file>`,
set through `Config.PageProps`. A fixed path needs revalidation, `Cache-Control: no-cache` with
an `ETag`, which this handler sends. Prefer the fingerprinted URL, with revalidation as the minimum.
