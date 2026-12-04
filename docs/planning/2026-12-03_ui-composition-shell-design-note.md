# UI Composition Shell (`appshell`) — Design Note

**Date:** 2026-12-03
**Last revised:** 2026-12-04 (revision v3)
**Status:** PROPOSED — owner ask: "why can't we have a pluggable/composable frontend for Go + templ + HTMX/datastar"
**Presentation:** `docs/planning/2026-12-03_appshell-design-brief.html` (this note is the canonical record)
**Diagrams:** `docs/architecture-understanding/2026-12-03_17-33_appshell-ui-composition{,-improved}.{d2,svg}`

**Revision history**

- v1 (2026-12-03, first draft): API sketched from scout summaries. Superseded the same day.
- v2 (2026-12-03): every cited existing symbol re-read at source; the three in-fleet page registries read directly; data model redesigned from first principles (lifecycle types, tri-state gates, seven independent policy axes); transport facts and request headers verified against the pinned counterparty artifacts; panel readiness verified per module. Corrections listed in §2.
- v3 (2026-12-04): evidence re-verified against six persisted scout reports; every v2 error kept visible in §2.1; the contracts v2 left open are closed (§4.3 detector semantics and Datastar fragments, §4.8 to §4.13); `Router` re-specified (§4.9); owner gates 4 and 5 added (§10). Still no code: the module remains a design.
- v3.1 (2026-12-04): section 11 records what the 2026-12-04 spikes proved about the section 4 model (throwaway prototype; CV agent console rewired on a copy); the browser-history and bank-sync spikes extend section 11 when they complete. Still no code: the module remains a design.

---

## 1. Problem

Every fleet app re-implements the same shell. templ-components (v1.28.0, adopted 19-21×) ships the view primitives — `layout.AppShell`, `navigation.SidebarNav`, `layout.Base`, `utils/wire` — yet each app re-assembles them by hand and re-invents the same registry. Two apps converged on the **identical** four-field descriptor independently:

- CV `brainPage{Path, Title, Description, Icon}` — `CV/internal/features/agent/handlers/console.go:56-61`
- browser-history `appPage{Path, Title, Description, Icon}` — `browser-history/api/shell.go:70-75`
- bank-sync `dashboardPageSpec{Page, NavLabel, Icon, Title, Subtitle, inNav, navParams, ownsPanels, patchSections}` — `bank-sync/internal/server/server.go:316`, table `dashboardPageSpecs` at `server.go:367`

The missing layer is **composition**, not components: one place that declares the pages, projects them into every navigation surface, and owns the policies the apps diverge on.

No app imports `go-appkit/appshell` today, and go-appkit holds no `appshell` module (checked 2026-12-04: no `appshell` string in any `.go`, `go.mod` or `go.work`).

### 1.1 Evidence (five apps, 2026-12-03, re-verified 2026-12-04)

Survey heads at re-verification: dnsblockd `4f8702e5`, webphone `c8076eb5`, bank-sync `493ef0d1`, CV `84b4b6da5`, browser-history `8980e22`.

| App             | Registry                              | Shell                                                 | Nav wiring                                  | Partial detection                                                      | Theme                              | Runtime (version)                   | CSP posture                        |
| --------------- | ------------------------------------- | ----------------------------------------------------- | ------------------------------------------- | ---------------------------------------------------------------------- | ---------------------------------- | ----------------------------------- | ---------------------------------- |
| dnsblockd       | hardcoded slices (`sidebar.go:15-42`) | hand `<aside>` in library `AppShell`, 1,829-line page | plain links (MPA)                           | `Hx-Request` header branch at the same URL (`admin/admin.go:45-47`)    | library `ThemeScript`              | htmx 2.0.10 inline (`HTMXSelfHost`) | nonce; script-free block pages     |
| webphone        | `Tab` enum + `navGroups`              | 462-line `layout.templ`, hand rail                    | explicit `hx-get=/partials…`, `hx-push-url` | URL prefix `/partials`                                                 | external preload (`NoThemeScript`) | htmx 2.0.11 (cqrs-htmx)             | zero-inline-script                 |
| bank-sync       | `dashboardPageSpec`                   | hand aside + mobile strip                             | plain links + `data-nav-params` allowlist   | `Sec-Fetch-Mode: navigate` inverse (`deep_link.go:16-18`)              | library `ThemeScript` + toggle     | htmx 2.0.10 **and** Datastar 1.0.4  | nonce + `'unsafe-eval'` (Datastar) |
| CV              | `brainPage`                           | `screen_base` + `console_shell`                       | `hx-boost` + `hx-target` + sidebar OOB swap | header (`Hx-Request` and not history restore); boosted by construction | library `ThemeScript` + toggle     | htmx 2.0.3 vendored                 | nonce; script-free fragments       |
| browser-history | `appPage`                             | `shell.templ` on `AppShell`                           | plain links                                 | `wire.IsHTMX(r)` or `?partial=1` (`render.go:14-17`)                   | cookie `bh-theme`                  | htmx 2.0.4                          | nonce; script-free partials        |

Divergence counts: four htmx versions in the set {2.0.3, 2.0.4, 2.0.10, 2.0.11} — CV 2.0.3, browser-history 2.0.4, dnsblockd and bank-sync 2.0.10, webphone alone 2.0.11; three nav-wiring styles; four partial-detection mechanisms (three are header branches: dnsblockd `Hx-Request`, CV `Hx-Request`, bank-sync `Sec-Fetch-Mode`; webphone uses a URL prefix); three theme policies; **five** CSRF wirings — body `hx-headers` JSON in webphone and browser-history, token auth in bank-sync, hidden inputs plus `X-Csrf-Token` in dnsblockd, and in CV a `<meta name="csrf-token">` that page scripts stamp as `X-CSRF-Token` (`CV/internal/server/middleware_chain.go:58`, `internal/ui/components/layout/csrf_meta.templ:7-8`, `internal/features/agent/handlers/console.go:198`). CV's is the only meta-tag + script-stamped-header style.

Runtime sources per row: bank-sync embeds htmx through `cqrs-htmx/v4` v4.16.0 (`htmx/embed.go:6`; pin `bank-sync/go.mod:24`) and serves Datastar from `go-datastar/static` v0.8.0 (`static.go:21`, client 1.0.4); CV vendors 2.0.3 (`assets/js/htmx.min.js`); webphone serves cqrs-htmx v4.19.0's embed (2.0.11).

Settled since v2 (each was scout-flagged UNVERIFIED): bank-sync's per-page SSE connect expression is `@get('/events?page=<page>', {retry: 'error', retryInterval: 2000})` (`internal/server/patchstream.go:206`, `:216-218`; mounted at `dashboard.templ:553`); webphone delivers `<meta name="htmx-config">` through `headExtras` into `layout.Base` `HeadContent`, ordered before the deferred `/htmx.min.js` (`internal/web/views/layout.templ:140`, `:423-427`; pinned by `contract_test.go:90-108`); CV has a full CSRF wiring (previous paragraph).

Still unverified: the bytes a running binary serves (no build or server was run; every version is read from the pinned artifact); byte identity of bank-sync's served `datastar.js` against the module file; the Datastar 1.0.4 client's header contract (§4.3); CV's boot environment and CSP emission order; dnsblockd's fragment coverage beyond the shared branch in `admin/admin.go`; which dependency pulls `justinas/nosurf` into CV (indirect only, `CV/go.mod:177`; comments naming "the global nosurf chain" are stale).

Provenance: the facts of this note were verified at source on 2026-12-04 and are persisted in six scout reports under `docs/research/` (indexed in `docs/research/README.md`): `2026-12-04_appshell-scout-five-app-layout-survey.md` (five apps at the heads named above); `2026-12-04_appshell-scout-transport-wiring.md` (templ-components at tag v1.28.0 `d9fe2155`, `master` `d20c9aab` and branch `integrate/open-work` `b43dbbb3`; the Datastar client read from `go-datastar/static@v0.6.1`, client 1.0.3); `2026-12-04_appshell-scout-cqrs-htmx-panel-seams.md` (cqrs-htmx `master` at `e3fe6427`); `2026-12-04_appshell-scout-plugmarket.md` (v0.3.0 `818fef0`, re-checked at v0.4.0 `77bcaf0` and HEAD `66da397`); `2026-12-04_appshell-scout-monitor365-ui-sdk.md` (v0.4.0 `dab7337`, HEAD `43a48e1`); `2026-12-04_appshell-scout-cordis-go.md` (`go/v0.1.0` `09499ce`). Repositories move during the day: every citation holds for the ref named next to it, never for "HEAD". Core's route API was read in the go-appkit working tree (unreleased).

## 2. What the first draft got wrong

