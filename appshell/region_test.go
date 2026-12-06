package appshell

import (
	"bytes"
	"context"
	"io"
	"testing"

	"github.com/a-h/templ"
	errorfamily "github.com/larsartmann/go-error-family"
)

func regionContentMarker() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "CONTENT"); err != nil {
			return errorfamily.NewRejection("region.write", "region test write failed")
		}

		return nil
	})
}

func regionOutOfBandMarker() templ.Component {
	return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
		if _, err := io.WriteString(w, "OOB"); err != nil {
			return errorfamily.NewRejection("region.write", "region test write failed")
		}

		return nil
	})
}

func TestRegionElementAroundContent(t *testing.T) {
	t.Parallel()
	buffer := bytes.Buffer{}
	component := region(regionProps{
		ContentID: "appshell-content",
		Page:      PageMeta{ID: "history"},
		Content:   regionContentMarker(),
		Element:   true,
	})
	if err := component.Render(context.Background(), &buffer); err != nil {
		t.Fatalf("region render failed: %v", err)
	}
	if got, want := buffer.String(), `<div id="appshell-content" tabindex="-1" data-page="history">CONTENT</div>`; got != want {
		t.Fatalf("region output mismatch: got %q, want %q", got, want)
	}
}

func TestRegionContentAlone(t *testing.T) {
	t.Parallel()
	buffer := bytes.Buffer{}
	component := region(regionProps{
		ContentID: "appshell-content",
		Page:      PageMeta{ID: "history"},
		Content:   regionContentMarker(),
	})
	if err := component.Render(context.Background(), &buffer); err != nil {
		t.Fatalf("region render failed: %v", err)
	}
	if got, want := buffer.String(), "CONTENT"; got != want {
		t.Fatalf("region output mismatch: got %q, want %q", got, want)
	}
}

func TestRegionElementPlusOutOfBand(t *testing.T) {
	t.Parallel()
	buffer := bytes.Buffer{}
	component := region(regionProps{
		ContentID: "appshell-content",
		Page:      PageMeta{ID: "history"},
		Content:   regionContentMarker(),
		Element:   true,
		OutOfBand: regionOutOfBandMarker(),
	})
	if err := component.Render(context.Background(), &buffer); err != nil {
		t.Fatalf("region render failed: %v", err)
	}
	if got, want := buffer.String(), `<div id="appshell-content" tabindex="-1" data-page="history">CONTENT</div>OOB`; got != want {
		t.Fatalf("region output mismatch: got %q, want %q", got, want)
	}
}
