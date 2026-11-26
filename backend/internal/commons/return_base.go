package commons

import (
	"context"
	"strings"
)

type returnBaseContextKey struct{}

func WithReturnBase(ctx context.Context, base string) context.Context {
	base = strings.TrimRight(strings.TrimSpace(base), "/")
	if base == "" {
		return ctx
	}
	return context.WithValue(ctx, returnBaseContextKey{}, base)
}

func ReturnBase(ctx context.Context) string {
	base, _ := ctx.Value(returnBaseContextKey{}).(string)
	return base
}
