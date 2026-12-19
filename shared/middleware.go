package shared

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/bytedance/sonic"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"go.uber.org/zap"
)

var sensitiveKeys = map[string]struct{}{
	"password": {}, "token": {}, "accesstoken": {}, "refreshtoken": {}, "otp": {}, "secret": {},
}

func redact(v any) {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			norm := strings.ReplaceAll(strings.ToLower(k), "_", "")
			if _, ok := sensitiveKeys[norm]; ok {
				t[k] = "***"
				continue
			}
			redact(val)
		}
	case []any:
		for _, e := range t {
			redact(e)
		}
	}
}

func bodyForLog(contentType string, body []byte) string {
	if len(body) == 0 {
		return ""
	}
	if !strings.Contains(strings.ToLower(contentType), "json") {
		return "<omitted: " + contentType + ">"
	}
	if len(body) > MAX_BODY_LOG {
		return fmt.Sprintf("<omitted: %d bytes>", len(body))
	}
	var v any
	if err := sonic.Unmarshal(body, &v); err != nil {
		return "<invalid json>"
	}
	redact(v)
	out, _ := sonic.Marshal(v)
	return string(out)
}

func logError(l *zap.Logger, status int, err error) {
	msg := "Request failed"
	var fields []zap.Field

	var ae *AppError
	var fe *fiber.Error
	if errors.As(err, &ae) {
		msg = ae.Message
		if ae.Detail != "" {
			msg = ae.Detail
		}
		if ae.Cause != nil {
			fields = append(fields, zap.Error(ae.Cause))
		}
		if ae.Origin != "" {
			fields = append(fields, zap.String("origin", ae.Origin))
		}
		if ae.Stack != "" {
			fields = append(fields, zap.String("stack", ae.Stack))
		}
	} else if errors.As(err, &fe) {
		msg = fe.Message
		if fe.Code == fiber.StatusNotFound {
			msg = "Route not found"
		}
	} else {
		fields = append(fields, zap.Error(err))
	}

	if status >= 500 {
		l.Error(msg, fields...)
	} else {
		l.Warn(msg, fields...)
	}
}

func RequestLoggerMiddleware(log *zap.Logger) fiber.Handler {
	return func(c fiber.Ctx) error {
		start := time.Now()
		l := log.With(zap.String("request_id", requestid.FromContext(c)))

		in := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("path", c.Path()),
			zap.String("ip", c.IP()),
			zap.String("user_agent", c.Get("User-Agent")),
		}
		if body := bodyForLog(c.Get(fiber.HeaderContentType), c.Body()); body != "" {
			in = append(in, zap.String("body", body))
		}
		l.Info("Incoming request", in...)

		err := c.Next()
		if err != nil {
			_ = c.App().Config().ErrorHandler(c, err)
		}

		status := c.Response().StatusCode()
		if err != nil {
			logError(l, status, err)
		}

		out := []zap.Field{
			zap.String("method", c.Method()),
			zap.String("route", c.Route().Path),
			zap.Int("status", status),
			zap.Duration("took_ms", time.Since(start)),
		}
		if body := bodyForLog(string(c.Response().Header.ContentType()), c.Response().Body()); body != "" {
			out = append(out, zap.String("body", body))
		}
		l.Info("Outgoing response", out...)

		return nil
	}
}
