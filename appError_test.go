package appError

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

// --- Constructores nombrados ---

func TestNamedConstructors(t *testing.T) {
	cases := []struct {
		name     string
		err      *AppError
		wantType ErrorType
	}{
		// 4xx
		{"NewBadRequest", NewBadRequest("bad req", nil), TypeBadRequest},
		{"NewUnauthenticated", NewUnauthenticated("unauth", nil), TypeUnauthenticated},
		{"NewForbidden", NewForbidden("forbidden", nil), TypeForbidden},
		{"NewNotFound", NewNotFound("not found", nil), TypeNotFound},
		{"NewMethodNotAllowed", NewMethodNotAllowed("method", nil), TypeMethodNotAllowed},
		{"NewRequestTimeout", NewRequestTimeout("req timeout", nil), TypeRequestTimeout},
		{"NewConflict", NewConflict("conflict", nil), TypeConflict},
		{"NewAlreadyExists", NewAlreadyExists("exists", nil), TypeAlreadyExists},
		{"NewGone", NewGone("gone", nil), TypeGone},
		{"NewPreconditionFailed", NewPreconditionFailed("precond", nil), TypePreconditionFailed},
		{"NewPayloadTooLarge", NewPayloadTooLarge("payload", nil), TypePayloadTooLarge},
		{"NewUnsupportedMedia", NewUnsupportedMedia("media", nil), TypeUnsupportedMedia},
		{"NewUnprocessable", NewUnprocessable("unprocessable", nil), TypeUnprocessable},
		{"NewRateLimited", NewRateLimited("rate", nil), TypeRateLimited},
		{"NewValidation", NewValidation("validation", nil), TypeValidation},
		// 5xx
		{"NewInternal", NewInternal("internal", nil), TypeInternal},
		{"NewNotImplemented", NewNotImplemented("not impl", nil), TypeNotImplemented},
		{"NewBadGateway", NewBadGateway("bad gateway", nil), TypeBadGateway},
		{"NewUnavailable", NewUnavailable("unavailable", nil), TypeUnavailable},
		{"NewTimeout", NewTimeout("timeout", nil), TypeTimeout},
		{"NewInsufficientStorage", NewInsufficientStorage("storage", nil), TypeInsufficientStorage},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.err.Type != tc.wantType {
				t.Errorf("got type %q, want %q", tc.err.Type, tc.wantType)
			}
			if tc.err.Code != string(tc.wantType) {
				t.Errorf("got code %q, want %q", tc.err.Code, tc.wantType)
			}
			if tc.err.Location == "" {
				t.Error("expected non-empty Location")
			}
		})
	}
}

// --- HTTPStatus: cobertura completa ---

func TestHTTPStatus(t *testing.T) {
	cases := []struct {
		errType    ErrorType
		wantStatus int
	}{
		// 4xx
		{TypeBadRequest, http.StatusBadRequest},
		{TypeValidation, http.StatusBadRequest},
		{TypeUnauthenticated, http.StatusUnauthorized},
		{TypeForbidden, http.StatusForbidden},
		{TypeNotFound, http.StatusNotFound},
		{TypeMethodNotAllowed, http.StatusMethodNotAllowed},
		{TypeRequestTimeout, http.StatusRequestTimeout},
		{TypeConflict, http.StatusConflict},
		{TypeAlreadyExists, http.StatusConflict},
		{TypeGone, http.StatusGone},
		{TypePreconditionFailed, http.StatusPreconditionFailed},
		{TypePayloadTooLarge, http.StatusRequestEntityTooLarge},
		{TypeUnsupportedMedia, http.StatusUnsupportedMediaType},
		{TypeUnprocessable, http.StatusUnprocessableEntity},
		{TypeRateLimited, http.StatusTooManyRequests},
		// 5xx
		{TypeInternal, http.StatusInternalServerError},
		{TypeNotImplemented, http.StatusNotImplemented},
		{TypeBadGateway, http.StatusBadGateway},
		{TypeUnavailable, http.StatusServiceUnavailable},
		{TypeTimeout, http.StatusGatewayTimeout},
		{TypeInsufficientStorage, http.StatusInsufficientStorage},
	}

	for _, tc := range cases {
		e := NewAppError(tc.errType, "msg", nil)
		got := HTTPStatus(e)
		if got != tc.wantStatus {
			t.Errorf("HTTPStatus(%s) = %d, want %d", tc.errType, got, tc.wantStatus)
		}
	}
}

// --- Semántica 401 vs 403 ---

