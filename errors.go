package autoenv

import (
	"errors"
	"fmt"
	"reflect"
)

var (
	ErrNilLoader = errors.New("global loader is nil")
	ErrNilInput  = errors.New("input is nil")

	// ErrMissing is a field tagged required:"true" that nothing gives a value.
	ErrMissing = errors.New("required value is missing")
	// ErrInvalidValue is a value that does not parse as its field's type.
	ErrInvalidValue = errors.New("value is invalid")
	// ErrNotAnOption is a value outside its field's options tag.
	ErrNotAnOption = errors.New("value is not one of the options")
	// ErrUnknownKey is a document key no field reads, with WithStrictDocument.
	ErrUnknownKey = errors.New("document key is not read by any field")
)

// FieldError says which setting a load failed on: its variable, its key in the document, or both.
// errors.Is matches its cause (ErrMissing, ErrInvalidValue, ErrNotAnOption, ErrUnknownKey).
type FieldError struct {
	Variable string
	Key      string
	Value    string
	Err      error
}

func (e *FieldError) Error() string {
	name := e.Variable
	if name == "" {
		name = e.Key
	}
	if e.Value != "" {
		return fmt.Sprintf("%s=%q: %s", name, e.Value, e.Err)
	}
	return fmt.Sprintf("%s: %s", name, e.Err)
}

func (e *FieldError) Unwrap() error { return e.Err }

type errUnsupportedKind struct {
	kind reflect.Kind
}

func (e *errUnsupportedKind) Error() string {
	return fmt.Sprintf("unsupported kind: %s", e.kind)
}

func IsUnsupportedKindError(err error) bool {
	var errUnsupportedKind *errUnsupportedKind
	ok := errors.As(err, &errUnsupportedKind)
	return ok
}
