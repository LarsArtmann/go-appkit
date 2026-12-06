package appshell

import (
	"context"
	"io"
	"net/http"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
)

const (
	codeSlotRenderFailed = "appshell.slot_render_failed"
	slotFailedFormat     = "slot %s failed to render"
)

// slotComponents returns one component that renders every contribution of the slot in
// frozen order, or nil when the slot has no contributions. A nil component from a
// contribution is skipped. The first error stops the render: a family error a
// contribution returns comes back unchanged, any other error is wrapped as an
// Orchestration failure with the code codeSlotRenderFailed.
func (s *Shell) slotComponents(slot Slot, r *http.Request) templ.Component {
	contributions := s.tables.slots[slot]
	if len(contributions) == 0 {
		return nil
	}

	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		for _, contribution := range contributions {
			component, err := contribution.Render(r)
			if err != nil {
				return errorfamily.WrapOncef(
					err,
					errorfamily.Orchestration,
					codeSlotRenderFailed,
					slotFailedFormat,
					slot,
				)
			}

			if component == nil {
				continue
			}

			if err = component.Render(ctx, w); err != nil {
				return errorfamily.WrapOncef(
					err,
					errorfamily.Orchestration,
					codeSlotRenderFailed,
					slotFailedFormat,
					slot,
				)
			}
		}

		return nil
	})
}
