package config

import (
	"errors"
	"fmt"

	errorfamily "github.com/larsartmann/go-error-family"
)

// FieldErrorKind classifies why a configuration field failed to load.
type FieldErrorKind string

const (
	// KindMissingRequired: a field tagged `env:"...,required"` resolved to its
	// zero value after every layer ran.
	KindMissingRequired FieldErrorKind = "missing_required"

	// KindParseFailed: a raw value (env, file, flag, or default) could not be
	// parsed into the field's type.
	KindParseFailed FieldErrorKind = "parse_failed"

	// KindUnsupportedType: a field carries an `env` tag but its type is not
	// one of the supported scalars.
	KindUnsupportedType FieldErrorKind = "unsupported_type"

	// KindFileRead: the configured file could not be read.
	KindFileRead FieldErrorKind = "file_read"

	// KindFileDecode: the file could not be decoded, holds a value no field
	// can consume, or contains a key no tagged field declares.
	KindFileDecode FieldErrorKind = "file_decode"

	// KindUnknownExtension: the file path's extension is neither .yaml/.yml
	// nor .json.
	KindUnknownExtension FieldErrorKind = "unknown_extension"

	// KindUnknownField: a WithValues entry names a field the type does not
	// declare.
	KindUnknownField FieldErrorKind = "unknown_field"

	// KindValidation: the consumer's WithValidate hook rejected the loaded
	// config.
	KindValidation FieldErrorKind = "validation"
)

// FieldError is the typed, per-field failure. Load returns a single
// go-error-family Rejection wrapping one FieldError per problem, so consumers
// can either read the joined message or errors.As their way to programmatic
// field paths.
type FieldError struct {
	// Field is the struct path of the offending field, e.g. "Nested.Addr".
	Field string
	// Key is the environment key, file key, or flag name that failed.
	Key string
	// Kind classifies the failure.
	Kind FieldErrorKind
	// Err is the underlying cause, if any.
	Err error
}

// Error renders the field, its key, and the reason on one line.
func (e *FieldError) Error() string {
	reason := string(e.Kind)
	if e.Err != nil {
		reason = e.Err.Error()
	}

	if e.Key == "" {
		return fmt.Sprintf("%s: %s", e.Field, reason)
	}

	return fmt.Sprintf("%s (%s): %s", e.Field, e.Key, reason)
}

// Unwrap exposes the underlying cause for errors.Is/errors.As.
func (e *FieldError) Unwrap() error { return e.Err }

// rejectionFrom folds FieldErrors (and any other error) into the single
// Rejection every Load failure returns.
func rejectionFrom(errs []error) error {
	joined := errors.Join(errs...)

	return errorfamily.WrapRejection(joined, "config.invalid", "invalid configuration")
}

// FieldErrorsOf collects every FieldError inside an error returned by Load
// (or Keys), walking the whole wrap/join tree. Nil for errors from other
// sources.
func FieldErrorsOf(err error) []*FieldError {
	var out []*FieldError

	var walk func(error)

	walk = func(node error) {
		if node == nil {
			return
		}

		if fieldErr, ok := node.(*FieldError); ok { //nolint:errorlint // exact-node match; errors.As would descend and double-count
			out = append(out, fieldErr)

			return
		}

		switch unwrapper := node.(type) { //nolint:errorlint // canonical join-tree walk: interface unwrap, not type detection
		case interface{ Unwrap() error }:
			walk(unwrapper.Unwrap())
		case interface{ Unwrap() []error }:
			for _, child := range unwrapper.Unwrap() {
				walk(child)
			}
		}
	}

	walk(err)

	return out
}
