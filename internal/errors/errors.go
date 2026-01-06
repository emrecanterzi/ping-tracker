package errors

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Err     error
}

func (e *AppError) Error() string {
	return e.Message
}

func NewNotFound(message string) *AppError {
	return &AppError{Code: 404, Message: message}
}

func NewBadRequest(message string) *AppError {
	return &AppError{Code: 400, Message: message}
}

func NewUnauthorized(message string) *AppError {
	return &AppError{Code: 401, Message: message}
}

func NewInternal(err error) *AppError {
	return &AppError{Code: 500, Message: "internal server error", Err: err}
}