| #  | v1 said                                                 | Ground truth                                                                                          | Consequence in v2                                                                        |
| -- | ------------------------------------------------------- | ----------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------- |
| 1  | API sketched from a summary                             | Two apps already share the identical `Page` shape                                                     | The descriptor is taken from the three real registries, not invented                     |
| 2  | `Gate func(*http.Request) bool`                         | CV renders a **locked** page (`chrome.Locked`), browser-history hides flag-gated pages                | Gates are a tri-state `Access` (Hide / Lock / Allow), declared by name                   |
| 3  | "sections render in declared order"                     | Registration order is init order — the cordis anti-pattern the scouts warned about                    | Sections carry an explicit `Order`; freeze sorts                                         |
| 4  | one `datastar-request` header claim, unverified         | Pinned `datastar.js`: `"Datastar-Request":!0`                                                         | Verified; `wire.HeaderDatastarRequest` already exists                                    |
| 5  | transport mentioned once                                | four nav wirings, a hybrid htmx+Datastar app, four htmx versions                                      | Seven independent policy axes; runtimes loaded ≠ nav wiring                              |
| 6  | "`*appkit.Service` satisfies `Router` via `HandleFunc`" | `Service.HandleFunc` is UNRELEASED core API; published v0.13.1 exposes `svc.Mux`                      | Router is satisfied by `*http.ServeMux` and `svc.Mux` (revised in v3, §2.1 #14 and §4.9) |
| 7  | every registration returns an undo                      | registrations are boot-time; undo is YAGNI                                                            | Builder → `Build()` → frozen Shell; no undo, no locks                                    |
| 8  | "the three cqrs-htmx panels become contributors"        | dashboardui has the seam, loginpage half, adminui none                                                | Readiness table in §4.6; adminui is a cross-repo ask                                     |
| 9  | one global shell per app                                | CV has a public page, a console shell and chip-row dashboards; dnsblockd has script-free public pages | Shells are values, scoped by prefix; an app can build several                            |
| 10 | sidebar is the projection                               | browser-history also feeds a command palette and the document title from the registry                 | Sidebar, mobile nav, palette and `<title>` are all shell projections                     |
| 11 | dashboard tiles and settings card in v1                 | no surveyed app receives tiles from another module                                                    | Page-scoped regions deferred with an explicit trigger (§6)                               |

Also missed in v1 and now load-bearing: **partials must be script-free** under a per-request nonce (browser-history `behaviors_templ.go:25-27`, CV `console.go:306-308`) — a CSP consequence that shapes the handler and the test plan.

### 2.1 What v2 got wrong or left open

| #  | v2 said                                                                                                                | Ground truth                                                                                                                                                                                                                                   | Consequence in v3                                                                                                   |
| -- | ---------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------- |
| 1  | "four CSRF wirings (…, none in CV, …)"                                                                                 | CV wraps every route in `middleware.APIKeyCSRFBypass(httputil.CSRFMiddleware(...))` (`CV/internal/server/middleware_chain.go:58`), renders `<meta name="csrf-token">` (`csrf_meta.templ:7-8`), scripts stamp `X-CSRF-Token` (`console.go:198`) | Five CSRF wirings (§1.1); CV's is the only meta-tag + script-stamped-header style                                   |
| 2  | bank-sync runs "htmx 2.0.11 and Datastar 1.0.3"                                                                        | htmx 2.0.10 (`cqrs-htmx/v4@v4.16.0/htmx/embed.go:6`, pin `bank-sync/go.mod:24`); Datastar 1.0.4 (`go-datastar/static@v0.8.0/static.go:21`)                                                                                                     | Cell corrected (§1.1); 2.0.11 is webphone alone; the 1.0.4 client's header contract is carried as unverified (§4.3) |
| 3  | dnsblockd detects partials by "separate fragment routes"                                                               | An `Hx-Request` header branch at the same URL (`dnsblockd/internal/server/admin/admin.go:45-47`, `:126`); separate routes exist only for live data                                                                                             | Cell corrected (§1.1)                                                                                               |
| 4  | bank-sync theme is "dark classes only"                                                                                 | Library `ThemeScript` kept by default plus `layout.ThemeToggle` (`dashboard.templ:1013`, `:829`)                                                                                                                                               | Cell corrected (§1.1)                                                                                               |
| 5  | "a partial is detected by a header (false in three of five apps)" (§4.1)                                               | Four of five branch on a header (dnsblockd, CV, bank-sync, browser-history); only webphone uses a URL prefix                                                                                                                                   | §4.1 corrected; the default detector is header-based (§4.3)                                                         |
| 6  | Three cells scout-flagged UNVERIFIED                                                                                   | All three read at source (§1.1)                                                                                                                                                                                                                | Replaced by the list of what is still unverified (§1.1)                                                             |
| 7  | adminui has an "unexported `Layout` templ"                                                                             | The component name is exported; it is uncallable only because its parameter type `pageData` is unexported (`adminui/layout.templ:14`, `adminui/models.go:33`)                                                                                  | §4.6 corrected; the ask (§7) is a hook plus an exported meta type, not an export of `Layout`                        |
| 8  | adminui: "only `Config.ExtraNav` appends"                                                                              | `Config.DashboardURL` also appends a sidebar cross-link (`adminui/config.go:151`); mirrored by `Config.AdminURL` in dashboardui (`dashboardui/config.go:201`)                                                                                  | §4.6 corrected                                                                                                      |
| 9  | adminui needs "an exported nav model"                                                                                  | The consumer-entry type `NavEntry` is exported (`adminui/config.go:197`); the panel's own nav model `navItem` is not (`adminui/models.go:23`)                                                                                                  | §4.6 corrected: the gap is the panel's own render model, reached through the hook's meta type                       |
| 10 | `dashboardui`: "`Config.Layout LayoutFunc` (…), `PageMeta.Nav`, `CSSURLs`, `ScriptURLs`" (readable as `Config` fields) | `CSSURLs` and `ScriptURLs` are fields of `PageMeta` (`dashboardui/layoutfunc.go:66`, `:71`), the value handed to `Config.Layout`; `Nav` at `:61`                                                                                               | §4.6 states where each field lives and what the host must do with them                                              |
| 11 | loginpage "Option B" at `loginpage/handler.go:31-33`                                                                   | The comment sits at `handler.go:23` (on `PageData`) and `:205-206` (on `NewPageData`, `:210`); lines 31-33 are field declarations (`e3fe6427`)                                                                                                 | Cite corrected (§4.6)                                                                                               |
| 12 | (v2 cited no `setup` lines; the earlier scout cites were stale)                                                        | `setup/mount.go:35` `Bundle.Mount` (admin `:57-66`, dashboard `:76-85`); `setup/run_appkit.go:41` `RunWithAppkit` (`:64-68`, `:82`)                                                                                                            | Composition stated with current lines (§4.9)                                                                        |
| 13 | "Lock → `Render` runs inside the lock frame"                                                                           | CV withholds the content: a locked request renders the locked state instead of the page content (`console.go`, lock branch; exact line not re-read in v3)                                                                                      | Contract 4 (§4.11): `Render` does not run                                                                           |
| 14 | `Router` is satisfied by `*http.ServeMux` and `svc.Mux`; `HandleFunc(pattern, handler)`                                | Core's unreleased `*appkit.Service` has `Handle(pattern string, handler http.Handler, summary string) error` (`routes.go:19`), which records the route for `GET /endpoints`; a `ServeMux` has no such method and panics on a bad pattern       | `Router` is `Handle(pattern, http.Handler, summary) error`; one adapter `MuxRouter` (§4.9)                          |
| 15 | §7: "the CDN default … ships 2.0.11"                                                                                   | At v1.28.0 and `master` the CDN default is `HTMXVersion2_0_10` (`layout/sri.go:13`, `:17`); 2.0.11 exists only at `b43dbbb3` on `integrate/open-work` (`layout/sri.go:19`, `:23`)                                                              | Ask 2 rewritten per ref (§7); nothing to file                                                                       |
| 16 | §3 monitor365: "WASM mount scopes" do not transfer                                                                     | `MountScope` (`src/mount.rs:86-87`, Drop at `:128-134`) is a renderer-neutral RAII teardown guard; WASM is only the host and a packaging caveat                                                                                                | Row corrected (§3); the non-transfer conclusion stands                                                              |
| 17 | §3 cordis: "Rendered UI is a pure function of installed modules"; "list-valued registries (never one value per key)"   | The sentence is "the set of running code is a pure function of the set of available services" (`go/doc.go:11-12`); the port has no UI layer; the service store is one value per key (`go/core.go:49`)                                          | Row corrected (§3); the pure-function law is appshell's own (§4.7)                                                  |
| 18 | §2 #3 calls init-order registration "the cordis anti-pattern"                                                          | cordis never iterates a map: fibers are sorted by ascending uid (`go/core.go:153-165`); list-valued registries are fibers (`go/plugin.go:241`) and hooks (`go/core.go:47`)                                                                     | Kept as appshell's rule (explicit `Order`), no longer attributed to cordis                                          |
| 19 | Theme built-in `Cookie`, listed next to library mechanisms                                                             | The library has no cookie-driven theme helper; `ThemeScript`/`ThemeToggle` persist to `localStorage` only (`layout/theme.templ:20`, `:89`, `:92`)                                                                                              | §4.3 states that `Cookie` is shell-built                                                                            |
| 20 | §4.4: the projection is "active by exact path or `AlsoActive`"                                                         | The library matches by equality only (`navigation/nav_link.templ:30`); an item's explicit `Active` wins (`navigation/sidebar_nav.templ:45-47`)                                                                                                 | The shell computes `Active` and owns its tests (§4.10, §9)                                                          |
| 21 | §2 #4: "pinned `datastar.js`"                                                                                          | The cached artifact is `go-datastar/static@v0.6.1` (client 1.0.3); bank-sync and templ-components v1.28.0 require `static` v0.8.0, whose bytes were not read                                                                                   | Header facts hold for 1.0.3 only (§4.3)                                                                             |
| 22 | §4.2 leaves `Config`, `PageMeta`, `SlotContribution`, `AssetKind`, `SectionFooter` undefined                           | None exist; the library has no `SectionFooter` but `SidebarNavProps.Footer` (`navigation/sidebar_nav.templ:30`)                                                                                                                                | All defined in §4.2; `SectionFooter` replaced by the library `Footer`                                               |
| 23 | `Page`, `Slot` and `Contribute` return an error, and `Build` validates too                                             | Two error paths for one problem (throwaway prototype, §4.13)                                                                                                                                                                                   | One gate: declarations record, `Build()` is the only error (§4.8)                                                   |
| 24 | `NavEntry.Badge` and `Nav` imply the library item carries badges and attributes                                        | `SidebarNavItem` has exactly `Label`, `Href`, `Icon`, `Active`, `Section` (`navigation/sidebar_nav.templ:10` at v1.28.0)                                                                                                                       | §4.2 states what the shell renders itself and what it delegates                                                     |
| 25 | `appshell.Frame` "mirrors the signature" of `LayoutFunc`                                                               | True of the cqrs-htmx half only (`dashboardui/layoutfunc.go:40`); nothing existed on the appshell side                                                                                                                                         | Now a stated contract (§4.8)                                                                                        |
| 26 | §5: "sole runtime dep is a published tag (v1.28.0)"                                                                    | templ-components is four modules: the root, `icons`, `utils`, `datastar` (`icons/icon_names.go:7`, `utils/wire/handler.go:75-81`, `datastar/sdk_script.go:24`)                                                                                 | §5 wording corrected                                                                                                |
| 27 | browser-history nonce evidence at `behaviors_templ.go:15-29`                                                           | The zero-`<script>` rule is stated at `behaviors_templ.go:25-27`                                                                                                                                                                               | Cite corrected (§2)                                                                                                 |

## 3. Prior art consulted

| Source                                              | What transfers                                                                                                                                                                                                                                                                                                              | What does not                                                                                                                                                                                                                       |
| --------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `monitor365-ui-sdk` v0.4.0                          | Registry as the composition source of truth; placement as data; gating checked before render (`src/requirements.rs:95`, `src/registry.rs:285-288`); modules ship plain metadata merged host-side; requirements declared, host schedules                                                                                     | Generic view-type parameters (templ components are the view); RAII mount/teardown guards — `MountScope`, `src/mount.rs:86-87`, Drop at `:128-134` — which a boot-time server shell has nothing to unwind; theming (none, by design) |
| `plugmarket` v0.3.0 (re-checked at v0.4.0 and HEAD) | Audience shells as typed components (ADR-0003, `marketplace/docs/adr/0003-layout-split.md:30-34`), with one documented `IsTenant` branch (`:47-48`, `views_templ.go:1969`); type-safe reverse routes (`routes.Links`); props-struct injection                                                                               | The WASM runtime (`pkg/plugin/registry.go:12-18` at v0.4.0), the event-sourced install lifecycle, `effect.Stack` undo (boot-time composition has nothing to unwind)                                                                 |
| `cordis` go/v0.1.0                                  | The pure-function discipline, restated by appshell itself (§4.7); list-valued registries for fibers (`go/plugin.go:241`) and hooks (`go/core.go:47`, `go/events.go:245-246`) beside a one-value-per-key service store (`go/core.go:49`); deterministic settle (`go/doc.go:18-20`); golden tests (`go/golden_test.go:12-14`) | The DI tree, isolate realms, HMR (an AOT factory swap, `go/hmr/hmr.go:15-18`). The port has no UI layer (`go/doc.go:11-12` is about running code)                                                                                   |

**Reverse-route table: stays out of v1.** plugmarket's `Links` earns its keep because its URLs combine three mount prefixes with route constants (`marketplace/routes/routes.go:207-261` at v0.3.0). appshell has no mount prefix: a literal pattern is its own href (§4.10), and a parametrized page receives a `Href` closure from the package that owns the route. A reverse-route table is deferred; the trigger is the second app that needs hrefs to parametrized pages from another package. The invariant transfers as a rule: no URL is built inside a slot or frame render.

## 4. Design

### 4.1 First-principles reflection (mandatory before any type)

1. **What is this in the domain?** An app's UI is a _shell_ (the persistent frame: head, sidebar, header, tail), a set of _destinations_ (pages), the _policies_ the app commits to (theme, CSP, transport, navigation), and the _contributors_ that declare destinations. The registry is the app's information architecture stated once as data.
2. **Lifecycle stages.** Declare (boot, mutable) → validate and freeze → mount (register routes and assets) → serve (per-request projection). The stages are different TYPES: a `Builder` that is mutable and a `Shell` that is frozen and concurrent-safe. Nothing can mutate after mount because the frozen type has no mutators.
3. **Invariants.** Page IDs unique; route patterns unique (the stdlib mux panics on a duplicate or a bad pattern — appshell surfaces it as a Rejection, never a panic); a nav entry references an existing page (by branded `PageID`); every referenced gate and section is declared; icons are valid; every page has a render function; every listed page has an href; partial responses carry no `<script>`; a document request always renders shell + content, a partial request content only — pages cannot bypass the handler.
4. **Independent axes of variation.** Runtimes loaded, nav wiring, partial detection, theme, CSP posture, mobile navigation, CSRF wiring, identity gates. They vary independently (bank-sync is a htmx+Datastar hybrid with plain links; webphone is zero-inline with explicit swaps) — so each is a small separate type, never a field bag of booleans.
5. **Painful to change later.** The `Page`, `Link` and `Contributor` types are the cross-repo contract — kept small and data-only. The content region ID and the frame signature mirror dashboardui's `LayoutFunc` so adapters stay trivial.
6. **Assumptions that might be wrong.** That every page lives in a sidebar shell (false: public pages); that gating means hiding (false: locked pages); that one transport per app (false: bank-sync); that a partial is detected only by a runtime header (false in two of five apps: webphone by URL prefix, bank-sync by `Sec-Fetch-Mode`).

### 4.2 Data model (PROPOSED — new package `appshell`)

```go
// skip-validate
package appshell // github.com/larsartmann/go-appkit/appshell (PROPOSED)

type PageID string   // branded: shared by Page and Link
type GateName string // branded: a gate the app declared at boot
type SectionID string

// Access is the tri-state verdict of a gate.
type Access int8

const (
	AccessHide  Access = iota // omitted from navigation; the handler answers 404
	AccessLock                // Render does not run; LockView renders in the content region
	AccessAllow
)

type Gate func(*http.Request) Access

// Runtimes is which client runtimes the document loads.
type Runtimes int8

const (
	RuntimesNone     Runtimes = iota // no runtime script
	RuntimesHTMX                     // htmx only
	RuntimesDatastar                 // Datastar only
	RuntimesBoth                     // htmx and Datastar (bank-sync)
)

// NavEntry is one row of the navigation surfaces. A Page without one is a detail page.
type NavEntry struct {
	Label      string    // defaults to Page.Title
	Section    SectionID // "" = ungrouped
	Order      int       // ties keep registration order
	AlsoActive []string  // path prefixes (segment boundary) that keep this row lit
	Badge      func(*http.Request) templ.Component // nil = no badge; forces the shell's own list (see below)
}

// Page is one destination the shell serves. Shape taken from the three in-fleet registries.
type Page struct {
	ID          PageID
	Pattern     string // stdlib pattern, "GET /history"
	Title       string // header and document-title stem
	Description string
	Icon        icons.Name
	Nav         *NavEntry  // nil = not listed (detail page)
	Requires    GateName   // "" = public
	CarryParams []string   // query params nav hrefs carry across page switches
	Href        func() string // only for a parametrized pattern that is listed; always wins
	Render      func(*http.Request) (templ.Component, error)
}

// Link lists a destination the shell does not serve (login page, admin panel, dashboard panel).
// It is merged into the same navigation projection and is never registered on the Router.
type Link struct {
	ID          PageID
	Href        string // non-empty, rendered verbatim
	Title       string
	Description string
	Icon        icons.Name
	Nav         *NavEntry // nil = not listed
	Requires    GateName  // "" = public; Lock counts as Allow (a link has nothing to lock)
}

type Section struct {
	ID    SectionID
	Label string
	Order int
}

// Slot names the shell-scoped contribution points of v1.
type Slot string

const (
	SlotHeaderStatus Slot = "header-status" // pills before the theme toggle
	SlotHeaderAction Slot = "header-action" // after the theme toggle
	SlotFooter       Slot = "sidebar-footer" // rendered through navigation.SidebarNavProps.Footer
	SlotTail         Slot = "tail"           // after content, once per document
)

type AssetKind int8

const (
	AssetScript AssetKind = iota
	AssetStylesheet
)

// Asset is something a slot needs the document to link. The shell dedups by URL.
type Asset struct {
	URL    string
	Kind   AssetKind
	Defer  bool
	Nonced bool
}

// SlotContribution is what a contributor puts into a Slot. Render is per request and
// is never called for a partial request (slots live in the frame only).
type SlotContribution struct {
	Order  int
	Assets []Asset
	Render func(*http.Request) (templ.Component, error)
}

// PageMeta is what the frame, LockView and ErrorView are told about the page being served.
type PageMeta struct {
	ID          PageID
	Title       string
	Description string
	Icon        icons.Name
	Href        string
	Section     SectionID
	SectionLabel string
	Order       int
	Active      bool
	Locked      bool
}

type Contributor interface {
	Name() string
	Mount(b *Builder) // records only; problems surface in Build, attributed to Name
}

// Router is how the shell registers a page. Core's unreleased *appkit.Service has this
// exact method (routes.go:19); MuxRouter adapts a plain *http.ServeMux.
type Router interface {
	Handle(pattern string, handler http.Handler, summary string) error
}

// Builder is the mutable boot stage. Not safe for concurrent use.
type Builder struct{ /* unexported */ }

func New(cfg Config) *Builder
func (b *Builder) Section(s Section)
func (b *Builder) Gate(name GateName, gate Gate)
func (b *Builder) Page(p Page)            // records; never returns an error
func (b *Builder) Link(l Link)            // records; never registered
func (b *Builder) Slot(id Slot, c SlotContribution)
func (b *Builder) Contribute(c Contributor) // sets the attribution name while c.Mount runs
func (b *Builder) Build() (*Shell, error)   // the ONE error gate: one Rejection names every problem

func MuxRouter(mux *http.ServeMux) Router // turns the mux panic into a Rejection naming the pattern

// Shell is the frozen stage: no mutators, safe for concurrent requests.
type Shell struct{ /* unexported */ }

func (s *Shell) Mount(r Router) error
func (s *Shell) Frame(page PageMeta, content templ.Component, r *http.Request) templ.Component
func (s *Shell) Nav(r *http.Request) []navigation.SidebarNavItem
func (s *Shell) PageMeta(id PageID) (PageMeta, error)
```

`Config` (the seven policy axes of §4.3 plus the hooks):

```go
// skip-validate
package appshell // github.com/larsartmann/go-appkit/appshell (PROPOSED)

type Config struct {
	Title          string // document-title suffix
	ContentRegion  string // id of the content region element; "" = "appshell-content"
	Runtimes       Runtimes
	NavWiring      NavWiring
	Partial        PartialDetector // nil = ByRuntimeHeader
	Theme          ThemePolicy
	CSP            CSPPosture
	MobileNav      MobileNav

	// Request hooks (all optional).
	Nonce       func(*http.Request) string          // "" = no nonce attribute is emitted
	CSRFHeaders func(*http.Request) string          // JSON for body hx-headers; "" omits the attribute
	HeadExtra   func(*http.Request) templ.Component // e.g. webphone's htmx-config meta
	BodyClass   func(*http.Request) string          // e.g. bank-sync kiosk
	HTMXSrc     string                              // "" = layout.HTMXSelfHost; the shell never loads from a CDN unless told

	// Contract hooks (§4.8 to §4.12).
	Wrap       func(PageMeta, http.Handler) http.Handler        // nil = identity
	ErrorView  func(http.ResponseWriter, *http.Request, error)  // nil = built-in text view
	LockView   func(PageMeta, *http.Request) templ.Component    // nil = built-in locked card
	LockBanner func(*http.Request) templ.Component              // nil = none; CV's AuthBanner
}
```

**What the shell renders itself and what it delegates.** `navigation.SidebarNavItem` has exactly `Label`, `Href`, `Icon`, `Active`, `Section` (`navigation/sidebar_nav.templ:10` at v1.28.0): no badge, no per-item attributes, and `SidebarNavProps.Section` values are grouped as runs of consecutive equal labels (`sidebar_nav.templ:60-82`). The shell therefore:

- delegates item markup, grouping, `aria-current` and the sidebar wrapper to `navigation.SidebarNav`, passing `Attrs` (for `Boost`), `CurrentPath` (unused for matching, kept for the library's own grouping highlight), `Items` and `Footer` (the `SlotFooter` contributions, in `Order`);
- computes `Active` itself for every item (the library matches by equality only, `navigation/nav_link.templ:30`);
- sorts items by `Section.Order` then `NavEntry.Order` before building the slice, so the library's run-grouping yields the intended groups;
- renders an **own list** (same markup contract, region id and ARIA label) when any visible item has a `Badge`. That is the only v1 trigger for the own list; per-item transport attributes stay deferred (§6).

`SectionFooter` from v2 does not exist and is not defined: the sidebar footer is the library's `SidebarNavProps.Footer` (`navigation/sidebar_nav.templ:30`), fed by `SlotFooter`.

### 4.3 Policies (seven independent axes in `Config`)

| Axis              | Type              | Built-ins                                                                                                     | Evidence                                                             |
| ----------------- | ----------------- | ------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------- |
| Runtimes loaded   | `Runtimes`        | `RuntimesNone`, `RuntimesHTMX`, `RuntimesDatastar`, `RuntimesBoth`                                            | dnsblockd script-free pages; bank-sync hybrid; webphone htmx         |
| Nav wiring        | `NavWiring`       | `Plain` (MPA), `Boost` (`hx-boost` on the sidebar wrapper), `PartialSwap` (explicit `hx-get` + `hx-push-url`) | dnsblockd / browser-history / bank-sync; CV; webphone                |
| Partial detection | `PartialDetector` | `ByRuntimeHeader` (default), `ByQueryParam`, `ByURLPrefix`, `NotSecFetchNavigate`, `Any` (see below)          | browser-history; webphone; bank-sync                                 |
| Theme             | `ThemePolicy`     | `Script`, `Cookie`, `Preload`                                                                                 | library default; browser-history; webphone                           |
| CSP posture       | `CSPPosture`      | `Nonce`, `NoInline`                                                                                           | four apps; webphone                                                  |
| Mobile navigation | `MobileNav`       | `Drawer`, `Rail`, `Strip`                                                                                     | browser-history / CV; webphone; bank-sync                            |
| Identity          | gate set          | declared by the app: `signed-in`, `admin`, feature flags                                                      | browser-history `ShowAdmin` / `AIEnabled`; CV lock (v2, not re-read) |

Theme: only `Script` is a library mechanism (`layout.ThemeScript`, `layout.ThemeToggle`; both persist to `localStorage`, `layout/theme.templ:20`, `:89`). `Cookie` is built by the shell (cookie read per request, body class, `NoThemeScript` set), as browser-history does (`api/theme.go:12-14`); `Preload` is an app-supplied external script through `HeadExtra` with `NoThemeScript` set, as webphone does (`layout.templ:139`, `:411`).

Plus request hooks for what no policy can derive: `Nonce(r)`, `CSRFHeaders(r)`, `HeadExtra(r)`, `BodyClass(r)` (§4.2). The shell does not own CSRF validation: each app keeps its middleware, the shell only carries the token into the document.

Reuse, not re-creation: the shell renders through `layout.Base` (`HTMXSrc`, `NoThemeScript`, `BodyDataAttrs`, `BodyClass`, `HeadContent`; `layout/base_templ.go:237`), `layout.AppShell` (`layout/appshell_templ.go:106`), `navigation.SidebarNav`, `display.CommandPalette`, `feedback.ToastContainer`, `htmx.GlobalErrorHandling`, `datastar.SDKScript` (`datastar/sdk_script.go:24`), and `utils/wire` for attributes. `layout.Base` and `layout.AppShell` take no children argument: children go through `templ.WithChildren`.

**The `hx-boost` claim is confirmed.** CV passes `{"hx-boost": "true", "hx-target": "#console-content", "hx-swap": "outerHTML"}` as `SidebarNavProps.Attrs` (`CV/internal/features/agent/handlers/console_shell.templ:21-27`, used at `:116`), so `NavWiring: Boost` on the library sidebar works. Two CV details the shell copies: the fragment answer is the content region plus the sidebar out of band (`hx-swap-oob="true"`, `console_shell.templ:115`), and header links opt out with `hx-boost="false"` (`console_shell.templ:173`). The mobile nav is a `display.Drawer` hosting the same `SidebarNav` without boost (same file; line not re-read in v3).

**Detector semantics.**

```go
// skip-validate
package appshell // github.com/larsartmann/go-appkit/appshell (PROPOSED)

type PartialDetector func(*http.Request) bool

const HeaderHistoryRestore = "HX-History-Restore-Request" // no library constant exists

func ByRuntimeHeader(r *http.Request) bool        // wire.IsHTMX(r) || wire.IsDatastar(r); the DEFAULT
func ByQueryParam(name string) PartialDetector    // r.URL.Query().Get(name) != "" (browser-history: "partial")
func ByURLPrefix(prefix string) PartialDetector   // strings.HasPrefix(r.URL.Path, prefix) (webphone: "/partials")
func NotSecFetchNavigate(r *http.Request) bool    // r.Header.Get("Sec-Fetch-Mode") != "navigate"
func Any(detectors ...PartialDetector) PartialDetector
```

- **Default: `ByRuntimeHeader`.** It is the only detector that cannot misclassify a request a browser did not make: a runtime header is present only when htmx or Datastar sent the request (`utils/wire/handler.go:75`, `:81`; constants `utils/wire/wire.go:19`, `:23`).
- **`NotSecFetchNavigate` is partial unless the request says `navigate`.** A request without a `Sec-Fetch-Mode` header — curl, a server-side fetch, an older client — therefore counts as a **partial**. An app with such consumers must not use it alone; bank-sync's use is the inverse (it detects a document to redirect it, `deep_link.go:16-18`).
- **A history-restore request is a document under every detector.** `HX-History-Restore-Request: true` forces the document answer before any detector runs. The vendored htmx 2.0.3 sends it together with `HX-Request`, `HX-Boosted`, `HX-Current-URL`, `HX-Target`, `HX-Trigger`; CV encodes the same rule (`Hx-Request: true` and not history restore, cqrs-htmx `htmx/htmx.go:170-176` at v4.17.0).
- **A request is never both:** the detector runs once per request; the result selects the whole answer (document or partial), never per region.

**Script in a partial: refused, never stripped.** Stripping would silently drop behaviour, and a partial's inline script could never run anyway under a per-request nonce (the nonce of the partial response is not in the page's CSP; browser-history `behaviors_templ.go:25-27`, CV `console.go:306-308`). The handler buffers every partial render (partials are small); if the buffer contains `<script`, the page's answer is not sent and the request takes the error path (§4.8) with a server-family error `appshell.partial_script`. The same condition is a test failure through `TestPartialsScriptFree` (§9), so it is caught before a request does. Behaviours belong to the document (delegated listeners) or to runtime attributes, not to partials.

**Datastar fragment responses.** Request headers on a Datastar `@get` (client 1.0.3, `go-datastar/static@v0.6.1/datastar.js:6`): `Datastar-Request: true`, `Accept: text/event-stream, text/html, application/json`, no `Content-Type` for a body-less method, plus the caller's headers. `wire.IsDatastar` keys on the first. Response headers the client honours when merging (`datastar.js:9`): `datastar-selector`, `datastar-mode`, `datastar-namespace`, `datastar-use-view-transition`; it merges only on a status-200 `text/html` answer; an absent `datastar-mode` means `outer` (not htmx's `innerHTML`). For a `wire.IsDatastar` request the shell renders the **content region element itself** (the element carrying `ContentRegion`), status 200, `Content-Type: text/html`, `Datastar-Selector: #<ContentRegion>` and `Datastar-Mode: outer` (the library constants `wire.HeaderDatastarSelector`, `wire.HeaderDatastarMode`, `utils/wire/wire.go:20-21`), no scripts, no slots. An htmx partial instead renders the region's **inner content** (a document fragment for the app's own `hx-target` / `hx-swap`). A Datastar request that fails gets the error view with its status; the client merges nothing on a non-200, which appshell does not change. **Verification status:** the header contract is verified for client 1.0.3 only. bank-sync and templ-components v1.28.0 pin `static` v0.8.0 (client 1.0.4); its bytes were not read, so the contract is UNVERIFIED for 1.0.4 and for the CDN bundle `datastar.SDKScript` loads.

