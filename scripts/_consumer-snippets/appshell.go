// The appshell recipe as one file: the Go blocks of the README chapters
// "Quick start", "Runtime and assets" and "Nonce, CSP and CSRF", in that order,
// with the target module aliased as consumer. Verify it against a published tag:
// scripts/verify-consumer.sh github.com/larsartmann/go-appkit/appshell@<version> \
//   --allow encoding/json --allow github.com/a-h/templ --allow log/slog --allow net/http \
//   --allow net/http/httptest --allow testing --allow appkit=github.com/larsartmann/go-appkit \
//   --allow github.com/larsartmann/go-appkit/security \
//   --allow github.com/larsartmann/httputil --allow datastar=github.com/larsartmann/go-datastar \
//   scripts/_consumer-snippets/appshell.go

func newShell() (*consumer.Shell, error) {
	builder := consumer.New(consumer.Config{Title: "Invoices"})

	builder.Page(consumer.Page{
		ID:      "home",
		Pattern: "GET /{$}",
		Title:   "Home",
		Nav:     &consumer.NavEntry{},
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
	if err = shell.Mount(consumer.MuxRouter(mux)); err != nil {
		return err
	}
	return http.ListenAndServe(":8080", mux)
}

// registerDatastar serves the Datastar runtime from the app itself.
func registerDatastar(svc *appkit.Service) error {
	return svc.Handle("GET /datastar.js", datastar.ScriptHandler(), "Datastar runtime script")
}

// datastarConfig is the Config of a shell whose document loads Datastar.
func datastarConfig() consumer.Config {
	return consumer.Config{
		Runtimes:    consumer.RuntimesDatastar,
		DatastarSrc: "/datastar.js",
	}
}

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
func shellConfig() consumer.Config {
	return consumer.Config{
		Title:       "Invoices",
		Nonce:       func(r *http.Request) string { return security.NonceFromContext(r.Context()) },
		CSRFHeaders: csrfHeaders,
		Wrap:        func(_ consumer.PageMeta, next http.Handler) http.Handler { return csrf(next) },
	}
}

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

func main() {}
