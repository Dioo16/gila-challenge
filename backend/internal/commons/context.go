package commons

import "context"

type ctxKey string

const requestIDKey ctxKey = "request_id"

func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

func RequestIDFromContext(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

func Detach(ctx context.Context) context.Context {
	out := context.Background()
	if id := RequestIDFromContext(ctx); id != "" {
		out = WithRequestID(out, id)
	}
	return out
}
