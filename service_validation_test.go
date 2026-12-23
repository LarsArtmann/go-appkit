package appkit

import (
	"testing"
	"time"
)

func TestNewService_Validation_NegativeReadTimeout(t *testing.T) {
	t.Parallel()

	_, err := NewService(ServiceConfig{
		Addr:        "localhost:0",
		ReadTimeout: -2 * time.Millisecond,
	})
	if err == nil {
		t.Fatal("expected error for negative ReadTimeout")
	}
}

func TestNewService_Validation_NegativeWriteTimeout(t *testing.T) {
	t.Parallel()

	_, err := NewService(ServiceConfig{
		Addr:         "localhost:0",
		WriteTimeout: -2 * time.Millisecond,
	})
	if err == nil {
		t.Fatal("expected error for negative WriteTimeout")
	}
}

func TestNewService_Validation_NegativeShutdownTimeout(t *testing.T) {
	t.Parallel()

	_, err := NewService(ServiceConfig{
		Addr:            "localhost:0",
		ShutdownTimeout: -1,
	})
	if err == nil {
		t.Fatal("expected error for negative ShutdownTimeout")
	}
}
