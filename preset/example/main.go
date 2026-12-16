// Command preset-example boots a complete service with preset.New: the
// always-on spine, one framed UI page through the leg (the shell's sidebar
// lists it, appkit's status and routes pages close the navigation, the
// version pill rides in the footer) — the whole composition story in one
// main.
package main

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"os"

	"github.com/a-h/templ"
	"github.com/larsartmann/go-appkit/appshell"
	"github.com/larsartmann/go-appkit/preset"
)

// ui is the example's contributor: one page, the way a feature package
// plugs into the leg.
type ui struct{}

func (ui) Name() string { return "example" }

func (ui) Mount(b *appshell.Builder) {
	//nolint:exhaustruct_v5 // a demo page carries no description, icon, gate or params — zero values are the point
	b.Page(appshell.Page{
		ID:      "hello",
		Pattern: "GET /hello",
		Title:   "Hello",
		Nav:     &appshell.NavEntry{}, //nolint:exhaustruct_v5 // ungrouped nav entry at order zero
		Render: func(_ http.ResponseWriter, _ *http.Request) (templ.Component, error) {
			return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
				_, err := io.WriteString(w, "<p>hello from a preset app</p>")

				return err //nolint:wrapcheck // the demo surfaces the write error as-is
			}), nil
		},
	})
}

func main() {
	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	svc, err := preset.New(preset.Config{ //nolint:exhaustruct_v5 // the minimal demo config — zero values are the point
		Addr:    addr,
		Version: "example-0.1.0",
		UI: &preset.UIConfig{ //nolint:exhaustruct_v5 // the demo shell keeps the defaults — title, brand and CSRF posture
			Enabled:      true,
			Contributors: []appshell.Contributor{ui{}},
		},
	})
	if err != nil {
		slog.Error("boot failed", "error", err)
		os.Exit(1)
	}

	if err := svc.Run(context.Background()); err != nil {
		slog.Error("service ended", "error", err)
		os.Exit(1)
	}
}
