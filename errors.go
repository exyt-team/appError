package appError

import "errors"

// Wrap crea un AppError envolviendo un error existente, capturando la ubicación del llamador.
func Wrap(errType ErrorType, message string, err error, opts ...AppOption) *AppError {
	return newAppError(2, errType, message, err, opts...)
}

// Is reporta si algún error en la cadena es un *AppError del tipo dado.
func Is(err error, errType ErrorType) bool {
	var appErr *AppError
	if errors.As(err, &appErr) {
		return appErr.Type == errType
	}
	return false
}

// As extrae el *AppError de la cadena de errores.
func As(err error) (*AppError, bool) {
	var appErr *AppError
	ok := errors.As(err, &appErr)
	return appErr, ok
}
