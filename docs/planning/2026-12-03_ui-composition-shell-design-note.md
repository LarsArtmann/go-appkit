# UI Composition Shell — Design Note

**Date:** 2026-12-03
**Status:** PROPOSED (owner ask: "why can't we have a plugable/composable frontend for Go + templ + HTMX/datastar")
**Inputs:** four scout reports + five-app duplication survey of 2026-12-03 (dnsblockd, webphone, bank-sync, CV, browser-history)

---

## 1. Problem

Every fleet app re-implements the same shell: chrome props struct, nav registry,
sidebar markup, header (pills/actions/logout/theme toggle), theme bootstrap,
tail-mount (toasts + global error handling). templ-components ships the _view
primitives_ (`AppShell`, `SidebarNav`, `Base`, `ThemeToggle`, v1.28.0, adopted
19-21×) — yet 3 of 5 surveyed apps STILL hand-roll their `<aside>`, because
wiring registry → nav → shell → routes has no home. The missing layer is
**composition**, not components.

### Evidence (survey, 2026-12-03)

| App             | Hand-rolled shell surface                                                            | Nav source                      | Theme policy                                              |
| --------------- | ------------------------------------------------------------------------------------ | ------------------------------- | --------------------------------------------------------- |
| dnsblockd       | 1,829-line dashboard.templ (shell L23-78), hand `<aside>` L52-78                     | hardcoded Go slices             | library ThemeScript + hand CSS                            |
| webphone        | 462-line layout.templ, hand rail + badges + admin gating                             | `Tab` enum + `navGroups`        | **diverged**: CSP-safe external preload (`NoThemeScript`) |
| bank-sync       | 1,032-line dashboard.templ + **page registry** `dashboardPageSpecs` (server.go L315) | registry (cleanest of the five) | dark: classes only                                        |
| CV              | screen_base/dashboard_header/jump_nav components                                     | `brainPages` registry           | library ThemeScript + toggle                              |
| browser-history | 232-line shell.templ — **fully on AppShell/SidebarNav**                              | `appPage` registry              | **diverged**: cookie-driven (`bh-theme`)                  |

Repeated copy-paste: chrome struct (5/5), nav model (5/5), sidebar markup (3/5),
header w/ pills+actions+logout+toggle (4/5), theme bootstrap w/ 3 divergent
policies (4/5), tail-mount Toast+GlobalErrorHandling (3/5), identical Tailwind
`@custom-variant dark` line (5/5). Genuinely app-specific and must stay
pluggable: webphone's persistent SIP island, bank-sync's datastar
kiosk/print modes, dnsblockd's script-free block page, CV's A4 print base,
per-app CSP postures.

## 2. Prior art consulted (scout reports, 2026-12-03)

| Source                            | What transfers into this design                                                                                                                                                                                                                                                                                                |
| --------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `monitor365-ui-sdk` v0.4.0 (Rust) | Registry as composition SSOT; descriptor = data (nav placement + dashboard placement); gating checked BEFORE render; third-party modules ship plain metadata merged host-side; generic fallback renderers; `DataRequirement{interval, refetch-on-sse}` → `hx-trigger`/datastar. No theming in the contract — host owns tokens. |
| `plugmarket` v0.3.0 (Go)          | `RenderRegistry` (typed key → render func); audience shells AS TYPES not `if` (ADR-0003); `routes.Links` reverse router; `effect.Stack` — every registration returns its undo; props-struct + ThemeConfig injection. NOT: WASM runtime, event-sourced install lifecycle, JSON-byte fragments.                                  |
| `cordis` go/v0.1.0 (fork)         | Type-keyed contributions; dispose-bag zero-lifecycle (registrations vanish on unload); "rendered UI is a pure function of installed modules"; synchronous settle; golden tests pinning composed output. NOT: full DI tree, isolate realms, HMR — UI needs Provide+Inject+bag+ordered registry, a fraction of it.               |

## 3. Design

**Principle:** one **registry** is the composition SSOT; modules (the app itself,
appkit legs, cqrs-htmx panels) CONTRIBUTE pages/tiles/pills/nav; the shell
renders FROM the registry; gating is data checked before render. UI is a pure
function of installed contributors. Compile-time Go modules only — no runtime
plugin loading (fleet reality: in-process modules like adminui).

### 3.1 Module + package

