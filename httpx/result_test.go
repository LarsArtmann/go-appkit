package httpx_test

import (
	"encoding/json/v2"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/larsartmann/go-appkit/httpx"
	errorfamily "github.com/larsartmann/go-error-family"
)

type thing struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func TestResultHandler_HappyPath(t *testing.T) {
	t.Parallel()

	handler := httpx.ResultHandler(func(_ *httpx.Context) (*thing, error) {
		return &thing{ID: "42", Name: "answer"}, nil
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/things/42", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	if got := rec.Result().Header.Get("Content-Type"); got != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got)
	}

	var got thing
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body %q: %v", rec.Body.String(), err)
	}

	if got.ID != "42" || got.Name != "answer" {
		t.Errorf("body = %+v, want the thing", got)
	}
}

// A nil-pointer result is 204: there is no payload, and a bare "null"
// body invites client bugs.
func TestResultHandler_NilResultIs204(t *testing.T) {
	t.Parallel()

	handler := httpx.ResultHandler(func(_ *httpx.Context) (*thing, error) {
		return nil, nil //nolint:nilnil // the nil result IS the test: it must render 204
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/things/none", nil))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}

	if rec.Body.Len() != 0 {
		t.Errorf("body = %q, want empty", rec.Body.String())
	}
}

// A handler that writes its own response (SSE, downloads) owns it: the
// battery must not append a JSON body, and Flusher-style reachability
// through http.ResponseController must survive the wrapper.
func TestResultHandler_DirectWriteTakesOwnership(t *testing.T) {
	t.Parallel()

	handler := httpx.ResultHandler(func(c *httpx.Context) (string, error) {
		flusher := http.NewResponseController(c.ResponseWriter)

		flushErr := flusher.Flush()
		if flushErr != nil {
			return "", flushErr //nolint:wrapcheck // test passthrough
		}

		_, _ = c.ResponseWriter.Write([]byte("streamed"))

		return "", nil
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/stream", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}

	if got := rec.Body.String(); got != "streamed" {
		t.Errorf("body = %q, want the streamed bytes only (no JSON append)", got)
	}
}

func TestResultHandler_ClassifiedErrorMapsStatus(t *testing.T) {
	t.Parallel()

	rejected := errorfamily.Newf(errorfamily.Rejection, "thing.not_found", "thing not found")

	handler := httpx.ResultHandler(func(_ *httpx.Context) (*thing, error) {
		return nil, rejected
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/things/42", nil))

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400 for the classified Rejection", rec.Code)
	}

	var body struct {
		Family  string `json:"family"`
		Code    string `json:"code"`
		Message string `json:"message"`
	}

	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error body %q: %v", rec.Body.String(), err)
	}

	if body.Family != "rejection" {
		t.Errorf("family = %q, want rejection", body.Family)
	}

	if body.Code == "" {
		t.Error("code empty: classified errors must carry their code on the wire")
	}
}

// TestResultHandler_WithStatus pins the success-status override: a Status
// result serializes its body under the code it names, defaulting to nothing.
func TestResultHandler_WithStatus(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		result     httpx.Status[*thing]
		wantCode   int
		wantBody   string
		wantNoBody bool
	}{
		{
			name:     "accepted with payload",
			result:   httpx.WithStatus(http.StatusAccepted, &thing{ID: "7"}),
			wantCode: http.StatusAccepted,
			wantBody: `{"id":"7","name":""}`,
		},
		{
			name:     "created with payload",
			result:   httpx.WithStatus(http.StatusCreated, &thing{ID: "9"}),
			wantCode: http.StatusCreated,
			wantBody: `{"id":"9","name":""}`,
		},
		{
			name:       "no content with payload writes no body",
			result:     httpx.WithStatus(http.StatusNoContent, &thing{ID: "1"}),
			wantCode:   http.StatusNoContent,
			wantNoBody: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			handler := httpx.ResultHandler(func(_ *httpx.Context) (httpx.Status[*thing], error) {
				return tc.result, nil
			})

			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/things", nil))

			if rec.Code != tc.wantCode {
				t.Fatalf("status = %d, want %d", rec.Code, tc.wantCode)
			}

			if tc.wantNoBody {
				if rec.Body.Len() != 0 {
					t.Errorf("body = %q, want none under 204", rec.Body.String())
				}

				return
			}

			if got := strings.TrimSpace(rec.Body.String()); got != tc.wantBody {
				t.Errorf("body = %s, want %s", got, tc.wantBody)
			}

			if got := rec.Result().Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
		})
	}
}

// TestResultHandler_WithStatusRejectsNon2xx: failure statuses belong to the
// error side; a non-2xx code in WithStatus is a handler bug and answers 500.
func TestResultHandler_WithStatusRejectsNon2xx(t *testing.T) {
	t.Parallel()

	handler := httpx.ResultHandler(func(_ *httpx.Context) (httpx.Status[*thing], error) {
		return httpx.WithStatus(http.StatusNotFound, &thing{ID: "404"}), nil
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/things/404", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}

	if strings.Contains(rec.Body.String(), "404") {
		t.Errorf("body %q echoes the payload of an invalid success status", rec.Body.String())
	}
}

// TestResultHandler_SuccessCarriesJSONContentType pins the issue #107 fix:
// every success response carries Content-Type application/json on the wire
// and in the recorder's first-write snapshot, for 200 and for WithStatus.
func TestResultHandler_SuccessCarriesJSONContentType(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		handler  http.Handler
		wantCode int
	}{
		{
			name: "200",
			handler: httpx.ResultHandler(func(_ *httpx.Context) (*thing, error) {
				return &thing{ID: "42", Name: "answer"}, nil
			}),
			wantCode: http.StatusOK,
		},
		{
			name: "201 via WithStatus",
			handler: httpx.ResultHandler(func(_ *httpx.Context) (httpx.Status[*thing], error) {
				return httpx.WithStatus(http.StatusCreated, &thing{ID: "9"}), nil
			}),
			wantCode: http.StatusCreated,
		},
		{
			name: "202 via WithStatus",
			handler: httpx.ResultHandler(func(_ *httpx.Context) (httpx.Status[*thing], error) {
				return httpx.WithStatus(http.StatusAccepted, &thing{ID: "7"}), nil
			}),
			wantCode: http.StatusAccepted,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(tc.handler)
			t.Cleanup(server.Close)

			req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.URL+"/", nil)
			if err != nil {
				t.Fatalf("build request: %v", err)
			}

			resp, err := server.Client().Do(req)
			if err != nil {
				t.Fatalf("GET /: %v", err)
			}
			defer func() { _ = resp.Body.Close() }()

			_, _ = io.Copy(io.Discard, resp.Body)

			if resp.StatusCode != tc.wantCode {
				t.Errorf("status = %d, want %d", resp.StatusCode, tc.wantCode)
			}

			if got := resp.Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("wire Content-Type = %q, want application/json", got)
			}

			rec := httptest.NewRecorder()
			tc.handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/", nil))

			if got := rec.Result().Header.Get("Content-Type"); got != "application/json" {
				t.Errorf("Content-Type = %q, want application/json", got)
			}
		})
	}
}

// TestResultHandler_NoContentCarriesNoContentType pins the 204 path: a nil
// pointer payload answers with an empty body and no Content-Type header at
// all, because there is nothing to type.
func TestResultHandler_NoContentCarriesNoContentType(t *testing.T) {
	t.Parallel()

	handler := httpx.ResultHandler(func(_ *httpx.Context) (*thing, error) {
		return (*thing)(nil), nil
	})

	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/things/none", nil))

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", rec.Code)
	}

	if got := rec.Result().Header.Get("Content-Type"); got != "" {
		t.Errorf("Content-Type = %q, want none under 204", got)
	}
}
