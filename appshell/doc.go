// Package appshell is the composition layer over the templ-components view
// primitives: one place where an app declares its pages, links, sections, gates
// and slot contributions, and from which every navigation surface (sidebar,
// mobile navigation, document title) is projected.
//
// It exists because every app re-assembles the same shell by hand. Each service
// builds its own sidebar from its own page list, decides on its own whether a
// request wants a full document or only the content region, and wires the
// client runtime script its own way. The differences between those apps live
// in the pages they declare, not in the frame around them, so the frame is
// stated once here and reused.
//
// A shell goes through two stages, which are two types. A Builder is the
// mutable boot stage: the app records its declarations on it. Build freezes
// them into a Shell, which has no mutators and is safe for concurrent
// requests. Because the frozen type cannot change, nothing can mutate after
// the routes are mounted.
//
// # Two ways to use a shell
//
// With served pages, the app declares Page values on a Builder, calls Build,
// mounts the Shell with Shell.Mount on a Router, and lets each Page.Render
// return the content component. The shell then owns the routes and the gates
// and wraps every page answer in the frame or the content region.
//
// With framed handlers, the app keeps its own handlers and calls Shell.Frame
// for a document and Shell.Region for a partial answer, deciding between the
// two with Shell.IsPartial. The gates are then the app's to apply.
//
// # What one request gets
//
// A partial detector chosen through Config.Partial decides between a full
// document and the content region alone. The default detector is
// ByRuntimeHeader. A history-restore request is always answered with a
// document. A partial answer carries no script, and slot contributions are
// rendered only for a document because slots live in the frame.
//
// # The one error gate
//
// The declaration methods of Builder only record and never return an error.
// Build is the single gate: it returns one Rejection from the go-error-family
// library with the code appshell.invalid, and that one error names every
// problem, each attributed to the contributor that recorded it. Match the
// error through that code with the helpers of go-error-family. A bad route
// pattern is reported the same way instead of panicking.
//
// # Client runtimes
//
// The shell never emits a CDN script. An empty Config.HTMXSrc means the
// embedded htmx of templ-components. Config.DatastarSrc is required when the
// runtimes include RuntimesDatastar or RuntimesBoth; Build rejects a shell
// that names Datastar without it. With RuntimesNone the document loads no
// runtime script.
//
// The package depends on no other module of go-appkit. The Router interface is
// structural, so any service with the matching Handle method satisfies it,
// and MuxRouter adapts a plain http.ServeMux. The full contract, the design
// reasoning and the migration notes live in the design note
// docs/planning/2026-12-03_ui-composition-shell-design-note.md of the
// go-appkit repository.
package appshell
