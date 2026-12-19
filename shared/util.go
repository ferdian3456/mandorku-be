package shared

import (
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
	"github.com/gofiber/fiber/v3"
)

func ReadRequestBody(ctx fiber.Ctx, out any) error {
	if err := ctx.Bind().Body(out); err != nil {
		return &AppError{Status: http.StatusBadRequest, Message: "The request is invalid or malformed."}
	}
	return nil
}

func SendSuccessResponseWithData(ctx fiber.Ctx, data interface{}) error {
	return ctx.Status(fiber.StatusOK).JSON(data)
}

var validate = func() *validator.Validate {
	v := validator.New(validator.WithRequiredStructEnabled())
	v.RegisterTagNameFunc(func(f reflect.StructField) string {
		name := strings.SplitN(f.Tag.Get("json"), ",", 2)[0]
		if name == "" || name == "-" {
			return f.Name
		}
		return name
	})
	if err := v.RegisterValidation("notblank", validators.NotBlank); err != nil {
		panic(err)
	}
	return v
}()

func Validate(s any) error {
	err := validate.Struct(s)
	if err == nil {
		return nil
	}

	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) {
		return &AppError{
			Status:  http.StatusInternalServerError,
			Message: ERR_INTERNAL_SERVER_ERROR_MESSAGE,
			Detail:  "validate: invalid input type",
			Cause:   err,
			Origin:  origin(2),
		}
	}

	fields := make([]FieldError, 0, len(verrs))
	for _, fe := range verrs {
		fields = append(fields, toFieldError(fe))
	}
	return &AppError{Status: http.StatusBadRequest, Message: ERR_VALIDATION_MESSAGE, Errors: fields, Origin: origin(2)}
}

func toFieldError(fe validator.FieldError) FieldError {
	f := FieldError{Field: fe.Field()}
	isString := fe.Kind() == reflect.String
	switch fe.Tag() {
	case "required", "notblank":
		f.Code = ERR_REQUIRED_CODE
	case "min":
		f.Code, f.Params = pick(isString, ERR_TOO_SHORT_CODE, ERR_TOO_SMALL_CODE), numParam("min", fe.Param())
	case "max":
		f.Code, f.Params = pick(isString, ERR_TOO_LONG_CODE, ERR_TOO_LARGE_CODE), numParam("max", fe.Param())
	case "len":
		f.Code, f.Params = ERR_INVALID_LENGTH_CODE, numParam("length", fe.Param())
	case "email", "uuid", "uuid4", "url":
		f.Code = ERR_INVALID_FORMAT_CODE
	default:
		f.Code = ERR_INVALID_VALUE_CODE
	}
	return f
}

func pick(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}

func numParam(key, raw string) map[string]any {
	if n, err := strconv.Atoi(raw); err == nil {
		return map[string]any{key: n}
	}
	return map[string]any{key: raw}
}
