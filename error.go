package flagshim

import (
	"errors"
	"flag"
	"fmt"
	"io"
)

// ParseError wraps an error returned during parsing alongside the active FlagSet.
type ParseError struct {
	Err     error
	FlagSet *FlagSet
}

// Error returns the error message.
func (e *ParseError) Error() string {
	return e.Err.Error()
}

// Unwrap returns the underlying error.
func (e *ParseError) Unwrap() error {
	return e.Err
}

// ErrorMapper is an interface implemented by the root command to map errors to exit codes.
type ErrorMapper interface {
	MapError(err error) int
}

// MapError converts a Go error to an exit code.
// It checks if the root command implements ErrorMapper.
// Otherwise, it falls back to sensible defaults.
func MapError(root Command, err error) int {
	if err == nil {
		return 0
	}

	// 1. Check if the root command implements ErrorMapper.
	if rootMapper, ok := root.(ErrorMapper); ok {
		return rootMapper.MapError(err)
	}

	// 2. Sensible defaults:
	if errors.Is(err, flag.ErrHelp) {
		return 0
	}

	var parseErr *ParseError
	if errors.As(err, &parseErr) {
		if errors.Is(parseErr.Err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	return 1
}

// writeDiagnostic is a helper to write diagnostic or usage output.
// It centralizes the design decision that these output errors are non-fatal.
func writeDiagnostic(w io.Writer, format string, args ...any) {
	_, _ = fmt.Fprintf(w, format, args...)
}
