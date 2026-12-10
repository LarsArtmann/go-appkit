# appkit/preset, the UI leg: design note (SUPERB UI/UX onramp, T17)

**Created:** 2026-12-09 · **Status:** v1, WRITTEN BEFORE ITS PROOF (section 9, question Q1) · **Plan:**
`docs/planning/2026-12-09_00-33_SUPERB-ui-ux-onramp.md`, tasks T17 to T21 (`:265-269`) · **Parent:**
`docs/planning/2026-11-06_appkit-preset-design-note.md`, whose frozen grammar (its section 2) lets a
new leg in only through a minor-version design note · **Provenance:** every line number was re-read
at 22:35 CET on 2026-12-09 in the tree of `17dfd4e63`; a source outside the repository names its
module and version. No test, build or service was run: every claim is read from source.

One call gives a preset service a framed UI. With `APPKIT_UI=on`, `preset.New` builds the appshell
shell with appkit's own pages, runs the consumer's contributors, mounts every page through
`Service.Handle` and places the nonce, CSP and CSRF chain. The leg composes what `appshell`, core and
`security` already ship and adds no symbol to any of them (decision D1, plan `:133`).

## 1. Problem and evidence

A preset service gets a UI today only by leaving the preset. The appshell recipe is written out
chapter by chapter (`appshell/README.md:15-605`), and the preset offers no place to run its steps.

| #  | Fact                                                                                                                                                                                                  | Where read                                                                                       |
| -- | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| E1 | The recipe's nonce and policy middleware goes into `ServiceConfig.ExtraMiddlewares`. `preset.Config` has no middleware field; `New` builds the `ServiceConfig` itself.                                | `appshell/README.md:472-475`; `preset/config.go:30-83`; `preset/preset.go:56-88`                 |
| E2 | The recipe's CSRF guard is one value wrapped around every mutating handler and, through `Config.Wrap`, around the pages. A preset consumer owns neither the chain nor the shell's `Config`.           | `appshell/README.md:477-485`, `:503-512`, `:515-519`                                             |
| E3 | `shell.Mount(svc)` has been possible since core v0.14.0 published `Service.Handle`, the one method `appshell.Router` asks for. Nothing under `preset/` names appshell; the backlog's leg (2) is open. | `appshell/README.md:59-61`; `appshell/appshell.go:130-134`; `routes.go:19-26`; `TODO_LIST.md:68` |
| E4 | The grammar is frozen: a new leg needs a minor-version design note. This note is it.                                                                                                                  | preset note `:59-60`; plan `:82-83` (F18, F19)                                                   |
| E5 | appkit has the guard pieces and no one call; five fleet apps carry five CSRF wirings.                                                                                                                 | plan `:89` (F25); `security/csp_nonce.go:18-44`; `security/csrf.go:25-39`                        |
| E6 | The service template is the hand-built implementation the leg ports (decision D4). Its three tasks run in another repository, which this note did not read.                                           | plan `:136`, `:415-451`                                                                          |

## 2. The grammar: a fifth switch

| Switch              | Type     | Values                       | Absent                                    | Invalid           |
| ------------------- | -------- | ---------------------------- | ----------------------------------------- | ----------------- |
| `APPKIT_OTEL`       | tri-bool | `on`, `off`                  | **off** (zero otel activity)              | Rejection at boot |
| `APPKIT_REALTIME`   | tri-bool | `on`, `off`                  | **off**                                   | Rejection at boot |
| `APPKIT_ERRORPAGES` | tri-bool | `on`, `off`                  | **on** (spine member)                     | Rejection at boot |
| `APPKIT_SECURITY`   | enum     | `none`, `standard`, `strict` | **none** (nothing silently joins a stack) | Rejection at boot |
| `APPKIT_UI`         | tri-bool | `on`, `off`                  | **off** (no page joins unasked)           | Rejection at boot |

The first four rows are the frozen four, copied (preset note `:46-49`). The fifth is the new leg.
The parent's rules (preset note `:51-61`) apply to it unchanged:

