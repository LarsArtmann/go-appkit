# UI Composition Shell (`appshell`) — Design Note

**Date:** 2026-12-03
**Status:** PROPOSED — owner ask: "why can't we have a pluggable/composable frontend for Go + templ + HTMX/datastar"
**Presentation:** `docs/planning/2026-12-03_appshell-design-brief.html` (this note is the canonical record)
**Diagrams:** `docs/architecture-understanding/2026-12-03_17-33_appshell-ui-composition{,-improved}.{d2,svg}`

**Revision history**

- v1 (2026-12-03, first draft): API sketched from scout summaries. Superseded the same day.
- v2 (2026-12-03): every cited existing symbol re-read at source; the three in-fleet page registries read directly; data model redesigned from first principles (lifecycle types, tri-state gates, seven independent policy axes); transport facts and request headers verified against the pinned counterparty artifacts; panel readiness verified per module. Corrections listed in §2.

---

## 1. Problem

Every fleet app re-implements the same shell. templ-components (v1.28.0, adopted 19-21×) ships the view primitives — `layout.AppShell`, `navigation.SidebarNav`, `layout.Base`, `utils/wire` — yet each app re-assembles them by hand and re-invents the same registry. Two apps converged on the **identical** four-field descriptor independently:

- CV `brainPage{Path, Title, Description, Icon}` — `CV/internal/features/agent/handlers/console.go:56-61`
- browser-history `appPage{Path, Title, Description, Icon}` — `browser-history/api/shell.go:70-75`
- bank-sync `dashboardPageSpec{Page, NavLabel, Icon, Title, Subtitle, inNav, navParams, ownsPanels, patchSections}` — `bank-sync/internal/server/server.go:315-343`

The missing layer is **composition**, not components: one place that declares the pages, projects them into every navigation surface, and owns the policies the apps diverge on.

### 1.1 Evidence (five apps, 2026-12-03)

| App             | Registry                              | Shell                             | Nav wiring                                  | Partial detection                                                 | Theme                            | Runtime (version)                  | CSP posture                    |
| --------------- | ------------------------------------- | --------------------------------- | ------------------------------------------- | ----------------------------------------------------------------- | -------------------------------- | ---------------------------------- | ------------------------------ |
| dnsblockd       | hardcoded slices (`sidebar.go:15-42`) | hand `<aside>`, 1,829-line page   | plain links (MPA)                           | separate fragment routes                                          | library `ThemeScript`            | htmx 2.0.10 inline (`HTMXSelfHost`) | nonce; script-free block pages |
| webphone        | `Tab` enum + `navGroups`              | 462-line `layout.templ`, hand rail | explicit `hx-get=/partials…`, `hx-push-url` | URL prefix `/partials`                                            | external preload (`NoThemeScript`) | htmx 2.0.11 (cqrs-htmx)            | zero-inline-script             |
| bank-sync       | `dashboardPageSpec`                   | hand aside + mobile strip         | plain links + `data-nav-params` allowlist   | `Sec-Fetch-Mode: navigate` inverse (`deep_link.go:16-18`)         | dark classes only                | htmx 2.0.11 **and** Datastar 1.0.3 | nonce + `'unsafe-eval'` (Datastar) |
| CV              | `brainPage`                           | `screen_base` + `console_shell`   | `hx-boost` + `hx-target` + sidebar OOB swap | boosted-by-construction; `htmx.RenderPartial`                     | library `ThemeScript` + toggle   | htmx 2.0.3 vendored                | nonce; script-free fragments   |
| browser-history | `appPage`                             | `shell.templ` on `AppShell`       | plain links                                 | `wire.IsHTMX(r) \|\| ?partial=1` (`render.go:14-16`)              | cookie `bh-theme`                | htmx 2.0.4                         | nonce; script-free partials    |

Divergence counts: four htmx versions (2.0.3 / 2.0.4 / 2.0.10 / 2.0.11); three nav-wiring styles; four partial-detection mechanisms; three theme policies; four CSRF wirings (body `hx-headers` JSON in webphone + browser-history, none in CV, token auth in bank-sync, hidden inputs + `X-Csrf-Token` in dnsblockd).

