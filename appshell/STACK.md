# STACK — appshell

> The deliberate foundation of this module: every significant dependency was
> chosen, not accumulated. Recorded 2026-12-05 from the design note's owner
> gates of 2026-12-04, in the shape the stack-selection skill owes at
> inception (profile: Go library, UI composition over templ).
> This is a LIVING document — update the row when the reason changes, delete
> the row when the dependency goes.
> Enforced by `stack-selection/scripts/stack-drift-check.sh appshell`:
> every direct github.com/larsartmann/* require must have a Chosen foundation
> row. Exit 0 = consistent; exit 1 = undeclared or contradicted dep; exit 2 =
> this file is missing.

## Profile

| Axis         | Answer                                                                                                                     |
| ------------ | -------------------------------------------------------------------------------------------------------------------------- |
| Shape        | library (a satellite module of go-appkit)                                                                                  |
| Domain       | UI composition: a page registry frozen into a shell that projects the navigation and renders documents and partial answers |
| Persistence  | none                                                                                                                       |
| Interfaces   | HTTP; HTML documents and htmx or Datastar partial answers                                                                  |
| Scale target | any single-process app; a Shell is frozen and safe for concurrent requests                                                 |
| Constraints  | no go-appkit sibling import; no runtime embedded or emitted from a CDN; published family tags only                         |

## Chosen foundation

| Category                    | Choice (first-party = ★)                                                 | Why this, not that                                                                                                                                                                                          | Owning skill / docs                      | Revisit when                                                                                  |
| --------------------------- | ------------------------------------------------------------------------ | ----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------- | --------------------------------------------------------------------------------------------- |
| Components and layout       | ★ templ-components v1.28.0 (root, icons, utils, datastar; htmx indirect) | `layout.Base`, `layout.AppShell`, `navigation.SidebarNav`, `display.Drawer` and `datastar.SDKScript` are the fleet's rendering contract; a private markup layer would fork the design system the apps share | `templ-components` skill; module README  | templ-components ships a sidebar item with per-item attributes (the shell's own list shrinks) |
| Component generator/runtime | github.com/a-h/templ v0.3.1100                                           | the version templ-components v1.28.0 selects and generates with (measured on a fresh module graph); the templ CLI on the machine prints v0.3.1123, which is not an upstream tag                             | `templ-components` skill; plan section 2 | templ-components moves its pin                                                                |
| Errors                      | ★ go-error-family v0.12.0                                                | one classification for Build, Mount and request errors, with the status and the public message derived from the family; `fmt.Errorf` chains would leave the status to each caller                           | `go-error-modernization` skill           | never for this module                                                                         |
| HTTP server                 | the standard library (`net/http`, `http.ServeMux`)                       | the shell renders and answers; the listener, the middleware and the lifecycle belong to the host (the go-appkit lifecycle module or any server), so the shell imports no server framework                   | go-appkit lifecycle module README        | never for this module                                                                         |

## Deliberately excluded

| Candidate                                               | Reason                                                                                                                                                                                                                             |
| ------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| the go-appkit lifecycle module and every sibling module | the shell stays usable by apps with or without it: `Router` is structural (one `Handle` method) and `MuxRouter` adapts a plain mux; an import would make the module wait on the lifecycle module's then-unpublished route registry |
| cqrs-htmx `setup`                                       | the direction is setup → appkit, never the reverse; the lint config's depguard rule denies the import                                                                                                                              |
| an embedded or CDN copy of htmx/Datastar                | owner gate 4 (design note section 10): the source of truth is the library's embed or a URL the app passes; the shell only wires sources                                                                                            |
| koanf, viper or any config loader                       | the shell takes a `Config` value; parsing the environment is `appkit/config`'s job                                                                                                                                                 |
| gorilla/mux, chi                                        | the standard mux accepts the page patterns; `MuxRouter` turns its panic into a Rejection                                                                                                                                           |
| go-codec                                                | the shell has no content negotiation and no JSON API                                                                                                                                                                               |
| testify                                                 | the repository's tests use the standard `testing` package                                                                                                                                                                          |
| samber/lo                                               | the module's call sites did not earn a runtime dependency; the standard library's `slices` and `maps` packages cover them                                                                                                          |

## Wiring order

1. **root**: `go get github.com/larsartmann/go-appkit/appshell@v0.1.0` (the first tag, cut 2026-12-07; before it, consumers had to require a commit). The module's graph brings templ-components v1.28.0 and go-error-family v0.12.0.
2. **root**: build the shell: `appshell.New(cfg)`, the record methods (`Section`, `Gate`, `Page`, `Link`, `Slot`, `Contribute`), then `Build`.
3. **root**: serve it: `shell.Mount(appshell.MuxRouter(mux))`, or frame your own handlers with `shell.Frame`, `shell.Region` and `shell.IsPartial`.
4. **root**: load the `templ-components` skill for component props, icons and the wire attributes.
5. **root**: pin the partial rule in the app's tests: `appshelltest.TestPartialsScriptFree(t, shell)`.
6. **root**: style the shell with the three lines of the [Stylesheets](README.md#stylesheets) chapter: the two templ-components lines plus appshell's own `@source "../vendor/github.com/larsartmann/go-appkit/appshell"` (the vendored layout), or appshell's inventory line `@source "./appshell-classes.txt"` (the synced layout; the inventory file ships with appshell v0.1.1); then serve the compiled file at `/app.css` and put `tc css check` in the verify gate.

## Decision log

- 2026-12-05 — Initial record (the appshell landing session). The choices were made by the design note v4.1 and its owner gates of 2026-12-04; this file records them as the stack-selection skill owes at inception. Not registered in `meta`: the module is a satellite of the registered go-appkit project.
