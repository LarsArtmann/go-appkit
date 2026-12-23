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

The page is unstyled until the stylesheet of [Stylesheets](#stylesheets) is served at `/app.css`.

## Install

The module path is `github.com/larsartmann/go-appkit/appshell`, released as `v0.1.0`:
`go get github.com/larsartmann/go-appkit/appshell@v0.1.0`.

The module depends on no other module of go-appkit. `Router` has one method, `Handle(pattern, handler, summary) error`,
the shape of the lifecycle module's `Service.Handle` since v0.14.0, so `shell.Mount(svc)` mounts straight onto an app it hosts;
for an older lifecycle version, or any other mux, `MuxRouter` adapts a `*http.ServeMux`: `shell.Mount(appshell.MuxRouter(svc.Mux))`.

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

| Condition                                                                                            | Fix                                                                                              |
| ---------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------ |
| An enum axis holds a value no constant defines                                                       | use a listed constant                                                                            |
| `RuntimesDatastar` or `RuntimesBoth` with an empty `Config.DatastarSrc`                              | serve `datastar.js` from the app and pass its URL; see [Runtime and assets](#runtime-and-assets) |
| `CSPNoInline` with the embedded htmx (empty `Config.HTMXSrc` under `RuntimesHTMX` or `RuntimesBoth`) | serve htmx from the app and pass its URL; see [Runtime and assets](#runtime-and-assets)          |
| `CSPNoInline` with `ThemeScript`                                                                     | `ThemeCookie` or `ThemePreload`                                                                  |
| `CSPNoInline` with `MobileDrawer`                                                                    | `MobileRail` or `MobileStrip`                                                                    |
| `Config.ContentRegion` contains whitespace or `#`                                                    | a bare element id (default `appshell-content`)                                                   |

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

## Stylesheets

The shell renders markup styled with Tailwind utility classes: the classes of templ-components and
the ones its own five templates use. It delivers no CSS at all. Nothing styles the page until your
own Tailwind build scans those templates or their class inventory. Your app then serves the compiled
file at the path the frame links: `/app.css`, unless your `Config.PageProps` hook sets the library's
`CSSPath` field to another one. How you serve the file is in [Runtime and assets](#runtime-and-assets).

templ-components owns the delivery, and appshell adds one line to each of its two layouts.
[ADR-0050](https://github.com/LarsArtmann/templ-components/blob/master/docs/adr/0050-css-delivery-sync-and-verification.md)
makes the vendored layout the default, the synced layout the fallback and `tc css check` the gate
for both. [ADR-0045](https://github.com/LarsArtmann/templ-components/blob/master/docs/adr/0045-css-class-delivery.md)
rejects compiled whole-library CSS: there is no prebuilt stylesheet to import. Each layout is three
lines in one Tailwind entry: two from templ-components, one from appshell.

The blocks below place the entry at `css/app.css`, one directory below the `go.mod` that requires
appshell, as the [`tc` documentation](https://github.com/LarsArtmann/templ-components/blob/master/docs/cli.md)
does. Every `@source` and `@import` path is relative to that file, never to the directory you run a
command in. Run every command below inside the module that requires appshell.

### Vendored layout (the default)

Run `go mod vendor` before Tailwind, then write the entry (the first two `@source` lines are yours):

```css
@import "tailwindcss" source(none);
@source "../internal/**/*.templ";
@source "../internal/**/*.go";
/* templ-components: the two lines ADR-0050 states. */
@source "../vendor/github.com/larsartmann/templ-components";
@import "../vendor/github.com/larsartmann/templ-components/layout/styles/templ-components.css";
/* appshell: this one line is what the module adds. */
@source "../vendor/github.com/larsartmann/go-appkit/appshell";
/* Class-based dark mode: the default theme toggle switches .dark on <html>. */
@custom-variant dark (&:where(.dark, .dark *));
```

That one `@source` line is enough, because `go mod vendor` carries the module's `.templ` files and
its class inventory file into that directory (the inventory from appshell v0.1.1 on). Nothing is
copied and nothing is generated, so nothing can drift: `go get -u` and `go mod vendor` move markup
and CSS together. Run `go mod vendor` again after every bump: a stale tree ships the previous version.

### Synced layout (the fallback)

The fallback serves a build that compiles CSS where no vendor tree exists: a CSS-only sandbox with
no Go toolchain and no module cache. `tc init` scaffolds the entry `app.css` with the five library
files. The sync writes them at the version your `go.mod` pins, each with a first-line stamp, and
prints the lines the entry still needs. `go get` updates the Go code only, so re-run the sync after
every library bump. The entry then takes these three lines instead of the three above:

```bash
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css sync
```

A sync that carries the companion inventories prints a `tc: wrote` line for
`appshell-classes.txt`; one that prints nothing for it does not carry them.

```css
@source "./templ-components-classes.txt";
@import "./templ-components.css";
/* appshell: this one line is what the module adds. */
@source "./appshell-classes.txt";
```

`appshell-classes.txt` arrives with appshell v0.1.1: a file in the module's package directory that
lists every class appshell's templates use, regenerated by the module's test suite. A `tc` that
carries the companion inventories copies the file beside the entry with a first-line stamp and
verifies it. The check compares the stamp, never the file's body, and a consumer pinned below
appshell v0.1.1 fails the synced-layout check with the `go get` that lifts the pin, because the file
did not exist before that version (the vendored layout is not affected). templ-components v1.28.0
does not carry them: until yours does, `tc css sync` does not
copy the file and `tc css check` passes without it, so a synced build leaves the shell partly
unstyled and the check does not say so. The sync's `tc: wrote ...appshell-classes.txt` line is how
you see that yours does. Use the vendored layout until then.

### Never

Each reason below is from
[ADR-0050](https://github.com/LarsArtmann/templ-components/blob/master/docs/adr/0050-css-delivery-sync-and-verification.md),
in its section Evidence or Root cause.

- An `@source` line that points into the Go module cache. The path carries one machine and one
  version and goes stale without a sign: the evidence lists a consumer whose entry held an absolute
  path to `templ-components@v1.24.0` while its `go.mod` pinned v1.27.0 (Evidence).
- A vendor tree that is absent where Tailwind runs. A gitignored `vendor/` exists only where
  `go mod vendor` ran. The explicit `@source` line into it is scanned, but 3 of the 47 repositories
  in the fleet run named a tree that does not exist where CSS is compiled (Evidence).
- A stylesheet or `custom.css` hand-copied out of the library. Nothing ties a copy to the pinned
  version and nothing fails when it drifts: the audit lists a consumer pinning v1.26.0 whose
  `custom.css` is the library's v1.8.2 to v1.9.0 (Evidence, Root cause).

### The gate

`tc css check` belongs in your verify gate, beside build and tests. It is read-only and exits 1 on a
finding. It passes the two layouts it is for: the vendored layout, whose entry scans the library's
vendor tree and imports its stylesheet, and the synced layout, whose entry scans the synced class
corpus and imports the synced stylesheet. It also passes an entry that scans a checkout of the
library (a directory whose `go.mod` names the library, a module-cache path for example) and gives it
no version check, so a passing check does not prove the entry uses one of the two layouts. The
[Never](#never) section forbids pointing an `@source` into that path. `GOFLAGS=-mod=mod` belongs to
the command: `cmd/tc` is never vendored. The last two lines are the compile and the proof:

```bash
GOFLAGS=-mod=mod go run github.com/larsartmann/templ-components/cmd/tc css check
tailwindcss -i css/app.css -o static/app.css --minify
grep -o -F '.min-h-48' static/app.css
```

Compile with the standalone `tailwindcss` binary, not with a Tailwind run embedded in a bundler.
Both layouts are proven with that binary, and a wrapper does not do the hand-off for you: ADR-0050
found that BuildFlow's `tailwind-build` provider writes neither the library files nor the `@source`
lines. In nix it is `pkgs.tailwindcss_4`, the package the library's guide names for Tailwind v4.

Until your `tc` carries the companion inventories the check is blind to appshell, so the last line is your proof.
No templ-components source or class inventory at v1.28.0 contains `min-h-48`; appshell's templates
use it for the built-in locked card. It prints `.min-h-48` when the shell's classes reached the build
and nothing when they did not. The CSP and nonce policy is in [Nonce, CSP and CSRF](#nonce-csp-and-csrf).

## Runtime and assets

`Shell.Mount` registers page patterns only: the shell embeds no runtime, so it has no asset route of its own.
What the document loads is decided by `Config` and by the assets you declare; serving each file is your app's
work. This chapter says what each runtime mode makes the document load and what you serve for it. The
stylesheet build is the subject of [Stylesheets](#stylesheets).

`Config.Runtimes` decides which runtime script each full document carries. A partial answer carries no script
([Partials](#partials)).

| `Config.Runtimes`  | What the document loads                                                                                                                                   | What you serve                                                     |
| ------------------ | --------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------ |
| `RuntimesNone`     | no runtime script                                                                                                                                         | no runtime file                                                    |
| `RuntimesHTMX`     | htmx: one inline `script` element holding the copy embedded in templ-components, or with `Config.HTMXSrc` set one `script` element with that URL as `src` | nothing by default; htmx at `Config.HTMXSrc` once you set it       |
| `RuntimesDatastar` | Datastar: one `script type="module"` element with `Config.DatastarSrc` as `src`; no htmx element                                                          | the Datastar bundle at `Config.DatastarSrc`                        |
| `RuntimesBoth`     | the htmx element first, then the Datastar element                                                                                                         | what the `RuntimesHTMX` and `RuntimesDatastar` rows make you serve |

`RuntimesNone` is the zero value of `Runtimes`, so a `Config` that does not set the field loads no runtime
script. Each source field is read only under the values that load its runtime: `Config.HTMXSrc` changes
nothing under `RuntimesNone` or `RuntimesDatastar`, and `Config.DatastarSrc` changes nothing under
`RuntimesNone` or `RuntimesHTMX`. The runtime elements come first in the order that
[Slots and assets](#slots-and-assets) describes.

htmx is the one runtime with an embedded copy. The `layout` package of templ-components embeds
`static/htmx.min.js`, and under `RuntimesHTMX` or `RuntimesBoth` an empty `Config.HTMXSrc` makes the shell
pass the library's `HTMXSelfHost` sentinel, so `layout.Base` writes that copy into an inline `script`
element. You serve nothing for htmx then. `Config.HTMXSrc` is the self-host step: you serve your own htmx
file from the app and pass its URL, and the document loads it by URL instead. The library keeps its copy in
an unexported variable, so the file is yours to embed.

Under `RuntimesNone` and `RuntimesDatastar` no htmx element exists, so `CSPNoInline` asks nothing of the
`Config.HTMXSrc` field there; the one case `Build` refuses is the embedded-htmx row of the Build-refusal
table under [Policies](#policies).

When `Config.Nonce` returns a nonce, the inline htmx element and the Datastar element carry it as their
`nonce` attribute. The htmx element loaded by URL carries none. [Nonce, CSP and CSRF](#nonce-csp-and-csrf)
covers the nonce.

Datastar has no embedded copy to inline, so the document loads it by URL only. The `go-datastar` module ships
the serving side: `datastar.ScriptHandler()` returns an `http.Handler` that serves the embedded client with
`Content-Type`, `ETag` and `Cache-Control` headers and answers `405` to every method but `GET` and `HEAD`.

On an app hosted on the lifecycle module you register that handler with `Service.Handle`, the method for an
`http.Handler` that also records the route for the endpoint listing; `HandleFunc` is the same call for a bare
handler function. The block needs `github.com/larsartmann/go-datastar` (package `datastar`), the lifecycle module
`github.com/larsartmann/go-appkit` (package `appkit`) and `github.com/larsartmann/go-appkit/appshell`:

```go
// registerDatastar serves the Datastar runtime from the app itself.
func registerDatastar(svc *appkit.Service) error {
	return svc.Handle("GET /datastar.js", datastar.ScriptHandler(), "Datastar runtime script")
}

// datastarConfig is the Config of a shell whose document loads Datastar.
func datastarConfig() appshell.Config {
	return appshell.Config{
		Runtimes:    appshell.RuntimesDatastar,
		DatastarSrc: "/datastar.js",
	}
}
```

`RuntimesBoth` takes the same two steps and adds the htmx decision above. On a plain `*http.ServeMux` the
registration is `mux.Handle("GET /datastar.js", datastar.ScriptHandler())`. The handler sends
`Cache-Control: public, max-age=86400`, so a browser skips revalidation for up to 24 hours; go-datastar
recommends a URL with the version as a `?v=` parameter, and with the shell that URL is your `DatastarSrc`. The
tracked ask for a self-hosted Datastar source in templ-components is its issue 108:
https://github.com/LarsArtmann/templ-components/issues/108.

Every document also links a stylesheet and a favicon, at paths that are the library's defaults. The shell
builds the document from `layout.PageProps` of templ-components v1.28.0 and starts from
`layout.DefaultPageProps()`, which sets `CSSPath` to `/app.css` and `Favicon` to `/favicon.svg`; `layout.Base`
renders each as a `link` element when it is not empty. Serve nothing there and every page answers 404 for
them. `Config.PageProps` runs last on those props: set `CSSPath` and `Favicon` there to your own paths, or to
`""` to drop the link.

Anything else the document needs is a slot asset (`AssetScript`, `AssetStylesheet`, `Nonced`), which
[Slots and assets](#slots-and-assets) describes. Serve the compiled stylesheet at `CSSPath` like any other
file of your app: embed it with `//go:embed` and register a handler for that path. [Stylesheets](#stylesheets)
shows how the file is built.

## Nonce, CSP and CSRF

The design note counts five CSRF wirings across the fleet's five apps. This chapter turns the wiring of the
three guards into one recipe and one test, for an app hosted on the lifecycle module (`appkit.NewService`),
because the [security](../security/README.md) module needs the lifecycle module (see the end). The shell owns none of it:
it validates no CSRF and sets no policy header, and it carries into the document what your middleware put
into the request through two hooks of `Config`, `Nonce` and `CSRFHeaders`.

**Nonce and CSP.** `Config.Nonce` returns the nonce of the request; the shell puts it into the nonce
attribute of the script elements that take one (see [Runtime and assets](#runtime-and-assets)) and of
every asset marked `Nonced`. Mint a fresh nonce per request, store it in the request context and name it
in the `Content-Security-Policy` header, and an inline script runs only when it carries the nonce.
The block needs `net/http` and `github.com/larsartmann/go-appkit/security`.

```go
// nonceAndCSP mints one nonce per request, stores it in the request context and sends the policy header.
func nonceAndCSP(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nonce, err := security.GenerateNonce()
		if err != nil {
			http.Error(w, "nonce generation failed", http.StatusInternalServerError)

			return
		}

		policy := security.BuildCSP(security.CSPConfig{Environment: security.Production, Nonce: nonce})
		w.Header().Set("Content-Security-Policy", policy)
		next.ServeHTTP(w, r.WithContext(security.WithNonce(r.Context(), nonce)))
	})
}
```

`BuildCSP` writes the nonce into `script-src` when `CSPConfig.Nonce` is set; `style-src` is `'self'` plus
`'unsafe-inline'` when `CSPConfig.StyleInline` is set (see [the security README](../security/README.md#batteries)).
`security.AddNonceToScriptSrc` does the same for a policy string you already hold. Put the middleware in
`ServiceConfig.ExtraMiddlewares` (`[]httputil.Middleware{nonceAndCSP}`), which appends to the default
stack; `Middlewares` replaces that stack and `OuterMiddlewares` wraps it. `Config.Nonce` takes a
`*http.Request`, `security.NonceFromContext` a `context.Context`: the hook needs a bridge.

**CSRF.** `security.CSRF` takes an `httputil.CSRFConfig` and a `*slog.Logger` and returns httputil's
double-submit middleware; set `Secure` to true in production. Wrap each mutating handler as you register it,
for example `svc.Handle("POST /logout", csrf(http.HandlerFunc(logout)), "Sign out")`. Mount the pages
on the same service (`shell.Mount(svc)`). A safe method passes: the middleware makes sure the cookie
`csrf_token` exists and keeps a token for the page to render. A POST, PUT, PATCH or DELETE must bring the
matching token in the header `X-Csrf-Token` or, as the fallback, in the form field `csrf_token`.
`Config.CSRFHeaders` returns the JSON of the body's `hx-headers` attribute, and htmx sends the headers named
there. The block needs `encoding/json`, `log/slog`, `net/http`, `github.com/larsartmann/go-appkit/appshell`,
`github.com/larsartmann/go-appkit/security` and `github.com/larsartmann/httputil`.

```go
// csrf is the one CSRF guard of the app.
var csrf = security.CSRF(httputil.CSRFConfig{Secure: true}, slog.Default())

// csrfHeaders is the JSON of the body hx-headers attribute: the header htmx sends back with each request.
func csrfHeaders(r *http.Request) string {
	token := httputil.CSRFTokenFromRequest(r)
	if token == "" {
		return ""
	}

	value, _ := json.Marshal(map[string]string{httputil.DefaultCSRFHeaderName: token})

	return string(value)
}

// shellConfig wires the hooks. Nonce bridges the request to the security package's context; Wrap lets each
// page request pass csrf, so the page can render the token.
func shellConfig() appshell.Config {
	return appshell.Config{
		Title:       "Invoices",
		Nonce:       func(r *http.Request) string { return security.NonceFromContext(r.Context()) },
		CSRFHeaders: csrfHeaders,
		Wrap:        func(_ appshell.PageMeta, next http.Handler) http.Handler { return csrf(next) },
	}
}
```

Two mistakes are easy. `Config.CSRFHeaders` must return the JSON alone: `httputil.CSRFTokenHXHeaders`
returns a whole attribute (`hx-headers='...'`), and the shell would set that string as the value of the body's
`hx-headers` attribute. And the pages must pass the CSRF middleware too, hence `Wrap`: the token exists only
in the request context inside that middleware, so a page that bypasses it has no token to render, and its
mutating requests arrive without one and are refused.

Three rules follow. Each cites the
[design note](../docs/planning/2026-12-03_ui-composition-shell-design-note.md) by its section heading.

1. **One mux and one middleware chain.** The header and the script elements of one document must name the
   same nonce. A page from a second chain has none, or one the header does not name, and under the policy its
   inline scripts do not run. Section 4.9, Per-page middleware and mount composition: "One mux, one chain."
2. **A mutating route never passes `Mount`.** `Mount` registers only the pages declared on the builder, so
   nothing the shell does guards a mutation: you wrap it yourself. Section 4.3, Policies: "The shell does not
   own CSRF validation: each app keeps its middleware, the shell only carries the token into the document."
3. **`Config.Wrap` wraps page routes only.** It runs around each page the shell serves and around nothing
   else, so it never guards a mutation. Section 4.9 again: "The shell never wraps routes it does not serve."

One test pins the guard. It needs `log/slog`, `net/http`, `net/http/httptest`, `testing`,
`github.com/larsartmann/go-appkit/security` and `github.com/larsartmann/httputil`.

```go
func TestMutationNeedsCSRFToken(t *testing.T) {
	t.Parallel()

	guard := security.CSRF(httputil.CSRFConfig{Secure: true}, slog.Default())
	logout := guard(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	// The loopback address lets httputil mark the request same-origin, as a browser's headers do.
	bare := httptest.NewRequest(http.MethodPost, "/logout", nil)
	bare.RemoteAddr = "127.0.0.1:1234"
	refused := httptest.NewRecorder()
	logout.ServeHTTP(refused, bare)
	if refused.Code != http.StatusForbidden {
		t.Fatalf("POST without a token: got status %d, want %d", refused.Code, http.StatusForbidden)
	}

	token, cookie := httputil.CSRFTestToken(guard)
	if token == "" || cookie == nil {
		t.Fatal("CSRFTestToken returned no token or no cookie")
	}

	signed := httptest.NewRequest(http.MethodPost, "/logout", nil)
	signed.RemoteAddr = "127.0.0.1:1234"
	signed.AddCookie(cookie)
	signed.Header.Set(httputil.DefaultCSRFHeaderName, token)
	accepted := httptest.NewRecorder()
	logout.ServeHTTP(accepted, signed)
	if accepted.Code != http.StatusNoContent {
		t.Fatalf("POST with the token: got status %d, want %d", accepted.Code, http.StatusNoContent)
	}
}
```

**Hosts outside appkit.** cqrs-htmx ships the one-call chain `RecommendedSecurityMiddleware`: recovery,
security headers and a per-request nonce with a policy of its own, read with `httputil.NonceFromRequest`,
which has the signature the `Nonce` hook takes. It leaves CSRF to you; `httputil.CSRFMiddleware` takes an
`httputil.CSRFConfig` directly, and `security.CSRF` only strips a `*` from `TrustedOrigins` with a warning.
The caveat stands: the security module's go.mod requires the lifecycle module. The command
`go get github.com/larsartmann/go-appkit/security` brings the lifecycle module into your module graph, although the
`security` package itself imports nothing from it.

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

For a shell mounted on a lifecycle `appkit.Service` through published tags, the reference is the integration module's
`integration/appshell_e2e_test.go` (`TestAppshellMountsOnCoreServiceThroughPublishedTags`): a document with the
service's `Server-Timing` header, an htmx partial, a locked page with its lock view and banner, a member page, and the
script-free partial check, all against the released module.

## Build & verify

Hermetic commands, run from the repository root:

```bash
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.5 go build ./...
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.5 go vet ./...
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.5 go test ./... -race -count=1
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
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.5 go run github.com/a-h/templ/cmd/templ@v0.3.1100 fmt .
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.5 go run github.com/a-h/templ/cmd/templ@v0.3.1100 generate
cd appshell && GOWORK=off GOTOOLCHAIN=go1.27.5 go mod tidy
```

`TestClassInventoryFreshness` guards the class inventory: it fails when `appshell-classes.txt` lags the package sources, and its message names the command that regenerates the file.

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
