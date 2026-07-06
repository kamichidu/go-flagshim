package flagshim

import (
	"context"
	"fmt"
	"io"
)

// -----------------------------------------------------------------------------
// Type-based and Keyed Context Helpers
// -----------------------------------------------------------------------------

type flagContextTypeKey[T any] struct{}

// ContextWithFlagKey stores a pointer to a struct of type T under a custom key in the context.
func ContextWithFlagKey[T any](ctx context.Context, key any, v *T) context.Context {
	return context.WithValue(ctx, key, v)
}

// FlagFromContextKey retrieves a pointer to a struct of type T from the context using a custom key.
// It returns (nil, false) if not found or if the value is not of type *T.
func FlagFromContextKey[T any](ctx context.Context, key any) (*T, bool) {
	val := ctx.Value(key)
	if val == nil {
		return nil, false
	}
	ptr, ok := val.(*T)
	return ptr, ok
}

// MustFlagFromContextKey retrieves a pointer to a struct of type T from the context using a custom key.
// It panics if the flag struct is not found or is of a different type.
func MustFlagFromContextKey[T any](ctx context.Context, key any) *T {
	ptr, ok := FlagFromContextKey[T](ctx, key)
	if !ok {
		panic(fmt.Sprintf("flagshim: flag struct of type %T not found in context for key %v", new(T), key))
	}
	return ptr
}

// ContextWithFlag stores a pointer to a struct of type T in the context, type-addressed.
func ContextWithFlag[T any](ctx context.Context, v *T) context.Context {
	return ContextWithFlagKey(ctx, flagContextTypeKey[T]{}, v)
}

// FlagFromContext retrieves a pointer to a struct of type T from the context, type-addressed.
// It returns (nil, false) if not found.
func FlagFromContext[T any](ctx context.Context) (*T, bool) {
	return FlagFromContextKey[T](ctx, flagContextTypeKey[T]{})
}

// MustFlagFromContext retrieves a pointer to a struct of type T from the context, type-addressed.
// It panics if the flag struct of type T is not found in the context.
func MustFlagFromContext[T any](ctx context.Context) *T {
	return MustFlagFromContextKey[T](ctx, flagContextTypeKey[T]{})
}

// -----------------------------------------------------------------------------
// Explicit Process Stream Context Helpers
// -----------------------------------------------------------------------------

type stdinContextKey struct{}
type stdoutContextKey struct{}
type stderrContextKey struct{}

// ContextWithStdin stores an io.Reader as the stdin stream in the context.
func ContextWithStdin(ctx context.Context, r io.Reader) context.Context {
	return context.WithValue(ctx, stdinContextKey{}, r)
}

// StdinFromContext retrieves the stdin stream from the context.
func StdinFromContext(ctx context.Context) (io.Reader, bool) {
	val := ctx.Value(stdinContextKey{})
	if val == nil {
		return nil, false
	}
	r, ok := val.(io.Reader)
	return r, ok
}

// MustStdinFromContext retrieves the stdin stream from the context, and panics if it is missing.
func MustStdinFromContext(ctx context.Context) io.Reader {
	r, ok := StdinFromContext(ctx)
	if !ok {
		panic("flagshim: stdin is missing from context")
	}
	return r
}

// ContextWithStdout stores an io.Writer as the stdout stream in the context.
func ContextWithStdout(ctx context.Context, w io.Writer) context.Context {
	return context.WithValue(ctx, stdoutContextKey{}, w)
}

// StdoutFromContext retrieves the stdout stream from the context.
func StdoutFromContext(ctx context.Context) (io.Writer, bool) {
	val := ctx.Value(stdoutContextKey{})
	if val == nil {
		return nil, false
	}
	w, ok := val.(io.Writer)
	return w, ok
}

// MustStdoutFromContext retrieves the stdout stream from the context, and panics if it is missing.
func MustStdoutFromContext(ctx context.Context) io.Writer {
	w, ok := StdoutFromContext(ctx)
	if !ok {
		panic("flagshim: stdout is missing from context")
	}
	return w
}

// ContextWithStderr stores an io.Writer as the stderr stream in the context.
func ContextWithStderr(ctx context.Context, w io.Writer) context.Context {
	return context.WithValue(ctx, stderrContextKey{}, w)
}

// StderrFromContext retrieves the stderr stream from the context.
func StderrFromContext(ctx context.Context) (io.Writer, bool) {
	val := ctx.Value(stderrContextKey{})
	if val == nil {
		return nil, false
	}
	w, ok := val.(io.Writer)
	return w, ok
}

// MustStderrFromContext retrieves the stderr stream from the context, and panics if it is missing.
func MustStderrFromContext(ctx context.Context) io.Writer {
	w, ok := StderrFromContext(ctx)
	if !ok {
		panic("flagshim: stderr is missing from context")
	}
	return w
}