1. **Explicit code wins over env, both directions.** `Config.UI *UIConfig`: nil means `APPKIT_UI`
   decides, through `triBool(envUI, false)`; non-nil means `UIConfig.Enabled` decides and the env var
   is ignored. That is the realtime leg line for line (`preset/env.go:82-88`); the const joins the
   frozen block (`preset/env.go:10-16`). Absent is off.
2. **Invalid is the shared Rejection.** `triBool` answers `preset.env_invalid` with
   `invalid APPKIT_UI="banana": want on|off` (`preset/env.go:21-37`) before any listener binds
   (`preset/preset.go:38-41`). Values stay case-sensitive and untrimmed (preset note `:61`).
3. **Five switches, frozen again.** Pages, themes and runtimes are `UIConfig` fields, never switches.

```go
// UIConfig controls the UI leg: Enabled plus the zero value composes appshell's
// defaults; each pointer field is an override, and nil means the leg's default.
type UIConfig struct {
	Enabled      bool
	Contributors []appshell.Contributor // run through builder.Contribute in slice order
	Title        string                 // document-title suffix; empty leaves appshell's behavior
	Brand        string                 // text at the top of the sidebar; empty leaves none
	Shell        *appshell.Config       // the axes and hooks to start from; nil is the zero Config
	NoCSRF       bool                   // removes the guard from the chain
	CSRF         *httputil.CSRFConfig   // the guard's config; nil is {Secure: true}
}
```

Field decisions:

- **A slice of `appshell.Contributor`, not a callback on the builder.** `Contribute` records under
  `contributor.Name()` (`appshell/builder.go:98-116`), so a bad pattern reads `billing: pattern: ...`
  in the one `Build` error; a callback's records read `app`, like appkit's own (`:54-55`). The type is
  the cross-repo contract (appshell design note `:125`), and a slice is data: built conditionally,
  tested alone, ordered by position.
- **Title and Brand as text.** `appshell.Config.Brand` is a `templ.Component` (`appshell/config.go:19`),
  so the leg wraps the text. Empty leaves appshell's behavior (`appshell/README.md:112`); the leg
  invents no name for a service.
- **Shell as one pointer.** One field carries every axis and hook (`appshell/config.go:10-41`); nil is
  appshell's zero-value defaults (`appshell/README.md:173`), the template's too (`RuntimesNone`, plan
  `:421`). The leg writes `Nonce` and `CSRFHeaders` last, whatever `Shell` holds.
- **CSRF and NoCSRF.** The default is the recipe's `httputil.CSRFConfig{Secure: true}`
  (`appshell/README.md:489`). `CSRF` serves a plain-HTTP host (whether a browser stores a Secure
  cookie there is browser behavior, not read here); `NoCSRF` serves the webhook case of section 4.

## 3. What one call composes

```mermaid
flowchart TD
  A["preset.New"] --> B["resolveLegs: APPKIT_UI, code wins"]
  B -->|off| Z["the spine only, as today"]
  B -->|on| C["the guard chain, appended after the security profile"]
  C --> D["appkit.NewService, health probe and dashboard, error pages, realtime"]
  D --> F["builder.Contribute: appkit's contributors, then the consumer's, in slice order"]
  F --> H{"Build: one Rejection, every problem with its owner"}
  H -->|problems| X["New fails, the otel provider is flushed"]
  H -->|a Shell| I["shell.Mount(svc): each page through Service.Handle"]
  I -->|a refused pattern| X
  I --> Y["svc returned: the consumer registers the rest and calls Run"]
```

### 3.1 Boot, in order

1. `resolveLegs` settles `legs.ui` (section 2).
2. Only when the leg is on, and before `appkit.NewService` reads the config (`service.go:93`), `New`
   appends the guard chain to `svcConfig.ExtraMiddlewares` after `applySecurity` wrote the profile's
   slice (`preset/preset.go:100-104`, `:239-248`). The spine then mounts as today (`:106-133`).