### 4.4 Request flow

1. `Mount` registers each page's `Pattern` on the `Router` (plus the runtime asset routes). `Link` entries are never registered.
2. For each request to a page the shell evaluates the page's gate. `Hide` → 404, the page's `Render` is not run. `Lock` → `Render` is **not** run; `Config.LockView(meta, r)` (or the built-in locked card) renders in the content region inside the full frame, with `Config.LockBanner(r)` above the frame when set (§4.11). `Allow` → `Wrap` is applied, then `Render`.
3. The partial detector decides (§4.3): partial → content only (never the shell, never slots, never scripts); document → `Frame(meta, content, r)` = head + sidebar + mobile nav + header + content + tail. A history-restore request is a document.
4. **Error path.** If `Render` or a slot's `Render` returns an error, or a partial contains a script, the request goes to the one error hook `Config.ErrorView` (§4.8): a partial request gets the error view without the shell, a document request inside the frame. Nothing is written to the client before this decision, because the content is buffered.
5. Navigation is a projection of the frozen page and link tables: gate-filtered, ordered by `Section.Order` then `NavEntry.Order`, `Active` computed by the shell (exact href, or `AlsoActive` prefix, §4.10), hrefs carrying `CarryParams`. The same projection feeds the sidebar, the mobile nav, the command palette and the document title.

