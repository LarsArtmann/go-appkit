# Roadmap — go-appkit

> Long-term direction and raw ideas not yet refined into actionable tasks.
> Bounded, short-to-mid-term work lives in [TODO_LIST.md](TODO_LIST.md).
> Point-in-time plans and research live in `docs/planning/`.

**Updated:** 2026-12-23 (front door re-fronted — the root README now leads with `preset`; the root module is the **lifecycle module** in every living doc, "core" is retired as its name; an open owner decision on moving the module to `go-appkit/<name>` opened below) — prior 2026-11-21 (SUPERB v17 T12 — divergence stances for the four nsfw-classifier blockers ruled; T6/T7 shipped the listener + log-handler seams the same day) — prior 2026-11-21 (docs-health verify pass — Raw ideas de-staled: the shipped `httpx` and `config`/F1 rows reworded to SHIPPED facts; only the B8 route-seam idea and F4 hot-reload remain as ideas) — prior: 2026-11-13 (docs-health pass — module-bay list current at 14 released modules; httpx shipped B1-B9 minus the H8-gated pair; W3 complete, W4-W5 routed) — prior: 2026-11-02 (httputil#41 `NewServerListener` SHIPPED upstream — composition + lifecycle TLS unblocked; see the v1.0.0 section)

## North star

A batteries-included SDK for the larsartmann Go ecosystem: when a family
service needs a security posture, an SSE contract, a worker loop, or a SQLite
lease, the answer is `go get github.com/larsartmann/go-appkit/<module>` — not a
fresh 400-LOC hand-roll. "Batteries included" never means a fat center: the
lifecycle module stays a thin, stable HTTP service lifecycle; capability
arrives as opt-in,
independently versioned satellite modules.

The module bay is built (cqrs, realtime, otel, health, flightrecorder,
flightrecorderhealth, errorpages, docs, security, httpx, config, systemd,
preset, appshell — 15 released modules plus the unreleased integration suite).
Filling it is demand-driven — the canonical demand analysis and per-battery
specs live in `docs/feedback/processed/2026-09-04_batteries-included-sdk-gap-analysis.md`
(waves W1–W3 shipped — B6/B8 remain H8-owner-gated; W4–W5 are routed into
TODO_LIST; this file holds the direction, not the tasks).

**Composition-mission program (OWNER RULING 2026-11-03):** the mission is
"make it easy for my apps to smartly use all my libs together" — family-lib
batteries are IN-SCOPE, demand-gating them contradicts the repo's purpose.
All W3-W5 batteries are blanket-promoted to planned work (sequencing lives
in TODO_LIST). The `httpx` handler-DX module SHIPPED (B1-B9 except the
H8-gated B6/B8; B5 content negotiation built on go-codec) — the remaining
structural ideas are the W4/W5 batteries and the auth-bridge decision (both
owner-gated, TODO_LIST). Server-Timing
now ships in the lifecycle module's default stack with a `ServerTiming *bool` knob —
framework-measured app phases are unservable (stamp-on-commit contract);
sub-phases are handler-side via the request collector.

## v1.0.0 (lifecycle module)

The lifecycle module's stability contract. The working exit-criteria draft lives at
`docs/planning/core-v1-exit-criteria.md` (hard criteria: mechanical API-break
check wired into the release ritual, consumer count, docs and telemetry
posture). v1-shaped additions already shipped: `OuterMiddlewares`,
`ShutdownHooks`, `DrainHooks`, the sentinel registry (`NoTimeout`, `NoDrainDelay`),
the metrics/version/testkit surface (v0.5.0).

Open questions on the way there (deliberate USER GATES, not tasks — full
context: TODO_LIST footer and `docs/status/archived/2026-09-17_14-22_setup-usage-verification-and-agentsmd-drift-fix.md` §g):

- ~~The httputil listener-injection API (`NewServerListener`) go/no-go~~
  RESOLVED — SHIPPED upstream 2026-10-25: httputil v1.7.0 carries
  `NewServerListener(ln, cfg, handler)` (closes
  [httputil#41](https://github.com/LarsArtmann/httputil/issues/41)). Both the
  composition refactor and lifecycle TLS are UNBLOCKED; the spike verdict doc
  carries the 2026-10-25 update banner and the work is the TODO_LIST P2
  composition row.
- ~~Whether to file the two ready upstream asks (go-sse `ReplayFiltered`,
  httputil Logging request-context).~~ RESOLVED 2026-10-13: `ReplayFiltered`
  already exists upstream (no ask); `LoggingFromContext` covers the
  request-context completion line (wired appkit-side in otel v0.3.0).
- ~~Pin philosophy for `integration/` (LATEST-only vs mirroring setup),
  cross-repo tracking posture, and where release-state pins live
  long-term.~~ RESOLVED: LATEST-only, enforced by the `documentedPins`
  fixture + `check-pin-drift.sh` (cross-repo legs since 2026-09-28);
  consumer claims guarded by `check-consumer-claims.sh` (2026-10-12).

## Ecosystem adoption (reverse direction)

The growth pattern that works: OTHER repos adopt appkit as their host layer —
appkit never grows application-shaped code.

- **cqrs-htmx `setup`** — reference consumer; ADR-001 decided, `RunWithAppkit`
  SHIPPED (drives an appkit Service; the Metrics/Version threading (M4)
  shipped in setup/v4.14.2 and rides every newer tag — AGENTS Release State
  owns the version truth); the `Bundle.Run`/`RunHandler` internals flip and
  the v5-window revisit remain on their side.
- **PapDashboard** — recommended reverse adoption (their repo); researched
  2026-09-04, door held open in TODO_LIST P3. First concrete lifecycle-TLS
  feature request if they keep app-level TLS.
- **go-plugin-mvp (Kernovia)** — same pattern recommended; pre-1.0, gated on
  their license/rename decisions (`docs/planning/2026-09-04_cordis-and-go-plugin-mvp-integration.md`).
- **cordis bridge module** — trigger-gated NOT NOW (`go/v0.1.0` tagged
  2026-09-16 = trigger 1 of 3 met; zero consumer demand, lifecycle v1 criteria
  pending).

## Divergence stances (the four nsfw-classifier blockers, ruled 2026-11-21)

nsfw-classifier's re-verification (`/home/lars/projects/nsfw-classifier/docs/review/libs/go-appkit.md`)
keeps non-adoption on four blockers; each now has a stance instead of a
calcified keep-out:

1. **DI-injected listener — SHIPPED 2026-11-21.** `ServiceConfig.Listener`
   (pre-bound listener: unix sockets, socket activation; design note:
   `docs/planning/2026-11-21_listener-injection-seam-design-note.md`) closes
   blocker ① and fires their recorded revisit trigger ("appkit adopting
   listener injection") — the flip is now TAKEABLE on their side.
2. **Error model (samber/oops vs go-error-family) — DECLINED with reason.**
   appkit's classification IS go-error-family everywhere (fleet convention);
   a second error model inside the framework is a split brain. nsfw-classifier
   keeps oops as THEIR lane; the lanes do not overlap (appkit never imports
   oops) and that is the stable end state.
3. **Metrics posture (zero-dep LAN JSON vs opt-in Prometheus + auth) —
   ACCEPTED as divergent.** The LAN-JSON shape stays consumer-side; appkit's
   opt-in Prometheus surface (auth mandatory by default) remains the framework
   posture. No second metrics surface absent a second consumer asking.
4. **Logger lane (charm.land/log/v2 vs charmbracelet/log v1) — SEAM SHIPPED,
   default owner-gated.** `ServiceConfig.LogHandler` (same train) accepts any
   `slog.Handler`, so a v2-lane or plain-slog service is one line away; the
   DEFAULT lane flip follows the census trigger in
   `docs/planning/2026-11-21_fleet-log-lane-owner-memo.md`.

## Undecided (to weigh before a decide-by date; nothing committed)

### OWNER DECISION, open since 2026-12-23 — move the lifecycle module out of the bare import path

**The idea.** Today the root module owns the framework's own import path:
`github.com/larsartmann/go-appkit` is the lifecycle module (package `appkit`,
bare `vX.Y.Z` tags) and every other module sits under it (`go-appkit/preset`,
`go-appkit/cqrs`, ...). The idea on the table: move the lifecycle module to
`github.com/larsartmann/go-appkit/<name>` like its siblings, and leave the bare
path to a final tag that carries a deprecation pointer.

**Why it is on the table (owner, 2026-12-22).** The owner dislikes the name
"core" and is unsure about the root import: "I feel like that makes people not
use the submodules." The part borrows the whole's name: the lowest
layer reads as THE framework, although `preset` is the recommended entry and
the composition mission ("make it easy for my apps to smartly use all my libs
together", 2026-11-03) lives one level up. pkg.go.dev shows the lifecycle
module as the framework's landing page.

**What the adoption data says (2026-12-24, `project-dependency-graph who-uses
"go-appkit*"`, indirect consumers included).** The path by itself does not
suppress submodule use. Of the 47 consumers of the root module (18 direct, 29
indirect), 13 of the 18 direct also import a submodule; 20 repos import a
submodule directly, 7 of them without the root; 22 apps get the root only
through cqrs-htmx, and only summit-planner among them imports a submodule
directly. The direct consumers that stop at the root are
Rolls-Royce-mtuGoHelpCenter-golang, bimi-lens,
cqrs-htmx, google-domain-detector and legal-graph-ai-system. A move alters
the signal, not an observed habit.

**What it would cost.** An import-line edit in the 18 direct repos (a `type X =
Y` line keeps every identifier, so no call site changes) and new tags; a new
tag shape `<name>/vX.Y.Z` for the module those repos pin; and a new home for
every rule that treats the root go.mod as special: its `go` directive is the
published floor by charter (`scripts/check-go-directives.sh`), the tag grammar
and module maps of the guards (pin-drift, features-claims, push-order,
foreign-tags, workspace-charter, module-inventory) map `.` to the bare tag
shape, and the lint configs that name the root package
(`.go-structure-linter.yaml`'s root-package exclusion, the root golangci
config's depguard allowlist). In this repository only `preset` and `systemd`
import the lifecycle package outside examples and tests.

**Name options.** `lifecycle` (the term the prose uses since 2026-12-23; it
reads without a stutter: `lifecycle.NewService`, `lifecycle.Hook`) over
`service` (collides with the generic word every doc already uses).

**Rejected alternative.** Making the bare path the composition (the `preset`
spine under `go-appkit`): it hijacks the version stream 18 repos pin and
breaks the rule that no module requires an unreleased sibling.

**Decide by.** Before the lifecycle module's v1.0.0: until then the move is
one import-line edit per consumer, after it a breaking change.

## Raw ideas (unrefined, no commitment)

- Per-route sampling/verbosity override for logs+traces (Stalwart
  `EventTracingLevel` analog). (The observability umbrella itself SHIPPED
  2026-09-16 as `docs/TELEMETRY.md`.)
- Route-cardinality fuzz guard: 10k distinct request paths must produce a
  bounded metric series (double-relevant after the pattern-propagation
  regression).
- Route metadata → docs live feed: generated docs that cannot drift from
  routes (B8; requires the lifecycle route-registration seam, owner-gated — the
  `httputil/endpoints` registry is the in-family candidate noted in
  AGENTS). The `httpx` module itself SHIPPED (v0.1.0 + v0.2.0: B1/B2/B9,
  B3/B4/B5/B7); B6/B8 remain H8-owner-gated (tracked in TODO_LIST).
- Config hot-reload (fsnotify watch with validate-gate → atomic swap) —
  F4; static loading SHIPPED as the `config` module (`Load[T]`, koanf
  declined per its design note). Hot-reload stays demand-gated on a
  consumer with runtime config needs.
- `worker` supervisor + typed pool, `sqlite` ops kit, `polite` outbound
  client, `do` bridge — W4; each is a standalone-module candidate with a
  port-from source in the battery spec.
- errorpages rendering `trace_id` when a span is active; flightrecorder
  linking the snapshot file to the active span (support-handoff UX). The
  baggage correlation-ID helpers and the outbound-client span transport
  (`appkitotel.Transport()`) SHIPPED in otel v0.3.0 (2026-10-18) — rows
  retired from this roadmap.
- Multi-instance realtime: external-bus driver story (NATS/Redis) behind the
  Hub, if a consumer actually scales out.
- Multi-recorder coordination ADR: one `fr.Recorder` serving the HTTP
  middleware + projection host + health triggers in one process (the READMEs
  claim it works; an ADR should own the contract; pairs with the
  go-health aggregate trigger below — both gate on the same multi-surface
  demand signal).
- cqrs ops/recipes backlog ported from the 2026-09-04 deep-dive brainstorm:
  CBOR→JSON transcode helper decision for SSE raw-payload consumers; one
  shared `fr.Recorder` demo across HTTP middleware + projections; DLQ admin
  and dead-letter-age alerting recipes; SnapshotStore/ReadModels accessor
  examples (Bundle-reachable, undocumented).
- Example-app and ops gaps from the 2026-09-04 SUPERB plan:
  errorpages+cqrs composition example (F44 — one cqrs/ES app serving
  classified error pages) and a per-projection readiness helper (F27,
  demand-gated — surface cqrs projection staleness as a go-health probe).
- go-health aggregate/federation adoption (evaluated 2026-09-20, plan T25;
  re-checked 2026-10-12 and re-baselined 2026-11-02: the health module now
  pins go-health v0.8.1 (health v0.3.0), so the old "v0.3.0 floor gate" is
  long resolved — the idea remains demand-gated, unchanged): `aggregate` merges N in-process probes into one
  go-health-compatible surface (passive, zero goroutines, "name/check"
  namespacing) — natural appkit composition is a `MountAggregate`-style
  handle next to `appkithealth.New` so a service running several surfaces
  (module probe + cqrs projection readiness + subsystem probes) can serve
  ONE /readyz; `federation` rolls up REMOTE go-health HTTP documents (5s
  fetch timeout, 1MiB cap) — that is fleet/ops-plane material, not a
  framework concern. Neither ships now: no consumer demand signal yet.
  Trigger: a real consumer needs single-endpoint multi-surface readiness →
  wrap aggregate in a Mounted-compatible handle (health module stays
  injector-free).

- Fleet tooling patterns (harvested 2026-10-13 from the 15-53 §f45 extras):
  workspace-exclusion convention (go.work member exclusions declared via
  tool config, not folklore — the BuildFlow#46 class, fleet-wide);
  per-tool config schema docs (`.buildflow.yml`, `.jscpd.json` — the
  dead-exhaustruct-block class argues for documented schemas); charter
  guard as a library (`check-workspace-charter.sh` is a per-repo copy —
  extract once it drifts between repos).
- Cross-repo follow-through (external, watch-only): quick fleet sweep for
  go-work-sync re-adds in sibling repos (leak #8's mutator was fleet-wide
  tooling, pre-#46); buildflow-skill PR documenting the `.jscpd.json`
  convention + the go-work-sync/charter caveat + the 2026-10-12
  verification-status rows.
- BuildFlow-repo link-check config: lychee excludes for archived
  dependency-diagram trees (`docs/library-analysis/archive`) so the link
  checker stops re-walking settled diagrams.
- appshell (the UI composition shell: shipped as `appshell/v0.1.0` on 2026-12-07 at design note v4.2, see `appshell/README.md`): raw
  ideas from the 2026-12-04 spikes, not commitments: re-check the
  page-scoped-regions trigger once another module must add a tile to a
  page; reconsider a reverse-route table (plugmarket's `routes.Links`); an
  adoption note for the library shell's CSS tokens (`--tc-sidebar-*`,
  `--tc-header-*`); a check for canonical icon names in apps that adopt the
  shell; a performance baseline against the hand shells at module time; a
  "framed handlers" E2E in the integration module after the first tag;
  consumer-side library pin bumps (v1.27.2 to v1.28.0 cost two apps zero
  fixes); per-page and query-value detectors at note v4. Source: `docs/status/2026-12-04_17-45_appshell-design-v3.2-three-spikes-green-hung-writer-and-usage-wall-status-and-next-36.md`
  §f items 29 to 36.
- appshell migration train (design note section 8): browser-history first (served pages, the cookie theme), then CV (`NavBoost`, the lock state), bank-sync (framed handlers, the kiosk policy), dnsblockd (a second, script-free shell) and webphone (`CSPNoInline`, `ThemePreload`, `NavPartialSwap`); each proves one policy surface. After the first tag: the preset leg (one-call assembly with appkit's own contributors) and the integration E2E legs that pin published tags.
- Open question, the identity-external shell of cqrs-htmx (repo: cqrs-htmx; routed 2026-12-10 from `docs/status/2026-11-27_11-53_SUPERB-native-query-log-third-session-status-and-next-50.md` §f item 28): `DisableService` mounts no tracking and rejects `TrackingSink` and `TrackingBackend` with the do-it-yourself recipe, because ADR-0054 keeps the shell free of the session stack (plan of record, section 9.5, row T17). Keep that, or should the shell mount tracking behind an identity seam of its own? The owner's answer to question 3 of that report is not on record.