3. Last, the leg: `appshell.New`, the contributors, `Build`, `shell.Mount(svc)`. An error leaves
   `New` through `bootFail(provider, err)`, the realtime leg's exit (`preset/preset.go:128-133`,
   `:284-291`). The leg adds no lifecycle hook: a `Shell` has nothing to start or drain.

### 3.2 appkit's contributors

- **health**: a page at `GET /status` with the probe's cached answer and a link to the dashboard at
  `/health` (to the probe routes under `NoDashboard`), and a pill in `SlotHeaderStatus` with the
  roll-up `mounted.Probe().Status()` last returned: pass, warn or fail (`health/mount.go:290`;
  go-health v0.11.0 `types.go:13-28`, `accessors.go:70-76`). A slot renders in a frame only
  (`appshell/README.md:140-141`), so the pill shows the verdict of the last document served.
- **endpoints**: the routes page at `GET /routes` (below), only when `Config.Endpoints` is set.
- **version**: a pill in `SlotFooter` with `Config.Version`, only when it is set, like `GET /version`
  (`routes.go:122-128`).

They run first, so a reserved pattern is the consumer's error to read, and their rows sit in a
closing section, so the consumer's pages come first in every navigation surface
(`appshell/README.md:109-110`).

The routes page is a table of `svc.Routes.Routes()` (`service.go:47`; httputil/endpoints v0.2.0
`endpoints.go:245`). It never widens who reads the route table, which the listing protects by
construction (`endpoints.go:32-38`, `:70-84`), so it takes the protection it is handed and none it
would have to copy: with `EndpointsConfig.Guard` the leg applies that middleware to the page; with
`AllowUnauthenticated` the page is public, as the listing is; with Basic Auth the sidebar carries a
`Link` to the listing instead of a page (`appshell/README.md:104`), because the challenge is the
listing's to send (`endpoints.go:93-104`) and core's comparison is unexported (`metrics.go:254-273`).

### 3.3 The request path

Core builds one chain, outer to inner (`service.go:93-101`, `middleware.go:54-61`): the otel
middleware when that leg is on (`preset/preset.go:96-98`); ServerTiming, Recovery, RequestID, Logging,
Timeout and the basic security headers (`middleware.go:29-47`); the profile's `SecurityHeaders`,
`BodyLimit` and, under strict, `OriginCheck` (`preset/security.go:39-50`); then the UI leg's chain;
then the mux and the page (the metrics collector sits last, `service.go:94-99`).

The leg's chain is two middlewares, in this order. (1) Nonce and policy, the recipe's `nonceAndCSP`
(`appshell/README.md:452-468`): `security.GenerateNonce` (`security/csp_nonce.go:18-27`), the policy
`security.BuildCSP` builds for `security.Production` and the nonce (`security/csp.go:75`), the header,
`security.WithNonce` (`security/csp_nonce.go:33-35`), and the shell's `Nonce` hook as the recipe's
bridge, `security.NonceFromContext(r.Context())` (`appshell/README.md:508`;
`security/csp_nonce.go:40-44`). (2) CSRF, `security.CSRF(cfg, slog.Default())`
(`security/csrf.go:25-39`; the recipe's value at `appshell/README.md:489`) with the recipe's
`CSRFHeaders` JSON (`:492-501`).

**The posture follows the security leg.** Under `none`, the absent default, the leg mints no nonce
and sends no policy: `appshell.Config.CSP` stays `CSPNonce`, the zero value
(`appshell/config.go:102-105`), and `Nonce` returns `""`, so no nonce attribute is emitted (`:23`). A
policy header is a security posture, and security never silently joins a stack (preset note `:49`,
`:147-148`). Under `standard` or `strict` both middlewares join, inside `OriginCheck` under strict;
`Origins` stays required (`preset/security.go:32-37`). The CSRF guard joins under all three, because
the shell renders its token into `hx-headers` (`appshell/README.md:483-484`) and a page that
advertises a token no guard checks is a false promise. With `NoCSRF` the guard is absent and the shell
emits no `hx-headers` attribute (`appshell/config.go:24`).

The position has three consequences. A request the profile refuses (a 413, a foreign origin) never
reaches the leg: no nonce is minted and no CSRF cookie is set. The chain carries one policy at most:
neither the default stack (httputil v1.9.1 `security.go:65-76`) nor the profile, which receives only
`Environment` (`preset/security.go:40-44`; `security/headers.go:27-29`), writes a
`Content-Security-Policy` header. The header's nonce and the document's come from one middleware
(`appshell/README.md:524-526`).

In the chain, not around single handlers, the guard covers every mutating route of the service, the
consumer's included; `Config.Wrap` therefore stays the consumer's. One cost is read, not run: the
recipe's middleware forks the request (`appshell/README.md:465`), and `httputil.CSRFMiddleware` forks
it again inside nosurf without copying the matched pattern back (httputil v1.9.1 `csrf.go:577-585`).
The otel middleware, outermost, names a span by `r.Pattern`, else by the bare method
(`otel/middleware.go:169-175`), so `APPKIT_OTEL=on` with the UI leg on would name every span `GET` or
`POST`. The leg copies the matched pattern back, as httputil's own `Nonce` middleware does (httputil
v1.9.1 `nonce.go:178-183`); section 5 pins it.

