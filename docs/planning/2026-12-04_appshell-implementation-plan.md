# appshell Implementation Plan

**Date:** 2026-12-04
**Status:** ACTIVE (the owner's go for module code was given on 2026-12-04)
**Contract:** `docs/planning/2026-12-03_ui-composition-shell-design-note.md` at revision v4.1 or later. Section 4's code blocks are the exported API; this plan never changes them. Where this plan and the note disagree, the note wins and this plan is corrected.
**Prior art:** the 2026-12-04 prototype, `docs/research/spikes/2026-12-04_appshell/proto-v3-new-files.patch` (it followed the note's v3 contract; it renders by hand-built strings and must not be copied for rendering).

## 1. Decisions the owner made (2026-12-04)

- Module `github.com/larsartmann/go-appkit/appshell`, directory `/appshell`, package `appshell`.
- The first migration app is browser-history. dnsblockd's script-free pages are a second shell with `Runtimes: none`. v1 ships without the cqrs-htmx `adminui` panel.
- The runtime source of truth is templ-components' embedded runtime; appshell embeds no runtime and never emits a CDN script (note §10, gate 4).

## 2. Decisions made for the implementation

- **Rendering is templ.** The shell's own markup lives in `.templ` files next to the Go code; the generated `*_templ.go` files are committed (consumers of a published module cannot run a generator), as templ-components does. No HTML is built from Go strings. The generator is pinned to the templ version the module graph selects (`go list -m github.com/a-h/templ`; v0.3.1118 with templ-components v1.28.0): `GOWORK=off go run github.com/a-h/templ/cmd/templ@v0.3.1118 generate`. The templ CLI installed on this machine prints v0.3.1123, which is not an upstream tag (checked 2026-12-04), so its output must not be committed.
- **Zero appkit dependencies.** appshell imports the standard library, templ, templ-components (root and its nested modules) and go-error-family. It never imports core or a sibling module: `Router` is structural, so `*appkit.Service` satisfies it without an import. The lint config enforces this (`no-appkit-siblings`).
- **Errors are go-error-family.** Three codes: `appshell.invalid` (`Build`, one Rejection listing every problem), `appshell.route_rejected` (`Mount` and `MuxRouter`), `appshell.partial_script` (a partial that contains a script). No `fmt.Errorf` at a return.
- **Build and test hermetically:** `cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go build ./... && GOWORK=off GOTOOLCHAIN=go1.27.4 go vet ./... && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1`. Lint from the module directory, never concurrently: `cd appshell && golangci-lint run ./...` (the manager runs it, once per wave). `go mod tidy` (same prefix) after any import change: the repository's pre-commit hook refuses a commit whose `go.mod` is not tidy.
- **Built in scratch, landed green.** Until a slice builds, vets, tests and lints, the module lives in a scratch copy; then its files are copied into `/appshell` in the same step as the wiring the pre-commit guards demand (`go.mod`, the `go.work` entry, the dependabot entry, the CI matrix slot). An empty module fails `go vet ./...` and `go test ./...` in CI (measured 2026-12-04), so the wiring never lands before compiling code does.
- **Tests** use the standard `testing` package, `t.Parallel()`, in-package (`package appshell`), `httptest` for requests; no sleeps.

## 3. File map (one item per file; the order is the dispatch order)

| #  | File           | Holds                                                                                                                                                                                                                                                                                                                                                                     | Note             | After   |
| -- | -------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------- | ------- |
| 1  | `appshell.go`  | The data model: `PageID`, `GateName`, `SectionID`, `Access`, `Gate`, `NavEntry`, `Page`, `Link`, `Section`, `Slot`, `AssetKind`, `Asset`, `SlotContribution`, `PageMeta`, `Contributor`, `Router`, exactly as the note's first code block states them                                                                                                                     | §4.2 block 1     |         |
| 2  | `config.go`    | `Config` and the policy types (`Runtimes`, `NavWiring`, `ThemePolicy`, `CSPPosture`, `MobileNav`, `NavSurfaces`, `DrawerTriggerPlacement`, `NavProjection`, `NavSelection`), exactly as the note's second code block; plus the unexported helpers `detector()` (nil `Partial` means `ByRuntimeHeader`) and `contentID()` (empty `ContentRegion` means `appshell-content`) | §4.2 block 2     | 1       |
| 3  | `detect.go`    | `PartialDetector` and the built-in detectors, exactly as the note's third code block; a history-restore request is decided by `Shell.IsPartial`, not here                                                                                                                                                                                                                 | §4.3             | 1       |
| 4  | `errors.go`    | The three codes and their constructors: `invalidRejection(details []string) error`, `routeRejection(pattern string, cause error) error`, `partialScriptError(pageID PageID) error`                                                                                                                                                                                        | §4.5, §4.8       | 1       |
| 5  | `href.go`      | Pattern to href: `literalHref(pattern string) (string, bool)`, `patternProblems(pattern string) []string`, `carryHref(href string, values url.Values, params []string) string` (every value of a repeated parameter), `activeAt(href string, alsoActive []string, path string) bool`                                                                                      | §4.10            | 1       |
| 6  | `shell.go`     | The frozen stage: `frozenPage`, `navEntry`, `shellTables`, `Shell` and its read-only methods `PageMeta`, `IsPartial`, plus `access(requires GateName, r *http.Request) Access`                                                                                                                                                                                            | §4.2, §4.3       | 2, 3    |
| 7  | `builder.go`   | `Builder`, `New`, the record methods, `Build`: every rule of the validation table, one Rejection, idempotent; it hands `shellTables` to `newShell`                                                                                                                                                                                                                        | §4.2, §4.5       | 4, 5, 6 |
| 8  | `nav.go`       | The per-request projection: `navRow`, `rows(r)`, `Shell.Nav`, the `NavigationPolicy` hook, and the navigation surfaces `navigationView{sidebar, mobile, trigger}`                                                                                                                                                                                                         | §4.4 step 5      | 6, 7    |
| 9  | `views.templ`  | The shell's own markup that is not the frame: the built-in header bar, the built-in locked card, the built-in text error view                                                                                                                                                                                                                                             | §4.11, §4.8      |         |
| 10 | `frame.templ`  | The document: head, sidebar, mobile navigation and trigger, header bar, banner, content region, tail                                                                                                                                                                                                                                                                      | §4.4 step 3      | 9       |
| 11 | `region.templ` | The partial answer: the content region, and the out-of-band navigation region under `Boost`                                                                                                                                                                                                                                                                               | §4.4 step 3      | 10      |
| 12 | `render.go`    | `Shell.Frame`, `Shell.Region`, `pageProps`, `headAssets` (the asset order), `headerBar`, `lockView`, `slotComponents`; it feeds the three templ views                                                                                                                                                                                                                     | §4.3, §4.11      | 8, 11   |
| 13 | `mount.go`     | `MuxRouter`, `Shell.Mount`, `serve` (the served-pages flow: gate, `Wrap`, `Render` with the writer, detector, error path), `write`, `writeError`                                                                                                                                                                                                                          | §4.4, §4.8, §4.9 | 12      |
| 14 | `doc.go`       | The package doc                                                                                                                                                                                                                                                                                                                                                           |                  |         |

Tests follow the note's test plan (§9), one file per concern: `detect_test.go`, `href_test.go`, `builder_test.go`, `nav_test.go`, `render_test.go`, `mount_test.go`, `partial_test.go`, `config_test.go`.

## 4. Seams between files (the contract the items share)

- `Shell.IsPartial(r)`: `HX-History-Restore-Request: true` means document; otherwise `cfg.detector()(r)`.
- `Shell.access(requires, r)`: an empty `GateName` is `AccessAllow`; a gate the app declared returns its verdict.
- `Build` computes each page's `PageMeta` (href from `literalHref` or `Page.Href`, section label, order) and each listed page's and link's `navEntry` (carry list), and freezes them in `shellTables`. `Shell` keeps pages by ID and in registration order; rows are listed pages in registration order followed by links.
- `rows(r)` filters by gate (`Hide` drops a row; `Lock` keeps it and marks `PageMeta.Locked`), computes `Active` with `activeAt`, applies `cfg.NavigationPolicy` when set, and carries `CarryParams` with `carryHref`. `Shell.Nav(r)` maps the rows to `navigation.SidebarNavItem`.
- `render.go` builds components only; it never writes to an `http.ResponseWriter`. `mount.go` is the only file that writes a response.
- `mount.go` never fixes a status before `Render` runs. `Page.Render` returning `(nil, nil)` means answered: the shell writes nothing more.
- Every string the shell puts into markup goes through templ or a templ-components component; `mount.go` writes text only in the built-in error view's fallback.

## 5. Progress

| Item | State       | Evidence                                                                       |
| ---- | ----------- | ------------------------------------------------------------------------------ |
| Bay  | in progress | `LICENSE` (copy of the sibling), `.golangci.yml` (verified by `config verify`) |
| 1    | not started |                                                                                |

## 6. Out of scope here

The first migration (browser-history's repository), the module's first tag and its release-state documents (TODO_LIST row "appshell module-bay extras"), and the follow-up spikes (TODO_LIST row "appshell follow-up spikes").