### 4.5 Validation layer

| Invalid state                                                 | When caught           | How                                                                                                                                          |
| ------------------------------------------------------------- | --------------------- | -------------------------------------------------------------------------------------------------------------------------------------------- |
| Duplicate page or link ID; duplicate pattern                  | `Build`               | one Rejection listing every problem                                                                                                          |
| Unknown gate, section, or icon                                | `Build`               | set lookup, `icons.NameIsValid` (`icons/icon_names.go:142`)                                                                                  |
| Nil render function                                           | `Build`               | Rejection                                                                                                                                    |
| Listed page without a derivable href                          | `Build`               | Rejection (§4.10)                                                                                                                            |
| `Link.Href` empty; `Page.Href` empty or not starting with `/` | `Build`               | Rejection                                                                                                                                    |
| Slot with nil `Render`; unknown slot id                       | `Build`               | Rejection                                                                                                                                    |
| Problem recorded inside `Contribute`                          | `Build`               | the same Rejection, each problem prefixed with the contributor's `Name()` (§4.8)                                                             |
| Pattern the Router refuses; duplicate at `Mount`              | `Mount`               | Rejection naming the pattern (`appshell.route_rejected`); the mux is not unwound, do not serve                                               |
| Mutation after mount                                          | compile time          | `Shell` has no mutators                                                                                                                      |
| Nav row without a page                                        | compile time          | rows are reached through `PageID`                                                                                                            |
| Script inside a partial                                       | test and request time | `appshell.TestPartialsScriptFree(t, shell)` renders every page as a partial and fails on `<script`; a request that hits it is refused (§4.3) |

