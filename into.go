package errors

import "errors"

// Into finds the first error in err's chain that matches target type T, and if so, returns it.
//
// Into is type-safe alternative to As.
//
// this function was ported from
// https://github.com/go-faster/errors
//
// Deprecated: use [AsType] instead, it has the same signature and
// follows the function added to the standard library in Go 1.26.
func Into[T error](err error) (val T, ok bool) {
	ok = errors.As(err, &val)

	return val, ok
}