Provenance: the registry types, `SidebarNav*`, `PageProps` fields, `wire` header constants and `IsHTMX`/`IsDatastar`, `layout.HTMXSelfHost`, browser-history's detector, and the `Datastar-Request` header were re-read directly for this note; the remaining per-app rows come from scout reports that carry file:line evidence. Scout-flagged UNVERIFIED: bank-sync's per-page SSE connect expression body, webphone's htmx-config delivery path, CV's repo-wide CSRF absence.

## 2. What the first draft got wrong

| #  | v1 said                                               | Ground truth                                                                        | Consequence in v2                                                                                      |
| -- | ----------------------------------------------------- | ----------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------ |
| 1  | API sketched from a summary                           | Two apps already share the identical `Page` shape                                   | The descriptor is taken from the three real registries, not invented                                   |
| 2  | `Gate func(*http.Request) bool`                       | CV renders a **locked** page (`chrome.Locked`), browser-history hides flag-gated pages | Gates are a tri-state `Access` (Hide / Lock / Allow), declared by name                                 |
| 3  | "sections render in declared order"                   | Registration order is init order — the cordis anti-pattern the scouts warned about  | Sections carry an explicit `Order`; freeze sorts                                                       |
| 4  | one `datastar-request` header claim, unverified       | Pinned `datastar.js`: `"Datastar-Request":!0`                                       | Verified; `wire.HeaderDatastarRequest` already exists                                                 |
| 5  | transport mentioned once                              | four nav wirings, a hybrid htmx+Datastar app, four htmx versions                    | Seven independent policy axes; runtimes loaded ≠ nav wiring                                            |
| 6  | "`*appkit.Service` satisfies `Router` via `HandleFunc`" | `Service.HandleFunc` is UNRELEASED core API; published v0.13.1 exposes `svc.Mux`     | Router is satisfied by `*http.ServeMux` and `svc.Mux`                                                  |
| 7  | every registration returns an undo                    | registrations are boot-time; undo is YAGNI                                          | Builder → `Build()` → frozen Shell; no undo, no locks                                                 |
| 8  | "the three cqrs-htmx panels become contributors"      | dashboardui has the seam, loginpage half, adminui none                              | Readiness table in §4.6; adminui is a cross-repo ask                                                  |
| 9  | one global shell per app                              | CV has a public page, a console shell and chip-row dashboards; dnsblockd has script-free public pages | Shells are values, scoped by prefix; an app can build several                                          |
| 10 | sidebar is the projection                             | browser-history also feeds a command palette and the document title from the registry | Sidebar, mobile nav, palette and `<title>` are all shell projections                                   |
| 11 | dashboard tiles and settings cards in v1              | no surveyed app receives tiles from another module                                  | Page-scoped regions deferred with an explicit trigger (§6)                                            |

Also missed in v1 and now load-bearing: **partials must be script-free** under a per-request nonce (browser-history `behaviors_templ.go:15-29`, CV fragments) — a CSP consequence that shapes the handler and the test plan.

## 3. Prior art consulted

| Source                   | What transfers                                                                                                                     | What does not                                                                                             |
| ------------------------ | ---------------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------- |
| `monitor365-ui-sdk` v0.4.0 | Registry as the composition source of truth; placement as data; gating checked before render; modules ship plain metadata merged host-side; requirements declared, host schedules | Generic view-type parameters (templ components are the view); WASM mount scopes; theming (none, by design) |
| `plugmarket` v0.3.0      | Audience shells as types, not `if` (ADR-0003); reverse routes; props-struct injection                                             | WASM runtime, event-sourced install lifecycle, `effect.Stack` undo (boot-time composition has nothing to unwind) |
| `cordis` go/v0.1.0       | "Rendered UI is a pure function of installed modules"; list-valued ordered registries (never one value per key); deterministic settle; golden tests | The DI tree, isolate realms, HMR — composition needs a fraction                                           |

## 4. Design

### 4.1 First-principles reflection (mandatory before any type)

