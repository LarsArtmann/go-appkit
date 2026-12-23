# Verify the wiring, then close the UX

Run the gate list to prove a wired shell, then close every page against the UX table. This file adds
no wiring: the guards and their tests (the nonce assertion, the refused-POST test) live in
[guards.md](guards.md), the stylesheet entry and its gate in [css-delivery.md](css-delivery.md), the
generator pin and the drift leg in [templ-toolchain.md](templ-toolchain.md). Component behavior past
the names below is the installed `templ-components` skill's business, with its
[`tc` documentation](https://github.com/LarsArtmann/templ-components/blob/master/docs/cli.md).

## The gate list

| Gate                | Command                                                                                                                                                                                                            | A failure means                                                                                                                                                                                                                                                                                                         | The detail lives in                                                                                                                |
| ------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------- |
| `tc doctor`         | `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc doctor`                                                                                                                                    | One of the consumer-integration traps holds: an `@source` path that silently compiles zero component classes, a generator older than the one the library generates with, or `GOEXPERIMENT=jsonv2` unset on a toolchain below Go 1.27. Every check prints pass or fail with a fix hint; the non-zero exit code gates CI. | [`tc` documentation, `tc doctor`](https://github.com/LarsArtmann/templ-components/blob/master/docs/cli.md#tc-doctor)               |
| `tc css check`      | `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check`                                                                                                                                 | The library's styling cannot reach a Tailwind entry: the vendor tree lags the `go.mod` pin, or the entry misses a required `@source` or `@import` line. The page would render unstyled while nothing else errors.                                                                                                       | [css-delivery.md](css-delivery.md)                                                                                                 |
| `tc lint`           | `GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc lint --rtl --dark --motion` over the app's template directory (a `DIR` argument; without one the current directory is scanned recursively) | A template carries a physical direction class, a color class without a same-line `dark:` variant, or a `transition-*`/`animate-*` class without a `motion-reduce:` fallback. Findings print as `file:line: rule: message`.                                                                                              | [`tc` documentation, `tc lint`](https://github.com/LarsArtmann/templ-components/blob/master/docs/cli.md#tc-lint)                   |
| The templ drift leg | `scripts/check-templ-fresh.sh`                                                                                                                                                                                     | A committed `*_templ.go` file is not what the pinned generator writes: a template changed without its regeneration in the same change.                                                                                                                                                                                  | [templ-toolchain.md](templ-toolchain.md)                                                                                           |
| `appshelltest`      | `appshelltest.TestPartialsScriptFree(t, shell, extraPaths...)`                                                                                                                                                     | A partial answer carries a `<script` element, or a path the caller passed was not recognized as a partial and so was not inspected.                                                                                                                                                                                     | [Testing your shell](../../../../appshell/README.md#testing-your-shell)                                                            |
| One render-verify   | no helper: request the quick start route `GET /{$}` through `httptest`, with the shell mounted by `shell.Mount(appshell.MuxRouter(mux))`; assert the body carries the stylesheet link and a library class          | The shell serves a page without the stylesheet link or without library markup, so the page renders bare.                                                                                                                                                                                                                | [Quick start](../../../../appshell/README.md#quick-start), [Testing your shell](../../../../appshell/README.md#testing-your-shell) |

Two notes. Until the templ-components release that teaches `tc css check` appshell's inventory, the
check is blind to the shell: keep the appshell class grep beside it, as [css-delivery.md](css-delivery.md)
states. The five checks the skill never makes optional are rows two, four, five and six of this table
plus the refused-POST test in [guards.md](guards.md).

Every gate exits non-zero when it fails, so one CI job can run the list and stop at the first red row:
`tc doctor` prints pass or fail per check with a fix hint and fails the run; `tc lint` exits 0 clean,
1 on findings or a scan failure, 2 on a usage error; `tc css check` exits 1 on a finding; the drift
leg exits 0 fresh, 1 stale or unformatted, 2 usage ([`tc` documentation](https://github.com/LarsArtmann/templ-components/blob/master/docs/cli.md);
[templ-toolchain.md](templ-toolchain.md)).

The one-line form a test file uses, with the extra paths the navigation does not list:

```go
appshelltest.TestPartialsScriptFree(t, shell, "/reports", "/admin/users")
```

`PartialsScriptFree(shell *appshell.Shell, paths ...string) error` is the same check as a value.

## The UX definition of done

A page is done when every row holds for every state a user can reach, with the component named
rendering that state. Two placements carry their own rules. The toast container sits once near the
top of the body, holds `aria-live="polite"` and ships its own script keyed by the nonce argument;
the toasts arrive per answer (the library's `feedback/toast.templ`). The theme toggle needs the
`ThemeScript` in the base layout and the `dark:` variants in the compiled CSS; it flips the `.dark`
class on `<html>`, the class strategy the entry's `@custom-variant dark` line selects (the library's
`layout/theme.templ`; the appshell README, Stylesheets).

| Expectation                | The component that provides it                                                                                                                                                                                                                                                                   |
| -------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Feedback after a mutation  | `feedback.Toast(props ToastProps)` per answer, inside a `feedback.ToastContainer(nonce string)` placed once in the body; package `github.com/larsartmann/templ-components/feedback`.                                                                                                             |
| An empty list              | `display.EmptyState(props EmptyStateProps)`, or `display.SimpleEmptyState(message string)` for one line of text; package `github.com/larsartmann/templ-components/display`.                                                                                                                      |
| Loading                    | `feedback.Skeleton(variant SkeletonVariant)`, a pulsing placeholder; package `github.com/larsartmann/templ-components/feedback`.                                                                                                                                                                 |
| An error or notice banner  | `feedback.Alert(props AlertProps)`; package `github.com/larsartmann/templ-components/feedback`.                                                                                                                                                                                                  |
| A destructive confirmation | the `hx-confirm` attribute, rendered by `htmx.ConfirmDelete(props ConfirmDeleteProps)`; package `github.com/larsartmann/templ-components/htmx`.                                                                                                                                                  |
| A long list                | `navigation.Pagination(props PaginationProps)`; package `github.com/larsartmann/templ-components/navigation`.                                                                                                                                                                                    |
| Dark mode                  | `layout.ThemeToggle(ariaLabel string, nonce string)` and `layout.ThemeScript(nonce string)`, package `github.com/larsartmann/templ-components/layout`, plus the entry line `@custom-variant dark (&:where(.dark, .dark *));`; the entry that carries it is [css-delivery.md](css-delivery.md)'s. |

The audit found one gap: the library ships no generic confirm dialog, a confirmation that is not a
delete, so build yours from `display.Modal`, which renders the native `<dialog>` element, until the
library ships one.

## Live regions

A page that updates without a reload rides the realtime module. Load the Datastar runtime first:
htmx is inline by default, Datastar comes through `ScriptHandler()` and `Config.DatastarSrc`
(appshell README, Runtime and assets). Register the stream with
`realtime.Mount(mux *http.ServeMux, pattern string, hub *Hub, opts ...MountOption)` (`realtime/handler.go`):
it registers an SSE endpoint on the mux through `Handler`, the convenience entry point for stdlib mux
consumers. The quick start form is `realtime.Mount(svc.Mux, "GET /events", hub)`; it works on any
`*http.ServeMux`, with no dependency on the go-appkit lifecycle module (`realtime/README.md`, Quick start).

Push patches with `Hub.BroadcastPatch(p PatchLike)` (`realtime/hub.go`): it converts the patch to an
`sse.Event` through the patch's `Event()` method and broadcasts it. `PatchLike` is structural, any type
with `Event() sse.Event`, so DataStar patches flow through without importing go-datastar.

Share one hub across transports with `broadcast.NewBroadcasterFromHub(hub *sse.Broadcaster[sse.Event],
opts ...Option) *Broadcaster` of `github.com/larsartmann/go-datastar/broadcast`, v0.7.0: it wraps an
existing go-sse broadcaster so two SSE flavors distribute from the same hub; without a replay option it
retains nothing for reconnection (its `broadcaster.go`).

Two live expectations no component ships, so the app writes both itself:

- On reconnect, the page refetches what it missed: a reconnecting browser sends `Last-Event-ID`, and
  when the Hub carries a store (`realtime.NewHub(realtime.WithStore(store))`) the handler replays
  exactly the missed suffix before live delivery, deduplicated against live events
  (`realtime/README.md`, section Reconnection replay).
- A last-updated clock: render one element that tells the user how fresh the shown data is; which
  timestamp that is and where it comes from is the app's domain, so pin only this: the element shows
  the data's freshness and updates on every patch.