`github.com/larsartmann/go-appkit/appshell` (satellite module, package
`appshell`). Runner-up names: `shell` (short, but reads as exec-shell in Go
contexts), `ui` (too broad). Zero dependency on core: it takes a `Router`
interface, so it composes on any mux.

```go
// Router is satisfied by *appkit.Service and *http.ServeMux (and chi, …).
type Router interface {
    HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request))
}

type Gate func(*http.Request) bool // auth/feature gating as DATA, checked before render

type NavPlacement struct {
    Section string                    // "Main", "Ops", "Admin"; sections render in declared order
    Label   string
    Icon    icons.Name                // templ-components icons name (typed)
    Order   int
    Badge   func(*http.Request) Badge // nil = none (unread counts, live state)
}

type Page struct {
    ID      string // reverse-router key: "bank-sync.transactions"
    Pattern string // "GET /transactions" (stdlib pattern syntax)
    Title   string
    Nav     NavPlacement       // zero value = page not in navigation
    Gate    Gate               // nil = public
    Render  func(*http.Request) (templ.Component, error) // nil component = decline (monitor365)
}

type Slot string
const (
    SlotHeaderActions  Slot = "header-actions"  // right side of the topbar
    SlotStatusPills    Slot = "status-pills"    // live/SSE/refresh pills
    SlotSidebarFooter  Slot = "sidebar-footer"
    SlotDashboardTiles Slot = "dashboard-tiles" // grid; Span Full|Half, order-driven
    SlotSettingsCards  Slot = "settings-cards"
    SlotTail           Slot = "tail"            // extras after content
)

type Tile struct {
    ID, Title string
    Span      Span  // Full | Half (css_class hint, host CSS owns the actual classes)
    Order     int
    Gate      Gate
    Render    func(*http.Request) (templ.Component, error)
}

type Pill struct { ID, Label string; Live bool; Order int; Gate Gate }

type Registry struct{ /* copy-on-write; snapshot per request; ordered list-valued (cordis lesson: NOT one-value-per-key) */ }

func New() *Registry
func (r *Registry) Page(p Page) (undo func(), err error)      // err: duplicate ID/pattern (Rejection)
func (r *Registry) Tile(slot Slot, t Tile) func()             // every registration returns its undo (plugmarket effect.Stack)
func (r *Registry) Pill(p Pill) func()
func (r *Registry) Nav(req *http.Request) []NavSection        // gated → ordered → active-marked projection
func (r *Registry) Tiles(req *http.Request, slot Slot) []Tile // gated + ordered
func (r *Registry) Link(pageID string) (*url.URL, error)      // reverse router (plugmarket routes.Links lesson)
```

### 3.2 Shell assembly

```go
type Config struct {
    Brand    string
    Chrome   Chrome                // the 5× repeated props tuple, finally typed once
    Theme    ThemePolicy           // see 3.3
    Mobile   MobileNav             // MobileDrawer | MobileRail | MobileStrip
    CSP      CSPPolicy             // CSPNonce (default) | CSPNoInline (webphone posture)
    Audience AudienceShell         // Public | SignedIn | Admin — shells AS TYPES (plugmarket ADR-0003)
}

type Chrome struct {
    Nonce   string
    Actor   Actor               // name/role/logout URL; nil = signed-out chrome (nav suppression)
    CSRF    CSRF                // meta tag + hx-headers wiring
    Flags   map[string]bool     // feature flags
    I18N    func(string) string // hook, not a framework
}

func Assemble(cfg Config, reg *Registry) *Shell
func (s *Shell) Mount(router Router) error        // registers every Page.Pattern (+ /appshell assets)
func (s *Shell) Handler(pageID string) http.HandlerFunc
func (s *Shell) Frame(content templ.Component, req *http.Request) templ.Component // escape hatch
```

`Handler` encodes the **partials-never-render-shell rule** (browser-history's
rule, generalized): an htmx request (`HX-Request: true`, not
history-restore) or a datastar request renders the page component ONLY; a
document request renders `Base → AppShell(SidebarNav(from reg) → Header →
Content) → tail-mount`. This single rule deletes the boost/OOB hand-rolls in
CV and browser-history and protects webphone's persistent island by
construction (nav = partial swap only).

### 3.3 Policies (mechanism common, policy pluggable — survey lesson)

