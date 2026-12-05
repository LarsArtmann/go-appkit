package config

import (
	"errors"
	"slices"
	"testing"
	"time"

	errorfamily "github.com/larsartmann/go-error-family"
)

type basicConfig struct {
	Addr     string        `default:":8080" env:"TEST_ADDR"`
	LogLevel string        `default:"info"  env:"TEST_LOG_LEVEL"`
	APIKey   string        `                env:"TEST_API_KEY,required"`
	TTL      time.Duration `default:"60s"   env:"TEST_TTL"`
	Retries  int           `default:"3"     env:"TEST_RETRIES"`
	Verbose  bool          `                env:"TEST_VERBOSE"`
	Hosts    []string      `                env:"TEST_HOSTS"`
}

type scalarsConfig struct {
	Text    string        `env:"SC_TEXT"`
	Flag    bool          `env:"SC_FLAG"`
	Small   int8          `env:"SC_SMALL"`
	Counter uint16        `env:"SC_COUNTER"`
	Ratio   float64       `env:"SC_RATIO"`
	Span    time.Duration `env:"SC_SPAN"`
}

type nestedConfig struct {
	Sub struct {
		Addr string `env:"ADDR"`
	} `env:"NESTED"`
	Top string `env:"NESTED_TOP"`
}

type embeddedBase struct {
	BaseAddr string `default:"embedded-default" env:"EMB_BASE_ADDR"`
}

type embeddedConfig struct {
	embeddedBase

	Own string `env:"EMB_OWN"`
}

type unsupportedConfig struct {
	Bad map[string]string `env:"UNSUPPORTED_BAD"`
}

func envMap(vals map[string]string) func(string) (string, bool) {
	return func(key string) (string, bool) {
		v, ok := vals[key]

		return v, ok
	}
}

func kindsOf(err error) map[string]FieldErrorKind {
	kinds := map[string]FieldErrorKind{}
	for _, fe := range FieldErrorsOf(err) {
		kinds[fe.Field] = fe.Kind
	}

	return kinds
}

