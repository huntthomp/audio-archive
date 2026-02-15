package requesterrors

import (
	"fmt"
	"net/http"
)

type RequestError struct {
	Status          int
	Message         string // Client error message
	Err             error  // Internal error
	InternalMessage string
}

func (e *RequestError) Error() string {
	return e.Message
}

func (e *RequestError) WithErr(err error, internalMessage string) *RequestError {
	return &RequestError{
		Status:          e.Status,
		Message:         e.Message,
		Err:             err,
		InternalMessage: internalMessage,
	}
}

func WriteError(w http.ResponseWriter, appErr *RequestError) {
	if appErr.Err != nil {
		// replace with structured logger
		fmt.Printf("internal error: %v\n", appErr.Err)
	}

	http.Error(w, appErr.Message, appErr.Status)
}

var (
	ErrInternal = &RequestError{
		Status:  http.StatusInternalServerError,
		Message: "Internal server error, please try again",
	}

	ErrStateNotFound = &RequestError{
		Status:  http.StatusBadRequest,
		Message: "State was not found, try logging in again",
	}

	ErrStateMismatch = &RequestError{
		Status:  http.StatusBadRequest,
		Message: "State mismatch, try logging in again",
	}

	ErrNoToken = &RequestError{
		Status:  http.StatusUnauthorized,
		Message: "No token was provided",
	}

	ErrBadToken = &RequestError{
		Status:  http.StatusUnauthorized,
		Message: "Invalid token",
	}

	ErrNoActiveSession = &RequestError{
		Status:  http.StatusUnauthorized,
		Message: "No active session",
	}
)
