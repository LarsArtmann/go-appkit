# Appshell hosts

Step 1 of the path picks the host: the process that owns the listener and hands the shell its router. The
signatures and the worked examples of the three mounting ways live in the appshell README, chapter
[Two ways to use a shell](../../../../appshell/README.md#two-ways-to-use-a-shell). This file carries only the
choice, the consequence of each choice, and the one host that needs a stated readiness ordering.

## Three hosts, one mux

| Host                   | Give the shell                         | Remember                                             |
| ---------------------- | -------------------------------------- | ---------------------------------------------------- |
| appkit `Service`       | `shell.Mount(svc)`                     | Via Handle: served AND listed; via Mux: served only. |
| plain `*http.ServeMux` | `shell.Mount(appshell.MuxRouter(mux))` | Refused pattern: `Rejection`, not panic.             |
| framed handlers        | `Frame`, `Region`, `IsPartial`         | Your handler keeps status and headers.               |

**The appkit `Service`.** Its `Handle(pattern, handler, summary) error` is the one method the shell's
`Router` asks for, so `shell.Mount(svc)` mounts straight onto an app hosted on the lifecycle module. The doc comment of `Handle`
fixes the consequence: a route registered through `Handle` or `HandleFunc` is served AND listed in the
endpoint listing, so the listing can never omit it; a route registered directly on `Service.Mux` bypasses the
listing and is served but absent from it. The route methods live in the lifecycle module's README under
[Endpoint listing (opt-in route registry)](../../../../README.md#endpoint-listing-opt-in-route-registry).

**A plain mux.** `appshell.MuxRouter(mux)` adapts a `*http.ServeMux`, or any router with a matching `Handle`
method. A pattern the mux refuses comes back from `Mount` as a `Rejection` naming the pattern, with the code
`appshell.route_rejected`, instead of the panic `http.ServeMux` raises; routes registered before it stay. A
`ServeMux` has nowhere to record the route summary, so the summary is dropped.

**Framed handlers.** For pages outside the shell's own routes, keep your handler and call the shell per
request:

```go
func (s *Shell) Frame(page PageMeta, content templ.Component, r *http.Request) templ.Component
func (s *Shell) Region(page PageMeta, content templ.Component, r *http.Request) templ.Component
func (s *Shell) IsPartial(r *http.Request) bool
```

`Frame` returns the full document and `Region` the partial answer; both return a component and never write to
the response writer, so the app keeps its own status and headers. `IsPartial` reports whether the request
wants a partial, as `Config.Partial` decides per request. The partial rules live in
[Partials](../../../../appshell/README.md#partials).

Whatever the host, the shell registers page patterns only and owns no listener: `Mount` registers every
served page on the router you hand it, in registration order, and never registers a `Link`. The listener, the
mux and the middleware chain stay the app's.

## One mux, one chain

Mount the shell on the one mux the listener serves, and put the middleware that creates the per-request nonce
and the CSRF wrapper on that same chain. A second chain that misses one of them fails silently: pages render
with scripts the CSP rejects, and mutating routes answer unguarded. [guards.md](guards.md) owns the wiring
and the order of the guards.

One appkit `Service` serves exactly one listener. The listener seam design note pins it under "Contract
pins": "Single-serve ownership carries over. A consumed listener cannot serve again (fresh `httputil.Server`
per `Start`, upstream contract)." The `ServiceConfig.Listener` field doc states the same shape: when set,
"the service serves on the pre-bound listener and Addr is ignored". A browser UI and a second protocol
therefore never become two listeners on one service: both are routes on the one mux, or the second one moves
to a different host, the daemon.

## The go-daemon host

On go-daemon (module `github.com/LarsArtmann/go-daemon`), a browser UI is a second server on the daemon, not
a second listener on the first server. Add it with the constructor the README shows for any network:

```go
func NewServer(network, addr string, opts ...ServerOption) *Server
func (s *Server) MarkReady(ctx context.Context)
// Lifecycle.DeferReady bool: Start skips the sd_notify READY=1 step
```

The call shape is `daemon.NewServer("tcp", "127.0.0.1:8080")`: server kind `tcp`, address loopback, the shape
the socket.go doc comment and the README both show. Keep the loopback address; a LAN or a mobile UI changes
the guard posture, and [guards.md](guards.md) owns that posture.

Readiness is the one host fact that needs a stated order. Each server sends READY on its own: step 5 of the
server lifecycle sends `sd_notify READY=1` at `Start` unless the `Lifecycle` sets `DeferReady`, and there is
no once-guard, so a second `MarkReady` call only repeats the notification. An app that must not report ready
before both servers serve sets the order itself: defer first, mark when every server serves.

Defer first: set `DeferReady: true` on every server's `Lifecycle`, so no `Start` sends READY on its own.
Mark when every server serves: call `MarkReady` exactly once, after `Start` is running; it calls
`NotifyReady`, which sends `sd_notify READY=1` (a no-op without `NOTIFY_SOCKET`), and starts the watchdog
keepalive.

go-daemon documents no two-server case, so treat this defer-and-mark order as the stated one for a daemon
that serves a protocol and a browser UI.
