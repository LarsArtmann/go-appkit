package httpx

import (
	"bytes"
	"encoding/json/v2"
	"errors"
	"io"
	"net/http"

	errorfamily "github.com/larsartmann/go-error-family"
)

// errorResponse is the JSON error contract. Field names match the
// errorpages module's JSON rendering (templ-components/errorpage's
// errorResponse) so one taxonomy serves two surfaces: errorpages for the
// pretty HTML, httpx for the API. Fields outside this set (diagnostic
// context values, cause chains, timestamps) are deliberately omitted —
// they are developer diagnostics and the no-leak contract keeps them off
// the wire.
type errorResponse struct {
	Family  string `json:"family"`
	Code    string `json:"code,omitempty"`
	Message string `json:"message"`
	Why     string `json:"why,omitempty"`
	Fix     string `json:"fix,omitempty"`
}

// WriteError renders err as the classified JSON error response: the HTTP
// status comes from [errorfamily.HTTPStatus] (the same mapping errorpages
// uses), the message passes the no-leak sanitizer (see SanitizeErrorMessage),
// and code/why/fix derive from the classification when the error is one.
// A nil error writes nothing — callers should check errors before reaching
// for the response.
func WriteError(w http.ResponseWriter, r *http.Request, err error) {
	if err == nil {
		return
	}

	family := errorfamily.Classify(err)

	resp := errorResponse{ //nolint:exhaustruct_v5 // Why and Fix are set conditionally below, from the classification
		Family:  family.String(),
		Code:    errorfamily.Code(err),
		Message: SanitizeErrorMessage(err),
	}

	if classified, ok := errors.AsType[errorfamily.Classified](err); ok {
		resp.Why = classified.ErrorFamily().DefaultWhy()
		resp.Fix = classified.ErrorFamily().DefaultFix()
	}

	var buf bytes.Buffer

	encodeErr := json.MarshalWrite(&buf, resp)

	w.Header().Set("Content-Type", "application/json")

	if encodeErr != nil {
		// The classified response itself failed to encode (a sanitized
		// message can still carry invalid UTF-8). Fall back to a static,
		// always-valid body instead of an empty one.
		w.WriteHeader(errorfamily.HTTPStatus(err))
		_, _ = io.WriteString(w, `{"family":"`+family.String()+`"}`)

		return
	}

	w.WriteHeader(errorfamily.HTTPStatus(err))
	_, _ = w.Write(buf.Bytes())
}
