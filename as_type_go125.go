//go:build !go1.26

package errors

// AsType finds the first error in err's tree that matches the type E,
// and if one is found, returns that error value and true.
// Otherwise, it returns the zero value of E and false.
func AsType[E error](err error) (E, bool) {
	if err == nil {
		var zero E

		return zero, false
	}

	if e, ok := err.(E); ok { //nolint:errorlint // fast path before As, which walks the whole tree.
		return e, true
	}

	var targetErr E

	if As(err, &targetErr) {
		return targetErr, true
	}

	var zero E

	return zero, false
}