### 3.4 Routes and assets

Reserved: every consumer page pattern, plus `GET /status` and, when it exists, `GET /routes`. The
spine's patterns are taken first: `/health`, `/health/sse`, `/favicon.svg` and `/health/app.css` with
the dashboard (go-health-dashboard v0.15.0 `routes.go:31-47`, `handlers.go:290-294`);
`/healthz`, `/readyz`, `/startupz`; `/health`, `/health/live`, `/health/ready` only with `NoDashboard`
(`routes.go:69-90`, `preset/preset.go:90-94`); `/events`, `/version`, `/metrics`, `/endpoints` when
their leg is on (`preset/preset.go:203-231`, `routes.go:92-146`); and `/`, the error-pages catch-all
(`errorpages/errorpages.go:57-58`). A consumer favicon therefore goes to another path, named in
`Shell.PageProps`.

The leg delivers no stylesheet and registers no asset route (`appshell/README.md:241-245`, `:359`). The
frame links `/app.css` and `/favicon.svg` (`appshell/README.md:426-431`). The stylesheet is the
consumer's own Tailwind build: its entry scans appshell's sources under the vendored layout
(`appshell/README.md:271`) or the class inventory `appshell-classes.txt` under the synced layout
(`:300`). The inventory arrives with appshell v0.1.1 and appshell's test suite regenerates it
(`:303-304`); it is named, never delivered, because ADR-0045 rejects a prebuilt stylesheet
(`:250-252`). The compiled file is served at `/app.css` by a handler the consumer registers
(`:433-436`); until then the page is unstyled (`:52`).

## 4. Conflict rules and non-goals

| Rule                                                                                                                        | Reason                                                                                                                                                                                                                                  | Where read                                                               |
| --------------------------------------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| On with no contributor is a Rejection at `New` (`preset.ui_no_pages`), also when `Config.UI` is nil and the env is on.      | appkit's pages are an operations surface, not the app: `APPKIT_UI=on` on a binary without UI code must fail, not serve that surface as the app. appshell exposes no page count, so the count is taken where the consumer hands it over. | `appshell/builder.go:44-52`; `appshell/exported_test.go:89-120`          |
| A `Build` Rejection fails `New` unchanged.                                                                                  | Its code is `appshell.invalid` and its lines carry each owner; the consumer matches the documented code.                                                                                                                                | `appshell/builder.go:118-129`; `appshell/README.md:147-166`              |
| A pattern already on the mux fails `New` (`preset.ui_mount_failed` around `appshell.route_rejected`, naming the pattern).   | The spine registers first. A page on `/` is such a pattern while the error-pages leg is on; declare `GET /{$}`.                                                                                                                         | `appshell/mount.go:56-68`; `preset/preset.go:220-224`; `routes.go:16-18` |
| The policy header follows the security leg.                                                                                 | Section 3.3.                                                                                                                                                                                                                            | preset note `:49`                                                        |
| The CSRF guard covers every mutating route; `NoCSRF` is the way out.                                                        | Core is single-listener (`config.go:175-187`, `service.go:50`), so a service that also receives webhooks cannot be split in two, and a webhook brings no token.                                                                         | httputil v1.9.1 `csrf.go:546-549`                                        |
| The routes page never widens the listing's protection.                                                                      | The listing is the service's route topology.                                                                                                                                                                                            | `endpoints.go:32-38`                                                     |
| Unknown paths stay the error-pages leg's: the pretty 404 outside the frame, or the stdlib 404 with `APPKIT_ERRORPAGES=off`. | `Mount` registers page patterns only.                                                                                                                                                                                                   | `appshell/mount.go:56-58`; `preset/conflict_test.go:67-91`               |

