package appshell

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
)

func TestNavviewSlotComponents(t *testing.T) {
	t.Parallel()

	boomed := errors.New("navview boom")
	text := func(marker string) func(*http.Request) (templ.Component, error) {
		return func(*http.Request) (templ.Component, error) { return templ.Raw(marker), nil }
	}
	failing := func(*http.Request) (templ.Component, error) {
		return templ.ComponentFunc(func(_ context.Context, w io.Writer) error {
			_, _ = fmt.Fprint(w, "<b>navview-boom</b>")

			return boomed
		}), boomed
	}
	//nolint:nilnil // (nil, nil) is Page.Render's answered contract
	skipped := func(*http.Request) (templ.Component, error) { return nil, nil }

	t.Run("frozen order through the footer", func(t *testing.T) {
		t.Parallel()

		slots := map[Slot][]SlotContribution{SlotFooter: {
			{
				Order:  2,
				Render: text("<b>second</b>"),
			},
			{Order: 1, Render: text("<i>first</i>")},
			{Order: 3, Render: skipped},
		}}
		shell := navviewBuild(t, Config{}, nil, slots)
		out := navviewRender(
			t,
			shell.slotComponents(SlotFooter, httptest.NewRequestWithContext(context.Background(), "GET", "/", nil)),
		)
		if !strings.HasPrefix(out, "<i>first</i><b>second</b>") {
			t.Errorf("slot rendered %q", out)
		}
	})

	t.Run("render error is wrapped", func(t *testing.T) {
		t.Parallel()

		boomOnRender := func(*http.Request) (templ.Component, error) {
			return templ.ComponentFunc(func(context.Context, io.Writer) error { return boomed }), nil
		}
		for name, broken := range map[string]func(*http.Request) (templ.Component, error){
			"contribution error": failing,
			"component error":    boomOnRender,
		} {
			t.Run(name, func(t *testing.T) {
				t.Parallel()

				slots := map[Slot][]SlotContribution{
					SlotFooter: {{Order: 1, Render: text("x")}, {Order: 2, Render: broken}},
				}
				shell := navviewBuild(t, Config{}, nil, slots)
				component := shell.slotComponents(
					SlotFooter,
					httptest.NewRequestWithContext(context.Background(), "GET", "/", nil),
				)
				err := component.Render(context.Background(), &bytes.Buffer{})
				if err == nil {
					t.Fatal("render must fail")
				}
				if got := errorfamily.Code(err); got != codeSlotRenderFailed {
					t.Errorf("code = %q, want %q", got, codeSlotRenderFailed)
				}
				if got := errorfamily.Classify(err); got != errorfamily.Orchestration {
					t.Errorf("family = %v, want Orchestration", got)
				}
				if !errors.Is(err, boomed) ||
					!strings.Contains(err.Error(), "slot sidebar-footer") ||
					!strings.Contains(err.Error(), boomed.Error()) {
					t.Errorf("err = %v", err)
				}
			})
		}
	})

	t.Run("a family error from a contribution is returned unchanged", func(t *testing.T) {
		t.Parallel()

		const (
			rejectionCode = "navview.test"
			rejectionText = "navview rejected"
		)
		rejected := errorfamily.NewRejection(rejectionCode, rejectionText)
		refusing := func(*http.Request) (templ.Component, error) { return nil, rejected }
		slots := map[Slot][]SlotContribution{SlotFooter: {{Order: 1, Render: refusing}}}
		shell := navviewBuild(t, Config{}, nil, slots)
		component := shell.slotComponents(
			SlotFooter,
			httptest.NewRequestWithContext(context.Background(), "GET", "/", nil),
		)
		err := component.Render(context.Background(), &bytes.Buffer{})
		if got := errorfamily.Code(err); got != rejectionCode {
			t.Errorf("code = %q, want %q", got, rejectionCode)
		}
		if got := errorfamily.Classify(err); got != errorfamily.Rejection {
			t.Errorf("family = %v, want Rejection", got)
		}
	})

	t.Run("empty slot is nil", func(t *testing.T) {
		t.Parallel()

		shell := navviewBuild(t, Config{}, nil, map[Slot][]SlotContribution{SlotTail: {{Order: 1, Render: skipped}}})
		if shell.slotComponents(
			SlotFooter,
			httptest.NewRequestWithContext(context.Background(), "GET", "/", nil),
		) != nil {
			t.Error("a slot without contributions must give a nil component")
		}
	})
}
