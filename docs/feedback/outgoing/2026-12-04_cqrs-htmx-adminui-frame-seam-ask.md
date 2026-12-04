Drafted: 2026-12-04 · for LarsArtmann/cqrs-htmx · not filed (the owner files it)

## Title

adminui: add a `Config.Layout` hook so the panel can render inside a consumer-owned page frame

## Body

## Problem

Every admin page hard-calls the panel's own layout — 14 `@Layout(p, …)` call sites across 7 templates (`adminui/dashboard.templ:10`, `adminui/users.templ:21,28,542,590`, `adminui/tenants.templ:17,180,238,373`, `adminui/merge.templ:41,122`, `adminui/members.templ:220`, `adminui/members_directory.templ:17`, `adminui/audit.templ:15`). An application that owns the document — its own shell, header, stylesheets — cannot host the panel without nesting two page shells.

There is no seam to route around:

- `templ Layout(p pageData, content templ.Component)` (`adminui/layout.templ:14`) is exported by name, but its parameter type `pageData` is unexported (`adminui/models.go:33`) — outside the package the call does not compile.
- The sidebar model is unexported too: `navItem` (`adminui/models.go:23`). The exported `NavEntry` (`adminui/config.go:197`) is only the consumer-entry type feeding `ExtraNav` (`adminui/config.go:144`).
- `Config` (`adminui/config.go:55-193`) has no layout/frame hook. Its navigation surface is `ExtraNav` plus `DashboardURL` (`adminui/config.go:151`), and `DashboardURL` only appends one sidebar cross-link (`adminui/handler.go:127-135`) — entries inside the panel's own shell, not a way to drop that shell.
- The asset surface is `var assetsFS embed.FS` (`adminui/assets.go:13`) with no exported URL helper; asset URLs are built privately inside the layout (`p.BasePath + "/-/admin-tw.css"`, `adminui/layout.templ:17`).

## Ask

The smallest change that closes this is the seam the sibling panel already ships:

- `dashboardui/layoutfunc.go:40`: `type LayoutFunc func(meta PageMeta, content templ.Component) templ.Component`, wired as `Config.Layout` (`dashboardui/config.go:171`). Its `PageMeta` carries the navigation (`Nav []NavLink`, `layoutfunc.go:61`) and the absolute asset URLs (`CSSURLs` `layoutfunc.go:66`, `ScriptURLs` `layoutfunc.go:71`, built from BasePath at `layoutfunc.go:116-127`).

For `adminui`:

- [ ] A `Config.Layout` hook of that shape: exported meta type carrying the panel's navigation and absolute asset URLs.
- [ ] Pages routed through the hook when it is set; when it is not, today's hard-called `Layout` stays the default — the zero value changes nothing.

Verified at `master` `3c17a48a16b4` (2026-12-04).

💘 Generated with Crush

## Manager notes

Verified this session (2026-12-04), read-only, in `/home/lars/projects/cqrs-htmx`, branch `master` at HEAD `3c17a48a16b4e6640d468332c43583912af7694d` (2026-12-04 13:03:31 +0100). Every cited line was read in this session and holds at the cited line — nothing had moved:

- `adminui/layout.templ:14` — `templ Layout(p pageData, content templ.Component) {`; `:17` builds `CSSPath: p.BasePath + "/-/admin-tw.css"`.
- `adminui/models.go:23` — unexported `type navItem struct`; `:33` — unexported `type pageData struct`.
- `adminui/config.go` — `Config` spans :55–193 with no layout/frame hook (only "Layout" hit in the file is the word inside `localeDateLayouts` at :167); `ExtraNav []NavEntry` at :144; `DashboardURL string` at :151; exported `type NavEntry struct` at :197.
- `adminui/handler.go:127-135` — `buildNav` appends the `DashboardURL` sidebar cross-link.
- `adminui/assets.go:13` — `var assetsFS embed.FS` (embed directive at :12); no exported asset-URL helper exists (grep over the package found exported `*URL*` identifiers only in tests).
- Call sites: grep over `adminui/*.templ` for `Layout(` — 14 `@Layout(p, …)` call sites in 7 files plus the definition; each hit carries its exact line in the body.
- `dashboardui/layoutfunc.go:40` — `type LayoutFunc func(meta PageMeta, content templ.Component) templ.Component`; `:61` `Nav []NavLink`; `:66` `CSSURLs []string`; `:71` `ScriptURLs []string`; `:116-127` `assetURLs` builds the BasePath-prefixed URLs; `dashboardui/config.go:171` — `Layout LayoutFunc`.

GitHub searches (both run 2026-12-04, exit 0, both returned no issues): `gh issue list --repo LarsArtmann/cqrs-htmx --state all --search "adminui frame"` and `gh issue list --repo LarsArtmann/cqrs-htmx --state all --search "adminui LayoutFunc"` — empty output, no existing issue under either search.

Left to the owner / not pinned by evidence:

- The exported meta type's name and exact field set for adminui (the ask pins the shape to dashboardui's `PageMeta`, not the naming).
- "Absolute asset URLs" follows dashboardui's meaning — BasePath-prefixed full URL paths (`dashboardui/layoutfunc.go:116-127`), not scheme-absolute URLs. Rephrase if a different meaning is intended.
- The 14-call-site count comes from grep over `*.templ` (line numbers as reported by grep); the definition and every non-templ citation were read directly.
