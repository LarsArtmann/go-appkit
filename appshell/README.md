# go-appkit/appshell

A UI composition shell for Go web apps built on templ and
[templ-components](https://github.com/larsartmann/templ-components) v1.28.0. An app declares its pages, links,
sections, gates and slot contributions on a `Builder`; `Build` freezes them into a `Shell`, which projects the
declarations into every navigation surface (sidebar, mobile navigation, document title) and serves each page as a full
document (the frame) or as a partial answer (the content region), decided per request.

It exists because the fleet re-assembles the same shell by hand: five apps (dnsblockd, webphone, bank-sync, CV,
browser-history) each build a sidebar from their own page list, decide on their own whether a request wants a document
or only the content region, and wire the runtime script their own way. The differences live in the pages, not in the
frame around them, so the frame is stated once here. Version v0.1.0 is the first release; the contract is
0.x, so a change to it is a new minor version.

## Quick start

The smallest working shell is one page, one `Build` and one `Mount`:

```go
func newShell() (*appshell.Shell, error) {
	builder := appshell.New(appshell.Config{Title: "Invoices"})

	builder.Page(appshell.Page{
		ID:      "home",
		Pattern: "GET /{$}",
		Title:   "Home",
		Nav:     &appshell.NavEntry{},
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.Raw("<p>Hello.</p>"), nil
		},
	})

	return builder.Build()
}

func serve() error {
	shell, err := newShell()
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	if err = shell.Mount(appshell.MuxRouter(mux)); err != nil {
		return err
	}
	return http.ListenAndServe(":8080", mux)
}
```

With the default policies the document loads no runtime script, navigation is plain MPA links, and a request is a partial
only when the htmx or Datastar runtime header is present.

## Install

The module path is `github.com/larsartmann/go-appkit/appshell`, released as `v0.1.0`:
`go get github.com/larsartmann/go-appkit/appshell@v0.1.0`.

The module depends on no other module of go-appkit. `Router` has one method, `Handle(pattern, handler, summary) error`,
the shape of core's `Service.Handle` since core v0.14.0, so `shell.Mount(svc)` mounts straight onto a core-hosted app;
for an older core, or any other mux, `MuxRouter` adapts a `*http.ServeMux`: `shell.Mount(appshell.MuxRouter(svc.Mux))`.

## Two ways to use a shell

| Way             | The app does                                                          | The shell owns                                                   |
| --------------- | --------------------------------------------------------------------- | ---------------------------------------------------------------- |
| Served pages    | declares `Page` values, calls `Build`, then `Shell.Mount`             | routes, gates, `Wrap`, `ErrorView`, `LockView`, frame or region  |
| Framed handlers | keeps its handlers, calls `Shell.Frame` or `Shell.Region` per request | the frame and the region; gates and hooks are the app's to apply |

A framed handler decides with `Shell.IsPartial` and renders what the shell returns. `Frame` and `Region` return a
component and never write to the response writer, so the app keeps its own status and headers:

```go
func dashboard(shell *appshell.Shell, content templ.Component) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		meta, err := shell.PageMeta("dashboard")
		if err != nil {
			http.Error(w, "unknown page", http.StatusInternalServerError)

			return
		}

		view := shell.Frame(meta, content, r)
		if shell.IsPartial(r) {
			view = shell.Region(meta, content, r)
		}
		if err = view.Render(r.Context(), w); err != nil {
			http.Error(w, "render failed", http.StatusInternalServerError)
		}
	})
}
```

## Declaration

Everything below is recorded on the `Builder` and frozen by `Build`. A `Contributor` is any type with `Name() string`
and `Mount(*Builder)`; `Contribute` runs `Mount` on the builder with the name as the owner.

| Call                           | Records                                                                                          | Rules Build enforces                                                            |
| ------------------------------ | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------- |
| `Section(Section)`             | a navigation group with `ID`, `Label`, `Order`                                                   | non-empty, unique ID                                                            |
| `Gate(GateName, Gate)`         | a named `func(*http.Request) Access`                                                             | non-empty unique name, non-nil function                                         |
| `Page(Page)`                   | a served destination                                                                             | unique ID, a pattern the standard mux accepts, unique pattern, non-nil `Render` |
| `Link(Link)`                   | a destination the shell does not serve (login page, admin panel); never registered on the router | non-empty href, unique ID                                                       |
| `Slot(Slot, SlotContribution)` | a contribution to a slot with its assets                                                         | a known slot, non-nil `Render`, every asset a URL                               |

A page's navigation href is derived from a literal `GET /path` pattern (`GET /{$}` becomes `/`); a listed page with a
parametrized pattern needs `Page.Href`, a path starting with `/` that always wins. A page without `Nav` is a detail
page: served, never listed. `NavEntry.Label` defaults to `Page.Title`, rows are sorted by `Section.Order` then
`NavEntry.Order` (ties keep registration order), and `NavEntry.AlsoActive` lists path prefixes that keep the row lit
at a segment boundary. `Page.CarryParams` names query parameters that every navigation href carries across page
switches, keeping every value of a repeated parameter. The document title is `Page.Title`, joined with `Config.Title`.

`Page.Render` receives the response writer: a page that writes its own answer (a redirect, a 503) returns `(nil, nil)`
and the shell writes nothing more; an error from `Render` takes the error path.

### Gates

A gate answers one of three verdicts per request; `Page.Requires` names it, and an empty name is public.

| Verdict       | Route                                                      | Navigation row                    |
| ------------- | ---------------------------------------------------------- | --------------------------------- |
| `AccessHide`  | 404, without `Wrap` and without `Render`                   | omitted                           |
| `AccessLock`  | `Render` does not run; the lock view renders in the region | listed, `PageMeta.Locked` is true |
| `AccessAllow` | `Render` runs                                              | listed                            |

On a locked page `Config.LockView` renders, or the built-in locked card when it is nil, and `Config.LockBanner`
renders above the frame when it is set. A partial request gets the region only, so no banner. For a `Link`, `Lock`
counts as `Allow` (a link has nothing to lock). A `Requires` that names a gate nobody declared fails `Build`.

### Slots and assets

| Slot               | Renders                                         |
| ------------------ | ----------------------------------------------- |
| `SlotHeaderStatus` | pills before the theme toggle in the header bar |
| `SlotHeaderAction` | after the theme toggle                          |
| `SlotFooter`       | the sidebar footer                              |
| `SlotTail`         | after the content, once per document            |

A contribution has an `Order`, optional `Asset` values and a per request `Render`. Slots live in the frame, so a
partial request never calls them. Assets are deduplicated by URL and linked from the document head: `AssetScript` is a
script element (with `defer` when asked), `AssetStylesheet` a stylesheet link, and `Nonced` adds the nonce attribute
when `Config.Nonce` returns one. Script order is fixed: the runtime scripts first (htmx per `Config.HTMXSrc`, then
Datastar per `Config.DatastarSrc`), then the declared assets in declaration order, then `Config.HeadExtra`. An inline
configuration script in `HeadExtra` therefore finds its runtime loaded.

## The one error gate

The record methods only record and never return an error. `Build` is the single gate: it returns one go-error-family
`Rejection` with the code `appshell.invalid`, and that one error lists every problem as a line of the form `owner:
kind: subject: message`. A problem recorded inside `Contribute` carries the contributor's name as the owner; one
recorded outside carries `app`. A problem of the `Config` itself reads `app: config: Field: message`. The error's
text starts with its family and code, then the list: `[rejection:appshell.invalid] invalid shell configuration:` and
one `- owner: kind: subject: message` line per problem.

```go
func buildOrExplain(builder *appshell.Builder) (*appshell.Shell, error) {
	shell, err := builder.Build()
	if err == nil {
		return shell, nil
	}
	if errorfamily.Code(err) == "appshell.invalid" {
		fmt.Fprintln(os.Stderr, err)
	}
	return nil, err
}
```

`Build` is idempotent and mutates nothing: the same records give the same error or an equivalent `Shell` every call.

## Policies

Six axes are chosen through `Config`; every zero value is the default.

| Axis              | Field       | Values                                                                                                                                                        | Default                         |
| ----------------- | ----------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------- |
| Runtimes          | `Runtimes`  | `RuntimesNone`, `RuntimesHTMX`, `RuntimesDatastar`, `RuntimesBoth`                                                                                            | `RuntimesNone`                  |
| Navigation wiring | `NavWiring` | `NavPlain` (MPA links), `NavBoost` (`hx-boost` on the sidebar), `NavPartialSwap` (explicit `hx-get` and `hx-push-url`)                                        | `NavPlain`                      |
| Theme             | `Theme`     | `ThemeScript` (library script and toggle), `ThemeCookie` (cookie `theme` read per request, body class), `ThemePreload` (the app's script through `HeadExtra`) | `ThemeScript`                   |
| CSP               | `CSP`       | `CSPNonce` (per-request nonce), `CSPNoInline` (no inline script)                                                                                              | `CSPNonce`                      |
| Mobile navigation | `MobileNav` | `MobileDrawer`, `MobileRail`, `MobileStrip`                                                                                                                   | `MobileDrawer`                  |
| Partial detector  | `Partial`   | `ByRuntimeHeader`, `ByQueryParam`, `ByURLPrefix`, `NotSecFetchNavigate`, `Any`, or the app's own function                                                     | nil, which is `ByRuntimeHeader` |

A seventh enum, `Config.NavSurfaces.DrawerTrigger` (`DrawerTriggerAboveHeader`, the default, or
`DrawerTriggerInHeader`), places the drawer trigger; the other `NavSurfaces` knobs default on their zero value.

`Build` refuses these combinations:

| Condition                                                                                            | Fix                                               |
| ---------------------------------------------------------------------------------------------------- | ------------------------------------------------- |
| An enum axis holds a value no constant defines                                                       | use a listed constant                             |
| `RuntimesDatastar` or `RuntimesBoth` with an empty `Config.DatastarSrc`                              | serve `datastar.js` from the app and pass its URL |
| `CSPNoInline` with the embedded htmx (empty `Config.HTMXSrc` under `RuntimesHTMX` or `RuntimesBoth`) | serve htmx from the app and pass its URL          |
| `CSPNoInline` with `ThemeScript`                                                                     | `ThemeCookie` or `ThemePreload`                   |
| `CSPNoInline` with `MobileDrawer`                                                                    | `MobileRail` or `MobileStrip`                     |
| `Config.ContentRegion` contains whitespace or `#`                                                    | a bare element id (default `appshell-content`)    |

No value ever makes the shell emit a CDN script: an empty `Config.HTMXSrc` means the htmx embedded in
templ-components, and a Datastar URL comes only from the app.

`Config.NavigationPolicy`, when set, runs per request after the gate filter. It receives a `NavProjection` (the
request, the gate-passing rows in projection order, the surfaces `Config` would render) and answers a `NavSelection`:
a subset of the given rows (nil keeps all) and whether the sidebar and the mobile navigation render. It cannot add a
row; adding is `Link` or `Contribute` at build time. It must not re-create a gate: a page that stays listed while its
handler answers a 503 needs no gate and no policy.

## Partials

`Config.Partial` decides per request whether the answer is a document or a partial; `Shell.IsPartial` exposes that
decision. A request carrying the `HeaderHistoryRestore` header is always a document.

- A partial never carries the shell, the slots or a script. A rendered partial whose buffer contains a script element
  is not sent; the request takes the error path with an `Orchestration` error of the code `appshell.partial_script`.
- An htmx partial is the content region's inner content, without the region element. A Datastar request, or any
  partial under `NavBoost`, gets the region element (its id is `Config.ContentRegion`), and a Datastar request also
  gets the headers `Datastar-Selector` (the region's selector) and `Datastar-Mode: outer`.
- Under `NavBoost` the partial carries the sidebar again out of band (`hx-swap-oob`).
- A `Link` whose href is not a local path (it does not start with a single `/`: another origin, a protocol-relative
  URL, a fragment, a mail address) is never wired for a partial swap under `NavPartialSwap`; it stays a plain link.

Behaviours belong to the document (delegated listeners) or to runtime attributes, not to partials.

## Errors on the wire

With served pages every error of a page takes the same path.

| Error                                     | Answer                                                                 |
| ----------------------------------------- | ---------------------------------------------------------------------- |
| A client family (`Rejection`, `Conflict`) | its own HTTP status and its own message                                |
| Any other family                          | 500 with the family's generic message; no cause chain reaches the wire |
| A partial answer that carries a script    | `appshell.partial_script`, through the same path                       |

When `Config.ErrorView` is set it owns the response for every one of them; when it is nil the built-in error view
renders the status and the message in the frame, or in the region for a partial. `Config.Wrap` wraps every page
handler with the page's `PageMeta`, and the writer it hands down carries the final status, so a middleware sees it.
`appshell.route_rejected` is the code of the `Rejection` that `Shell.Mount` returns for a pattern the router refuses;
routes registered before it stay.

## Testing your shell

`appshelltest.TestPartialsScriptFree(t, shell, extraPaths...)` mounts the shell on a fresh `ServeMux`, requests every
destination it exposes as an htmx partial and fails the test when an answer contains a script element.
`PartialsScriptFree(shell, extraPaths...) error` is the same check as a value.

```go
func TestShellPartialsAreScriptFree(t *testing.T) {
	t.Parallel()

	shell, err := newShell()
	if err != nil {
		t.Fatal(err)
	}
	appshelltest.TestPartialsScriptFree(t, shell, "/reports", "/admin/users")
}
```

Two limits. The destinations are the hrefs of `Shell.Nav` for a plain document request, so a destination a gate hides
or the navigation policy deselects is not among them: pass it as an extra path. And a path the shell's detector does
not treat as a partial is reported as not inspected: pass it in the form the detector recognizes (for example
`/history?partial=1` under `ByQueryParam`).

The module's own tests are in-package standard tests with `httptest`. The golden composition tests render the full
cross product of the five policy axes (runtimes, wiring, theme, CSP and mobile navigation) as one trace line per
combination, plus curated full documents; regenerate them with `go test -run TestGolden -update`. The exported-set
freeze test pins every exported symbol to the design note: a new exported symbol fails it until the design note is
revised.

## Build & verify

Hermetic commands, run from the repository root:

```bash
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go build ./...
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go vet ./...
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go test ./... -race -count=1
```

Lint from the module directory, never concurrently with another module's lint run:

```bash
cd appshell && golangci-lint run ./...
```

The templ generator is pinned to the version the module graph selects. Its output is committed, because a consumer of
a published module cannot run a generator, so a changed `.templ` file is always formatted with the pinned formatter
and then regenerated in the same change (the generator does not format, and CI's `templ-fresh` job checks both). Run
the two lines after any template change, and the last line after any import change:

```bash
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go run github.com/a-h/templ/cmd/templ@v0.3.1100 fmt .
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go run github.com/a-h/templ/cmd/templ@v0.3.1100 generate
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.4 go mod tidy
```

## Dependencies

| Module                                                                         | Version   | Role                                                                       |
| ------------------------------------------------------------------------------ | --------- | -------------------------------------------------------------------------- |
| `github.com/larsartmann/templ-components` (root, `icons`, `utils`, `datastar`) | v1.28.0   | layout, navigation, display, icons, request detection, the Datastar script |
| `github.com/larsartmann/templ-components/htmx`                                 | v1.28.0   | indirect                                                                   |
| `github.com/a-h/templ`                                                         | v0.3.1100 | the generator and the runtime                                              |
| `github.com/larsartmann/go-error-family`                                       | v0.12.0   | the error families and codes                                               |

Go 1.27.

## Non-goals (v1)

No runtime embedded or emitted from a CDN. No reverse-route table. No command palette. No i18n resolver (labels are
final strings; an app serving several locales builds one shell per locale). No hosting of the cqrs-htmx admin panel
(it is listed through a `Link`). No WebSocket. No config parsing (the shell takes a `Config` value).

## Release state

v0.1.0 (2026-12-07) is the first tag. The first migration app is browser-history, per the design note's migration order;
that migration has not started.
