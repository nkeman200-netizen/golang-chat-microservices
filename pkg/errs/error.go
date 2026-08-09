package errs

import (
	"net/http"
)

type AppError struct{
	Code int
	Message string
	Err error
}

func(e *AppError) Error() string{
	return e.Message
}

func NewErrInvalidRequest(mesg string) *AppError {
	return &AppError{
		Code: http.StatusBadRequest,
		Message: mesg,
		Err: nil,
	}
}

func NewErrUnauthorize(mesg string)  *AppError{
	return &AppError{
		Code: http.StatusUnauthorized,
		Message: mesg,
		Err: nil,
	}
}

func NewErrInternalServerErr(err error)  *AppError{
	return &AppError{
		Code: http.StatusInternalServerError,
		Message: "Masalah pada server, silahkan coba beberapa saat lagi",
		Err: err,
	}
}