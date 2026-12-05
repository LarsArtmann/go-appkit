package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestLoad_FileYAML(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "app.yaml")
	content := `
addr: ":7000"
ttl: 90s
retries: 9
hosts:
  - a.example.com
  - b.example.com
`
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load[basicConfig](
		WithFile(path),
		WithLookup(envMap(map[string]string{"TEST_API_KEY": "k"})),
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Addr != ":7000" || cfg.TTL != 90*time.Second || cfg.Retries != 9 {
		t.Errorf("file values not applied: %+v", cfg)
	}

	want := []string{"a.example.com", "b.example.com"}
	if !slices.Equal(cfg.Hosts, want) {
		t.Errorf("Hosts = %v, want %v", cfg.Hosts, want)
	}
}

func TestLoad_FileJSONEnvOverridesFile(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "app.json")
	if err := os.WriteFile(path, []byte(`{"addr": ":7000", "ttl": "90s"}`), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load[basicConfig](
		WithFile(path),
		WithLookup(envMap(map[string]string{
			"TEST_API_KEY": "k",
			"TEST_ADDR":    ":8000",
		})),
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Addr != ":8000" {
		t.Errorf("Addr = %q, want env value :8000", cfg.Addr)
	}

	if cfg.TTL != 90*time.Second {
		t.Errorf("TTL = %v, want file value 90s", cfg.TTL)
	}
}

func TestLoad_FileNestedYAML(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "nested.yaml")
	if err := os.WriteFile(path, []byte("sub:\n  addr: nested-value\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load[nestedConfig](
		WithFile(path),
		WithLookup(envMap(map[string]string{})),
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Sub.Addr != "nested-value" {
		t.Errorf("Sub.Addr = %q, want nested-value", cfg.Sub.Addr)
	}
}

func TestLoad_FileUnknownKeyIsStrict(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "unknown.yaml")
	if err := os.WriteFile(path, []byte("typo_key: value\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load[basicConfig](WithFile(path), WithLookup(envMap(map[string]string{"TEST_API_KEY": "k"})))
	if err == nil {
		t.Fatal("unknown file key must fail Load")
	}

	found := false

	for _, fe := range FieldErrorsOf(err) {
		if fe.Kind == KindFileDecode && fe.Key == "typo_key" {
			found = true
		}
	}

	if !found {
		t.Errorf("no strict unknown-key error: %v", FieldErrorsOf(err))
	}
}

func TestLoad_FileUnknownExtension(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "app.toml")
	if err := os.WriteFile(path, []byte("addr = x"), 0o600); err != nil {
		t.Fatal(err)
	}

	_, err := Load[basicConfig](WithFile(path), WithLookup(envMap(map[string]string{"TEST_API_KEY": "k"})))
	if kindsOf(err)["(file)"] != KindUnknownExtension {
		t.Errorf("kinds = %v, want unknown_extension for (file)", kindsOf(err))
	}
}

func TestLoad_FileMissing(t *testing.T) {
	t.Parallel()

	_, err := Load[basicConfig](
		WithFile(filepath.Join(t.TempDir(), "absent.yaml")),
		WithLookup(envMap(map[string]string{"TEST_API_KEY": "k"})),
	)
	if kindsOf(err)["(file)"] != KindFileRead {
		t.Errorf("kinds = %v, want file_read for (file)", kindsOf(err))
	}
}

func TestLoad_EmbeddedFileKeyIsPromoted(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "embedded.yaml")
	if err := os.WriteFile(path, []byte("baseaddr: :4000\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load[embeddedConfig](WithFile(path), WithLookup(envMap(map[string]string{"EMB_OWN": "own"})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.BaseAddr != ":4000" {
		t.Errorf("BaseAddr = %q, want promoted file key :4000", cfg.BaseAddr)
	}
}