func TestLoad_DefaultsApplied(t *testing.T) {
	t.Parallel()

	cfg, err := Load[basicConfig](WithLookup(envMap(map[string]string{"TEST_API_KEY": "k"})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Addr != ":8080" || cfg.LogLevel != "info" || cfg.TTL != 60*time.Second {
		t.Errorf("defaults not applied: %+v", cfg)
	}

	if cfg.Retries != 3 {
		t.Errorf("Retries = %d, want 3", cfg.Retries)
	}

	if cfg.Verbose {
		t.Error("Verbose must default to false")
	}
}

func TestLoad_ScalarTypesRoundTrip(t *testing.T) {
	t.Parallel()

	cfg, err := Load[scalarsConfig](WithLookup(envMap(map[string]string{
		"SC_TEXT":    "hello",
		"SC_FLAG":    "true",
		"SC_SMALL":   "-12",
		"SC_COUNTER": "4000",
		"SC_RATIO":   "3.14",
		"SC_SPAN":    "1h30m",
	})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Text != "hello" || !cfg.Flag || cfg.Small != -8-4 || cfg.Counter != 4000 || cfg.Ratio != 3.14 {
		t.Errorf("scalar round trip wrong: %+v", cfg)
	}

	if cfg.Span != 90*time.Minute {
		t.Errorf("Span = %v, want 1h30m", cfg.Span)
	}
}

func TestLoad_MissingRequiredIsRejectionWithFieldPath(t *testing.T) {
	t.Parallel()

	cfg, err := Load[basicConfig](WithLookup(envMap(map[string]string{})))
	if err == nil {
		t.Fatal("Load() = nil error, want missing-required rejection")
	}

	if cfg != nil {
		t.Error("cfg must be nil on error")
	}

	rejection, ok := errors.AsType[*errorfamily.Error](err)
	if !ok {
		t.Fatalf("error is not a *errorfamily.Error: %v", err)
	}

	if rejection.Family() != errorfamily.Rejection {
		t.Errorf("family = %v, want Rejection", rejection.Family())
	}

	fieldErrs := FieldErrorsOf(err)
	if len(fieldErrs) != 1 {
		t.Fatalf("FieldErrorsOf = %v, want exactly one", fieldErrs)
	}

	fe := fieldErrs[0]
	if fe.Field != "APIKey" || fe.Key != "TEST_API_KEY" {
		t.Errorf("FieldError = %s/%s, want APIKey/TEST_API_KEY", fe.Field, fe.Key)
	}

	if fe.Kind != KindMissingRequired {
		t.Errorf("Kind = %s, want missing_required", fe.Kind)
	}
}

func TestLoad_BadValueClassifiedNeverPanic(t *testing.T) {
	t.Parallel()

	_, err := Load[basicConfig](WithLookup(envMap(map[string]string{
		"TEST_API_KEY": "k",
		"TEST_TTL":     "not-a-duration",
		"TEST_RETRIES": "many",
	})))
	if err == nil {
		t.Fatal("Load() = nil error, want parse failures")
	}

	kinds := kindsOf(err)
	if kinds["TTL"] != KindParseFailed {
		t.Errorf("TTL kind = %v, want parse_failed (all: %v)", kinds["TTL"], kinds)
	}

	if kinds["Retries"] != KindParseFailed {
		t.Errorf("Retries kind = %v, want parse_failed", kinds["Retries"])
	}
}

func TestLoad_BadDefaultCaughtAtLoad(t *testing.T) {
	t.Parallel()

	_, err := Load[struct {
		TTL time.Duration `default:"bogus" env:"BADDEF_TTL"`
	}](WithLookup(envMap(map[string]string{})))
	if err == nil {
		t.Fatal("bad default must fail Load")
	}

	if kindsOf(err)["TTL"] != KindParseFailed {
		t.Errorf("kinds = %v, want parse_failed for TTL", kindsOf(err))
	}
}

func TestLoad_NestedEnvPrefixes(t *testing.T) {
	t.Parallel()

	cfg, err := Load[nestedConfig](WithLookup(envMap(map[string]string{
		"NESTED_ADDR": ":6000",
		"NESTED_TOP":  "top",
	})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.Sub.Addr != ":6000" || cfg.Top != "top" {
		t.Errorf("nested prefixes wrong: %+v", cfg)
	}
}

func TestLoad_EmbeddedFieldsBindPromoted(t *testing.T) {
	t.Parallel()

	cfg, err := Load[embeddedConfig](WithLookup(envMap(map[string]string{
		"EMB_BASE_ADDR": ":5000",
		"EMB_OWN":       "own",
	})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.BaseAddr != ":5000" {
		t.Errorf("BaseAddr = %q, want :5000 (promoted env binding)", cfg.BaseAddr)
	}

	if cfg.Own != "own" {
		t.Errorf("Own = %q, want own", cfg.Own)
	}

	cfgDefaults, err := Load[embeddedConfig](WithLookup(envMap(map[string]string{"EMB_OWN": "own"})))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfgDefaults.BaseAddr != "embedded-default" {
		t.Errorf("BaseAddr = %q, want embedded default", cfgDefaults.BaseAddr)
	}
}

func TestLoad_UnsupportedTaggedType(t *testing.T) {
	t.Parallel()

	_, err := Load[unsupportedConfig](WithLookup(envMap(map[string]string{"UNSUPPORTED_BAD": "x"})))
	if kindsOf(err)["Bad"] != KindUnsupportedType {
		t.Errorf("kinds = %v, want unsupported_type for Bad", kindsOf(err))
	}
}

func TestLoad_ValidateHookRunsLast(t *testing.T) {
	t.Parallel()

	_, err := Load[basicConfig](
		WithLookup(envMap(map[string]string{"TEST_API_KEY": "k"})),
		WithValidate(func(c *basicConfig) error {
			if c.TTL <= time.Minute {
				return errors.New("ttl at or below one minute")
			}

			return nil
		}),
	)
	if kindsOf(err)["(validate)"] != KindValidation {
		t.Errorf("kinds = %v, want validation for (validate)", kindsOf(err))
	}

	cfg, err := Load[basicConfig](
		WithLookup(envMap(map[string]string{"TEST_API_KEY": "k", "TEST_TTL": "2m"})),
		WithValidate(func(c *basicConfig) error { return nil }),
	)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	if cfg.TTL != 2*time.Minute {
		t.Errorf("TTL = %v, want 2m", cfg.TTL)
	}
}

func TestLoad_NonStructTypeParameterFails(t *testing.T) {
	t.Parallel()

	_, err := Load[int]()
	if err == nil {
		t.Fatal("Load[int]() must fail")
	}
}

func TestKeys_ListsEveryEnvKey(t *testing.T) {
	t.Parallel()

	keys, err := Keys[basicConfig]()
	if err != nil {
		t.Fatalf("Keys() error = %v", err)
	}

	want := []string{
		"TEST_ADDR", "TEST_API_KEY", "TEST_HOSTS", "TEST_LOG_LEVEL",
		"TEST_RETRIES", "TEST_TTL", "TEST_VERBOSE",
	}
	if !slices.Equal(keys, want) {
		t.Errorf("Keys() = %v, want %v", keys, want)
	}
}

func TestKeys_NestedPrefixes(t *testing.T) {
	t.Parallel()

	keys, err := Keys[nestedConfig]()
	if err != nil {
		t.Fatalf("Keys() error = %v", err)
	}

	want := []string{"NESTED_ADDR", "NESTED_TOP"}
	if !slices.Equal(keys, want) {
		t.Errorf("Keys() = %v, want %v", keys, want)
	}
}

func TestLoader_Reusable(t *testing.T) {
	t.Parallel()

	loader := NewLoader[basicConfig](WithLookup(envMap(map[string]string{"TEST_API_KEY": "k"})))

	first, err := loader.Load()
	if err != nil {
		t.Fatalf("first Load() error = %v", err)
	}

	second, err := loader.Load()
	if err != nil {
		t.Fatalf("second Load() error = %v", err)
	}

	if first == second {
		t.Error("each Load must produce a fresh value")
	}
}
