---
name: appshell
description: >-
  Use this skill when a Go service needs a web UI or a browser surface. Triggers on "add a web UI",
  "dashboard page", "browser surface", "mount a shell", "style appshell", "CSRF for htmx", adding a
  page to a shell, serving a stylesheet for templ-components inside a shell, and bumping or reviewing
  a repo that imports github.com/larsartmann/go-appkit/appshell. Use it even when the library is not
  named. It gives the order of the work, the traps that fail silently and the definition of done, each
  routed to the one document that owns it, so the service gets a styled, guarded shell without a
  source audit. Not for authoring or styling a component (the templ-components skill), CQRS panels,
  an event-sourced app, login or user management (the cqrs-htmx skill), or a static site or a docs
  site (the website-launch skill).
metadata:
  tags: appshell, go-appkit, templ, templ-components, htmx, server-rendered-ui, csp, csrf
---

# Using appshell superbly

This skill is a router. It carries the order of the work, the traps that fail silently and the
definition of done; every fact lives once, in the document a step names. Read the sections in order,
open the named document before you act, and stop at the first rule that applies. Each trap in
section 3 is silent (the page renders unstyled or unguarded and nothing errors), so never wire the
shell from memory and never name an appshell API the appshell README does not show.

## 1. Stop rule: is there a browser at all?

Look for what would open a page: a request that wants HTML, a templ file, or a user asking for a
page or a dashboard.

- **API only** (the clients are other programs): no UI. Write a short verdict,
  `NOT APPLICABLE: no browser asks for this service`, with the evidence (what the daemon serves
  instead), and stop. Do not mount a shell for a client that never renders one.
- **An app with an event store:** start on the cqrs-htmx `setup` module instead, with the
  `cqrs-htmx` skill.
- **A static site or a docs site:** the `website-launch` skill.
- **A component to author or style, not a page to mount:** the `templ-components` skill.
- **A browser asks for the pages of a Go service:** continue.

## 2. The path in eight steps

Read the rows in order and open the document a row names before you act on it. This file holds the
order and no snippet: each fact stays in the document the last column links.

| Step | Action                                                                                                                                                | The fact lives in                                                                                                          |
| ---- | ----------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------------------------- |
| 0    | Apply the stop rule: is there a browser at all?                                                                                                       | [Section 1](#1-stop-rule-is-there-a-browser-at-all)                                                                        |
| 1    | Pick the host: the appkit `Service` with `shell.Mount(svc)`, any mux with `MuxRouter`, or framed handlers. Keep one mux and one chain.                | [Two ways to use a shell](../../../appshell/README.md#two-ways-to-use-a-shell), [references/hosts.md](references/hosts.md) |
| 2    | Pin appshell and the templ generator through a `tool` directive at the version the module graph selects. Commit the generated files. Add a drift leg. | [references/templ-toolchain.md](references/templ-toolchain.md)                                                             |
| 3    | Deliver the stylesheet, vendored or synced, with appshell's line. Put `tc css check` in the gate. Serve the artifact at `CSSPath`.                    | [Stylesheets](../../../appshell/README.md#stylesheets), [references/css-delivery.md](references/css-delivery.md)           |
| 4    | Declare the shell: `appshell.New(Config)`, pages on the `Builder`, `Build` as the one error gate, then `Mount`.                                       | [Declaration](../../../appshell/README.md#declaration)                                                                     |
| 5    | Serve the runtimes and assets: htmx inline by default; Datastar through `ScriptHandler()` and `DatastarSrc`.                                          | [Runtime and assets](../../../appshell/README.md#runtime-and-assets)                                                       |
| 6    | Add the guards: recovery, headers, nonce and CSP, logging. Put CSRF around the mutating routes. Set the `Nonce` and `CSRFHeaders` hooks.              | [Nonce, CSP and CSRF](../../../appshell/README.md#nonce-csp-and-csrf), [references/guards.md](references/guards.md)        |
| 7    | Verify: `tc doctor`, `tc css check`, `tc lint`, the templ drift leg, `appshelltest`, the refused-POST test, one render-verify.                        | [references/verify-and-ux.md](references/verify-and-ux.md)                                                                 |
| 8    | Close against the UX definition of done.                                                                                                              | [references/verify-and-ux.md](references/verify-and-ux.md)                                                                 |

## 3. Traps that fail silently

Each trap below looks finished until its gate runs. Each line names that gate.

- **An unstyled shell** (the page renders bare): the stylesheet gate (`tc css check`) plus the
  appshell class grep of section 4.
- **A second middleware chain without the nonce:** the nonce test of
  [guards.md](references/guards.md) (the document's inline scripts carry the nonce its CSP header names), and a
  CSP error in the browser console.
- **A mutating route registered outside the CSRF wrapper:** the refused-POST test.
- **Stale generated files after a templ bump:** the templ drift leg.
- **A gitignored vendor tree:** the stylesheet gate in CI.
- **A script element inside a partial answer:** `appshelltest.TestPartialsScriptFree`.

## 4. Definition of done

The complete list, with its commands and its UX items, is
[references/verify-and-ux.md](references/verify-and-ux.md). Five checks are never optional:

1. `tc css check` passes. Until the templ-components release that learns appshell's inventory, also
   grep the compiled stylesheet for one class only appshell's templates use (the appshell class grep).
2. The templ drift leg passes: the committed generated files are what the pinned generator writes.
3. `appshelltest.TestPartialsScriptFree` passes.
4. The refused-POST test passes: a POST without a token is refused.
5. One render-verify of the real page: its body carries the stylesheet link and a library class.

## 5. Wiring order

Wire in this order. Each line opens the document that owns it.

1. Pins: [references/templ-toolchain.md](references/templ-toolchain.md).
2. The stylesheet entry: [references/css-delivery.md](references/css-delivery.md).
3. The shell and its pages: [references/hosts.md](references/hosts.md).
4. The runtimes and assets route: [Runtime and assets](../../../appshell/README.md#runtime-and-assets).
5. The guards and the tests: [references/guards.md](references/guards.md) and
   [references/verify-and-ux.md](references/verify-and-ux.md).

## References

- [references/css-delivery.md](references/css-delivery.md): how does the stylesheet reach the
  browser? Both layouts with their lines, the gate, serving at `CSSPath`, and the bump procedure.
- [references/templ-toolchain.md](references/templ-toolchain.md): how is the templ generator pinned
  and its output kept fresh? The `tool` directive, committed generated files, the drift leg.
- [references/hosts.md](references/hosts.md): where does the shell mount? The appkit `Service`, a
  plain mux, framed handlers, the go-daemon host, and why one mux and one chain.
- [references/guards.md](references/guards.md): which guards sit in the chain, in which order, and
  which test proves them?
- [references/verify-and-ux.md](references/verify-and-ux.md): which commands prove the wiring, and
  when is the UX done?