- **ThemePolicy** — `ThemeScriptPolicy` (library default, FOUC script + ThemeToggle),
  `CookiePolicy` (browser-history's `bh-theme` pattern), `PreloadPolicy`
  (webphone's CSP-safe external preload). Interface roughly
  `{ Head(req) []templ.Component; Toggle(req) templ.Component; RootClass(req) string }`.
- **CSPPolicy** — `CSPNoInline` makes the shell REFUSE at Assemble time any
  built-in that would inline a script (webphone's zero-inline posture becomes a
  type-level contract instead of a divergence).
- **MobileNav** — drawer (browser-history/CV) | icon rail (webphone) | bottom
  strip (bank-sync). All render from the same registry projection.

### 3.4 Contributor contract (the "pluggable" core)

```go
type Contributor interface {
    Name() string
    Mount(b *Registry) error
}
```

First contributors: appkit's own surfaces — health dashboard (nav section +
live pill), `GET /endpoints` listing page, metrics, version (dnsblockd's
hand-rolled header pills become registry pills). cqrs-htmx's three panels
(adminui, dashboardui, loginpage) follow via its `setup` module — it already
pins appkit core, so the adapters ride the next setup tag. Mounting a panel
then makes it APPEAR in the sidebar automatically: the drift-tax lesson
applied to UI.

### 3.5 appkit integration

- `preset` gains an optional leg: `Assemble` + `Mount(svc)` + the built-in
  contributors in one call; `APPKIT_UI` follows the trool leg grammar only
  after the module exists (constraint: satellites compose SHIPPED batteries).
- Pages registered through `Service.Handle` flow into the existing
  `GET /endpoints` route registry — nav and endpoints share one source of truth.
- Data hints: `Page`/`Tile` get `Poll time.Duration` + `RefetchOnSSE bool`
  rendered through templ-components `wire` (htmx `hx-trigger` / datastar
  signals) — the monitor365 `DataRequirement` transfer.

## 4. Where it lives — decision + dismissed alternatives

**Decision:** go-appkit satellite module `/appshell`.

1. The composition-mission ruling (2026-11-03) — "the entire reason this repo
   exists is to make it easy for my apps to smartly use all my libs together".
   The shell is the biggest remaining integration burden (survey §1).
2. Precedent: errorpages already depends on templ-components inside appkit.
3. The module bay pattern (go.mod, LICENSE, .golangci.yml, doc.go, README,
   CHANGELOG) makes a new satellite a well-trodden path; preset/integration
   wiring comes free.

**Dismissed:** (a) new package inside templ-components — that repo is the view
primitives library (zero HTTP/route concept by design, released v1.28.0 with
count guards); composition needs request context, routing, and gating, which
is appkit's domain. (b) standalone contract repo (monitor365-ui-sdk shape) —
the contract/host split pays off with third-party ecosystem or multiple hosts;
here every contributor is in-process Go in one fleet. Re-entry trigger: a
non-appkit host (e.g. a Rust/TS host) needs the same contract → extract then.

## 5. Out of scope (deliberate)

Runtime plugin loading (WASM), design tokens/visual theming (templ-components
owns via `@theme`), routing framework (stdlib patterns + existing registries),
i18n framework (hook only), client-side SPA/hydration. Golden composition
tests (cordis lesson) are IN scope from day one: pin the rendered shell HTML
per policy combination.

## 6. Migration order (delete the duplication)

1. **browser-history** — already fully on AppShell; swap its shell.templ for
   the registry + CookiePolicy (validates the divergent theme path first).
2. **CV** — registry + audience shells; validates Tail mount + auth banner slot.
3. **bank-sync** — validates datastar transport + kiosk/print via `Frame`.
4. **dnsblockd** — deletes the hand `<aside>` + hardcoded slices.
5. **webphone** — hardest (CSPNoInline + i18n + rail); lands last, proves the
   policy interfaces.

Estimated deletion: ~1.5-2.5k lines of near-identical shell code across five
apps; every future app starts with a mounted shell instead of a copy-pasted
layout. **→ TODO P2 — appshell UI composition module**

## 7. Open questions (owner)

1. Module name `appshell` — confirm or rename (`shell`, `ui`).
2. First migration app (proposal: browser-history).
3. Do dnsblockd's script-free public pages need a `Minimal`-audience shell in
   v1, or is `Frame` enough? (Proposal: Frame.)