Non-goals, one reason each:

- **No second listener.** Core serves one `Addr` or one `Listener` (`config.go:175-187`); the UI shares the service's mux and chain (plan `:84`, F20).
- **No auth leg.** Gates exist (`appshell/README.md:117-129`), but who the user is waits for the auth-bridge owner gate (`TODO_LIST.md:171`); appkit's three contributors stay public, as the dashboard is.
- **No stylesheet, runtime file or favicon of the leg's own.** Section 3.4.
- **No new symbol in appshell, core or security.** appshell's exported set is frozen to its design note (`appshell/exported_test.go:89-120`); decision D1 (plan `:133`).
- **No `*appshell.Shell` handed out.** The framed-handler way (`appshell/README.md:68`) stays a direct appshell use until a consumer asks.
- **No wrap around `Run`.** The consumer still registers the rest and blocks (preset note `:148-149`).

## 5. Test plan

| File                                            | Tests                                                                                                                                                                                                      | Observable                                                                                                                                                                                                                                                                                       |
| ----------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| `preset/env_test.go`                            | the resolver tests gain the `ui` case: absent is off, code wins both ways, env decides on nil, invalid rejects                                                                                             | `legs.ui`; the invalid-values table (`:107-117`) gains `APPKIT_UI`                                                                                                                                                                                                                               |
| `preset/conflict_test.go`                       | `TestConflictMatrix_UI`, the six house rows (`:13-17`)                                                                                                                                                     | on: the consumer's page answers 200 in the frame; off: the path answers the pretty 404 (`pretty404`, `:67-80`), with the dashboard on and with `NoDashboard`                                                                                                                                     |
| `preset/ui_test.go` (new)                       | `TestUI_NoContributorsRejects`, `TestUI_BuildRejectionFailsNew`, `TestUI_ReservedPatternRejects`, `TestUI_GuardChainOrder`, `TestUI_PolicyFollowsSecurity`, `TestUI_NoCSRF`, `TestUI_OtelSpanKeepsPattern` | the Rejection codes; a planted duplicate page ID is reported under its contributor's name; a POST without a token is 403 and passes with `httputil.CSRFTestToken` (`appshell/README.md:537-567`); a refused origin gets neither a policy header nor a CSRF cookie; a page span keeps its pattern |
| `preset/uicontributors_test.go` (new)           | each contributor alone and all together, with `NoDashboard`, without `Version`, with `Endpoints`; `appshelltest.TestPartialsScriptFree` over every page (`appshell/README.md:580-582`)                     | a failing planted check turns the pill to fail; the version pill is absent without `Version`; the routes page or link appears only with `Endpoints`                                                                                                                                              |
| `integration/preset_ui_e2e_test.go` (new, held) | a preset service with the leg on, through published tags                                                                                                                                                   | the document (frame, stylesheet link, nonce), an htmx partial (the region, script-free), the status page listed, the routes page when on; the leg off is a 404; an invalid value is a Rejection (plan `:505-506`)                                                                                |

The integration file is written at T20 and runs after T21's re-pin: the integration module pins the
versions it resolves (`integration/go.mod:9`, `:18`). The hermetic command is the plan's (`:560`).

## 6. Release shape

