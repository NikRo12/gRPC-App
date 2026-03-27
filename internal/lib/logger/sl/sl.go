package sl

import (
	"context"
	"log/slog"

	"github.com/grpc-ecosystem/go-grpc-middleware/v2/interceptors/logging"
)

func Err(err error) slog.Attr {
	return slog.Attr{
		Key:   "error",
		Value: slog.StringValue(err.Error()),
	}
}

func InterceptorLogger(l *slog.Logger) logging.Logger {
	return logging.LoggerFunc(func(ctx context.Context, level logging.Level, msg string, fields ...any) {
		fields = maskSensitiveFields(fields)
		l.Log(ctx, slog.Level(level), msg, fields...)
	})
}

func maskSensitiveFields(fields []any) []any {
	result := make([]any, len(fields))
	copy(result, fields)

	for i := 0; i < len(result)-1; i += 2 {
		key, ok := result[i].(string)
		if !ok {
			continue
		}
		if key == "password" || key == "pass" || key == "pass_hash" {
			result[i+1] = "********"
		}
	}

	return result
}
