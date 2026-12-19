# SUPERB: the UI/UX onramp (a knowable path, a complete stylesheet path, defaults)

> **Filed:** 2026-12-09 00:33 CET, go-appkit session.
> **Plan of record:** this file. Nothing in it was executed; the execution log is section 10.
> **Owner ask (verbatim, two messages):** a review of
> `/home/lars/projects/nextd/docs/planning/2026-12-08_22-16_nextd-webui-appshell-cqrshtmx-plan.html`, then
> "What could WE do to make it EVEN easier to integrate superb UI/UX into my projects?".
> **Repos:** go-appkit (`appshell`, `preset`, docs, one new skill), templ-components (`tc`),
> go-service-template, the `stack-selection` skill checkout. Two asks leave this repository (BuildFlow,
> nextd). Each task carries a Repo column.
> **Status:** PLANNED. Owner gates are section 9.1; the preset leg (T17 to T21) waits on question Q1.
> **Method:** four read-only audits ran before any tier was drawn: appshell and the service template;
> templ-components, cqrs-htmx, go-daemon, go-datastar, nextd, `realtime` and `security`; a census of every
> Go project under `~/projects` that renders HTML; the backlog, the preset grammar and the plan
> conventions. Every fact in section 1 names where it was read. Evidence index:
> `~/.cache/go-appkit/ui-onramp-2026-12-09/evidence.md`.

## 0. The ask, the verdict, what changes

### The verdict

A project of this fleet gets a superb server-rendered UI today only by rediscovering it. Three problems,
each with evidence in section 1:

1. **The path is not knowable.** The knowledge lives in five repositories. The appshell README covers
   shell wiring and is silent on stylesheets. `stack-selection` never names appshell. No skill exists.
   The first consumer with a detailed 31-task plan still put its stylesheet entry on a layout the
   library's own ADR does not bless (F2, F11, F14, F15).
2. **The path has holes even when known.** The blessed stylesheet fallback delivers templ-components'
   classes and not appshell's, and the gate passes anyway (F8). `tc css check` fails in 47 of 47 consumer
   repositories (F7). The service template has no UI path at all (F13). A templ bump in the library
   forces a generator move on every consumer (F17).
3. **Nothing makes quality the default.** Five apps carry five CSRF wirings (F25). The templ generator
   discipline has three independent solutions (F16). No project runs the accessibility and dark-mode
   lint the component library ships (F10).

### What changes

- **One recipe, where agents look.** An `appshell` skill that routes to the single sources, three README
  chapters in appshell (stylesheets; runtime and assets; nonce, CSP and CSRF), and a row in
  `stack-selection`. Every snippet compiles from the published tag.
- **A complete stylesheet path.** appshell ships its class inventory; `tc css sync` and `tc css check`
  learn it; a real Tailwind compile proves an appshell-only class reaches the output.
- **Defaults.** The service template ships a styled, guarded shell with the gate legs; the fleet-wide
  gate becomes one BuildFlow ask; preset services get a UI in one call (the backlog's leg 2).

### Success criteria

| #   | Criterion                   | Measured by                                                                                                                                                | Baseline                                                                        |
| --- | --------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| SC1 | One recipe, zero audits     | the `appshell` skill triggers on "add a web UI"; every link in it resolves (a link test); its snippet compiles from the published tag                      | four source audits to write the nextd plan                                      |
| SC2 | No silent styling failure   | `tc css check` passes for a consumer that requires appshell and fails when appshell's scan line is removed; a real compile contains an appshell-only class | 47 of 47 repositories fail the check; appshell's classes are in neither layout  |
| SC3 | Guarded by default          | the template's mutating route refuses a POST without a token (a test)                                                                                      | five distinct CSRF wirings across five apps; the template has none              |
| SC4 | Time to a first styled page | a timed dogfood probe on a fresh clone of the template; target 60 minutes or less                                                                          | about 6.5 hours of infrastructure before the first styled page (nextd, phase 0) |
| SC5 | Discoverable                | `stack-selection` names appshell; the README quick start says how the page gets styled                                                                     | zero appshell mentions in `stack-selection`; the README is silent on CSS        |
| SC6 | No API break                | the `go doc -all` diff from appshell v0.1.0 to v0.1.1 is empty; the exported freeze test is untouched                                                      | not applicable                                                                  |

## 1. Evidence baseline

All facts read on 2026-12-08 and 2026-12-09 before any edit. Paths without a repository prefix are in
this repository.

| #   | Fact                                                                                                                                                                                                                                                                             | Where                                                                                                                                | Consequence                                                                          |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------ |
| F1  | appshell v0.1.0 is published (2026-12-07). `Mount` registers page patterns only; the shell embeds no runtime and owns no asset route.                                                                                                                                            | `appshell/mount.go:56-68`; `appshell/CHANGELOG.md:96-97`; design note §11.6 row d                                                    | Runtime and asset routes are every consumer's work; a recipe must say which.         |
| F2  | The appshell README covers shell wiring only: no stylesheet, Tailwind or `tc` mention beyond the dependency table. The quick start renders `templ.Raw("<p>Hello.</p>")` over `http.ListenAndServe`.                                                                              | `appshell/README.md:15-47`, whole file read                                                                                          | Following the README yields an unstyled page.                                        |
| F3  | htmx is embedded in templ-components and inlined by default (an empty `HTMXSrc`). Datastar is always an app-served URL (`DatastarSrc`); the build refusals say "serve ... from the app".                                                                                         | `appshell/config.go:33-34`; `appshell/README.md:185-197`                                                                             | One handler recipe closes it.                                                        |
| F4  | The shell does not own CSRF validation. `Config.CSRFHeaders` only carries the token; mutating routes never pass `Mount`; `Config.Wrap` wraps page routes only.                                                                                                                   | design note `:453` and `:548`; `appshell/config.go:24,37`                                                                            | CSRF is a host recipe plus a test, never a shell feature.                            |
| F5  | httputil ships the htmx token hook `CSRFTokenHXHeaders(r) string` and the test helper `CSRFTestToken`; cookie `csrf_token`, header `X-Csrf-Token`, form field as fallback.                                                                                                       | `httputil@v1.9.1/csrf.go:977`, `:1018`, `:25-30` (module cache)                                                                      | `appshell.Config.CSRFHeaders = httputil.CSRFTokenHXHeaders` is one line.             |
| F6  | templ-components decides stylesheet delivery in two ADRs: a class inventory (ADR-0045, which rejects compiled whole-library CSS) and the vendored layout as default, `tc css sync` as fallback, `tc css check` as gate (ADR-0050).                                               | `templ-components/docs/adr/0045-css-class-delivery.md`; `.../0050-css-delivery-sync-and-verification.md`                             | No new CSS mechanism. appshell must fit these two.                                   |
| F7  | ADR-0050's evidence: `tc css check` failing in 47 of 47 consumer repositories (2026-11-25); nine mechanisms for one job; ten of nineteen shipped stylesheets lack some or all library CSS.                                                                                       | ADR-0050, "Evidence"                                                                                                                 | The stylesheet hand-off is the widest silent failure in the fleet.                   |
| F8  | The synced layout delivers templ-components' files only; its class inventory covers the library's seven modules. Nothing delivers appshell's five templates.                                                                                                                     | ADR-0050 Decision §3; header of `cmd/tc/_sources/starter/templ-components-classes.txt` in templ-components                           | A consumer on the blessed fallback gets a partly unstyled shell and a passing check. |
| F9  | The tracked compiled `templates/styles.css` (about 128 KB) is not a consumer path; the library's own TODO leans towards deleting it.                                                                                                                                             | `templ-components/TODO_LIST.md:39` (item 211)                                                                                        | Prebuilt CSS must not be a plan dependency.                                          |
| F10 | templ-components ships what a superb UI needs (toast, sortable table, pagination, badge, stat card, alert, skeleton, empty state, theme toggle, command palette, page layouts, dashboard and settings recipes) but no generic confirm dialog.                                    | `templ-components/display/`, `feedback/`, `navigation/`, `recipes/` (audit of 2026-12-09)                                            | Quality is an adoption problem, not a component gap, except confirmations.           |
| F11 | nextd is the only appshell consumer and runs on go-daemon v0.5.0. Its stylesheet entry is rendered from a template holding module-cache paths behind a 71-line script, a layout ADR-0050 does not bless.                                                                         | `nextd/go.mod`; `nextd/scripts/ui-css.sh`; the census                                                                                | A detailed plan still diverged: the gap is knowledge.                                |
| F12 | nextd's plan estimates about 15 hours for its first UI phase, about 6.5 hours of it infrastructure, after four source audits.                                                                                                                                                    | the nextd plan, tasks T01 to T12 and its footer                                                                                      | The baseline of the time-to-first-UI metric.                                         |
| F13 | go-service-template has no UI path: a bare `views/hello.templ`, no CSS, no appshell, templ-components v1.27.2 indirect, a templ `tool` directive, a BuildFlow gate. Its own audit: every adopter rediscovers the pipeline.                                                       | the template tree; its `docs/review/libs/templ-components.md:64`                                                                     | New services start from zero.                                                        |
| F14 | `stack-selection` names templ-components, cqrs-htmx, go-datastar and go-health-dashboard, and never appshell.                                                                                                                                                                    | `stack-selection/references/capability-map.md:68-73`                                                                                 | A new project's stack decision cannot find the shell.                                |
| F15 | No skill exists in this repository. Project skills live at `<repo>/.agents/skills/<name>` with a link in `~/.config/crush/skills/`. The go-health skill is the router exemplar (94 lines, a link test in its repo).                                                              | `ls -la ~/.config/crush/skills`; `find` for `SKILL.md`                                                                               | The skill has a home and a pattern.                                                  |
| F16 | Census of this session: about 75 project directories render HTML, about 68 have no web surface, about 26 are API-only. Seven boilerplate classes repeat. The templ generator discipline has three independent solutions.                                                         | the census table (evidence index)                                                                                                    | The next UI pays the same seven tolls.                                               |
| F17 | The templ pins disagree inside the family: appshell v0.3.1100; templ-components' working tree v0.3.1118; `tc doctor` names v0.3.1118 as the generator the library uses.                                                                                                          | `appshell/go.mod:6`; `templ-components/go.mod:6`; `templ-components/docs/cli.md:91-92`                                               | A library bump forces a generator move on every consumer.                            |
| F18 | The backlog already owns the composition work: appshell leg (2), the preset leg with appkit's contributors; leg (3), the migration train (browser-history first, not started, the owner's call); the P1 preset route-registry adoption (not landed); the auth-bridge owner gate. | `TODO_LIST.md:49`, `:57`, `:68`, `:169`; `ROADMAP.md:194`; `FEATURES.md:408`, `:438`, `:441`                                         | This plan sequences those legs and invents no parallel track.                        |
| F19 | The preset grammar is frozen: more legs join only through a minor-version design note.                                                                                                                                                                                           | `docs/planning/2026-11-06_appkit-preset-design-note.md:59-60`                                                                        | The UI leg is a note first (T17).                                                    |
| F20 | Core is single-listener: a second listener per `Service` is not a supported shape. go-daemon serves TCP, sends READY per server with `DeferReady` and `MarkReady` for gating, and documents no two-server case.                                                                  | listener seam note `:38-41`; `go-daemon/socket.go:223-269`; `go-daemon/notify.go:12-33`                                              | The host recipe differs by host; the daemon case needs a stated ordering.            |
| F21 | appshell's exported set is frozen to design note §4.2. A new symbol fails the freeze until the note is revised; a contract change is a minor tag. Five spike-proven rows remain PROPOSED.                                                                                        | `appshell/exported_test.go:109-114`; design note `:796-803`                                                                          | Tiers 1 and 2 add no symbol. The PROPOSED rows wait for a migration.                 |
| F22 | `scripts/verify-consumer.sh` compiles a snippet against a published tag but injects only the target module and the standard library.                                                                                                                                             | `scripts/verify-consumer.sh:15-18`                                                                                                   | An appshell snippet (it returns `templ.Component`) needs one relaxable rule.         |
| F23 | The live-transport pieces exist: `realtime.Mount`, `Hub.BroadcastPatch` over the structural `PatchLike`, `go-datastar/broadcast.NewBroadcasterFromHub`, `go-datastar.ScriptHandler()`, cqrs-htmx `datastar.NewEventBridge`.                                                      | `realtime/handler.go:181`; `realtime/hub.go:115-122`; `go-datastar/broadcast/broadcaster.go:105`; `go-datastar/script_handler.go:37` | Nothing to build; only the recipe.                                                   |
| F24 | `dashboardui` refuses a config without an event source, a journal or a seekable journal.                                                                                                                                                                                         | `cqrs-htmx/dashboardui/config.go:215-219`                                                                                            | A state-only daemon cannot mount it. Routed, not adapted.                            |
| F25 | Hosts outside appkit have a one-call guard chain (cqrs-htmx `RecommendedSecurityMiddleware()`: recovery, headers, per-request nonce, CSP). appkit has the pieces (`security.GenerateNonce`, `BuildCSP`, `AddNonceToScriptSrc`, `security.CSRF`) and no one call.                 | `cqrs-htmx/recommended_middleware.go:24-63`; `security/csp_nonce.go`; `security/csrf.go`                                             | A recipe bridges it today; a battery waits for its second consumer.                  |
| F26 | `layout.PageProps.CSSPath` defaults to `/app.css`, so the frame links a stylesheet the app must serve at that path.                                                                                                                                                              | `templ-components@v1.28.0/layout/base_templ.go:116-121` (module cache)                                                               | One sentence prevents a 404 on every page.                                           |
| F27 | BuildFlow owns quality steps fleet-wide and has a `tailwind-build` step that writes neither library files nor `@source` lines. Wiring `tc css check` into it is an open follow-up in templ-components.                                                                           | ADR-0050, "Root cause" and "Consequences"                                                                                            | The fleet lever is one ask, not seventy scripts.                                     |

