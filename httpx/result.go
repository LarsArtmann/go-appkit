package httpx

import (
	"bytes"
	"encoding/json/v2"
	"net/http"
	"reflect"

	errorfamily "github.com/larsartmann/go-error-family"
)

// resultWriter wraps the ResponseWriter to record whether the wrapped
// handler function wrote its own response. It forwards Unwrap so
// http.ResponseController (and everything reachable through it: Flusher,
// Hijacker, per-request deadlines) stays reachable from inside handlers —
// a wrapper that hides those interfaces is the SSE-stall class of bug the
// W3 battery exists to prevent.
type resultWriter struct {
	http.ResponseWriter

	didWrite bool
}

func (w *resultWriter) Write(b []byte) (int, error) {
	w.didWrite = true

	//nolint:wrapcheck // the wrapper IS the pass-through by design; the handler decides on errors
	return w.ResponseWriter.Write(b)
}

func (w *resultWriter) WriteHeader(status int) {
	w.didWrite = true

	w.ResponseWriter.WriteHeader(status)
}

// Unwrap exposes the underlying writer to http.ResponseController.
func (w *resultWriter) Unwrap() http.ResponseWriter {
	return w.ResponseWriter
}

// ResultHandler converts a function returning (T, error) into an
// http.Handler. A nil error serializes T as JSON with status 200 (204 when
// T is a nil pointer — there is no payload to speak of); a non-nil error
// renders through the classified error contract (see WriteError) with the
// status from go-error-family's taxonomy.
//
// A handler function that writes to c.ResponseWriter directly (file
// download, SSE stream, custom encoding) takes ownership: the battery
// skips its own serialization once any write has gone through.
//
// A success status other than 200 rides [WithStatus]: return
// httpx.WithStatus(http.StatusAccepted, job) from a handler whose result
// type is httpx.Status[*Job]. Everything else about the happy path —
// serialization, the direct-write ownership rule — is unchanged.
func ResultHandler[T any](fn func(c *Context) (T, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		recWriter := &resultWriter{ResponseWriter: w, didWrite: false}
		ctx := &Context{ResponseWriter: recWriter, Request: r}

		result, err := fn(ctx)
		if err != nil {
			WriteError(w, r, err)

			return
		}

		if recWriter.didWrite {
			return
		}

		writeResult(ctx, result)
	})
}

// Status is a ResultHandler result carrying its own success status — the
// 202-accepted job dispatch, the 201 create — with the payload the battery
// serializes exactly as it does for the default 200. Build it with
// [WithStatus].
type Status[T any] struct {
	Code int
	Body T
}

// WithStatus pairs a 2xx status with the payload ResultHandler serializes.
func WithStatus[T any](code int, body T) Status[T] {
	return Status[T]{Code: code, Body: body}
}

// statusBearer is the type-erased view of a Status result at the writeResult
// boundary.
type statusBearer interface {
	SuccessStatus() (int, any)
}

// SuccessStatus implements the internal unwrapping seam.
func (s Status[T]) SuccessStatus() (int, any) { return s.Code, any(s.Body) }

// writeResult serializes the happy path: 204 for nil-pointer payloads,
// JSON 200 otherwise, or the status a [Status] result names. Called only
// when the handler function has not written its own response (the caller
// checks the recording writer).
func writeResult(ctx *Context, result any) {
	status := http.StatusOK

	if wrapped, ok := result.(statusBearer); ok {
		status, result = wrapped.SuccessStatus()

		// A non-2xx code is a handler bug: the error side of the battery
		// owns failure statuses, so answer 500 without echoing the payload.
		if status < 200 || status > 299 {
			WriteError(ctx.ResponseWriter, ctx.Request, errorfamily.NewCorruption(
				"httpx.success_status_invalid",
				"WithStatus needs a 2xx code; return an error for any failure status",
			))

			return
		}
	}

	if isNilValue(result) || status == http.StatusNoContent {
		ctx.ResponseWriter.WriteHeader(http.StatusNoContent)

		return
	}

	var buf bytes.Buffer

	// Serialize before the status is committed: an in-memory value CAN
	// fail to encode (an unsafe string or any carrying invalid UTF-8),
	// and only before the header is written is there an honest 500 left
	// to answer with.
	if err := json.MarshalWrite(&buf, result); err != nil {
		WriteError(ctx.ResponseWriter, ctx.Request, errorfamily.NewCorruption(
			"httpx.result_encode_failed",
			err.Error(),
		))

		return
	}

	ctx.ResponseWriter.Header().Set("Content-Type", "application/json")
	ctx.ResponseWriter.WriteHeader(status)
	_, _ = ctx.ResponseWriter.Write(buf.Bytes())
}

// isNilValue reports whether the happy path carries no payload: an
// untyped nil or a nil pointer of any type (including typed nils like
// (*Thing)(nil)). Values of non-pointer kinds always serialize — an
// empty struct is information. Takes any (not a generic T) because the
// writeResult boundary erases the type parameter: a generic would see
// Kind Interface there and never detect the nil.
func isNilValue(v any) bool {
	if v == nil {
		return true
	}

	rv := reflect.ValueOf(v)

	return rv.Kind() == reflect.Pointer && rv.IsNil()
}
