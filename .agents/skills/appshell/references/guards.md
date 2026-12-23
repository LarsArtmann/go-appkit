# The guards of an appkit-hosted shell

Which guard wraps a request in which order, which of them a preset-hosted app already has, and which
test proves each one. The wiring code and the rules live in the appshell README chapter
[Nonce, CSP and CSRF](../../../../appshell/README.md#nonce-csp-and-csrf); this file repeats no code
from it and carries only the order, the provenance and the tests.

## The chain, in order

A request to a page of a shell hosted on the appkit `Service` passes, from the outside in:

1. **The outer middlewares.** You provide them through `ServiceConfig.OuterMiddlewares`; the field
   wraps the entire chain, default stack included, outermost, before Recovery, and tracing is the
   canonical case (go-appkit `config.go`; root README,
   [Middleware](../../../../README.md#middleware)). The preset puts the otel middleware there when
   the `APPKIT_OTEL` leg resolves on (`preset.New`, preset/preset.go).
2. **The default stack.** The lifecycle module provides it, in exactly this order: ServerTiming, then Recovery,
   RequestID, Logging, Timeout, SecurityHeaders (`defaultMiddlewareStack` in go-appkit
   `middleware.go`; root README, [Middleware](../../../../README.md#middleware)).
3. **The nonce and CSP middleware.** You provide it and append it through
   `ServiceConfig.ExtraMiddlewares`, which appends to the default stack. It mints one nonce per
   request, names it in the `Content-Security-Policy` header and stores it in the request context.
   Recipe: [Nonce, CSP and CSRF](../../../../appshell/README.md#nonce-csp-and-csrf).
4. **The CSRF middleware.** You provide it (`security.CSRF`) and wrap each mutating handler with it
   as you register the route, and the pages through the shell's `Config.Wrap`, which wraps page
   routes only. Recipe: [Nonce, CSP and CSRF](../../../../appshell/README.md#nonce-csp-and-csrf).
5. **The handler.** `Mount` registers only the pages declared on the builder, so nothing the shell
   does guards a mutation: your CSRF wrapper is the only guard a mutating route meets.

Append, never replace: `Middlewares` replaces the default stack and drops Recovery, Logging and the
default SecurityHeaders with it; `ExtraMiddlewares` keeps them and adds yours (go-appkit
`config.go`, `ServiceConfig.Middlewares` and `ServiceConfig.ExtraMiddlewares`). And keep one mux and
one chain: a page from a second chain carries a nonce the response header does not name, so its
inline scripts do not run; the gate for that trap is the refused-POST test (SKILL.md, section 3).

## What a preset-hosted app already has

`APPKIT_SECURITY` picks `none`, `standard` or `strict`; absent means `none` (preset/doc.go, the
grammar). The preset adds no capability of its own: `securityMiddlewares` composes shipped security
middleware only (preset/security.go). The guard set per profile:

- **`none`:** Recovery, RequestID, Logging, Timeout and the basic SecurityHeaders set, all from the
  lifecycle module default stack: `preset.New` sets no `Middlewares` of its own and no security leg joins
  (preset/preset.go, `New`; go-appkit `middleware.go`).
- **`standard`:** the `none` set plus the security leg, which appends `security.SecurityHeaders`
  with `security.Production` and `security.BodyLimit` (the 1 MiB default) through
  `ExtraMiddlewares` (`securityMiddlewares` in preset/security.go; `applySecurity` in
  preset/preset.go). Header writes use Set semantics, so the profile's environment-tuned values win
  over the basic set; HSTS is production-only, so dev and staging stay clean over plain http
  ([security README](../../../../security/README.md#batteries)).
- **`strict`:** the `standard` set plus `security.OriginCheck` over the allowlist in
  `Config.Security.Origins` (preset/security.go); strict without Origins is rejected at `New`
  (preset/security.go and preset/doc.go).
- **Every profile:** nonce, CSP and CSRF are absent. Minting the nonce, sending the policy and
  wrapping mutations stay the app's work, and so do the shell's two hooks, `Config.Nonce` and
  `Config.CSRFHeaders`: the shell validates no CSRF and sets no policy header.

A profile set in code composes like the env pick: `resolveLegs` resolves both to the same profile,
so `Config.Security` with `Enabled`, `Profile` and `Origins` arms the same middlewares
(preset/security.go; preset/env.go, `resolveLegs`). No profile mints a nonce, so `Config.Nonce`
reads what your own appended middleware stored: the middleware keeps it with `security.WithNonce`,
and the hook bridges from the request with `security.NonceFromContext(r.Context())`, the security
package's context reader (recipe in the chapter).

## Origin and the loopback policy

`security.OriginCheck(allowedOrigins []string, logger *slog.Logger)` validates the request's Origin
header, falling back to the Referer's origin, against the allowlist. Same-origin requests are always
allowed; a request with no Origin and no Referer passes, because machine clients send neither; a
cross-origin request must appear in the allowlist; a rejected one gets 403 with `ORIGIN_REJECTED`
(security/origin_check.go; the battery row in the
[security README](../../../../security/README.md#batteries)). An empty allowlist or a `*` entry
means allow-all and is logged once at construction. The preset arms the check only under
`APPKIT_SECURITY=strict`, with the allowlist from `Config.Security.Origins`.

A UI bound to loopback needs no login by the fleet's current decision; a LAN or mobile UI changes
the guard posture and waits for an owner gate. For the daemon host and its address, open
[hosts.md](hosts.md).

## The tests

`appshelltest` ships the partials check (`TestPartialsScriptFree`) and no render helper, so render a
document by requesting the quick start's `GET /{$}` page through `httptest`, with the shell mounted
by `shell.Mount(appshell.MuxRouter(mux))` (appshell README,
[Testing your shell](../../../../appshell/README.md#testing-your-shell) and
[Quick start](../../../../appshell/README.md#quick-start)).

| Guard         | The test, or the assertion to write                                                                                                                                                                                                                                  | The source of the expected behavior                                      |
| ------------- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------ |
| Nonce and CSP | No named test exists: assert that every inline script element of a rendered document carries a `nonce` attribute equal to the nonce named in the response's `Content-Security-Policy` header.                                                                        | [Nonce, CSP and CSRF](../../../../appshell/README.md#nonce-csp-and-csrf) |
| CSRF          | `TestMutationNeedsCSRFToken`: a POST without a token is refused with 403 Forbidden; a POST with the token from `httputil.CSRFTestToken` is accepted with 204 No Content.                                                                                             | [Nonce, CSP and CSRF](../../../../appshell/README.md#nonce-csp-and-csrf) |
| Origin        | No named test in the security README: assert that a POST whose Origin names an origin outside the allowlist and not the serving host is refused with 403 `ORIGIN_REJECTED`, that a same-origin POST passes, and that a request with no Origin and no Referer passes. | security/origin_check.go, `OriginCheck`                                  |

Run the refused-POST test against the guard alone, as the chapter does: it pins the CSRF middleware
itself, not the shell around it.
