package appError

import (
	"fmt"
	"runtime"
)

type ErrorType string

type AppError struct {
	Type        ErrorType `json:"type"`
	Message     string    `json:"message"`
	TraceID     string    `json:"trace_id,omitempty"`
	Location    string    `json:"-"`
	Err         error     `json:"-"`
	Code        string    `json:"code"`
	UserMessage string    `json:"user_message,omitempty"`
	Details     []string  `json:"details,omitempty"`
}

type AppOption func(*AppError)

func WithCode(code string) AppOption {
	return func(e *AppError) {
		e.Code = code
	}
}

func WithUserMessage(msg string) AppOption {
	return func(e *AppError) {
		e.UserMessage = msg
	}
}

func WithDetails(details []string) AppOption {
	return func(e *AppError) {
		e.Details = details
	}
}

func WithTraceID(traceID string) AppOption {
	return func(e *AppError) {
		e.TraceID = traceID
	}
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("[%s] %s: %v", e.Type, e.Message, e.Err)
	}
	return fmt.Sprintf("[%s] %s", e.Type, e.Message)
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func newAppError(depth int, errType ErrorType, message string, err error, opts ...AppOption) *AppError {
	_, file, line, _ := runtime.Caller(depth)
	location := fmt.Sprintf("%s:%d", file, line)

	appErr := &AppError{
		Type:     errType,
		Message:  message,
		Location: location,
		Err:      err,
		Code:     string(errType),
	}

	for _, opt := range opts {
		opt(appErr)
	}

	return appErr
}

// NewAppError es el constructor base. Para constructores con nombre ver types.go.
func NewAppError(errType ErrorType, message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, errType, message, err, opts...)
}