`Build` returns one go-error-family `Rejection` whose code is `appshell.invalid` and whose details list every problem as `kind: subject: message`; the constructor is whatever go-error-family exports for a rejection with details (the module's choice at implementation). `Build` is idempotent: it returns the same error on every call while problems are recorded.

### 4.6 Contributor readiness (verified per module, 2026-12-04 at cqrs-htmx `master` `e3fe6427`)

| Module        | Seam today                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                            | Verdict and host duties                                                                                                                                                                                                                                                    |
| ------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `dashboardui` | `Config.Layout LayoutFunc` — `func(meta PageMeta, content templ.Component) templ.Component` (`dashboardui/layoutfunc.go:40`, field at `dashboardui/config.go:171`). `Nav` (`layoutfunc.go:61`), `CSSURLs` (`:66`) and `ScriptURLs` (`:71`) are fields of `PageMeta` (`:43`), the value handed to `Config.Layout`. `Config.ExtraNav []NavEntry` (`config.go:192`) and `Config.AdminURL` (`config.go:201`) append sidebar entries                                                                                       | Works in a foreign shell today, zero cqrs-htmx change. The host must link `PageMeta.CSSURLs` and `ScriptURLs`, render `PageMeta.Nav`, and prefix each `Href` with `BasePath` unless `NavLink.Verbatim` (`layoutfunc.go:91`). `appshell.Frame` mirrors the signature (§4.8) |
| `loginpage`   | exported `NewPageData(config, r)` (`loginpage/handler.go:210`) + `Page(p PageData)` (`loginpage/page_templ.go:24`); "Option B" comment at `handler.go:23` and `:205-206`; `Mount(mux, pattern)` at `handler.go:188`                                                                                                                                                                                                                                                                                                   | Works at component level; no nav concept; mounting stays with the host; the host serves the stylesheet at the `Config.CSSPath` it passes                                                                                                                                   |
| `adminui`     | `templ Layout(p pageData, content templ.Component)` (`adminui/layout.templ:14`): exported name, unexported parameter type (`adminui/models.go:33`); 15 page components call `Layout(p` directly; `Config` has no `Frame`, `Layout` or `LayoutFunc` field. `Config.ExtraNav []NavEntry` (`config.go:144`) **and** `Config.DashboardURL` (`config.go:151`) append; `NavEntry` (`config.go:197`) is exported, the panel's own `navItem` (`models.go:23`) is not; assets in a private `embed.FS` (`adminui/assets.go:13`) | **blocked** — needs a frame hook whose meta type carries the panel's own nav and its asset URLs. Whether v1 waits for it is owner gate 5 (§10)                                                                                                                             |

All three pin templ-components v1.28.0; `setup` pins go-appkit v0.13.1 (`setup/go.mod:16`, published).

### 4.7 What "pluggable" means here

Compile-time Go contributors only: the app's feature packages, appkit's own legs (health dashboard, endpoints listing, metrics pill) and the cqrs-htmx panels that have a seam. Mounting a contributor makes its pages appear in every navigation surface. appshell's own law (it restates cordis's discipline about running code, `cordis go/doc.go:11-12`; it is not a quotation about UI): once frozen, every document and partial is fully determined by the frozen page table plus the request. No runtime plugin loading.

### 4.8 Error contract

**Contract 1 — errors.** `Hide` answers 404. A failed `Render` or slot `Render` is classified with go-error-family: a client family keeps its status and its public message; a server family answers 500 with a generic message — no cause chain on the wire. All errors go through one hook, `Config.ErrorView func(http.ResponseWriter, *http.Request, error)`; when nil, a built-in text view answers. errorpages satisfies the hook shape, so an app wires it without appshell importing it. A partial request gets the error view without the shell; a document request gets it inside the frame. Boot-time failures are Rejections that list every problem (§4.5).