A minor: preset v0.2.0. A new leg is a new capability, and the grammar's own rule makes it a minor
(preset note `:59-60`; plan `:518`). Additions only: one switch, one `Config` field, `UIConfig`, two
Rejection codes. The grammar tables in `preset/doc.go` (`:7-12`) and `preset/README.md` (`:27-32`)
go from four switches to five; the claims follow the tag (plan `:514-521`).

## 7. Alternatives dismissed

| Alternative                 | Dismissed because                                                                                                                                                                                                                                                              |
| --------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| A composition module for UI | It splits the composition layer the backlog already placed (appshell, then the preset leg), costs a module bay and a release train, and never reaches go-daemon hosts (plan `:133`).                                                                                           |
| Growing appshell itself     | The shell takes a `Config` value and owns no host (`appshell/README.md:647-651`): the guard chain needs a `ServiceConfig` and the mount needs a `Service` (`appshell/appshell.go:130-134`), while its exported set is frozen to its note (`appshell/exported_test.go:89-120`). |
| The service template alone  | It proves the composition for one kind of host; a service already on the preset has no template to adopt and no seam for the chain (E1, E2).                                                                                                                                   |

## 8. Dependencies

| Depends on                                             | Why                                                                                                                                                                                          | State when read                                                                                  |
| ------------------------------------------------------ | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| The preset route-registry adoption (`TODO_LIST.md:49`) | `Config.Endpoints` (`preset/config.go:45-53`) and the mount through `svc.Handle` (`preset/preset.go:203-231`) are the shape the leg copies                                                   | in the tree, landing the same day; T18 stops if they are gone (plan `:479`)                      |
| Core v0.14.0 (`preset/go.mod:6`)                       | `Service.Handle` makes `*appkit.Service` an `appshell.Router` (`routes.go:19-26`; `appshell/README.md:59-61`)                                                                                | pinned                                                                                           |
| appshell v0.1.1, a new direct require                  | the class inventory (`appshell/README.md:303-304`)                                                                                                                                           | CHANGELOG section dated (`appshell/CHANGELOG.md:10-27`); tag `appshell/v0.1.1` on the local list |
| templ                                                  | appshell pins v0.3.1100 (`appshell/go.mod:6`); the preset graph holds v0.3.1118 (`preset/go.mod:24`), on which the integration module already builds appshell (`integration/go.mod:6`, `:9`) | no action                                                                                        |

## 9. The owner gate: question Q1

**Q1** (plan `:570`): does the leg start after the template dogfood (T15) or after the
browser-history migration? The plan recommends after T15, and its graph makes T17 wait for T15
(`:209`).

**What happened.** Neither. The owner's "get this all done" (`TODO_LIST.md:68` records it, dated
2026-12-05) is read as the go, and this note is written while T13 to T15 are still in flight. That
is a reading, not an answer to Q1: no document records the owner answering Q1 itself.

**What is kept of D4** (plan `:136`): the leg still ports the template's composition, as the plan
specifies it (`:415-451`). What the running template teaches beyond that reaches the leg through a
dated revision of this note (v2), not through a second track.

**What the note therefore does not know.** Sections 2 and 3 state their defaults from appshell, core
and the recipe, not from a running template: the zero-value policies, `Secure: true` as the CSRF
default, and the two reserved patterns. Each is a guess the dogfood can correct.

**Ask.** Confirm the reading, or name the trigger the leg waits for.

### Self-review against the preset's recorded defects

- A resolved value that never reached the composer (`APPKIT_SECURITY=strict` booted the standard
  profile, `preset/CHANGELOG.md:51-61`): `legs.ui` gates the mount, and the nonce and policy read the
  resolved profile, as `applySecurity` does (`preset/preset.go:233-235`).
- A mount riding another module's default routes panicked at boot (`preset/CHANGELOG.md:42-50`): the
  leg registers only through `shell.Mount(svc)`, whose refusals are Rejections
  (`appshell/mount.go:56-68`), and the on-row of the matrix runs with and without the dashboard.
- A lifecycle action in the wrong hook bucket (`preset/CHANGELOG.md:69-92`): the leg adds no hook.
