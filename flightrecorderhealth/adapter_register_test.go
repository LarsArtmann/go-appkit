package flightrecorderhealth_test

import (
	"strings"
	"testing"

	frhealth "github.com/larsartmann/go-appkit/flightrecorderhealth"
	"github.com/samber/do/v2"
)

// --- Register tests ---

func TestRegister_CreatesServiceInInjector(t *testing.T) {
	injector := do.New()

	rec, _ := newTestRecorder(t)

	c := frhealth.Register(injector, rec, "my-recorder")

	if c == nil {
		t.Fatal("expected non-nil Checkable from Register")
	}

	if c.Name() != "my-recorder" {
		t.Fatalf("expected name 'my-recorder', got %q", c.Name())
	}

	retrieved, err := do.InvokeNamed[*frhealth.Checkable](injector, "my-recorder")
	if err != nil {
		t.Fatalf("failed to invoke registered service: %v", err)
	}

	if retrieved == nil {
		t.Fatal("expected non-nil service from injector")
	}
}

func TestRegister_DefaultName(t *testing.T) {
	injector := do.New()

	rec, _ := newTestRecorder(t)

	c := frhealth.Register(injector, rec, "")

	if c.Name() != "flight-recorder" {
		t.Fatalf("expected default name 'flight-recorder', got %q", c.Name())
	}
}

// Register documents do's duplicate-name contract: a second registration
// under the same name panics ("service `%s` has already been declared").
func TestRegister_DuplicateNamePanics(t *testing.T) {
	injector := do.New()

	rec, _ := newTestRecorder(t)

	frhealth.Register(injector, rec, "my-recorder")

	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("expected a panic on duplicate registration, got none")
		}

		dup, ok := r.(error)
		if !ok || !strings.Contains(dup.Error(), "already been declared") {
			t.Fatalf("panic = %v, want an error mentioning 'already been declared'", r)
		}
	}()

	rec2, _ := newTestRecorder(t)
	frhealth.Register(injector, rec2, "my-recorder")
}
