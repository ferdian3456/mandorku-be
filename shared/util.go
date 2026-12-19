package shared

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"errors"
	"net/http"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/go-playground/validator/v10/non-standard/validators"
	"github.com/gofiber/fiber/v3"
	"github.com/wneessen/go-mail"
)

func ReadRequestBody(ctx fiber.Ctx, out any) error {
	if err := ctx.Bind().Body(out); err != nil {
		return &AppError{Status: http.StatusBadRequest, Message: "The request is invalid or malformed."}
	}
	return nil
}

func GenerateOTP() (string, error) {
	const digits = "0123456789"
	const length = 6

	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	for i := range b {
		b[i] = digits[b[i]%10]
	}

	return string(b), nil
}

func HashSHA256(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func SendEmail(ctx context.Context, host string, port int, senderName string, senderEmail string, senderPassowrd string, receiverEmail string, subject string, body string) error {
	msg := mail.NewMsg()
	if err := msg.FromFormat(senderName, senderEmail); err != nil {
		return err
	}
	if err := msg.To(receiverEmail); err != nil {
		return err
	}
	msg.Subject(subject)
	msg.SetBodyString(mail.TypeTextHTML, body)

	client, err := mail.NewClient(host,
	  mail.WithPort(port),
	  mail.WithTLSPolicy(mail.TLSMandatory),
	  mail.WithSMTPAuth(mail.SMTPAuthAutoDiscover),
	  mail.WithUsername(senderEmail),
	  mail.WithPassword(senderPassowrd),
	  mail.WithTimeout(10*time.Second),
    )

	if err != nil {
		return err
	}

	err = client.DialAndSendWithContext(ctx, msg)
	if err != nil {
		return err
	}

	return nil
}

//go:embed template/*.html
var TemplateFS embed.FS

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
