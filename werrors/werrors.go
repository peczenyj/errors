// werrors is a minimalistic package that providers only
// Wrap, Wrapf, WithMessage, WithMessagef, Cause and AsType functions.
//
// This allow use the standard "errors" package for New / Errorf, Is, As, etc.
package werrors

import "github.com/peczenyj/errors"

// Wrap returns an error annotating err, it is the equivalent to
//
//	fmt.Errorf("%s: %w", message, err)
//
// If err is nil, Wrap returns nil.
func Wrap(err error, message string) error {
	return errors.Wrap(err, message)
}

// Wrapf returns an formatted error annotating err, it is the equivalent to
//
//	message := fmt.Sprintf(format, args...)
//	fmt.Errorf("%s: %w", message, err)
//
// If err is nil, Wrapf returns nil.
func Wrapf(err error, format string, args ...any) error {
	return errors.Wrapf(err, format, args...)
}

// WithMessage is an alias to Wrap.
func WithMessage(err error, message string) error {
	return errors.WithMessage(err, message)
}

// WithMessagef is an alias to Wrapf.
func WithMessagef(err error, format string, args ...any) error {
	return errors.WithMessagef(err, format, args...)
}

// Cause returns the underlying cause of the error, if possible.
// An error value has a cause if it implements the following
// interface:
//
//	type causer interface {
//	       Cause() error
//	}
//
// If the error does not implement Cause, we will call Unwrap in a loop until
// find the original error.
// If the error is nil, nil will be returned without further investigation.
func Cause(err error) error {
	return errors.Cause(err) //nolint:wrapcheck // Cause returns the underlying error as is, by contract.
}

// Into finds the first error in err's chain that matches target type T, and if so, returns it.
//
// Into is type-safe alternative to As.
//
// Deprecated: use [AsType] instead, it has the same signature and
// follows the function added to the standard library in Go 1.26.
func Into[T error](err error) (val T, ok bool) {
	return errors.Into[T](err)
}

// AsType finds the first error in err's tree that matches the type E,
// and if one is found, returns that error value and true.
// Otherwise, it returns the zero value of E and false.
//
// AsType is type-safe alternative to As. It is available on all supported
// Go versions; from Go 1.26 it delegates to the standard library.
func AsType[E error](err error) (E, bool) {
	return errors.AsType[E](err)
}
