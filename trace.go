package appError

import "context"

type contextKey string

const traceIDKey contextKey = "trace_id"

// ContextWithTraceID almacena un trace ID en el contexto.
func ContextWithTraceID(ctx context.Context, traceID string) context.Context {
	return context.WithValue(ctx, traceIDKey, traceID)
}

// TraceIDFromContext extrae el trace ID del contexto, o vacío si no existe.
func TraceIDFromContext(ctx context.Context) string {
	v, _ := ctx.Value(traceIDKey).(string)
	return v
}

// FromContext crea un AppError inyectando automáticamente el trace ID del contexto.
func FromContext(ctx context.Context, errType ErrorType, message string, err error, opts ...AppOption) *AppError {
	if traceID := TraceIDFromContext(ctx); traceID != "" {
		opts = append([]AppOption{WithTraceID(traceID)}, opts...)
	}
	return newAppError(2, errType, message, err, opts...)
}
