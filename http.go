package appError

import "net/http"

// HTTPStatus devuelve el código HTTP correspondiente al tipo de error.
func HTTPStatus(e *AppError) int {
	switch e.Type {
	// 4xx
	case TypeBadRequest, TypeValidation:
		return http.StatusBadRequest
	case TypeUnauthenticated:
		return http.StatusUnauthorized
	case TypeForbidden:
		return http.StatusForbidden
	case TypeNotFound:
		return http.StatusNotFound
	case TypeMethodNotAllowed:
		return http.StatusMethodNotAllowed
	case TypeRequestTimeout:
		return http.StatusRequestTimeout
	case TypeConflict, TypeAlreadyExists:
		return http.StatusConflict
	case TypeGone:
		return http.StatusGone
	case TypePreconditionFailed:
		return http.StatusPreconditionFailed
	case TypePayloadTooLarge:
		return http.StatusRequestEntityTooLarge
	case TypeUnsupportedMedia:
		return http.StatusUnsupportedMediaType
	case TypeUnprocessable:
		return http.StatusUnprocessableEntity
	case TypeRateLimited:
		return http.StatusTooManyRequests
	// 5xx
	case TypeInternal:
		return http.StatusInternalServerError
	case TypeNotImplemented:
		return http.StatusNotImplemented
	case TypeBadGateway:
		return http.StatusBadGateway
	case TypeUnavailable:
		return http.StatusServiceUnavailable
	case TypeTimeout:
		return http.StatusGatewayTimeout
	case TypeInsufficientStorage:
		return http.StatusInsufficientStorage
	default:
		return http.StatusInternalServerError
	}
}