**One error gate (manager's proposal: confirmed).** The declaration methods (`Section`, `Gate`, `Page`, `Link`, `Slot`, `Contribute`) only record and never return an error; `Build()` is the single gate, and its one Rejection names every problem, including the ones declared inside a contributor. Attribution works because the builder knows which contributor is mounting: `Contribute` sets the current name for the duration of `Mount` and resets it afterwards, so each recorded problem carries the name of the contributor that recorded it; problems recorded outside any `Contribute` call are attributed to `app`. Why one gate: a throwaway prototype validated both at the call and at `Build` (§4.13) and gave callers two error paths for one problem — a `Contribute` that returned early on its first bad page hid the rest, while `Build` repeated the same finding. A contributor also cannot abort a mount usefully: boot either produces a `Shell` or the process does not serve.

**Frame signature.** `Shell.Frame(PageMeta, templ.Component, *http.Request) templ.Component` mirrors dashboardui's `LayoutFunc` (`dashboardui/layoutfunc.go:40`) with the request added; an adapter from dashboardui's `PageMeta` is field copying.

### 4.9 Per-page middleware and mount composition

**Contract 2 — `Wrap`.** One hook, `Config.Wrap func(PageMeta, http.Handler) http.Handler` (nil = identity), applied at `Mount` around each page the shell serves, after the gate and before `Render` (§4.4 step 2). The shell never wraps routes it does not serve. The setup composition, stated:

1. The app creates one mux and calls `b.Mount(mux)` (`setup/mount.go:35`): the panels bring their own chains — the admin panel at `cfg.AdminPath` behind session and CSRF (`mount.go:57-66`), the dashboard at `cfg.DashboardPath` behind session and `RequireSession` (`mount.go:76-85`).
2. The app mounts the shell on the same mux (`shell.Mount(MuxRouter(mux))`, or the core `*appkit.Service` directly, contract 10).
3. The app wraps the mux in `b.Middleware()` and hands that handler to `RunWithAppkit(ctx, addr, handler)` (`setup/run_appkit.go:41`).

Why not next to a nil-handler bundle: with `handler == nil` the bundle builds its own mux, mounts itself and wraps it (`run_appkit.go:64-68`), then registers it at `/` on `svc.Mux` (`:82`). Pages the app registers directly on `svc.Mux` win over that catch-all but are served **outside** the bundle's middleware chain — no security headers, no nonce, no session. The same holds for two independent chains: a shell page with its own nonce and a bundle page with the bundle's nonce emit different nonces under one CSP source. One mux, one chain.

**Contract 10 — `Mount` coexistence (manager's proposal: confirmed).** `Router` is `Handle(pattern string, handler http.Handler, summary string) error` because core's unreleased `*appkit.Service` has exactly that method (`routes.go:19`): it registers on `s.Mux` through `s.Routes`, so a page is served **and** listed at the opt-in `GET /endpoints`, and a pattern the mux rejects comes back as an `appkit.route_rejected` Rejection instead of a panic (`routes.go:10-26`). Routes registered directly on `svc.Mux` bypass the listing (`routes.go:13`). appshell keeps its zero-core direction; a registry-backed router gets the listing for free. UNRELEASED: it rides core's next tag; published v0.13.1 has neither `Service.Handle` nor `Service.HandleFunc`. `*http.ServeMux` does not satisfy `Router`, so appshell ships one adapter, `MuxRouter(*http.ServeMux)`: it calls `Handle` inside a recover and turns the panic into one Rejection naming the pattern. A `ServeMux` has nowhere to record the route summary, so the adapter drops it. Integration rule: pages register once, and `/endpoints` stays a separate projection that appshell never feeds.

**Contract 8 — audience.** Shells are values scoped by their pages' patterns; an app builds several: CV's public page, console and chip-row dashboards; dnsblockd's script-free public pages as a second shell with `Runtimes: none`. Each shell has its own `Config` (its own hooks and policies) and its own page table. **Collision rule:** two shells of one app must declare disjoint patterns. The router is the arbiter — the second `Mount` gets a Rejection naming the pattern from the mux (`MuxRouter`) or from core (`route_rejected`) — and because a failed `Mount` does not unwind the mux, an app that mounts several shells does so before serving and treats any `Mount` error as fatal. Shells never see each other's pages; a destination of another shell is listed through a `Link`.

### 4.10 Href derivation

A `Link` carries its href verbatim. A `Page` derives it, or is given it.

**Link descriptor (manager's proposal: confirmed, with two additions).** v2's `Page` always registers a pattern, so it cannot describe the login page, the admin panel or the dashboard panel that setup mounts with their own middleware without a mux conflict. v3 adds `Link{ID, Href, Title, Description, Icon, Nav, Requires}`, merged into the same navigation projection and never registered. Additions: `ID` shares the `PageID` namespace (uniqueness is checked across pages and links, so a typo'd `ID` is caught once) and `Requires` obeys `Hide` only (`Lock` counts as `Allow`, since a link has no content to lock). Kept out on purpose: a `Pattern`, middleware, or a lock state — each would re-create `Page`.

**Derivation.** At freeze (`Build`), from the literal pattern:

| Pattern           | Href          |
| ----------------- | ------------- |
| `GET /history`    | `/history`    |
| `GET /{$}`        | `/`           |
| `GET /`           | `/`           |
| `GET /docs/`      | `/docs/`      |
| `GET /items/{id}` | not derivable |
| `POST /items`     | not derivable |

A pattern with a method other than GET, a host, or any `{…}` segment derives no href. A parametrized GET pattern is a **detail page**: it has no nav entry unless the app supplies `Page.Href func() string`, which always wins (also over a derivable href). A listed page (`Nav != nil`) without a derivable or supplied href is a `Build` Rejection; an unlisted one is fine. This is how bank-sync's table already works: `dashboardPageSpecs` carries per-page query parameters (`navParams`, `server.go:334-336`) so context survives a page switch; `CarryParams` is that allowlist. No reverse-route table in v1 (§3).

**Active matching (owned by the shell).** The library matches by equality only (`navigation/nav_link.templ:30`), so the shell computes `Active` per item: the request path equals the href after normalising a trailing slash (the root keeps its slash), or the path starts with an `AlsoActive` prefix on a segment boundary (`/console` matches `/console/x`, not `/consolex`). Sibling views (CV's chip-row dashboards) light the parent row through the parent's `AlsoActive`. An item's explicit `Active` is what the shell passes, so the library's `CurrentPath` match never runs for shell items.

### 4.11 Lock frame

On `AccessLock` the handler does **not** run `Render`. It renders `Config.LockView func(PageMeta, *http.Request) templ.Component` in the content region, inside the full frame (the sidebar stays, the row stays listed), and `Config.LockBanner func(*http.Request) templ.Component` above the frame when set — CV's `AuthBanner(chrome.Locked)` sits above the `AppShell` (`console_shell.templ`; line not re-read in v3). When `LockView` is nil, a built-in locked card answers; its wording is to be taken from CV's lock state at implementation (not quoted here, because the string was not re-read in v3). A partial request gets the region only, without the banner. This matches CV: a locked request renders the locked state instead of the page content, and the page's content render is not run.

### 4.12 i18n

Labels are final strings resolved by the app before registration; templ-components owns component text through its `Label` hook. No resolver hook in v1. An app serving several locales builds one shell per locale: shells are values (§4.9), so a locale is one more shell with disjoint patterns or one selected per request host — never a per-request translation layer inside the shell.

### 4.13 Prototype check (2026-12-04)

A throwaway prototype of the section 4 model (one Go file with its test, built against templ-components v1.28.0, not persisted, not the module, no app migrated) was written on 2026-12-04 to test the model against the real library. It settled the library facts and left the decisions to the module:

- Settled: `SidebarNavItem` has exactly `Label`, `Href`, `Icon`, `Active`, `Section` (`navigation/sidebar_nav.templ:10` at v1.28.0); active matching is equality only (`navigation/nav_link.templ:30`); templ-components is four separate modules (root, `icons`, `utils`, `datastar`); `layout.Base` and `layout.AppShell` take children through `templ.WithChildren` (`layout/base_templ.go:237`, `layout/appshell_templ.go:106`); no library constant exists for `HX-History-Restore-Request`; `DefaultPageProps.HTMXSrc = HTMXSelfHost` (`layout/base_templ.go:223`).
- Left to the module: the single error gate (§4.8); the default detector and the script-in-partial policy (§4.3); the route summary the mux adapter cannot record (§4.9).

## 5. Where it lives — module gate

Decision: satellite module `github.com/larsartmann/go-appkit/appshell`.

| Gate       | Verdict     | Evidence                                                                                                                    |
| ---------- | ----------- | --------------------------------------------------------------------------------------------------------------------------- |
| Purpose    | pass        | "compose declared pages into one navigable shell"                                                                           |
| Payoff     | pass (pipe) | five apps named by the owner; the TODO row                                                                                  |
| Direction  | pass        | appshell → templ-components (root, `icons`, `utils`, `datastar`) + go-error-family + stdlib; no core, no errorpages, no app |
| Surface    | pass        | one package; exported set pinned by a freeze test                                                                           |
| Solo build | pass        | runtime deps are published tags (templ-components v1.28.0)                                                                  |

Dismissed: a templ-components submodule (the view-primitives library would grow request, routing and gating concerns — not domain-shaped); a standalone repo (passes the gates, but there is no second host and the satellite carries the composition-mission ruling of 2026-11-03). Recorded risk: apps outside appkit may not look for a UI shell under the appkit name — mitigated by the zero-core dependency and by registration in `meta`, which happens when the module exists (today there is no `appshell` module in go-appkit).

## 6. Out of scope (with the trigger that reopens it)

| Deferred                                                               | Trigger                                                                                                           |
| ---------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------- |
| Page-scoped regions (tiles on a dashboard, settings cards)             | the first module that must contribute a tile to another module's page                                             |
| Runtime plugin loading                                                 | never for this fleet (in-process modules only)                                                                    |
| Theming tokens, routing framework, i18n framework, reverse-route table | owned by templ-components, stdlib patterns, one shell per locale (§4.12), §3 respectively                         |
| Per-item transport attributes and badges on `SidebarNavItem`           | the first app needing `PartialSwap` on the library sidebar (webphone); badges use the shell's own list until then |

## 7. Cross-repo asks this design depends on

1. **cqrs-htmx `adminui`**: a `Config.Layout` hook of dashboardui's `LayoutFunc` shape, with an exported meta type carrying the panel's own nav and its asset URLs, through which the page components render when it is set. No issue or pull request exists (GitHub, 2026-12-04). A draft ask is prepared at `docs/feedback/outgoing/2026-12-04_cqrs-htmx-adminui-frame-seam-ask.md`; filing is the owner's act.
2. **templ-components**: nothing to file. v2's sentence ("the CDN default ships 2.0.11") was wrong: at tag v1.28.0 (`d9fe2155`) and `master` (`d20c9aab`) the embed and the CDN default agree on 2.0.10 (`layout/sri.go:13` `HTMXVersion2_0_10`, `:17` `defaultHTMXVersion`); on `integrate/open-work` (`b43dbbb3`) both are 2.0.11 (`layout/sri.go:19`, `:23`), unmerged and untagged as of 2026-12-04. The embed alignment is tracked by issue #105 (open since 2026-11-29), and the fix commit `b43dbbb3` is that branch. `DefaultPageProps.HTMXSrc = HTMXSelfHost`, so a default consumer already gets the embedded copy. The real 2.0.11 gap is cqrs-htmx (`htmx/embed.go:6` on `master`) and upstream htmx. Per-item attributes stay deferred by §6 and have no issue.

## 8. Migration order

| # | App             | What it validates                                                                                         |
| - | --------------- | --------------------------------------------------------------------------------------------------------- |
| 1 | browser-history | already on `AppShell`; cookie theme, `Any(ByRuntimeHeader, ByQueryParam)` detection, body `hx-headers`    |
| 2 | CV              | `Boost` wiring, sidebar OOB, the `AccessLock` gate state, htmx 2.0.3 → shell-pinned (owner gate 4)        |
| 3 | bank-sync       | both runtimes, `Plain` wiring, `CarryParams`, `NotSecFetchNavigate`, kiosk body class, Datastar fragments |
| 4 | dnsblockd       | `HTMXSelfHost`, script-free public pages as a second shell, hidden-input CSRF (empty hook)                |
| 5 | webphone        | `NoInline`, `Preload` theme, `PartialSwap`, `HeadExtra` config meta                                       |

The order is contingent: rows 2 to 4 depend on owner gate 4 and the admin panel on gate 5 (§10).

## 9. Test plan

The library's active matching is equality only (`navigation/nav_link.templ:30`), so the shell owns active matching and its tests.

| Test group                                      | What it pins                                                                                                                                                                                                           |
| ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Golden composition tests per policy combination | the exact document per (runtimes × nav wiring × theme × CSP × mobile nav); cordis-style trace with no timestamps                                                                                                       |
| `TestPartialsScriptFree`                        | every page rendered as a partial contains no `<script` under a per-request nonce                                                                                                                                       |
| Freeze test of the exported symbol set          | the exported set of `appshell` equals the §4.2 list; any addition fails until the note is revised                                                                                                                      |
| Freeze-validation tables                        | duplicate ID, duplicate pattern, unknown gate, unknown section, invalid icon, nil render, listed page without href, empty `Link.Href` — each is one Rejection naming the subject                                       |
| Active-matching tables                          | exact, trailing slash (both sides), `AlsoActive` on a segment boundary, `AlsoActive` not matching a longer segment, sibling views lighting the parent                                                                  |
| Handler tests per detector                      | document against partial for each built-in; a history-restore request is a document under every detector; a request without `Sec-Fetch-Mode` is a partial under `NotSecFetchNavigate` and a document under the default |
| Lock behaviour                                  | `Render` is not run on `AccessLock`; `LockView` in the region inside the frame; banner above the frame; partial gets the region only                                                                                   |
| Error contract tests                            | client and server families, partial and document; no cause chain on the wire for server families                                                                                                                       |
| Contributor error attribution                   | a problem recorded inside `Contribute` is reported with the contributor's name; one recorded outside is attributed to `app`                                                                                            |
| Datastar fragment responses                     | region element body, status 200, `text/html`, `Datastar-Selector`, `Datastar-Mode: outer`, no script                                                                                                                   |
| Script-in-partial refusal                       | a partial whose content contains `<script` is not sent and takes the error path                                                                                                                                        |
| `MuxRouter`                                     | a bad pattern and a duplicate pattern become one Rejection naming the pattern; no panic                                                                                                                                |
| Mount composition                               | pages mounted after `b.Mount(mux)` and wrapped by `b.Middleware()` receive the bundle's headers and nonce                                                                                                              |
| Integration E2E through published tags          | `dashboardui` behind `Frame`, linking `PageMeta.CSSURLs`/`ScriptURLs` and rendering `PageMeta.Nav`                                                                                                                     |

## 10. Open questions (owner gates)

1. Module name: `appshell` (proposal) — alternatives `shell`, `ui`.
2. First migration app: browser-history (proposal).
3. Should dnsblockd's script-free public pages get a `Minimal`-audience shell in v1, or is a shell with `Runtimes: none` enough? (Proposal: the latter.)
4. Runtime source of truth for htmx and Datastar in the fleet. Fact for every option: templ-components' default already serves its embedded copy (`DefaultPageProps.HTMXSrc = HTMXSelfHost`, `layout/base_templ.go:223`); the fleet runs {2.0.3, 2.0.4, 2.0.10, 2.0.11} and Datastar 1.0.4.
   - (a) The shell embeds its own copy of each runtime and pins the version. Consequence: every migrated app runs one version; appshell gains a vendored asset and becomes the place a runtime upgrade lands; the templ-components embed becomes a second copy in the same binary.
   - (b) templ-components' embed is the source and moves to 2.0.11 (issue #105, fix on `integrate/open-work` unmerged). Consequence: no new copy; the fleet's version changes when templ-components tags; the shell waits on that tag and pins templ-components at or above it.
   - (c) The shell only wires URLs the app gives it (`Config.HTMXSrc`, an app-served Datastar URL). Consequence: no runtime decision in appshell at all; the fleet's four htmx versions stay until each app converges on its own.
5. `adminui` in v1. (a) A frame seam in cqrs-htmx first: v1 ships after the ask of §7 is filed and merged, and the admin panel joins as a contributor. (b) v1 without the admin panel: nothing blocks, the admin panel stays self-framed and is listed through a `Link` (§4.10), and the contributor joins in a later revision.

Default already taken (unless overruled): the first migration app is browser-history. No appshell code starts before the owner's go.

## 11. Spike findings (2026-12-04)

Three throwaway spikes ran on 2026-12-04 to test the section 4 model against copies of real apps. Every copy lived under `/tmp/asv3-spike/`; no real repository was changed, no app was migrated and nothing shipped. The module stays a design: section 4's code block is not edited here. §11.3 records the proposed contract changes for its next revision, and nothing in this section decides an owner gate (§10).

How to read the evidence. The prototype (§4.13) is not persisted: "the prototype" names a throwaway file, and what it did is an observation about that file, never durable evidence. The evidence for every finding is the app's hand-shell code at the clone's HEAD or the library at v1.28.0. In §11.2 and §11.3 a bare file name such as `console_shell.templ:67` means `CV/internal/features/agent/handlers/console_shell.templ:67` read at CV's `e4fa954` (the rewired working tree has different lines); `screen_base.templ` is `CV/internal/ui/components/layout/screen_base.templ`.

### 11.1 What ran

| Spike             | Copy and HEAD                                                                                   | Result                                                                                                                                                                                                              | Diff                                                                                                                                                                                                                                                                                                                          | Tests                                                                                                                                                                                                                                                                                                                                 |
| ----------------- | ----------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Prototype (§4.13) | the prototype: one Go file with its test, built against templ-components v1.28.0; not persisted | build, vet and `go test -race` green                                                                                                                                                                                | not measured                                                                                                                                                                                                                                                                                                                  | green                                                                                                                                                                                                                                                                                                                                 |
| CV agent console  | shallow clone of `github.com/LarsArtmann/CV` at `e4fa954` (the spike brief named `0ace3d322`)   | three stages, each build, vet and test exit 0: baseline; add-only (the prototype made visible in the workspace, which lifted CV from templ-components v1.27.2 to v1.28.0 and forced zero fixes); after the rewiring | seven files, +398/−148, all under `CV/internal/features/agent/handlers/`: `console_appshell.go` new (+275), `console_shell.templ` +88/−92, `console_pages.go` +6/−15, `console_shell_test.go` +11/−5, `agent_handler.go` +14/−24, `console.go` +1/−11, `console_suite_test.go` +3/−1; `go.mod` and `go.sum` identical to HEAD | the handlers package's 64 test functions green at every stage; two assertions adapted (§11.3, sidebar row)                                                                                                                                                                                                                            |
| browser-history   | clone at `2e723b9`                                                                              | baseline green; the rewiring was started and interrupted (a quota wall on the dispatching service)                                                                                                                  | none recorded                                                                                                                                                                                                                                                                                                                 | baseline build, vet and test exit 0                                                                                                                                                                                                                                                                                                   |
| bank-sync         | clone at `5c00976e`                                                                             | baseline build 0, vet 0; interrupted before its rewiring                                                                                                                                                            | none                                                                                                                                                                                                                                                                                                                          | test exit 1 with exactly one failure, `TestChartGapMonthsGolden`, which fails at the committed HEAD for a reason outside the spike: the golden expects the muted tone `text-slate-600 dark:text-slate-400` while the template at HEAD renders `text-slate-400 dark:text-slate-600` (the real repository carries that fix uncommitted) |

Sources: the CV spike's report and logs under `/tmp/asv3-spike/cv-log/` (not persisted with this note); the per-file numbers are the clone's `git diff --numstat`, where `console.go` is +1/−11 (the report's prose says −12; the numstat is what sums to −148).

### 11.2 What the spikes confirmed

Each item is a section 4 claim, with the evidence that carried it:

- **`NavWiring: Boost` reproduces CV's wiring (§4.3).** `NavBoost` emits exactly CV's `consoleNavAttrs` (`console_shell.templ:21-27`) on the sidebar wrapper, where CV passes it (`console_shell.templ:115-117`). A boosted partial carries the content region plus the navigation region out of band, which is CV's own fragment shape: the region, then the sidebar with `hx-swap-oob="true"` (`console_shell.templ:84-97`, `:115`).
- **A partial is script-free and frame-less (§4.3).** A partial renders no frame and no nonce, and one that contains a `<script>` is refused. CV states the same rule for its fragments (`console.go:306-308`).
- **A locked page never runs `Render` and stays listed (§4.11).** CV answers a locked request with the region and no page content (`console_pages.go:36-37`) and still sends the sidebar (`console_shell.templ:97`).
- **The hooks were enough for everything not listed in §11.3:** `Title`, `Nonce`, `BodyClass`, `HeadExtra`, `Wrap`, `ErrorView`, `Slot`, `Asset` and the content-region setting (`Config.ContentRegion`; the spike report calls it `ContentID`). Nonce posture and the library theme script are unchanged from CV's.
- **Partial detection (§4.3).** CV passes cqrs-htmx's `RenderPartial` (`console.go:320`) through `Config.Partial`, which is what `PartialDetector` exists for; the default `ByRuntimeHeader` is not what CV needs, and that is why the hook is a policy.
- **The route summary (§4.9).** The adapter over CV's `routing.Registrar` drops the summary because `Registrar` has no such parameter, so nothing was lost against today. This confirms contract 10: a registry-backed router is where the summary goes, and CV has none.
- **A `go.work` workspace resolves the module through `use` alone** (`go work edit -use ../proto`); no `replace` in `go.mod` was needed, and `go.mod` and `go.sum` are identical to HEAD.
- **The templ-components v1.27.2 to v1.28.0 lift cost CV zero fixes (add-only stage: build, vet and test exit 0).** This is the first measured data point for the migration risk of §5 and for owner gate 4: one app moved one minor version of the library without a change. It is one app and one version step, not a proof for the fleet.

### 11.3 What the model could not carry: proposed contract changes

Every finding comes from the CV console rewiring. The third column is a proposal for the next revision of section 4, with its evidence; none of it is in the §4.2 code block today, and each new `Config` field widens the exported set that the freeze test pins (§9).

| Finding (evidence at the clone's HEAD)                                                                                                                                                                                                                                                                                                                                                                                                                                       | Workaround used in the spike                                                                                                                | Proposed contract change                                                                                                                                                                                                                                                                                                                                                                                               |
| ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| **Two renderers for one target.** CV's write and poll answers reuse the page's region fragment (`console_pages.go:49-51`, `console_actions.go:62`, `:77`, `console_shell.templ:84-97`). The shell serves page GETs only, so after the rewiring a page GET answered the shell's bare region while every write and poll answer still rendered the hand-rolled region; a boosted navigation and a write swapped structurally different regions into the same `#console-content` | kept CV's hand-rolled region and sidebar for writes                                                                                         | the shell exports its partial answer, `Shell.Region(PageMeta, templ.Component, *http.Request) templ.Component` (the content region plus the out-of-band navigation region where the nav wiring needs it), uses it for its own page answers, and an app's non-page handlers (writes, polls) call the same function. Evidence: `console_pages.go:47-51` states that one shape serves every write answer and poll refresh |
| **A sign-in banner on every document that hides itself when unlocked** (`console_shell.templ:67`, `AuthBanner(chrome.Locked)` above the `AppShell`). `LockBanner` fires on locked documents only                                                                                                                                                                                                                                                                             | injected the banner after `<body>` through `Config.Wrap` with a buffering response writer                                                   | a document-level `Config.Banner func(*http.Request) templ.Component` rendered above the frame on every document; the lock banner becomes what CV passes. Evidence: `console_shell.templ:67`. The same revision must settle where a banner renders: §4.11 says above the frame, and the prototype rendered it inside `<main>` above the region, so §4.11's placement is today untested                                  |
| **A vendored htmx source** (`console_shell.templ:55`, `:64`)                                                                                                                                                                                                                                                                                                                                                                                                                 | declared `RuntimesNone` plus an `Asset`, so the declaration says "no htmx runtime" while the page loads one                                 | v3's `Config.HTMXSrc` already covers htmx; there is no equivalent for Datastar (bank-sync serves `/datastar.js`, per the bank-sync spike brief). Add `Config.DatastarSrc` next to `HTMXSrc`. Which source the fleet standardises on stays owner gate 4 (§10)                                                                                                                                                           |
| **The base document's own surface:** the favicon `/assets/favicon.ico` and the stylesheet path, both set by `screen_base.templ` at HEAD; the noindex meta; and body-end components (`ToastContainer`, `GlobalErrorHandling`) that must land after the main element                                                                                                                                                                                                           | noindex and stylesheet through `HeadExtra`; the body-end components through `SlotTail`, where they land inside `<main>` instead of after it | one overlay hook, `Config.PageProps func(*http.Request, layout.PageProps) layout.PageProps`, applied last on the `layout.Base` props; and `SlotTail` rendered after the main element, as §4.2's comment on the slot already says                                                                                                                                                                                       |
| **`layout.AppShell` props that the hand shell sets:** sidebar width, sticky header, container (`console_shell.templ:73-76`)                                                                                                                                                                                                                                                                                                                                                  | none: the shell's defaults happened to equal CV's (MD, sticky, container, LG)                                                               | covered by the same `Config.PageProps` hook, applied to the `layout.AppShell` props; without it a migrating app relies on the defaults matching                                                                                                                                                                                                                                                                        |
| **The region's own attributes** (`class="py-6 space-y-5" tabindex="-1"`, `console_shell.templ:85`)                                                                                                                                                                                                                                                                                                                                                                           | none on page GETs; writes kept the hand-rolled region                                                                                       | `Config.RegionAttrs func(PageMeta, *http.Request) templ.Attributes`                                                                                                                                                                                                                                                                                                                                                    |
| **The page header inside the region** (`console_shell.templ:86-89`)                                                                                                                                                                                                                                                                                                                                                                                                          | rendered from `Render` and `LockView` instead                                                                                               | none proposed: rendering it from `Render` is acceptable, and `RegionAttrs` keeps the wrapper faithful. Recorded so the next migration expects it                                                                                                                                                                                                                                                                       |
| **A custom header bar:** name link, breadcrumb, model pill, theme toggle, hub link (`console_shell.templ:149-179`)                                                                                                                                                                                                                                                                                                                                                           | content passed through `SlotHeaderStatus` and `SlotHeaderAction`                                                                            | `Config.Header func(PageMeta, *http.Request) templ.Component` (nil = the built-in header bar with its slots). Today the slots render inside the shell's page header, which prints the page title a second time, and CV's bar already prints the title as its breadcrumb (`console_shell.templ:160`)                                                                                                                    |
| **The sidebar wrapper:** id `console-sidebar`, its sticky classes and the aria-label "Agent console" (`console_shell.templ:115`, `:118`)                                                                                                                                                                                                                                                                                                                                     | accepted the shell's own wrapper                                                                                                            | record as open knobs for the module: the sidebar's aria label, the mobile nav title and footer (next two rows). A migrating app otherwise accepts the shell's defaults and adapts its markup tests                                                                                                                                                                                                                     |
| **The mobile drawer's trigger:** it sits in the sticky header (`console_shell.templ:151-159`) with the id `console-drawer` (`:51`)                                                                                                                                                                                                                                                                                                                                           | accepted the trigger in the shell's mobile nav slot, under a derived id, and adapted the test                                               | open knob, same as above                                                                                                                                                                                                                                                                                                                                                                                               |
| **The mobile drawer's title, content and footer:** SidebarNav, title "Agent console", hub-link footer (`console_shell.templ:128-144`)                                                                                                                                                                                                                                                                                                                                        | accepted the shell's plain list titled "Navigation" with no footer                                                                          | open knob, same as above. The spike's two adapted assertions show what a migration pays: the nav assertion (`aria-label="Agent console"` at least 2) became exactly one `<aside` plus one `<dialog id="console-content-mobile-nav">`, and the drawer-trigger assertion now names the shell's derived id                                                                                                                |
| **A failed render.** CV's hand shell only logged the error (`console.go:300-304`); the error contract (§4.8) answers 500 through `ErrorView`                                                                                                                                                                                                                                                                                                                                 | none: the spike took the 500                                                                                                                | no change. Deliberate: a failed render that answers 200 is the bug §4.8 removes. Recorded as a migration note, not a contract change                                                                                                                                                                                                                                                                                   |
| **The icon alias.** The prototype's `Build` rejected `icons.HandThumbUp` (CV's registry row, `console.go:89`), although the library renders it (`icons@v1.28.0/icon_names.go:141-150`, `icon_paths.go:128`)                                                                                                                                                                                                                                                                  | switched the registry row to the canonical `icons.ThumbUp`                                                                                  | no appshell change: appshell validates through `icons.NameIsValid` (§4.5), so apps use canonical names. Record the mismatch (a name the library renders but its validator rejects) as a CANDIDATE cross-repo ask in §7's terms, templ-components' `icons` module; not filed, because filing is the owner's act (§7)                                                                                                    |

### 11.4 Corrections to the spike briefs

So that the next spike starts from truth:

- CV's `go.work` is gitignored and absent from a fresh clone (`.gitignore:19` at `e4fa954`); the spike copied it and `go.work.sum` from the real repository and added one `use` line.
- CV's `go.mod` requires templ v0.3.1100 directly (`CV/go.mod:19`) and its replace is an identity (`CV/go.mod:335`); there is no v0.3.1118 pin, as the spike brief said. The templ CLI the spike ran printed v0.3.1123, a warning only.
- The generated templ files are not committed in CV; a fresh clone generates them before the first build.
- The CV clone's HEAD is `e4fa954`, not the `0ace3d322` the spike brief named; the cited lines matched at `e4fa954`.
- CV's console files were renamed in the real repository's working tree during the run (by another actor, uncommitted at the time of the report). Citations in this section hold for `e4fa954` only.

### 11.5 Open

- The browser-history (first migration app, §8 row 1) and bank-sync (§8 row 3) spikes resume on their copies; their findings extend this section. bank-sync's baseline is not green until `TestChartGapMonthsGolden` is settled in the real repository.
- The proposed contract changes of §11.3 await the manager and the owner: they are input to the next revision of section 4, and the list of open knobs (sidebar aria label, mobile nav title and footer) is not decided.
- Owner gates 1 to 5 (§10) are unchanged. No app was migrated and nothing shipped; `**Status:** PROPOSED` stands.
