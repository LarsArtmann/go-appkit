package appshell

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
	"github.com/larsartmann/templ-components/utils/wire"
)

const (
	htmlContentType   = "text/html; charset=utf-8"
	selectorPrefix    = "#"
	datastarModeOuter = "outer"
	scriptOpening     = "<script"

	statusOK          = http.StatusOK
	statusServerError = http.StatusInternalServerError
)

// MuxRouter adapts a standard ServeMux to the shell's Router. A pattern the mux
// refuses comes back as a Rejection naming the pattern instead of a panic. A
// ServeMux has nowhere to record the route summary, so the summary is dropped.
func MuxRouter(mux *http.ServeMux) Router {
	return muxRouter{mux: mux}
}

// muxRouter is the Router MuxRouter returns.
type muxRouter struct {
	mux *http.ServeMux
}

// Handle registers the pattern on the mux inside a recover.
func (m muxRouter) Handle(pattern string, handler http.Handler, _ string) (err error) {
	defer func() {
		value := recover()
		if value == nil {
			return
		}

		err = routeRejection(
			pattern,
			//nolint:err113 // a recovered panic value is converted into an error here
			fmt.Errorf("%v", value),
		)
	}()

	m.mux.Handle(pattern, handler)

	return nil
}

// Mount registers every served page of the shell on the Router, in registration
// order, and never registers a Link. The first pattern the Router refuses ends
// the loop with a Rejection naming it; routes registered before it stay.
func (s *Shell) Mount(r Router) error {
	for _, page := range s.tables.order {
		err := r.Handle(page.page.Pattern, s.serve(page), page.meta.Title)
		if err != nil {
			return routeRejection(page.page.Pattern, err)
		}
	}

	return nil
}

// serve returns the handler of one page. The gate decides first: a hidden page
// answers 404 without Wrap and Render, a locked page renders the lock view, and
// an allowed page runs Render. No status is written before the content is known.
func (s *Shell) serve(page *frozenPage) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		verdict := s.access(page.page.Requires, r)
		if verdict == AccessHide {
			http.NotFound(w, r)

			return
		}

		s.wrapped(page, verdict).ServeHTTP(w, r)
	})
}

// wrapped applies Config.Wrap, or the identity, around the handler that produces
// the content of the page for the given gate verdict. The pageWriter is made
// from the writer the Wrap chain hands down, so a middleware that wraps the
// response writer sees the status and the body of the page.
func (s *Shell) wrapped(page *frozenPage, verdict Access) http.Handler {
	produce := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.produce(page, verdict, newPageWriter(w), r)
	})
	if s.cfg.Wrap == nil {
		return produce
	}

	return s.cfg.Wrap(page.meta, produce)
}

// produce runs the allowed or the locked path of a page on its pageWriter.
func (s *Shell) produce(page *frozenPage, verdict Access, w *pageWriter, r *http.Request) {
	meta := page.meta

	switch verdict {
	case AccessHide:
		return
	case AccessLock:
		meta.Locked = true
		s.answer(w, r, meta, s.lockView(meta, r))
	case AccessAllow:
		content, err := page.page.Render(w, r)
		if err != nil {
			s.writeError(w, r, meta, err)

			return
		}

		if content == nil || w.wrote {
			return
		}

		s.answer(w, r, meta, content)
	}
}

// pageWriter wraps the response writer a page renders on. It records the first
// status and whether a body was written, so the shell can tell a page that
// answered itself from one that returned a component.
type pageWriter struct {
	http.ResponseWriter

	status int
	wrote  bool
}

// newPageWriter wraps the given response writer.
func newPageWriter(w http.ResponseWriter) *pageWriter {
	return &pageWriter{ResponseWriter: w, status: 0, wrote: false}
}

// WriteHeader forwards the first status and ignores every later one.
func (w *pageWriter) WriteHeader(status int) {
	if w.status != 0 {
		return
	}

	w.status = status
	w.ResponseWriter.WriteHeader(status)
}

// Write records that a body was written and forwards it.
func (w *pageWriter) Write(body []byte) (int, error) {
	w.wrote = true

	//nolint:wrapcheck // a response writer's write error is forwarded unchanged
	return w.ResponseWriter.Write(body)
}

// Unwrap returns the real writer, so http.ResponseController reaches it.
func (w *pageWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// answer renders the content in the region for a partial request and in the
// frame for a document into a buffer, then writes the buffer. A partial answer
// that carries a script element takes the error path instead.
func (s *Shell) answer(w *pageWriter, r *http.Request, page PageMeta, content templ.Component) {
	partial := s.IsPartial(r)

	var view templ.Component
	if partial {
		//nolint:contextcheck // the request carries its context
		view = s.Region(page, content, r)
	} else {
		//nolint:contextcheck // the request carries its context
		view = s.Frame(page, content, r)
	}

	var buf bytes.Buffer

	err := view.Render(r.Context(), &buf)
	if err != nil {
		s.writeError(w, r, page, err)

		return
	}

	if partial && bytes.Contains(bytes.ToLower(buf.Bytes()), []byte(scriptOpening)) {
		s.writeError(w, r, page, partialScriptError(page.ID))

		return
	}

	if wire.IsDatastar(r) {
		w.Header().Set(wire.HeaderDatastarSelector, selectorPrefix+s.contentID)
		w.Header().Set(wire.HeaderDatastarMode, datastarModeOuter)
	}

	w.Header().Set("Content-Type", htmlContentType)

	if w.status == 0 {
		w.WriteHeader(statusOK)
	}

	_, _ = w.Write(buf.Bytes())
}

// writeError answers a request with an error. Config.ErrorView owns the response
// when it is set; otherwise the built-in error view answers with the status and
// the message wireError derives, in the region for a partial and in the frame
// for a document.
func (s *Shell) writeError(w *pageWriter, r *http.Request, page PageMeta, err error) {
	if s.cfg.ErrorView != nil {
		s.cfg.ErrorView(w, r, err)

		return
	}

	status, message := wireError(err)
	partial := s.IsPartial(r)

	var view templ.Component
	if partial {
		//nolint:contextcheck // the request carries its context
		view = s.Region(page, s.errorView(status, message), r)
	} else {
		//nolint:contextcheck // the request carries its context
		view = s.Frame(page, s.errorView(status, message), r)
	}

	var buf bytes.Buffer

	renderErr := view.Render(r.Context(), &buf)
	if renderErr != nil {
		http.Error(w, errorfamily.Orchestration.DefaultMessage(), statusServerError)

		return
	}

	w.Header().Set("Content-Type", htmlContentType)
	w.WriteHeader(status)
	_, _ = w.Write(buf.Bytes())
}

// wireError returns the status and the message an error puts on the wire. A
// client family keeps its status and its own message; every other family answers
// 500 with the default message of its family, so no cause chain reaches the wire.
func wireError(err error) (int, string) {
	family := errorfamily.Classify(err)
	if family != errorfamily.Rejection && family != errorfamily.Conflict {
		return statusServerError, family.DefaultMessage()
	}

	own, ok := errors.AsType[*errorfamily.Error](err)
	if !ok {
		return errorfamily.HTTPStatus(err), err.Error()
	}

	return errorfamily.HTTPStatus(err), own.Message()
}
