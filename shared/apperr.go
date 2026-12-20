package shared

import (
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
)

func origin(skip int) string {
	_, file, line, ok := runtime.Caller(skip)
	if !ok {
		return ""
	}
	if i := strings.LastIndex(file, "/"); i >= 0 {
		if j := strings.LastIndex(file[:i], "/"); j >= 0 {
			file = file[j+1:]
		}
	}
	return file + ":" + strconv.Itoa(line)
}

func BadRequest(errs ...FieldError) *AppError {
	return &AppError{Status: http.StatusBadRequest, Message: ERR_VALIDATION_MESSAGE, Errors: errs, Origin: origin(2)}
}

func Internal(detail string, cause error) *AppError {
	return &AppError{
		Status:  http.StatusInternalServerError,
		Message: ERR_INTERNAL_SERVER_ERROR_MESSAGE,
		Detail:  detail,
		Cause:   cause,
		Origin:  origin(2),
	}
}

func PanicHandler(_ fiber.Ctx, r any) error {
	return &AppError{
		Status:  http.StatusInternalServerError,
		Message: ERR_INTERNAL_SERVER_ERROR_MESSAGE,
		Detail:  "panic occurred and recover",
		Cause:   fmt.Errorf("%v", r),
		Stack:   string(debug.Stack()),
	}
}

func Unauthorized(code string, message string) *AppError {
	return &AppError{
		Status:  http.StatusUnauthorized,
		Message: message,
		Errors:  []FieldError{{Field: FIELD_AUTHORIZATION, Code: code}},
		Origin:  origin(2),
	}
}

func NotFound(errs ...FieldError) *AppError {
	return &AppError{Status: http.StatusNotFound, Message: ERR_NOT_FOUND_MESSAGE, Errors: errs, Origin: origin(2)}
}

func Conflict(errs ...FieldError) *AppError {
	return &AppError{Status: http.StatusConflict, Message: ERR_CONFLICT_MESSAGE, Errors: errs, Origin: origin(2)}
}

func Forbidden() *AppError {
	return &AppError{
		Status:  http.StatusForbidden,
		Message: ERR_FORBIDDEN_MESSAGE,
		Errors:  []FieldError{{Field: "role", Code: ERR_FORBIDDEN_CODE}},
		Origin:  origin(2),
	}
}

func NewErrorHandler() fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		body := ErrorResponse{RequestID: requestid.FromContext(c)}
		status := http.StatusInternalServerError

		var ae *AppError
		var fe *fiber.Error
		switch {
		case errors.As(err, &ae):
			status, body.Message, body.Errors = ae.Status, ae.Message, ae.Errors
		case errors.As(err, &fe):
			status, body.Message = fe.Code, fe.Message
		default:
			body.Message = ERR_INTERNAL_SERVER_ERROR_MESSAGE
		}
		return c.Status(status).JSON(body)
	}
}