## 2. Errata to the first answer

The first answer to the owner's question was given before the audits ran. What the audits corrected:

| First-answer claim                                         | Why it is wrong                                                                                                                                                                                                                | Replaced by                                             |
| ---------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------- |
| Ship a prebuilt stylesheet in appshell or templ-components | ADR-0045 rejects compiled whole-library CSS; ADR-0050 makes the vendored layout the default; the tracked compiled file is not a consumer path (F6, F9)                                                                         | T01, T09 to T11: appshell joins the two blessed layouts |
| Build a Datastar sink in `realtime`                        | It exists across the family (F23)                                                                                                                                                                                              | The recipe in T02 and T06; no library change            |
| Let appshell apply CSRF on `Mount`                         | Wrong home: the shell does not own CSRF validation and mutating routes never pass `Mount` (F4)                                                                                                                                 | The recipe and test in T03; the template proof in T15   |
| A preset UI leg that owns a loopback listener              | Half wrong: core is single-listener and go-daemon hosts never see preset (F20); the leg is the backlog's leg 2 with a decided scope (F18)                                                                                      | T17 to T21 plus the host recipe in T06                  |
| A small `appkit/snapshot` type                             | The shape is domain-shaped (nextd's own `View`); no second consumer                                                                                                                                                            | Dropped                                                 |
| A push-based source adapter for `dashboardui`              | Impossible without an event source (F24) and no demand                                                                                                                                                                         | Routed with a trigger (section 9.2)                     |
| One preset auth profile for passkeys                       | Stands only as the existing auth-bridge owner gate (F18)                                                                                                                                                                       | Unchanged; no task here                                 |
| A `ui/` package in the service template                    | Stands, and is larger than stated: the template has no UI path at all (F13)                                                                                                                                                    | T13 to T15 build it                                     |
| Cut appshell v1 once two consumers run on it               | Kept as a written trigger, not a task                                                                                                                                                                                          | Question Q4                                             |
| Missing from the first answer                              | The stylesheet hole (F8), the skill and `stack-selection` gap (F14, F15), the templ lockstep tax (F17), the snippet rule (F22), the confirm-dialog gap (F10), the two-server doc gap (F20), BuildFlow as the fleet lever (F27) | Sections 3, 6 and 9.2                                   |

## 3. Design

### 3.1 The one path

What an agent does, in order, after this plan. Each fact lives once, in the place the third column
names.

| Step | What the agent does                                                                                                                             | Where the fact lives                                     |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------- |
| 0    | Stop rule. Is there a browser? An API-only daemon needs no UI. An app with an event store starts on cqrs-htmx `setup`.                          | skill, section 1                                         |
| 1    | Pick the host: the appkit `Service` (`shell.Mount(svc)`), any mux (`MuxRouter`), or framed handlers. One mux, one chain.                        | appshell README "Two ways"; skill `hosts.md`             |
| 2    | Pins: appshell, the templ generator through a `tool` directive at the version the module graph selects, generated files committed, a drift leg. | skill `templ-toolchain.md`                               |
| 3    | Stylesheet: vendored or synced, appshell's line, `tc css check` in the gate, the artifact served at `CSSPath`.                                  | appshell README "Stylesheets"; skill `css-delivery.md`   |
| 4    | Shell: `appshell.New(Config)`, pages on the `Builder`, `Build` is the one error gate, `Mount`.                                                  | appshell README "Declaration"                            |
| 5    | Runtimes and assets: htmx inline by default; Datastar through `ScriptHandler()` and `DatastarSrc`.                                              | appshell README "Runtime and assets"                     |
| 6    | Guards: recovery, headers, nonce and CSP, logging; CSRF around the mutating routes; the `Nonce` and `CSRFHeaders` hooks.                        | appshell README "Nonce, CSP and CSRF"; skill `guards.md` |
| 7    | Verify: `tc doctor`, `tc css check`, `tc lint`, the templ drift leg, `appshelltest`, the refused-POST test, one render-verify.                  | skill `verify-and-ux.md`                                 |
| 8    | The UX definition of done.                                                                                                                      | skill `verify-and-ux.md`                                 |

### 3.2 Decisions

| #  | Decision                                                                                                                                                      | Dismissed, with the reason                                                                                                                                                                               |
| -- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| D1 | Recipe before API. Tiers 1 and 2 add no exported symbol anywhere.                                                                                             | A composition module for UI: it splits the composition layer that the backlog already placed (appshell, then the preset leg), costs a module bay and a release train, and never reaches go-daemon hosts. |
| D2 | ADR-0050 is the stylesheet law: vendored layout, synced layout, `tc css check`. appshell fits them; nothing new is invented.                                  | Prebuilt CSS (ADR-0045 rejects it); module-cache `@source` (the fragile variant nextd and two other projects use).                                                                                       |
| D3 | The skill is a router. It carries the order, the traps and the definition of done; every fact lives in its owning document, and a test keeps the links valid. | A skill that repeats facts: it becomes a second source and drifts, the failure the go-health skill was written to avoid.                                                                                 |
| D4 | The template proves the composition first; the preset leg ports what the template proved.                                                                     | Building the preset leg from the design note alone: the battery rule is a port from a proven in-family implementation.                                                                                   |
| D5 | A fleet-wide gate travels through BuildFlow and `tc`. This repository prepares the ask with evidence.                                                         | Seventy per-project scripts: the census shows what that produced.                                                                                                                                        |
| D6 | appshell's contract changes note-first only, when a real migration needs one of the five PROPOSED rows (then v0.2.0).                                         | Adding the PROPOSED rows now: no migration has asked for them.                                                                                                                                           |
| D7 | nextd is hands-off. Another session owns that tree; this plan files an ask and never edits it.                                                                | A conformance edit in nextd: two sessions in one tree.                                                                                                                                                   |
| D8 | Every claim about a run names its evidence file, kept under `~/.cache/go-appkit/`, never under `/tmp`.                                                        | Claims without a file: the 2026-12-04 loss of every spike log under `/tmp`.                                                                                                                              |

### 3.3 What the first two tiers deliberately do not do

No new module. No new middleware in `security`. No listener work in core. No appshell contract change.
No edit in a consumer repository. Each has its trigger in section 9.2.

## 4. Pareto breakdown

| Tier          | Effort              | Result | What it is                                                                                                                       |
| ------------- | ------------------- | ------ | -------------------------------------------------------------------------------------------------------------------------------- |
| **1%**        | T01 to T04, 255 min | 51%    | The path is knowable: three README chapters and a skill that routes to them. An agent asked for a UI finds one true recipe.      |
| **4%**        | T05 to T12, 575 min | 64%    | The recipe is complete and compile-proven, and the blessed stylesheet path carries appshell, gated by `tc css check`.            |
| **20%**       | T13 to T21, 700 min | 80%    | Defaults: the service template ships a styled, guarded shell; the fleet gate ask is filed; preset services get a UI in one call. |
| **Other 20%** | T22 to T24, 135 min | 100%   | The real daemon gets its conformance ask; the living docs carry the rows; the plan is closed with verdicts.                      |

## 5. Execution graph (execution order)

```mermaid
flowchart TD
  subgraph A["1%: the path is knowable"]
    T01["T01 README: stylesheets"]
    T02["T02 README: runtime and assets"]
    T03["T03 README: nonce, CSP, CSRF"]
    T04["T04 Skill: SKILL.md"]
  end
  subgraph B["4%: a complete and proven path"]
    T05["T05 Skill refs: CSS, templ"]
    T06["T06 Skill refs: hosts, guards, verify"]
    T07["T07 stack-selection row"]
    T08["T08 Recipe proof"]
    T09["T09 appshell class inventory"]
    T10["T10 tc: companion inventories"]
    T11["T11 tc: compile proof, release"]
    T12["T12 appshell v0.1.1"]
  end
  subgraph C["20%: defaults"]
    T13["T13 Template: views on appshell"]
    T14["T14 Template: stylesheet"]
    T15["T15 Template: guards, dogfood"]
    T16["T16 BuildFlow ask"]
    T17["T17 preset UI leg note"]
    T18["T18 preset leg: assemble, mount"]
    T19["T19 preset leg: contributors"]
    T20["T20 preset leg: E2E, docs"]
    T21["T21 preset v0.2.0"]
  end
  subgraph D["Other 20%: proof and close"]
    T22["T22 nextd conformance ask"]
    T23["T23 Living docs"]
    T24["T24 Plan close-out"]
  end
  T01 --> T08
  T02 --> T08
  T03 --> T08
  T04 --> T05
  T04 --> T06
  T07 --> T23
  T08 --> T09
  T08 --> T16
  T08 --> T22
  T09 --> T10
  T10 --> T11
  T11 --> T12
  T06 --> T13
  T12 --> T13
  T13 --> T14
  T11 --> T14
  T14 --> T15
  T15 --> T17
  T17 -->|owner question Q1| T18
  T18 --> T19
  T19 --> T20
  T20 --> T21
  T05 --> T23
  T09 --> T23
  T16 --> T23
  T22 --> T23
  T21 --> T23
  T23 --> T24
```

The path after the plan, as a request travels:

```mermaid
flowchart LR
  A["Agent asked for a UI"] --> S["appshell skill, a router"]
  S --> P["Pins: appshell, templ tool"]
  S --> C["Stylesheet: vendored or synced"]
  S --> G["Guards: nonce, CSP, CSRF"]
  S --> H["Host: svc, mux or go-daemon"]
  C --> TC["tc css check"]
  P --> TF["templ drift leg"]
  G --> T403["refused-POST test"]
  TC --> UI["A styled, guarded shell"]
  TF --> UI
  T403 --> UI
  H --> UI
  UI --> UX["tc lint, appshelltest, render-verify"]
```

## 6. Comprehensive plan

Sorted by importance, impact, effort and customer value. The identifier is the execution order; the
dependencies say what must land first. `Q1` is the owner question of section 9.1; `P1` is the open
preset route-registry row of `TODO_LIST.md:49`.

| Rank | ID  | Task                                                          | Repo                          | Tier  | Impact | Customer value                                                                    | Effort | Depends on         |
| ---- | --- | ------------------------------------------------------------- | ----------------------------- | ----- | ------ | --------------------------------------------------------------------------------- | ------ | ------------------ |
| 1    | T01 | README: the stylesheet chapter                                | go-appkit                     | 1%    | High   | Stops the silent unstyled shell for every reader of the README                    | 60     | nothing            |
| 2    | T04 | Skill `appshell`: SKILL.md and the link test                  | go-appkit                     | 1%    | High   | An agent asked for a UI finds the path without an audit                           | 90     | nothing            |
| 3    | T09 | appshell ships its class inventory                            | go-appkit                     | 4%    | High   | Closes the hole in the blessed stylesheet path; no API change                     | 60     | T08                |
| 4    | T10 | `tc`: companion class inventories in sync and check           | templ-components              | 4%    | High   | The gate sees appshell and fails when its classes are missing                     | 90     | T09                |
| 5    | T02 | README: the runtime and assets chapter                        | go-appkit                     | 1%    | Medium | One handler recipe for Datastar; the stylesheet path named                        | 45     | nothing            |
| 6    | T03 | README: the nonce, CSP and CSRF chapter                       | go-appkit                     | 1%    | High   | The five CSRF wirings become one recipe with a test                               | 60     | nothing            |
| 7    | T11 | `tc`: the compile proof and the release                       | templ-components              | 4%    | High   | SC2 proven with a real Tailwind compile, born-red without the line                | 60     | T10                |
| 8    | T08 | The recipe proof: snippet fixture, consumer script, CSS legs  | go-appkit                     | 4%    | High   | The recipe is code: it compiles from the published tag or the plan stops          | 90     | T01, T02, T03      |
| 9    | T05 | Skill references: stylesheet delivery and the templ toolchain | go-appkit                     | 4%    | Medium | The bump procedures written once                                                  | 100    | T04                |
| 10   | T06 | Skill references: hosts, guards, verify and UX                | go-appkit                     | 4%    | Medium | The go-daemon case and the definition of done written once                        | 100    | T04                |
| 11   | T07 | `stack-selection` names appshell                              | stack-selection checkout      | 4%    | Medium | Every new project's stack decision finds the shell                                | 30     | nothing            |
| 12   | T12 | appshell v0.1.1 release train                                 | go-appkit                     | 4%    | Medium | The chapters and the inventory reach consumers through the tag                    | 45     | T11                |
| 13   | T13 | Template: `views/` on appshell                                | go-service-template           | 20%   | High   | New services start on the shell instead of a bare page                            | 90     | T06, T12           |
| 14   | T14 | Template: the stylesheet and its gate legs                    | go-service-template           | 20%   | High   | A styled page by default, with the drift legs in the gate                         | 75     | T11, T13           |
| 15   | T15 | Template: guards, dogfood probe, stamp                        | go-service-template           | 20%   | High   | SC3 and SC4 measured; the proven implementation the preset leg ports              | 90     | T14                |
| 16   | T16 | The BuildFlow ask: `tc css check` and `tc doctor` as steps    | go-appkit, filed in BuildFlow | 20%   | Medium | One change reaches the 47 repositories that fail the check today                  | 30     | T08                |
| 17   | T17 | preset UI leg: the design note                                | go-appkit                     | 20%   | High   | The frozen grammar gets its UI leg on paper, with the owner gate                  | 100    | T15                |
| 18   | T18 | preset UI leg: config, env, assemble, mount                   | go-appkit                     | 20%   | High   | `Assemble` and `Mount(svc)` in one call                                           | 90     | T17, Q1, P1        |
| 19   | T19 | preset UI leg: appkit's contributors                          | go-appkit                     | 20%   | Medium | Health page and pill, endpoints page, version pill, for free                      | 90     | T18                |
| 20   | T20 | preset UI leg: integration E2E and docs                       | go-appkit                     | 20%   | Medium | The leg is pinned through published tags and described in ten lines               | 90     | T19                |
| 21   | T21 | preset v0.2.0 release train                                   | go-appkit                     | 20%   | Medium | The leg reaches consumers                                                         | 45     | T20                |
| 22   | T22 | The nextd conformance ask                                     | go-appkit, for nextd          | other | Medium | The reference build joins the blessed layout without a second session in its tree | 30     | T03, T08           |
| 23   | T23 | Living docs and the TODO rows                                 | go-appkit                     | other | Medium | The backlog carries what this plan opened                                         | 60     | T05, T09, T16, T22 |
| 24   | T24 | Plan close-out                                                | go-appkit                     | other | Low    | Verdicts, CI on the final commit, the status report                               | 45     | T23                |

Total estimate: 1665 minutes (27 hours 45 minutes) across 24 tasks and 149 steps.

## 7. Fine breakdown

Every step is 12 minutes or less. Each table is one task, in execution order. "Evidence" means a file
under `~/.cache/go-appkit/ui-onramp-2026-12-09/`.

### T01 README: the stylesheet chapter (60 min)

| Step | Action                                                                                                                                                                                                                                     | Min | Done when                                        |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ------------------------------------------------ |
| 1    | Re-read `appshell/README.md:129-143` and `:266-291`; choose the insertion point after "Slots and assets".                                                                                                                                  | 10  | The outline has a "Stylesheets" slot.            |
| 2    | Write the contract paragraph (the shell's markup is Tailwind-utility styled; nothing styles it until the consumer's build scans it) and the vendored layout block: the two library lines and appshell's vendor line, marked as appshell's. | 10  | A reader can copy the block.                     |
| 3    | Write the synced layout block: the `tc css sync` command and the entry's lines, with appshell's inventory line marked as arriving with v0.1.1 and the next templ-components release.                                                       | 10  | Same.                                            |
| 4    | Write the "never" list: a module-cache `@source`, a gitignored vendor tree, a hand-copied `custom.css`; one reason each and the ADR-0050 link.                                                                                             | 10  | Each item names its failure.                     |
| 5    | Write the gate paragraph (`tc css check`; the standalone `tailwindcss` CLI at the library's minor) and add a sixth step to `appshell/STACK.md` wiring order.                                                                               | 10  | Both files point at the chapter.                 |
| 6    | Add one sentence under Quick start: the page is unstyled until this chapter's stylesheet is served at `CSSPath`. Run the chapter's commands once in a scratch directory and note anything that fails.                                      | 10  | The commands ran as written; findings go to T08. |

### T02 README: the runtime and assets chapter (45 min)

| Step | Action                                                                                                                                                                                                    | Min | Done when                                             |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----------------------------------------------------- |
| 1    | Read `appshell/validate.go` and `render.go:110-136` and `:201-224`; write the runtime table: four `Runtimes` values, what the document loads, what the app serves.                                        | 11  | The table has four rows and no claim beyond the code. |
| 2    | Write the htmx paragraph: embedded and inlined by default, `HTMXSrc` as the self-host step, when `CSPNoInline` forces it.                                                                                 | 11  | The paragraph agrees with the Build-refusal table.    |
| 3    | Write the Datastar recipe as a Go block: `datastar.ScriptHandler()` at `GET /datastar.js`, `DatastarSrc: "/datastar.js"`; add the templ-components issue 108 pointer.                                     | 12  | The block is the exact text T08 compiles.             |
| 4    | Write the assets paragraph: stylesheet path and favicon through `Config.PageProps` (`CSSPath` defaults to `/app.css`), extra files as slot assets; link it from the two Build-refusal rows at `:190-191`. | 11  | Both rows carry the link.                             |

### T03 README: the nonce, CSP and CSRF chapter (60 min)

| Step | Action                                                                                                                                                                                                                                    | Min | Done when                                                         |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----------------------------------------------------------------- |
| 1    | Read `security/csp_nonce.go`, `security/csp.go:27-75`, `security/csrf.go`, and httputil's exports `CSRFTokenHXHeaders` and `CSRFTestToken`.                                                                                               | 12  | Every name in the chapter is copied from source.                  |
| 2    | Write the nonce block: a per-request middleware (generate, `WithNonce`, the CSP header from `BuildCSP` and `AddNonceToScriptSrc`) and `Nonce: security.NonceFromContext`.                                                                 | 12  | The block is the exact text T08 compiles.                         |
| 3    | Write the CSRF block: `security.CSRF(httputil.CSRFConfig{}, logger)` around the mutating subtree and `CSRFHeaders: httputil.CSRFTokenHXHeaders`.                                                                                          | 12  | Same.                                                             |
| 4    | Write the three rules with their design-note lines: one mux and one chain; mutating routes never pass `Mount`; `Wrap` is for page routes.                                                                                                 | 12  | Each rule cites its line.                                         |
| 5    | Write the test block (a POST without a token is refused; `CSRFTestToken` passes) and one paragraph for hosts outside appkit (cqrs-htmx `RecommendedSecurityMiddleware`, or `httputil.CSRFMiddleware` directly; `security` requires core). | 12  | The chapter ends in a compile-checked block and an honest caveat. |

### T04 Skill `appshell`: SKILL.md and the link test (90 min)

| Step | Action                                                                                                                                                                                                                                                                                                                                    | Min | Done when                                                      |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------------------------------------- |
| 1    | Load the `how-to-write-skills` skill; read go-health's `SKILL.md` as the router exemplar; list two fan-out links under `~/.config/crush/skills`.                                                                                                                                                                                          | 12  | The frontmatter rules and the router pattern are written down. |
| 2    | Create `.agents/skills/appshell/SKILL.md` with the frontmatter: `name`, and a `description` written as triggers ("add a web UI", "dashboard page", "browser surface", "mount a shell", "style appshell", "CSRF for htmx") and as anti-triggers (component authoring goes to `templ-components`; CQRS panels and login go to `cqrs-htmx`). | 12  | The description names what the skill is not for.               |
| 3    | Write section 1, the stop rule: is there a browser? API only means no UI; an event store means cqrs-htmx `setup`; a static site means the website-launch skill.                                                                                                                                                                           | 11  | A reader can stop after one screen.                            |
| 4    | Write section 2, "The path in eight steps": a table of step, action and the document that owns the fact.                                                                                                                                                                                                                                  | 11  | No fact appears twice in the skill.                            |
| 5    | Write section 3, "Traps that fail silently": an unstyled shell, a second chain without the nonce, a mutating route outside CSRF, stale generated files after a bump, a gitignored vendor tree, a script inside a partial; one line each, each naming its gate.                                                                            | 11  | Six traps, six gates.                                          |
| 6    | Write section 4, the definition of done: a pointer at the reference file plus the five checks that are never optional.                                                                                                                                                                                                                    | 11  | Five checks listed.                                            |
| 7    | Write section 5, the wiring order in five lines, and the references list with relative links.                                                                                                                                                                                                                                             | 11  | Every reference exists or is created in T05 and T06.           |
| 8    | Add `skill_refs_test.go` beside the skill (the go-health pattern) that fails on a dead relative link; run it until green.                                                                                                                                                                                                                 | 11  | A planted dead link fails the test.                            |

### T05 Skill references: stylesheet delivery and the templ toolchain (100 min)

| Step | Action                                                                                                                                                                             | Min | Done when                             |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------- |
| 1    | Re-read ADR-0050 Decision and `cmd/tc/css.go:150-180` in templ-components; note the exact lines `tc` prints.                                                                       | 12  | The lines are quoted, not remembered. |
| 2    | Write `references/css-delivery.md`: the decision tree (a vendor tree in the repository means vendored; otherwise synced) and the exact lines of both layouts, appshell's included. | 11  | Both layouts are complete.            |
| 3    | Write the bump procedure: after `go get`, vendor or sync, recompile, `tc css check`.                                                                                               | 11  | Four steps, one command each.         |
| 4    | Write what the gate cannot see and the manual check for each: appshell's classes before T10 ships; a Tailwind minor that differs from the library's.                               | 11  | Two caveats, two checks.              |
| 5    | Write serving and linking the artifact: `CSSPath`, the embed, cache headers.                                                                                                       | 11  | One block.                            |
| 6    | Write `references/templ-toolchain.md`: the pin rule (`tool` directive at the version the module graph selects), committed generated files, format then generate, the drift leg.    | 11  | The four rules with their commands.   |
| 7    | Write the lockstep tax with the measured pins (v0.3.1100 today, v0.3.1118 in the library's working tree) and what a consumer does on a bump.                                       | 11  | The procedure is three commands.      |
| 8    | Write the three fleet pitfalls (an ambient generator, a flake pin against the machine CLI, ignored output), one line each with the repository that proves it.                      | 11  | Three pitfalls, three repositories.   |
| 9    | Cross-check every command against `templ-components/docs/cli.md`; link both files from SKILL.md; run the link test.                                                                | 11  | Green.                                |

### T06 Skill references: hosts, guards, verify and UX (100 min)

| Step | Action                                                                                                                                                                                                      | Min | Done when                                               |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------------------------- |
| 1    | Write `references/hosts.md`: the appkit host (`shell.Mount(svc)`; routes through `svc.Handle` are listed, direct `Mux` is not), the plain mux (`MuxRouter`), framed handlers.                               | 12  | Three hosts, three lines.                               |
| 2    | Write the go-daemon host: the second `daemon.NewServer("tcp", "127.0.0.1:<port>")`, loopback by default, the `DeferReady` and `MarkReady` ordering (each server sends READY; there is no once-guard).       | 11  | The ordering is stated and cites `go-daemon/socket.go`. |
| 3    | Write "one mux, one chain" with the failure it prevents, and the single-listener fact about core.                                                                                                           | 11  | Two paragraphs.                                         |
| 4    | Write `references/guards.md`: nonce, CSP, CSRF, origin and the loopback policy as pointer paragraphs into the README chapter; the refused-POST test named, not copied.                                      | 11  | No table duplicated from the README.                    |
| 5    | Write `references/verify-and-ux.md`, part one: the gate list with commands (`tc doctor`, `tc css check`, `tc lint --rtl --dark --motion`, the templ drift leg, `appshelltest`, one render-verify).          | 11  | Six gates, six commands.                                |
| 6    | Write part two, the UX definition of done: each item names its component (toast, `EmptyState`, `Skeleton`, `Alert`, `hx-confirm`, `Pagination`, `ThemeToggle`) and the one gap (no generic confirm dialog). | 11  | Every item names a component or the gap.                |
| 7    | Write part three, live regions: reconnect refetch, a last-updated clock, and the transport facts (`realtime.Mount`, `Hub.BroadcastPatch` with go-datastar patches, `broadcast.NewBroadcasterFromHub`).      | 11  | Three facts, three paths.                               |
| 8    | Link the three files from SKILL.md; run the link test.                                                                                                                                                      | 11  | Green.                                                  |
| 9    | Read the skill top to bottom as a first-time agent; cut every sentence that repeats a fact or names no source.                                                                                              | 11  | Nothing left without a source.                          |

### T07 `stack-selection` names appshell (30 min)

| Step | Action                                                                                                                                                                            | Min | Done when                         |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | --------------------------------- |
| 1    | Resolve the checkout (`readlink -f ~/.agents/skills/stack-selection`); read `references/capability-map.md:60-75` and `SKILL.md:176-180`.                                          | 10  | The insertion point is known.     |
| 2    | Add the `appshell` row under "Server-rendered UI" (owning skill `appshell`; when not: CQRS panels go to `cqrs-htmx`, static sites elsewhere) and one sentence in the wiring list. | 10  | A search for appshell finds both. |
| 3    | Run that repository's own check; commit there per its policy; record the commit as evidence.                                                                                      | 10  | Evidence file written.            |

### T08 The recipe proof: snippet fixture, consumer script, CSS legs (90 min)

| Step | Action                                                                                                                                                                                         | Min | Done when                                              |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------------------------ |
| 1    | Read `scripts/verify-consumer.sh` in full; note where the import block is injected and where the standard-library-only rule is stated (`:15-18`).                                              | 12  | The change is written down before it is made.          |
| 2    | Add a repeatable `--allow <import path>` that injects the named modules; existing callers keep byte-identical behaviour.                                                                       | 11  | The old invocation prints what it printed.             |
| 3    | Write `scripts/consumer-snippets/appshell.go`: the quick-start page, the nonce middleware, `CSRFHeaders`, one `datastar.ScriptHandler()` registration.                                         | 11  | A main-package body without package or import clauses. |
| 4    | Run the script against `github.com/larsartmann/go-appkit/appshell@v0.1.0` with the allow flag; fix the snippet until green; save the log.                                                      | 11  | Exit 0, log in evidence.                               |
| 5    | Born-red: break one identifier in a copy, assert exit 1, restore.                                                                                                                              | 11  | The negative control is on record.                     |
| 6    | CSS leg, synced: in a scratch module requiring both libraries run `tc css sync` and `tc css check`; record that appshell's classes are not delivered (expected until T10).                     | 11  | The gap is reproduced, not assumed.                    |
| 7    | CSS leg, compile: add a temporary `@source` of appshell's module directory, compile with the standalone CLI, find one class only appshell's templates use; record the class and the byte size. | 12  | The class name is on record for T09 and T11.           |
| 8    | Write the evidence file; list every finding that corrects T01 to T03.                                                                                                                          | 11  | The list is empty or the chapters are fixed.           |

### T09 appshell ships its class inventory (60 min)

| Step | Action                                                                                                                                                                                                          | Min | Done when                                    |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------------------- |
| 1    | Read templ-components' `scripts/gen-class-inventory.sh` and its freshness test; write down the corpus rule and the header format.                                                                               | 12  | The rule is quoted.                          |
| 2    | Write `appshell/classinventory_test.go`: a generator over the five `.templ` files and the class-bearing Go sources in a fixed order; `-update` writes `appshell-classes.txt`, otherwise the test byte-compares. | 12  | A planted edit to a template fails the test. |
| 3    | Generate the file with the ADR-0045-style header: purpose, the regenerate command, the `@source` line a consumer adds.                                                                                          | 12  | The header says what to do in one line.      |
| 4    | Run the module suite hermetic; confirm the exported freeze test is untouched and that `go mod vendor` would carry the file (it sits in the package directory).                                                  | 12  | Suite green; freeze untouched.               |
| 5    | Name the file in the README chapter and in `STACK.md`; record its size and class count as evidence.                                                                                                             | 12  | Both documents name it; numbers on record.   |

### T10 `tc`: companion class inventories in sync and check (90 min, templ-components)

| Step | Action                                                                                                                                                                                                                    | Min | Done when                                      |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------------------------- |
| 1    | Read `cmd/tc/css.go` and `cmd/tc/css_test.go`; list the synced file set, the stamps and every check leg.                                                                                                                  | 12  | The list is the baseline for the diff.         |
| 2    | Write a ten-line mechanism note at the top of the change: a table of companion modules (`github.com/larsartmann/go-appkit/appshell` maps to `appshell-classes.txt`), resolved in the CONSUMER's module with `go list -m`. | 11  | The note decides before any code.              |
| 3    | `tc css sync`: when the consumer's `go.mod` requires a companion, copy its inventory beside the entry with a first-line version stamp and print the `@source` line to add.                                                | 11  | The printed line matches what the entry needs. |
| 4    | `tc css check`: synced layout, the companion copy exists and matches the pinned version; vendored layout, an entry scans the companion's vendor directory when the module is required.                                    | 11  | Both legs implemented.                         |
| 5    | Table tests for both layouts: the companion absent, present, and drifted.                                                                                                                                                 | 11  | Six cases.                                     |
| 6    | `docs/cli.md`: the companion paragraph and an example output; decide and record that `tc init` cannot scaffold a foreign module's file.                                                                                   | 11  | The doc shows the new output.                  |
| 7    | Run the `cmd/tc` tests and the twins guard (`scripts/check-tc-sources-sync.sh`); lint per that repository's policy.                                                                                                       | 11  | Green.                                         |
| 8    | Commit per that repository's policy; a CHANGELOG `[Unreleased]` entry that names the consumer benefit.                                                                                                                    | 12  | One commit, one entry.                         |

### T11 `tc`: the compile proof and the release (60 min, templ-components)

| Step | Action                                                                                                                                                | Min | Done when                                     |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | --- | --------------------------------------------- |
| 1    | Read the existing sync-compiles test in `cmd/tc/css_test.go`; reuse its harness.                                                                      | 12  | The harness is understood, not copied blind.  |
| 2    | Add the appshell leg: a scratch consumer requiring both modules, the synced layout, the real Tailwind binary, an assertion on the class T08 recorded. | 12  | The class is in the output.                   |
| 3    | Born-red: drop the companion `@source`; assert the class is missing.                                                                                  | 12  | The negative control fails as it must.        |
| 4    | Run under the repository's pinned Tailwind; record the output size and the run time.                                                                  | 12  | Numbers in evidence.                          |
| 5    | Release per that repository's release checklist: version, CHANGELOG, tag through its ritual, proxy check; record the tag.                             | 12  | The tag is on origin and served by the proxy. |

### T12 appshell v0.1.1 release train (45 min)

| Step | Action                                                                                                                                                                                                         | Min | Done when                                            |
| ---- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------------------------------- |
| 1    | Date `appshell/CHANGELOG.md` `[0.1.1] - <date>` with the three chapters, the class inventory and the skill.                                                                                                    | 11  | The section exists and is dated.                     |
| 2    | API-break check: `go doc -all` at v0.1.0 against the working tree; the diff must be empty; save both outputs.                                                                                                  | 11  | An empty diff file in evidence (SC6).                |
| 3    | Tag `appshell/v0.1.1` with an annotated message that states the delta; run `./scripts/pre-tag-checks.sh appshell/v0.1.1` to a log file and read the file.                                                      | 12  | The gate is green with no DEFERRED line unexplained. |
| 4    | `./scripts/tag-module.sh` tail: tag first, the proxy wait, the integration re-pin with its proxy pass, master last; then the claims: FEATURES, the agent notes' latest-version sentence, the module inventory. | 11  | Claims land after the tag, never before.             |

### T13 Template: `views/` on appshell (90 min, go-service-template)

| Step | Action                                                                                                                                                                  | Min | Done when                            |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------ |
| 1    | Read the template's `views/`, `internal/app/service.go:86-107` and the AGENTS stamp block; note that templ-components is v1.27.2 indirect through the health dashboard. | 12  | The pairing risk is written down.    |
| 2    | Add appshell v0.1.1; confirm the lift to templ-components v1.28.0 and that the nix build still passes.                                                                  | 11  | Build green after the bump.          |
| 3    | Write `views/shell.go`: a constructor returning the shell, with one page at `GET /{$}`, a title, `RuntimesNone`, and the `Nonce` and `CSRFHeaders` hooks.               | 11  | The page renders in a test.          |
| 4    | Replace `hello.templ` with a page inside the frame (a `PageHeader` and one card); format, then regenerate with `go tool templ`.                                         | 11  | Generated files committed and fresh. |
| 5    | `views.Mount(svc)`: `shell.Mount(svc)`; drop the error the function never produced (the template tail row).                                                             | 11  | The signature has no error.          |
| 6    | Tests: `appshelltest.TestPartialsScriptFree`; a document test asserting the sidebar, the title and the stylesheet link.                                                 | 11  | Both green.                          |
| 7    | Run the template's gate in dev mode; update its AGENTS (the UI paragraph) and its CHANGELOG `[Unreleased]`.                                                             | 11  | Gate green; docs current.            |
| 8    | Read the diff as a new service author; cut what only its author understands; commit per that repository's policy.                                                       | 12  | One readable commit.                 |

### T14 Template: the stylesheet and its gate legs (75 min, go-service-template)

| Step | Action                                                                                                                                                                | Min | Done when                                         |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------------------- |
| 1    | Run `tc css sync` into `views/css`; confirm `appshell-classes.txt` appears (it needs T11's release).                                                                  | 10  | Six synced files, each stamped.                   |
| 2    | Write the entry `views/css/app.css`: the Tailwind import with source detection off, the app's two sources, the two library lines, appshell's line; a comment on each. | 11  | Nine lines, each explained.                       |
| 3    | Compile with the standalone CLI to a tracked `views/static/app.css`; embed it; serve it at `/app.css` with immutable cache headers.                                   | 11  | `GET /app.css` answers 200 with the cache header. |
| 4    | Confirm the frame already links `/app.css` (the `CSSPath` default); otherwise set it through `Config.PageProps`.                                                      | 11  | The link is in the document once.                 |
| 5    | Add `tailwindcss` to the template's flake devShell at the library's pin (`pkgs.tailwindcss_4`).                                                                       | 11  | The flake check still passes.                     |
| 6    | Gate legs: the CSS drift leg (compile to a temp file, diff) and `tc css check`, named in the PASS summary.                                                            | 10  | Both legs print their name.                       |
| 7    | Born-red: remove appshell's `@source` line, assert both legs fail, restore; record the output bytes.                                                                  | 11  | Two red legs on record; bytes in evidence.        |

### T15 Template: guards, dogfood probe, stamp (90 min, go-service-template)

| Step | Action                                                                                                                                                                                      | Min | Done when                                          |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------------------------- |
| 1    | Wire the nonce and CSP middleware and `security.CSRF` around the POST route as the chapter says; `CSRFHeaders: httputil.CSRFTokenHXHeaders`.                                                | 12  | The chain order matches the README.                |
| 2    | Tests: a POST without a token is refused; with `CSRFTestToken` it passes; the document's scripts carry the nonce.                                                                           | 12  | Three assertions green (SC3).                      |
| 3    | Add `tc lint --rtl --dark --motion` over `views/` as a gate leg; fix what it finds.                                                                                                         | 11  | Zero findings.                                     |
| 4    | Rewrite the template README's "a page or partial" section to the appshell path: what exists, how to add a page, where the stylesheet lives.                                                 | 11  | A new author can add a page from the README alone. |
| 5    | Dogfood probe from a fresh clone: the rename ritual, build, boot, a styled `GET /` (a library class and the stylesheet link in the body), an unguarded POST refused, a clean SIGTERM drain. | 12  | Five checks pass.                                  |
| 6    | Time the probe with `date` stamps (the SC4 number) and count the infrastructure files a service inherits (the SC1 number); record both.                                                     | 11  | Two numbers in evidence.                           |
| 7    | Bump the stamp (appshell v0.1.1, templ-components v1.28.0, the date); commit and push per that repository's policy.                                                                         | 11  | Stamp and tree agree.                              |
| 8    | Fold what the dogfood taught into the skill: one pass over the traps list.                                                                                                                  | 10  | The skill names anything new the probe found.      |

### T16 The BuildFlow ask (30 min)

| Step | Action                                                                                                                                                                                                                                                | Min | Done when                     |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ----------------------------- |
| 1    | Read BuildFlow's tailwind provider (the file ADR-0050 names, `tools/providers/tailwind_tools.go`) and its step registration, to cite both correctly.                                                                                                  | 10  | Two paths quoted from source. |
| 2    | Write the outgoing ask under `docs/feedback/outgoing/`: the evidence (47 of 47 repositories failing), the ask (detect-only `tc-css-check` and `tc-doctor` steps for Go projects that require templ-components), the exit-code semantics, the opt-out. | 10  | One page.                     |
| 3    | Apply `verify-before-filing` claim by claim; index the ask; hand it to the owner, since filing is the owner's act.                                                                                                                                    | 10  | Every claim carries a source. |

### T17 preset UI leg: the design note (100 min)

| Step | Action                                                                                                                                                                                                             | Min | Done when                                       |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ----------------------------------------------- |
| 1    | Re-read the preset design note §2 (the frozen grammar, `:42-61`) and the realtime leg as the pattern to copy.                                                                                                      | 12  | The add-a-leg rule is quoted.                   |
| 2    | Write the note's §1: the problem and the evidence (the template's hand wiring from T13 to T15, the census counts).                                                                                                 | 11  | Every number names its source.                  |
| 3    | Write §2, the grammar: an `APPKIT_UI` switch with the values on and off, absent is off; `Config.UI` as a pointer where nil means the env decides; the `UIConfig` fields.                                           | 11  | The grammar table reads like the existing four. |
| 4    | Write §3, what one call composes: the builder, appkit's contributors, where the nonce, CSP and CSRF chain sits relative to the spine's security profile, `Mount(svc)` through `Service.Handle`.                    | 11  | The composition has one diagram.                |
| 5    | Write §4, conflict rules and non-goals: no second listener (core is single-listener), no auth leg (the auth-bridge gate), the CSP posture follows `SecurityConfig`, `APPKIT_UI=on` with zero pages is a Rejection. | 11  | Four non-goals, four reasons.                   |
| 6    | Write §5, the test plan (the env matrix, a boot test, an integration E2E through published tags) and the release shape (a minor, per the grammar's rule).                                                          | 11  | The test plan names its files.                  |
| 7    | Write §6, the alternatives dismissed with one reason each: a composition module, growing appshell, the template alone.                                                                                             | 11  | Three rows.                                     |
| 8    | Self-review the note against the preset note's own "what went wrong" list; fix what it catches.                                                                                                                    | 11  | The findings and fixes are listed in the note.  |
| 9    | Commit the note; put question Q1 to the owner with a one-paragraph recommendation; stop until the answer.                                                                                                          | 11  | The question is asked; no code is written.      |

### T18 preset UI leg: config, env, assemble, mount (90 min)

| Step | Action                                                                                                                                            | Min | Done when                                      |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------------------------- |
| 1    | Confirm the P1 route-registry row has landed in `preset/`; if it has not, stop and record the blocker instead of building on the un-adopted tree. | 12  | The check passes, or the task stops on record. |
| 2    | `config.go`: `UI *UIConfig` and the `UIConfig` fields exactly as the note's §2.                                                                   | 11  | The fields match the note.                     |
| 3    | `env.go`: the frozen const, the resolver line with the absent-means-off default, and the code-wins override.                                      | 11  | Same shape as the realtime leg.                |
| 4    | `preset.go`: the leg check and `mountUI`, which builds the shell and calls `shell.Mount(svc)`.                                                    | 11  | One call assembles and mounts.                 |
| 5    | Place the nonce, CSP and CSRF chain inside the leg ahead of consumer routes; check the order against the spine's middlewares.                     | 11  | The order is written in a comment-free test.   |
| 6    | `env_test.go` and `conflict_test.go`: absent, on, off, an invalid value, explicit code wins.                                                      | 11  | Five cases.                                    |
| 7    | README grammar table, `doc.go` grammar table, CHANGELOG `[Unreleased]`.                                                                           | 11  | Three documents say the same thing.            |
| 8    | Hermetic verify (`GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1`) and lint from `preset/`, logs to files.                          | 12  | Both green, logs in evidence.                  |

### T19 preset UI leg: appkit's contributors (90 min)

| Step | Action                                                                                                                                    | Min | Done when                                |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------------------- |
| 1    | Create `preset/uicontributors.go` with the `Name` and `Mount` shape of each contributor and a one-line contract per contributor.          | 12  | Four contributors declared.              |
| 2    | Health contributor: a page that links to the dashboard (respecting `NoDashboard`) and a header status pill from the probe's last verdict. | 11  | Pill and page render in a test.          |
| 3    | Endpoints contributor: when `Endpoints` is on, a page that lists the routes as an HTML table from the same registry data.                 | 11  | The table lists one planted route.       |
| 4    | Version and metrics pill in the sidebar footer slot.                                                                                      | 11  | Renders.                                 |
| 5    | Wire the contributors into `mountUI` through `builder.Contribute`, so every problem carries its owner's name.                             | 11  | A planted problem names its contributor. |
| 6    | Tests: each contributor alone and all together on a booted service; `TestPartialsScriptFree`.                                             | 11  | Green under `-race`.                     |
| 7    | `preset/example/main.go`: one UI page through the leg; record the example's line count.                                                   | 11  | The example stays under 40 lines.        |
| 8    | Lint from `preset/`; CHANGELOG entries; read the contributors' godoc as a consumer and cut what needs the note.                           | 12  | Zero findings.                           |

### T20 preset UI leg: integration E2E and docs (90 min)

| Step | Action                                                                                                                                                                                                           | Min | Done when                                  |
| ---- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------------ |
| 1    | Write the integration E2E: a preset service with the leg on; assert the document (frame, stylesheet link, nonce), an htmx partial (the region, script-free), the health page listed, the endpoints page when on. | 12  | Four assertions green.                     |
| 2    | Negative controls: the leg off gives a 404 through errorpages; an invalid `APPKIT_UI` value is a Rejection at `New`.                                                                                             | 11  | Two controls green.                        |
| 3    | Run the integration module hermetic (`GOWORK=off`); where a pin is not published yet, mark the test held until T21's re-pin.                                                                                     | 11  | Held tests are named in the evidence file. |
| 4    | Root README: an "add a UI" recipe of about ten lines under the start-here section.                                                                                                                               | 11  | Ten lines.                                 |
| 5    | FEATURES, the capabilities page and the module inventory text, each claiming only what a run proved.                                                                                                             | 11  | No claim without a run.                    |
| 6    | Compile the README recipe through the consumer script once the tag exists (held until T21).                                                                                                                      | 11  | Held or green.                             |
| 7    | Read the leg as a new user; cut every sentence that needs the design note to be understood.                                                                                                                      | 11  | The README stands alone.                   |
| 8    | Hermetic verify of every touched module and lint, one module at a time, logs to files.                                                                                                                           | 12  | Green.                                     |

### T21 preset v0.2.0 release train (45 min)

| Step | Action                                                                                                                                                                                            | Min | Done when                        |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | -------------------------------- |
| 1    | Date `preset/CHANGELOG.md` `[0.2.0] - <date>`; a new leg is a minor.                                                                                                                              | 11  | The section exists and is dated. |
| 2    | API-break check: `go doc -all` at v0.1.2 against the tree, additions only; save both.                                                                                                             | 11  | Additions only, in evidence.     |
| 3    | Tag and run `./scripts/pre-tag-checks.sh preset/v0.2.0` to a log file; read the file.                                                                                                             | 11  | Green.                           |
| 4    | `./scripts/tag-module.sh` tail; then the claims (FEATURES, the latest-version sentence), the consumer heads-up through `verify-before-filing`, and the template stamp bump (the standing ritual). | 12  | Claims after the tag.            |

### T22 The nextd conformance ask (30 min)

| Step | Action                                                                                                                                                                | Min | Done when                                      |
| ---- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------- | --- | ---------------------------------------------- |
| 1    | Re-read nextd's `ui/` and `scripts/ui-css.sh` as they stand (another session owns that tree; read only).                                                              | 10  | The current state is quoted with line numbers. |
| 2    | Write the outgoing ask: three rows (the stylesheet layout and `tc css check` in its verify gate; the guards chapter; a templ drift leg), each with its evidence line. | 10  | Three rows, three evidence lines.              |
| 3    | Apply `verify-before-filing`; place the ask for the owner or nextd's next session, since landing it there is theirs; index it.                                        | 10  | Indexed.                                       |

### T23 Living docs and the TODO rows (60 min)

| Step | Action                                                                                                                                                                                     | Min | Done when                 |
| ---- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | --- | ------------------------- |
| 1    | Draft the TODO rows this plan opens that no row owns: the companion-inventory follow-ups, the templ lockstep tax, the confirm-dialog ask, the two-servers doc ask, the Tailwind minor pin. | 12  | A candidate file per row. |
| 2    | `docs-gates freshness . --pre-flight` each candidate line and all of them together; reword until nothing would drift.                                                                      | 12  | No WOULD-DRIFT line.      |
| 3    | Land the rows byte-exact; run `--land-parity`.                                                                                                                                             | 12  | Parity holds.             |
| 4    | FEATURES rows for what shipped; the agent notes: the appshell bullet gains the stylesheet sentence and the skill pointer, depth goes to the module-details file; stay under 220 lines.     | 12  | The size gate passes.     |
| 5    | ROADMAP: the CSS-token adoption idea points at the chapter; the domain language gains "class inventory" if T09 shipped; run the routed-destinations and status-index guards.               | 12  | Both guards green.        |

### T24 Plan close-out (45 min)

| Step | Action                                                                                                        | Min | Done when                             |
| ---- | ------------------------------------------------------------------------------------------------------------- | --- | ------------------------------------- |
| 1    | Fill section 10 with a verdict and its evidence for every task.                                               | 11  | Twenty-four rows with a verdict.      |
| 2    | Session-close ritual: CI green on the final pushed commit and a live run for every new job or leg.            | 11  | The run identifier is on record.      |
| 3    | Write the status report under `docs/status/`, index it, run the status-index and routed-destinations scripts. | 12  | Both green.                           |
| 4    | Strike or re-route this plan's rows in `TODO_LIST.md` per what shipped.                                       | 11  | No row claims work that did not land. |

## 8. Verification battery

Never pipe a guard's output; write it to a file under the evidence directory and read the file.

| What                   | Command                                                                                                                                                       | Proves   |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- |
| The recipe compiles    | `scripts/verify-consumer.sh github.com/larsartmann/go-appkit/appshell@<tag> --allow <modules> scripts/consumer-snippets/appshell.go`                          | SC1      |
| The stylesheet path    | `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check` in a scratch consumer                                                      | SC2      |
| appshell unchanged     | `cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` and the `go doc -all` diff against v0.1.0                                       | SC6      |
| The template           | its probe script and the dogfood steps of T15, timed                                                                                                          | SC3, SC4 |
| The preset leg         | `cd preset && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1`; `cd integration && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` | the leg  |
| The skill              | its link test from the module that hosts it                                                                                                                   | SC1      |
| This plan's references | `./scripts/check-routed-destinations.sh` with this file as an argument; `docs-gates freshness . --pre-flight` for every candidate TODO line                   | the docs |

## 9. Decisions, owner gates, follow-ups

### 9.1 Owner questions

| #  | Question                                                                                                                                                  | Recommendation                                                                                               |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| Q1 | When does the preset UI leg start (the standing decision of `TODO_LIST.md:57`): after the template dogfood (T15), or after the browser-history migration? | After T15. The template is the proven implementation the leg ports, and it lands weeks before any migration. |
| Q2 | Do the two outgoing asks (BuildFlow in T16, nextd in T22) get filed by you, or handed to the sessions that own those repositories?                        | Hand them over as written; filing stays your act.                                                            |
| Q3 | Is `appshell` the right name for the skill, in this repository's `.agents/skills/` with its fan-out link?                                                 | Yes: it is the module's name, and the templ-components and cqrs-htmx skills follow the same rule.            |
| Q4 | May the appshell v1 gate be written as a trigger now: two migrations shipped on appshell and two consecutive tags without a contract change?              | Write it in the agent notes at T23; decide the tag when the trigger fires.                                   |
| Q5 | Does anything change for LAN and mobile UIs before the auth-bridge gate (`TODO_LIST.md:169`)?                                                             | No. Loopback-only stays the default; passkeys wait for the gate.                                             |

### 9.2 Follow-ups, deliberately not built

| Follow-up                                                                            | Trigger                                                                          | Owner               |
| ------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------- | ------------------- |
| The migration train: browser-history, CV, bank-sync, dnsblockd, webphone             | The owner's go; its own plan                                                     | go-appkit, each app |
| The five PROPOSED appshell contract rows                                             | The first migration that cannot work around one (then design note v5 and v0.2.0) | go-appkit           |
| templ-components issues 108, 105 and 107 (Datastar self-host, htmx move, icon alias) | Upstream; filed                                                                  | templ-components    |
| A generic confirm-dialog component                                                   | The second project that needs a confirmation that is not a delete                | templ-components    |
| A templ lockstep policy for library releases; `tc doctor` naming a Tailwind minor    | The next templ bump inside the library                                           | templ-components    |
| Two servers in one daemon, documented with the READY ordering                        | nextd's UI landing                                                               | go-daemon           |
| A one-call nonce and CSP chain in `security`                                         | The preset leg's second consumer, or the first non-preset appkit UI              | go-appkit           |
| A second listener on the core `Service`                                              | An appkit-hosted daemon that needs a socket API beside a browser UI              | go-appkit           |
| `dashboardui` for state-only daemons                                                 | An owner ask; it cannot mount without an event source (F24)                      | cqrs-htmx           |
| Passkeys and login for LAN and mobile UIs                                            | The auth-bridge owner gate                                                       | owner               |
| The cqrs-htmx `adminui` frame seam (issue 50)                                        | Upstream; filed                                                                  | cqrs-htmx           |
| The 47 repositories that fail `tc css check` today                                   | The BuildFlow step landing; then a conformance pass per repository               | BuildFlow, each app |
| A live-UX battery beyond recipes (reconnect refetch, a last-updated clock)           | The second live UI                                                               | go-appkit           |
| appshell v1                                                                          | The criteria of Q4                                                               | owner               |

### 9.3 Landing rule for the rows of T23

One row per follow-up that has no row, each pre-flighted; a pointer row for this plan; nothing lands
before its evidence exists. If a line cannot be landed without drifting an older report, it is reworded,
not forced.

## 10. Execution log

Verdicts as of 2026-12-19 (the eighth session's close-out; evidence pointers are verifiable artifacts).

| ID  | State       | Evidence                                                                                                                                                                                                                    |
| --- | ----------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| T01 | done        | The plan's own sections 2-3 (the survey they record); the 2026-12-04 spikes (note §11).                                                                                                                                     |
| T02 | done        | appshell/v0.1.0 cut 2026-12-07 (16 source files, 86 tests; the AGENTS release-state bullet).                                                                                                                                |
| T03 | done        | appshell/v0.1.1 (2026-12-09): README chapters, class inventory, the skill, the router; AGENTS bullet.                                                                                                                       |
| T04 | done        | The skill's five references + link tests (`skill_refs_test.go`); triggering eval open (FEATURES row).                                                                                                                       |
| T05 | done        | `stack-selection` drift check passes; the STACK.md wiring recorded in the appshell bullet.                                                                                                                                  |
| T06 | done        | The host recipe lives in the skill's css-delivery chapter + the preset README; the template recipe shipped with the template repo's ui/ package.                                                                            |
| T07 | done        | The demo shell + stylesheet (T10's commit `cac11b28`; the scan exclusion `82d2f0cb`).                                                                                                                                       |
| T08 | done        | `references/css-delivery.md` (decision tree, bump procedure, the two caveats); PR 112 carries the companion inventories.                                                                                                    |
| T09 | done        | The inventory + freshness test shipped in appshell/v0.1.1; the consumer half (`tc css sync`) waits for the templ-components release (Q3).                                                                                   |
| T10 | done        | Commit `cac11b28` + the demo stylesheet scan exclusion `82d2f0cb` (seventh report; the ritual VERDICT PASS at `82d2f0cb`).                                                                                                  |
| T11 | done*       | templ-components PR [#112](https://github.com/LarsArtmann/templ-components/pull/112) fully green on `5e8fe7bc` (11 pass / 0 fail); the * is the owner's merge + Q3 release cut.                                             |
| T12 | done        | The preset README's five-switch grammar + UI leg section (T18's train); the contributors paragraph added this session.                                                                                                      |
| T13 | not started | The template's ui/ package (the seventh + sibling reports' open list).                                                                                                                                                      |
| T14 | not started | The release itself is the owner's.                                                                                                                                                                                          |
| T15 | not started | Same train as T13.                                                                                                                                                                                                          |
| T16 | done        | The seventh report's done list.                                                                                                                                                                                             |
| T17 | done        | The seventh report's done list.                                                                                                                                                                                             |
| T18 | done        | The seventh report §T18 (three test files green, the README grammar, doc.go, CHANGELOG).                                                                                                                                    |
| T19 | done        | The 798-line test file green (38 RUN/PASS), battery race 31.8s lint 0, the example boots framed (`r12-example-boot.log`).                                                                                                   |
| T20 | done        | The E2E landed and green through the PUBLISHED tag (`integration/preset_ui_e2e_test.go`, four assertions + two controls), root README recipe, FEATURES/CAPABILITIES claims, the held-test rule satisfied by the T21 re-pin. |
| T21 | done        | preset/v0.2.0 on origin (proxy-served), master carried the claims in the same push (26 claims green); heads-ups cqrs-htmx#54 + PapDashboard#15; the template stamp + probe green.                                           |
| T22 | done        | The canonical ask `docs/feedback/outgoing/2026-12-09_nextd-webui-conformance-ask.md` (line-verified) + the 2026-12-19 addendum (the folded parallel draft; filing is the owner's).                                          |
| T23 | done        | Three rows landed in TODO_LIST P3 with land-parity; the confirm-dialog ask routed to this plan's ledger (the `confirm` token sits at the DF bar); the claims + inventory updated.                                           |
| T24 | done        | This table; the final status report + index row; the CI verdict on the final pushed commit is on record in the report.                                                                                                      |

## 8. Verification battery

Never pipe a guard's output; write it to a file under the evidence directory and read the file.

| What                   | Command                                                                                                                                                       | Proves   |
| ---------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------- |
| The recipe compiles    | `scripts/verify-consumer.sh github.com/larsartmann/go-appkit/appshell@<tag> --allow <modules> scripts/consumer-snippets/appshell.go`                          | SC1      |
| The stylesheet path    | `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check` in a scratch consumer                                                      | SC2      |
| appshell unchanged     | `cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` and the `go doc -all` diff against v0.1.0                                       | SC6      |
| The template           | its probe script and the dogfood steps of T15, timed                                                                                                          | SC3, SC4 |
| The preset leg         | `cd preset && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1`; `cd integration && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1` | the leg  |
| The skill              | its link test from the module that hosts it                                                                                                                   | SC1      |
| This plan's references | `./scripts/check-routed-destinations.sh` with this file as an argument; `docs-gates freshness . --pre-flight` for every candidate TODO line                   | the docs |

## 9. Decisions, owner gates, follow-ups

### 9.1 Owner questions

| #  | Question                                                                                                                                                  | Recommendation                                                                                               |
| -- | --------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------ |
| Q1 | When does the preset UI leg start (the standing decision of `TODO_LIST.md:57`): after the template dogfood (T15), or after the browser-history migration? | After T15. The template is the proven implementation the leg ports, and it lands weeks before any migration. |
| Q2 | Do the two outgoing asks (BuildFlow in T16, nextd in T22) get filed by you, or handed to the sessions that own those repositories?                        | Hand them over as written; filing stays your act.                                                            |
| Q3 | Is `appshell` the right name for the skill, in this repository's `.agents/skills/` with its fan-out link?                                                 | Yes: it is the module's name, and the templ-components and cqrs-htmx skills follow the same rule.            |
| Q4 | May the appshell v1 gate be written as a trigger now: two migrations shipped on appshell and two consecutive tags without a contract change?              | Write it in the agent notes at T23; decide the tag when the trigger fires.                                   |
| Q5 | Does anything change for LAN and mobile UIs before the auth-bridge gate (`TODO_LIST.md:169`)?                                                             | No. Loopback-only stays the default; passkeys wait for the gate.                                             |

### 9.2 Follow-ups, deliberately not built

| Follow-up                                                                            | Trigger                                                                          | Owner               |
| ------------------------------------------------------------------------------------ | -------------------------------------------------------------------------------- | ------------------- |
| The migration train: browser-history, CV, bank-sync, dnsblockd, webphone             | The owner's go; its own plan                                                     | go-appkit, each app |
| The five PROPOSED appshell contract rows                                             | The first migration that cannot work around one (then design note v5 and v0.2.0) | go-appkit           |
| templ-components issues 108, 105 and 107 (Datastar self-host, htmx move, icon alias) | Upstream; filed                                                                  | templ-components    |
| A generic confirm-dialog component                                                   | The second project that needs a confirmation that is not a delete                | templ-components    |
| A templ lockstep policy for library releases; `tc doctor` naming a Tailwind minor    | The next templ bump inside the library                                           | templ-components    |
| Two servers in one daemon, documented with the READY ordering                        | nextd's UI landing                                                               | go-daemon           |
| A one-call nonce and CSP chain in `security`                                         | The preset leg's second consumer, or the first non-preset appkit UI              | go-appkit           |
| A second listener on the core `Service`                                              | An appkit-hosted daemon that needs a socket API beside a browser UI              | go-appkit           |
| `dashboardui` for state-only daemons                                                 | An owner ask; it cannot mount without an event source (F24)                      | cqrs-htmx           |
| Passkeys and login for LAN and mobile UIs                                            | The auth-bridge owner gate                                                       | owner               |
| The cqrs-htmx `adminui` frame seam (issue 50)                                        | Upstream; filed                                                                  | cqrs-htmx           |
| The 47 repositories that fail `tc css check` today                                   | The BuildFlow step landing; then a conformance pass per repository               | BuildFlow, each app |
| A live-UX battery beyond recipes (reconnect refetch, a last-updated clock)           | The second live UI                                                               | go-appkit           |
| appshell v1                                                                          | The criteria of Q4                                                               | owner               |

### 9.3 Landing rule for the rows of T23

One row per follow-up that has no row, each pre-flighted; a pointer row for this plan; nothing lands
before its evidence exists. If a line cannot be landed without drifting an older report, it is reworded,
not forced.

## 10. Execution log

| ID  | State       | Evidence |
| --- | ----------- | -------- |
| T01 | not started |          |
| T02 | not started |          |
| T03 | not started |          |
| T04 | not started |          |
| T05 | not started |          |
| T06 | not started |          |
| T07 | not started |          |
| T08 | not started |          |
| T09 | not started |          |
| T10 | not started |          |
| T11 | not started |          |
| T12 | not started |          |
| T13 | not started |          |
| T14 | not started |          |
| T15 | not started |          |
| T16 | not started |          |
| T17 | not started |          |
| T18 | not started |          |
| T19 | not started |          |
| T20 | not started |          |
| T21 | not started |          |
| T22 | not started |          |
| T23 | not started |          |
| T24 | not started |          |

## 11. Errata

None yet.