1. **What is this in the domain?** An app's UI is a _shell_ (the persistent frame: head, sidebar, header, tail), a set of _destinations_ (pages), the _policies_ the app commits to (theme, CSP, transport, navigation), and the _contributors_ that declare destinations. The registry is the app's information architecture stated once as data.
2. **Lifecycle stages.** Declare (boot, mutable) → validate and freeze → mount (register routes and assets) → serve (per-request projection). The stages are different TYPES: a `Builder` that is mutable and a `Shell` that is frozen and concurrent-safe. Nothing can mutate after mount because the frozen type has no mutators.
3. **Invariants.** Page IDs unique; route patterns unique (the stdlib mux panics on a duplicate — appshell must reject it at freeze, never let the mux panic); a nav entry references an existing page (by branded `PageID`); every referenced gate and section is declared; icons are valid; every page has a render function; partial responses carry no `<script>`; a document request always renders shell + content, a partial request content only — pages cannot bypass the handler.
4. **Independent axes of variation.** Runtimes loaded, nav wiring, partial detection, theme, CSP posture, mobile navigation, CSRF wiring, identity gates. They vary independently (bank-sync is a htmx+Datastar hybrid with plain links; webphone is zero-inline with explicit swaps) — so each is a small separate type, never a field bag of booleans.
5. **Painful to change later.** The `Page` descriptor and the `Contributor` interface are the cross-repo contract — kept small and data-only. The content region ID and the frame signature are mirrored on dashboardui's existing `LayoutFunc` so adapters stay trivial.
6. **Assumptions that might be wrong.** That every page lives in a sidebar shell (false: public pages); that gating means hiding (false: locked pages); that one transport per app (false: bank-sync); that a partial is detected by a header (false in three of five apps).

### 4.2 Data model (PROPOSED — new package `appshell`)

```go
// skip-validate
package appshell // github.com/larsartmann/go-appkit/appshell (PROPOSED)

type PageID string   // branded: reverse-route key
type GateName string // branded: a gate the app declared at boot
type SectionID string

// Access is the tri-state verdict of a gate.
type Access int8

const (
	AccessHide  Access = iota // omitted from navigation; the handler answers 404
	AccessLock                // page renders with its lock state; navigation shows it
	AccessAllow
)

type Gate func(*http.Request) Access

// NavEntry is one row of the navigation surfaces. A page without one is a detail page.
type NavEntry struct {
	Label      string // defaults to Page.Title
	Section    SectionID // "" = ungrouped; SectionFooter renders in the sidebar footer
	Order      int
	AlsoActive []string // extra path prefixes that keep this row lit
	Badge      func(*http.Request) templ.Component
}

// Page is one destination. Shape taken from the three in-fleet registries.
type Page struct {
	ID          PageID
	Pattern     string // stdlib pattern, "GET /history"
	Title       string // header and document-title stem
	Description string
	Icon        icons.Name
	Nav         *NavEntry // nil = not listed
	Requires    GateName  // "" = public
	CarryParams []string  // query params nav hrefs carry across page switches
	Render      func(*http.Request) (templ.Component, error)
}

type Section struct {
	ID    SectionID
	Label string
	Order int
}

// Slot names the four shell-scoped contribution points of v1.
type Slot string

const (
	SlotHeaderStatus Slot = "header-status" // pills before the theme toggle
	SlotHeaderAction Slot = "header-action" // after the theme toggle
	SlotFooter       Slot = "sidebar-footer"
	SlotTail         Slot = "tail" // after content, once per document
)

// Asset is something a contributor needs the document to link. The shell dedups.
type Asset struct {
	URL    string
	Kind   AssetKind // AssetScript | AssetStylesheet
	Defer  bool
	Nonced bool
}

type Contributor interface {
	Name() string
	Mount(b *Builder) error
}

type Router interface {
	HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request))
}

// Builder is the mutable boot stage. *http.ServeMux and svc.Mux satisfy Router.
type Builder struct{ /* unexported */ }

func New(cfg Config) *Builder
func (b *Builder) Section(s Section)
func (b *Builder) Gate(name GateName, gate Gate)
func (b *Builder) Page(p Page) error
func (b *Builder) Slot(id Slot, c SlotContribution) error
func (b *Builder) Contribute(c Contributor) error // errors carry the contributor name
func (b *Builder) Build() (*Shell, error)         // validates everything, then freezes

// Shell is the frozen stage: no mutators, safe for concurrent requests.
type Shell struct{ /* unexported */ }

func (s *Shell) Mount(r Router) error
func (s *Shell) Frame(page Page, content templ.Component, r *http.Request) templ.Component
func (s *Shell) Nav(r *http.Request) []navigation.SidebarNavItem
func (s *Shell) PageMeta(id PageID) (PageMeta, error)
```

### 4.3 Policies (seven independent axes in `Config`)