func TestAuthSemantics(t *testing.T) {
	unauth := NewUnauthenticated("no token", nil)
	if HTTPStatus(unauth) != http.StatusUnauthorized {
		t.Errorf("Unauthenticated should map to 401, got %d", HTTPStatus(unauth))
	}

	forbidden := NewForbidden("no permission", nil)
	if HTTPStatus(forbidden) != http.StatusForbidden {
		t.Errorf("Forbidden should map to 403, got %d", HTTPStatus(forbidden))
	}
}

// --- Is / As / Wrap / Unwrap ---

func TestIsAndAs(t *testing.T) {
	inner := errors.New("db error")
	e := NewNotFound("resource missing", inner)

	if !Is(e, TypeNotFound) {
		t.Error("Is: expected TypeNotFound")
	}
	if Is(e, TypeInternal) {
		t.Error("Is: should not match TypeInternal")
	}

	extracted, ok := As(e)
	if !ok {
		t.Fatal("As: expected ok=true")
	}
	if extracted.Type != TypeNotFound {
		t.Errorf("As: got type %q", extracted.Type)
	}
}

func TestWrapPreservesChain(t *testing.T) {
	inner := errors.New("original")
	wrapped := Wrap(TypeInternal, "something failed", inner)

	if !errors.Is(wrapped, inner) {
		t.Error("Wrap: errors.Is should find the inner error through Unwrap")
	}
}

func TestUnwrap(t *testing.T) {
	inner := errors.New("cause")
	e := NewInternal("msg", inner)

	if e.Unwrap() != inner {
		t.Error("Unwrap: should return the wrapped error")
	}
}

// --- Opciones ---

func TestOptions(t *testing.T) {
	e := NewBadRequest("msg", nil,
		WithCode("CUSTOM_CODE"),
		WithUserMessage("Por favor revise los datos"),
		WithDetails([]string{"campo requerido: nombre"}),
		WithTraceID("trace-123"),
	)

	if e.Code != "CUSTOM_CODE" {
		t.Errorf("WithCode: got %q", e.Code)
	}
	if e.UserMessage != "Por favor revise los datos" {
		t.Errorf("WithUserMessage: got %q", e.UserMessage)
	}
	if len(e.Details) != 1 || e.Details[0] != "campo requerido: nombre" {
		t.Errorf("WithDetails: got %v", e.Details)
	}
	if e.TraceID != "trace-123" {
		t.Errorf("WithTraceID: got %q", e.TraceID)
	}
}

// --- Contexto / TraceID ---

func TestFromContext(t *testing.T) {
	ctx := ContextWithTraceID(context.Background(), "req-abc-123")
	e := FromContext(ctx, TypeInternal, "db failure", nil)

	if e.TraceID != "req-abc-123" {
		t.Errorf("FromContext: expected traceID req-abc-123, got %q", e.TraceID)
	}
}

func TestFromContextNoTraceID(t *testing.T) {
	e := FromContext(context.Background(), TypeInternal, "db failure", nil)
	if e.TraceID != "" {
		t.Errorf("FromContext: expected empty traceID, got %q", e.TraceID)
	}
}

func TestTraceIDFromContext(t *testing.T) {
	ctx := ContextWithTraceID(context.Background(), "xyz")
	if got := TraceIDFromContext(ctx); got != "xyz" {
		t.Errorf("TraceIDFromContext: got %q", got)
	}
	if got := TraceIDFromContext(context.Background()); got != "" {
		t.Errorf("TraceIDFromContext empty: got %q", got)
	}
}

// --- Serialización JSON ---

func TestJSONSerialization(t *testing.T) {
	e := NewNotFound("user not found", nil,
		WithCode("USER_NOT_FOUND"),
		WithUserMessage("El usuario no existe"),
		WithDetails([]string{"id: 42"}),
		WithTraceID("t-001"),
	)

	data, err := json.Marshal(e)
	if err != nil {
		t.Fatalf("json.Marshal: %v", err)
	}

	var out map[string]interface{}
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatalf("json.Unmarshal: %v", err)
	}

	checks := map[string]string{
		"type":         "NOT_FOUND",
		"message":      "user not found",
		"code":         "USER_NOT_FOUND",
		"user_message": "El usuario no existe",
		"trace_id":     "t-001",
	}
	for field, want := range checks {
		if got, ok := out[field]; !ok || got != want {
			t.Errorf("JSON field %q: got %v, want %q", field, got, want)
		}
	}

	if _, present := out["location"]; present {
		t.Error("JSON should not expose 'location' field")
	}
}

func TestErrorMethod(t *testing.T) {
	inner := errors.New("causa")
	e := NewInternal("algo falló", inner)

	msg := e.Error()
	if msg == "" {
		t.Error("Error() should not be empty")
	}

	e2 := NewInternal("sin causa", nil)
	if e2.Error() == "" {
		t.Error("Error() should not be empty even without inner error")
	}
}
