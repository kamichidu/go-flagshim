package flagshim

import (
	"context"
	"fmt"
)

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