| Axis               | Type               | Built-ins                                                                                                  | Evidence                                  |
| ------------------ | ------------------ | ---------------------------------------------------------------------------------------------------------- | ----------------------------------------- |
| Runtimes loaded    | `Runtimes`         | htmx, datastar, both, none                                                                                 | bank-sync hybrid; dnsblockd script-free pages |
| Nav wiring         | `NavWiring`        | `Plain` (MPA), `Boost` (`hx-boost` on the sidebar wrapper), `PartialSwap` (explicit `hx-get` + `hx-push-url`) | dnsblockd / browser-history / bank-sync; CV; webphone |
| Partial detection  | `PartialDetector`  | `ByRuntimeHeader` (`wire.IsHTMX \|\| wire.IsDatastar`), `ByQueryParam`, `NotSecFetchNavigate`, `ByURLPrefix` | browser-history; bank-sync; webphone      |
| Theme              | `ThemePolicy`      | `Script`, `Cookie`, `Preload`                                                                               | library default; browser-history; webphone |
| CSP posture        | `CSPPosture`       | `Nonce`, `NoInline`                                                                                        | four apps; webphone                       |
| Mobile navigation  | `MobileNav`        | `Drawer`, `Rail`, `Strip`                                                                                  | browser-history / CV; webphone; bank-sync |
| Identity           | gate set           | declared by the app: `signed-in`, `admin`, feature flags                                                   | browser-history `ShowAdmin` / `AIEnabled`; CV lock |

Plus request hooks for what no policy can derive: `Nonce(r)`, `CSRFHeaders(r)` (JSON for body `hx-headers`; empty omits — the webphone/browser-history pattern through `PageProps.BodyDataAttrs`), `HeadExtra(r)` (webphone's `htmx-config` meta, browser-history's `allowEval=false`) and `BodyClass(r)` (bank-sync kiosk).

Reuse, not re-creation: the shell renders through `layout.Base` (`HTMXSrc`, `NoThemeScript`, `BodyDataAttrs`, `BodyClass`, `HeadContent`), `layout.AppShell`, `navigation.SidebarNav`, `display.CommandPalette`, `feedback.ToastContainer`, `htmx.GlobalErrorHandling`, `datastar.SDKScript`, and `utils/wire` for attributes.

### 4.4 Request flow

1. `Mount` registers each page's `Pattern` on the `Router` (plus the runtime asset routes).
2. The handler evaluates the page's gate: `Hide` → 404; `Lock` → `Render` runs inside the lock frame; `Allow` → `Render`.
3. The partial detector decides: partial → content only (never the shell, never scripts); document → `Frame(page, content, r)` = head + sidebar + mobile nav + header + content + tail.
4. Navigation is a projection of the frozen page table: gate-filtered, ordered by `Section.Order` then `NavEntry.Order`, active by exact path or `AlsoActive`, hrefs carrying `CarryParams`. The same projection feeds the sidebar, the mobile nav, the command palette and the document title.

### 4.5 Validation layer

| Invalid state                   | When caught   | How                                                                                             |
| ------------------------------- | ------------- | ----------------------------------------------------------------------------------------------- |
| Duplicate page ID or pattern    | `Build`       | one Rejection listing every problem                                                             |
| Unknown gate, section, or icon  | `Build`       | set lookup, `icons.NameIsValid`                                                                 |
| Nil render function             | `Build`       | Rejection                                                                                       |
| Mutation after mount            | compile time  | `Shell` has no mutators                                                                         |
| Nav row without a page          | compile time  | rows are reached through `PageID`                                                               |
| Script inside a partial         | test time     | `appshell.TestPartialsScriptFree(t, shell)` renders every page as a partial and fails on `<script` |

### 4.6 Contributor readiness (verified per module, 2026-12-03)

| Module        | Seam today                                                                                                                                            | Verdict                                                                       |
| ------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------- |
| `dashboardui` | `Config.Layout LayoutFunc` — `func(meta PageMeta, content templ.Component) templ.Component` (`dashboardui/layoutfunc.go:40`), `PageMeta.Nav`, `CSSURLs`, `ScriptURLs` | works in a foreign shell today; `appshell.Frame` mirrors the signature         |
| `loginpage`   | exported `NewPageData` + `Page` ("Option B", `loginpage/handler.go:31-33`)                                                                            | works at component level; no nav, mounting stays with the host                 |
| `adminui`     | unexported `Layout` templ hard-called by every page; only `Config.ExtraNav` appends                                                                   | **blocked** — needs a Frame hook, an exported nav model and asset URLs         |

