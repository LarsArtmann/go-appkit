package config

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"
)

func TestLoad_EnvOverridesDefaults(t *testing.T) {
	t.Parallel()

	cfg, err := Load[basicConfig](WithLookup(envMap(map[string]string{
		"TEST_API_KEY": "k",
		"TEST_ADDR":    ":9000",
		"TEST_TTL":     "5m",
		"TEST_VERBOSE": "true",
		"TEST_HOSTS":   "a.example.com, b.example.com",
	})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Addr != ":9000" {
		t.Errorf("Addr = %q, want :9000", cfg.Addr)
	}

	if cfg.TTL != 5*time.Minute {
		t.Errorf("TTL = %v, want 5m", cfg.TTL)
	}

	if !cfg.Verbose {
		t.Error("Verbose = false, want true")
	}

	want := []string{"a.example.com", "b.example.com"}
	if !slices.Equal(cfg.Hosts, want) {
		t.Errorf("Hosts = %v, want %v", cfg.Hosts, want)
	}
}

func TestLoad_EmptyEnvCountsAsUnset(t *testing.T) {
	t.Parallel()

	cfg, err := Load[basicConfig](WithLookup(envMap(map[string]string{
		"TEST_API_KEY": "k",
		"TEST_ADDR":    "",
	})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Addr != ":8080" {
		t.Errorf("Addr = %q, want default :8080", cfg.Addr)
	}
}

func TestLoad_PrecedenceMatrix(t *testing.T) {
	t.Parallel()

	type target struct {
		Addr string `default:"default-value" env:"PREC_ADDR"`
	}

	writeFile := func(t *testing.T, content string) string {
		t.Helper()

		path := filepath.Join(t.TempDir(), "app.yaml")
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}

		return path
	}

	tests := []struct {
		name  string
		file  string
		env   map[string]string
		flags map[string]string
		want  string
	}{
		{
			name: "only default applies",
			env:  map[string]string{},
			want: "default-value",
		},
		{
			name: "file beats default",
			file: "addr: file-value",
			env:  map[string]string{},
			want: "file-value",
		},
		{
			name: "env beats file",
			file: "addr: file-value",
			env:  map[string]string{"PREC_ADDR": "env-value"},
			want: "env-value",
		},
		{
			name:  "flag beats env",
			file:  "addr: file-value",
			env:   map[string]string{"PREC_ADDR": "env-value"},
			flags: map[string]string{"Addr": "flag-value"},
			want:  "flag-value",
		},
		{
			name:  "empty flag falls through to env",
			file:  "addr: file-value",
			env:   map[string]string{"PREC_ADDR": "env-value"},
			flags: map[string]string{"Addr": ""},
			want:  "env-value",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var fileOpt Option

			if tt.file != "" {
				fileOpt = WithFile(writeFile(t, tt.file))
			} else {
				noop := func(*loaderConfig) {}
				fileOpt = noop
			}

			cfg, err := Load[target](fileOpt, WithLookup(envMap(tt.env)), WithValues(tt.flags))
			if err != nil {
				t.Fatalf("Load() error = %v", err)
			}

			if cfg.Addr != tt.want {
				t.Errorf("Addr = %q, want %q", cfg.Addr, tt.want)
			}
		})
	}
}

func TestLoad_WithValuesFlagLayer(t *testing.T) {
	t.Parallel()

	cfg, err := Load[basicConfig](
		WithLookup(envMap(map[string]string{
			"TEST_API_KEY": "k",
			"TEST_ADDR":    "env-value",
		})),
		WithValues(map[string]string{"addr": "flag-value"}),
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Addr != "flag-value" {
		t.Errorf("Addr = %q, want flag-value (case-insensitive field match)", cfg.Addr)
	}
}

func TestLoad_WithValuesUnknownField(t *testing.T) {
	t.Parallel()

	_, err := Load[basicConfig](
		WithLookup(envMap(map[string]string{"TEST_API_KEY": "k"})),
		WithValues(map[string]string{"Nope": "x"}),
	)
	if kindsOf(err)["Nope"] != KindUnknownField {
		t.Errorf("kinds = %v, want unknown_field for Nope", kindsOf(err))
	}
}

func TestLoad_DefaultLookupUsesProcessEnv(t *testing.T) {
	t.Setenv("TEST_API_KEY", "from-process-env")
	t.Setenv("TEST_ADDR", ":3000")

	cfg, err := Load[basicConfig]()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.APIKey != "from-process-env" || cfg.Addr != ":3000" {
		t.Errorf("process env not consulted: %+v", cfg)
	}
}
