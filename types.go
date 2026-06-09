package appError

const (
	// 4xx — errores del cliente
	TypeBadRequest          ErrorType = "BAD_REQUEST"           // 400
	TypeUnauthenticated     ErrorType = "UNAUTHENTICATED"       // 401 — falta autenticación
	TypeForbidden           ErrorType = "FORBIDDEN"             // 403 — autenticado pero sin permiso
	TypeNotFound            ErrorType = "NOT_FOUND"             // 404
	TypeMethodNotAllowed    ErrorType = "METHOD_NOT_ALLOWED"    // 405
	TypeRequestTimeout      ErrorType = "REQUEST_TIMEOUT"       // 408 — el cliente tardó demasiado
	TypeConflict            ErrorType = "CONFLICT"              // 409
	TypeAlreadyExists       ErrorType = "ALREADY_EXISTS"        // 409
	TypeGone                ErrorType = "GONE"                  // 410 — recurso eliminado permanentemente
	TypePreconditionFailed  ErrorType = "PRECONDITION_FAILED"   // 412
	TypePayloadTooLarge     ErrorType = "PAYLOAD_TOO_LARGE"     // 413
	TypeUnsupportedMedia    ErrorType = "UNSUPPORTED_MEDIA"     // 415
	TypeUnprocessable       ErrorType = "UNPROCESSABLE"         // 422
	TypeRateLimited         ErrorType = "RATE_LIMITED"          // 429

	// 5xx — errores del servidor
	TypeInternal            ErrorType = "INTERNAL"              // 500
	TypeNotImplemented      ErrorType = "NOT_IMPLEMENTED"       // 501
	TypeBadGateway          ErrorType = "BAD_GATEWAY"           // 502
	TypeUnavailable         ErrorType = "UNAVAILABLE"           // 503
	TypeTimeout             ErrorType = "TIMEOUT"               // 504 — gateway/upstream timeout
	TypeInsufficientStorage ErrorType = "INSUFFICIENT_STORAGE"  // 507

	// Semántico — sin código HTTP fijo, se resuelve como 400
	TypeValidation ErrorType = "VALIDATION" // 400
)

// --- Constructores 4xx ---

func NewBadRequest(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeBadRequest, message, err, opts...)
}

func NewUnauthenticated(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeUnauthenticated, message, err, opts...)
}

func NewForbidden(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeForbidden, message, err, opts...)
}

func NewNotFound(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeNotFound, message, err, opts...)
}

func NewMethodNotAllowed(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeMethodNotAllowed, message, err, opts...)
}

func NewRequestTimeout(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeRequestTimeout, message, err, opts...)
}

func NewConflict(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeConflict, message, err, opts...)
}

func NewAlreadyExists(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeAlreadyExists, message, err, opts...)
}

func NewGone(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeGone, message, err, opts...)
}

func NewPreconditionFailed(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypePreconditionFailed, message, err, opts...)
}

func NewPayloadTooLarge(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypePayloadTooLarge, message, err, opts...)
}

func NewUnsupportedMedia(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeUnsupportedMedia, message, err, opts...)
}

func NewUnprocessable(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeUnprocessable, message, err, opts...)
}

func NewRateLimited(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeRateLimited, message, err, opts...)
}

func NewValidation(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeValidation, message, err, opts...)
}

// --- Constructores 5xx ---

func NewInternal(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeInternal, message, err, opts...)
}

func NewNotImplemented(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeNotImplemented, message, err, opts...)
}

func NewBadGateway(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeBadGateway, message, err, opts...)
}

func NewUnavailable(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeUnavailable, message, err, opts...)
}

func NewTimeout(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeTimeout, message, err, opts...)
}

func NewInsufficientStorage(message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, TypeInsufficientStorage, message, err, opts...)
}
