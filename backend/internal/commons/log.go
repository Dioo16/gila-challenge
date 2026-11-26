package commons

import (
	"context"
	"log/slog"
)

func LogAttrs(ctx context.Context, err error, attrs ...any) []any {
	fields := make([]any, 0, 6+len(attrs))
	if id := RequestIDFromContext(ctx); id != "" {
		fields = append(fields, LogAttrRequestID, id)
	}
	if err != nil {
		app := Normalize(err)
		fields = append(fields, LogAttrCode, app.Code, LogAttrError, app.Message)
	}
	return append(fields, attrs...)
}

func Info(log *slog.Logger, ctx context.Context, event string, attrs ...any) {
	if log == nil {
		return
	}
	log.InfoContext(ctx, event, LogAttrs(ctx, nil, attrs...)...)
}

func Warn(log *slog.Logger, ctx context.Context, event string, err error, attrs ...any) {
	if log == nil {
		return
	}
	log.WarnContext(ctx, event, LogAttrs(ctx, err, attrs...)...)
}

func Error(log *slog.Logger, ctx context.Context, event string, err error, attrs ...any) {
	if log == nil {
		return
	}
	log.ErrorContext(ctx, event, LogAttrs(ctx, err, attrs...)...)
}
