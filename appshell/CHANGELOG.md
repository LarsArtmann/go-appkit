# Changelog

All notable changes to this module are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/); the module follows
semantic versioning. The contract is the design note
(`docs/planning/2026-12-03_ui-composition-shell-design-note.md`, revision v4.3;
the contract is unchanged since v4.2); its section 4 code blocks are the
exported API, and a test freezes them.

## [Unreleased]

### Added

- No entries yet.

### Changed

- The five templates are laid out as `templ fmt` leaves them (the pinned templ version):
  `navlist.templ` and `views.templ` move one doc comment each into the shape that both the
  pinned version and the machine's newer templ CLI keep; the two generated files carry the
  moved comments and their new line positions. No rendered output differs (the goldens are
  untouched). CI's `templ-fresh` job and `scripts/check-templ-fresh.sh` run `fmt -fail` before
  they regenerate.

## [0.1.0] - 2026-12-07

### Added — initial module (the UI composition shell)

- The data model of the design note's section 4.2, unchanged: `PageID`,
  `GateName`, `SectionID`, the tri-state `Access` with `Gate`, `Runtimes`,
  `NavEntry`, `Page`, `Link`, `Section`, the four `Slot` constants, `Asset`
  with `AssetKind`, `SlotContribution`, `PageMeta`, `Contributor` and the
  one-method `Router`.
- `Builder`: `New`, the record methods `Section`, `Gate`, `Page`, `Link`,
  `Slot` and `Contribute` (they only record), and `Build`, the one error
  gate: one `appshell.invalid` Rejection whose details list every problem
  as `owner: kind: subject: message`, attributed to the contributor that
  recorded it or to `app`. `Build` is idempotent.
- `Shell`: `Mount`, `Frame`, `Region`, `IsPartial`, `Nav` and `PageMeta` on
  a frozen table that is safe for concurrent requests. `MuxRouter` adapts a
  `*http.ServeMux`; a pattern the router refuses becomes an
  `appshell.route_rejected` Rejection instead of a panic.
- The five built-in partial detectors (`ByRuntimeHeader` as the default,
  `ByQueryParam`, `ByURLPrefix`, `NotSecFetchNavigate`, `Any`) and
  `HeaderHistoryRestore`: a history-restore request is a document under
  every detector.
- The policy axes of `Config` with their Build rules: an unknown enum value
  is a Rejection; Datastar needs `Config.DatastarSrc` under
  `RuntimesDatastar` or `RuntimesBoth`; `CSPNoInline` refuses the embedded
  htmx (unless `Config.HTMXSrc` is set), the library theme script and the
  mobile drawer.
- Rendering through templ-components v1.28.0: `layout.Base`,
  `layout.AppShell`, `navigation.SidebarNav` and `display.Drawer`. The
  shell's own list renders when a row has a badge or the wiring is
  `NavPartialSwap`. A row whose href is not a local path (another origin,
  a protocol-relative URL, a fragment, a mail address) is never wired for
  partial swap: the runtime refuses a cross-origin request and would cancel
  the click.
- The request hooks of `Config`: `Nonce`, `CSRFHeaders`, `HeadExtra`,
  `BodyClass`, `HeaderBar`, `NavigationPolicy`, `PageProps`, `HTMXSrc`,
  `DatastarSrc`, `Wrap`, `ErrorView`, `LockView` and `LockBanner`. The asset
  order is fixed: runtime scripts, declared assets, then `HeadExtra`.
- The served-pages flow: the gate decides first (`Hide` answers 404,
  `Lock` renders the lock view without running `Render`, `Allow` runs
  `Wrap` and then `Render`); the writer `Render` and the answer write on is
  the one the `Wrap` chain hands down, so a wrapping middleware sees every
  status and byte; a status is never written before `Render` ran; `(nil, nil)`
  means the page answered itself.
- The error contract: a Rejection keeps 400 and a Conflict 409 with their own
  message; every other error answers 500 with the default message of its
  family, so no cause chain reaches the wire; `Config.ErrorView` owns the
  response when set; a partial request gets the error view in the region, a
  document request inside the frame. A partial that contains a script
  element is refused with `appshell.partial_script` (Orchestration); a slot
  that fails to render answers with `appshell.slot_render_failed` unless
  the contribution's error is already a family error.
- `appshelltest`: `PartialsScriptFree` and `TestPartialsScriptFree` request
  every destination of a shell as a partial and fail naming each path whose
  answer contains a script element; a path the shell's detector does not
  treat as a partial is reported as not inspected, never as an offender.
- Tests: every rule of the design note's test plan that the module can pin
  without another repository, the golden composition test (the full cross
  product of the five policy axes as one trace line per combination, plus
  fifteen full documents), and the freeze test of the exported symbol set
  against the note's list.

### Decisions beyond the note's text

- `appshell.partial_script` is an Orchestration error (it is a shell
  invariant that failed, not a transient condition).
- `HeaderHistoryRestore` is spelled in canonical header form
  (`Hx-History-Restore-Request`), as the library spells `Hx-Request`; both
  spellings name the same header on the wire.
- The document title is the page title, then ` · ` and `Config.Title` when
  that is not empty.
- `Mount` registers page patterns only: the shell embeds no runtime, so it
  has no asset routes of its own.
- `NavProjection.Rows` is an empty slice, never nil, when no row passes its
  gate.
