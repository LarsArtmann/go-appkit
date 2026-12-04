Filed 2026-12-04 as LarsArtmann/cqrs-htmx#50: https://github.com/LarsArtmann/cqrs-htmx/issues/50
Drafted: 2026-12-04 · for LarsArtmann/cqrs-htmx

## Title

adminui: add a `Config.Layout` hook so the panel can render inside a consumer-owned page frame

## Body

> [!NOTE]
> This filing was drafted by GLM-5.4 via Crush from an AI-run investigation, not at my request. When the failure traces to an external report, that source is linked in the body.
>
> - [ ] MANUALLY REVIEWED by `@Lars Artmann` at `[<date-time>]`

## Problem

Every admin page hard-calls the panel's own layout — 14 `@Layout(p, …)` call sites across 7 templates (`adminui/dashboard.templ:10`, `adminui/users.templ:21,28,542,590`, `adminui/tenants.templ:17,180,238,373`, `adminui/merge.templ:41,122`, `adminui/members.templ:220`, `adminui/members_directory.templ:17`, `adminui/audit.templ:15`). An application that owns the document — its own shell, header, stylesheets — cannot host the panel without nesting two page shells.

This is not blocking anything today: `appshell` v1 ships without the admin panel (decision 2026-12-04), the panel stays self-framed, and it joins `appshell` in a later revision. This issue is the heads-up for that revision — filed now because the seam it will need does not exist in `adminui` yet.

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

Verified at `master` `f5e7afa1283` (2026-12-04).

💘 Generated with Crush

## Manager notes

Re-verified 2026-12-04 (filing session), read-only, in `/home/lars/projects/cqrs-htmx`: HEAD had moved from the drafting-time pin `3c17a48a16b4e6640d468332c43583912af7694d` to `f5e7afa1283`; every citation was re-read at `f5e7afa1283` via `git show` and holds at the exact cited line — nothing moved. Framing updated the same day: `appshell` v1 ships without the admin panel (owner decision 2026-12-04), so the ask is a heads-up for the later revision that hosts the panel inside `appshell` — technical content unchanged.

- `adminui/layout.templ:14` — `templ Layout(p pageData, content templ.Component) {`; `:17` builds `CSSPath: p.BasePath + "/-/admin-tw.css"`.
- `adminui/models.go:23` — unexported `type navItem struct`; `:33` — unexported `type pageData struct`.
- `adminui/config.go` — `Config` spans :55–193 (`type Config struct` at :55, closing brace at :193) with no layout/frame hook (the only "Layout" hit in the file is the word inside `localeDateLayouts` at :167); `ExtraNav []NavEntry` at :144; `DashboardURL string` at :151; exported `type NavEntry struct` at :197.
- `adminui/handler.go:127-135` — `buildNav` (defined :103) appends the `DashboardURL` sidebar cross-link (`if config.DashboardURL != ""` at :127 through the `navItem` literal's closing `})` at :135).
- `adminui/assets.go:13` — `var assetsFS embed.FS` (embed directive at :12); no exported asset-URL helper function exists (package-wide grep for `URL` at `f5e7afa1283`: exported `*URL*` identifiers in non-test code are config/model string fields only — `LogoutURL`, `SSEURL`, `DashboardURL`, page-model fields; URL-named funcs appear only in tests).
- Call sites: grep over `adminui/*.templ` for `@Layout(` — 14 `@Layout(p, …)` call sites in 7 files plus the definition; each hit carries its exact line in the body.
- `dashboardui/layoutfunc.go:40` — `type LayoutFunc func(meta PageMeta, content templ.Component) templ.Component`; `:61` `Nav []NavLink`; `:66` `CSSURLs []string`; `:71` `ScriptURLs []string`; `:116-127` `assetURLs` builds the BasePath-prefixed URLs; `dashboardui/config.go:171` — `Layout LayoutFunc`.

GitHub searches (2026-12-04, filing session; every query run against open and closed items separately because this gh version rejects `--state all`; all exit 0): `gh search issues` and `gh search prs` on `LarsArtmann/cqrs-htmx` for "adminui frame", "adminui Layout", "LayoutFunc adminui", "frame seam" — no issue covers the ask. The only non-empty result was open PR #48 ("UserDeleted → RemoveMember membership cascade"), which is unrelated to a layout/frame seam.

Left to the owner / not pinned by evidence:

- The exported meta type's name and exact field set for adminui (the ask pins the shape to dashboardui's `PageMeta`, not the naming).
- "Absolute asset URLs" follows dashboardui's meaning — BasePath-prefixed full URL paths (`dashboardui/layoutfunc.go:116-127`), not scheme-absolute URLs. Rephrase if a different meaning is intended.
- The 14-call-site count comes from grep over `*.templ` at `f5e7afa1283` (line numbers as reported by grep); the definition and every non-templ citation were read directly.