All three pin templ-components v1.28.0; `setup` pins go-appkit v0.13.1 (published).

### 4.7 What "pluggable" means here

Compile-time Go contributors only: the app's feature packages, appkit's own legs (health dashboard, endpoints listing, metrics pill) and the cqrs-htmx panels that have a seam. Mounting a contributor makes its pages appear in every navigation surface; the rendered UI is a pure function of the contributors that mounted. No runtime plugin loading.

## 5. Where it lives — module gate

Decision: satellite module `github.com/larsartmann/go-appkit/appshell`.

| Gate      | Verdict    | Evidence                                                                             |
| --------- | ---------- | ------------------------------------------------------------------------------------ |
| Purpose   | pass       | "compose declared pages into one navigable shell"                                    |
| Payoff    | pass (pipe) | five apps named by the owner; the TODO row                                           |
| Direction | pass       | appshell → templ-components + go-error-family + stdlib; imports no app, no core      |
| Surface   | pass       | one package; exported set pinned by a freeze test                                    |
| Solo build | pass       | sole runtime dep is a published tag (v1.28.0)                                        |

Dismissed: a templ-components submodule (the view-primitives library would grow request, routing and gating concerns — not domain-shaped); a standalone repo (passes the gates, but there is no second host and the satellite carries the composition-mission ruling of 2026-11-03). Recorded risk: apps outside appkit may not look for a UI shell under the appkit name — mitigated by the zero-core dependency and registration in `meta`.

## 6. Out of scope (with the trigger that reopens it)

| Deferred                                                         | Trigger                                                                              |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------------------ |
| Page-scoped regions (tiles on a dashboard, settings cards)       | the first module that must contribute a tile to another module's page                |
| Runtime plugin loading                                           | never for this fleet (in-process modules only)                                       |
| Theming tokens, routing framework, i18n framework                | owned by templ-components, stdlib patterns, the `Label` hook respectively             |
| Per-item transport attributes on `SidebarNavItem`                | the first app needing `PartialSwap` on the library sidebar (webphone)                |

## 7. Cross-repo asks this design depends on

1. **cqrs-htmx `adminui`**: a `Config.Frame` hook (dashboardui's `LayoutFunc` shape), an exported nav model, and the panel's asset URLs.
2. **templ-components**: the embedded htmx is 2.0.10 (`layout/embed.go`) while the CDN default and cqrs-htmx ship 2.0.11 — align the embed. Optional: per-item attributes on `SidebarNavItem`.

## 8. Migration order

| #   | App             | What it validates                                                                                       |
| --- | --------------- | ------------------------------------------------------------------------------------------------------- |
| 1   | browser-history | already on `AppShell`; cookie theme, `ByRuntimeHeader ∨ query` detection, body `hx-headers`             |
| 2   | CV              | `Boost` wiring, sidebar OOB, the `AccessLock` gate state, htmx 2.0.3 → shell-pinned                    |
| 3   | bank-sync       | both runtimes, `Plain` wiring, `CarryParams`, `NotSecFetchNavigate`, kiosk body class                   |
| 4   | dnsblockd       | `HTMXSelfHost`, script-free public pages as a second shell, hidden-input CSRF (empty hook)             |
| 5   | webphone        | `NoInline`, `Preload` theme, `PartialSwap`, `HeadExtra` config meta                                    |

## 9. Test plan

Golden composition tests per policy combination (cordis lesson); `TestPartialsScriptFree`; freeze-validation tables (duplicate ID, duplicate pattern, unknown gate, bad icon, nil render); active-matching tables (exact, `AlsoActive`, sibling views); handler tests per detector (document vs partial); contributor error attribution; an integration E2E through published tags with dashboardui mounted behind `Frame`.

## 10. Open questions (owner gates)

1. Module name: `appshell` (proposal) — alternatives `shell`, `ui`.
2. First migration app: browser-history (proposal).
3. Should dnsblockd's script-free public pages get a `Minimal`-audience shell in v1, or is a shell with `Runtimes: none` enough? (Proposal: the latter.)
