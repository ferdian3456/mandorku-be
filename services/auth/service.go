package auth

import (
	"bytes"
	"context"
	"text/template"
	"time"
	"uuid"

	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/knadh/koanf/v2"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	Repository *Repository
	Log *zap.Logger
	Config *koanf.Koanf
}

func NewService(repository *Repository, log *zap.Logger, config *koanf.Koanf) *Service {
	return &Service{
		Repository: repository,
		Log: log,
		Config: config,
	}
}

func (s Service) StartSignup(ctx context.Context, req StartSignupRequest) (StartSignupResponse, error)  {
	var res StartSignupResponse

	err := shared.Validate(req)
	if err != nil {
		return res, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return res, shared.Internal("Failed to hash password", err)
	}

	exists, err := s.Repository.CheckUniqueEmail(ctx, req.Email)
	if err != nil {
		return res, err
	}

	if exists {
		return res, shared.Conflict(shared.FieldError{
			Field: "email", Code: shared.ERR_ALREADY_EXISTS_CODE},
	   )
	}

	var sessionExists bool
	var prevSessionId string
	sessionExists, prevSessionId, err = s.Repository.CheckSignupEmailSession(ctx, req.Email)
	if err != nil {
		return res, err
	}

	if sessionExists {
		err = s.Repository.DeleteEmailSession(ctx, prevSessionId)
		if err != nil {
			return res, err
		}

		err = s.Repository.DeleteSignupEmailSession(ctx, req.Email)
		if err != nil {
			return res, err
		}
	}

	var otp string
	otp, err = shared.GenerateOTP()
	if err != nil {
		return res, shared.Internal("Failed to generate otp", err)
	}

	otpHash := shared.HashSHA256(otp)
	sessionId := uuid.New().String()
	otpExpiresAt := time.Now().Add(5 * time.Minute).Unix()

	res.SessionId= sessionId
	res.OtpExpiresAt = otpExpiresAt

	var tmpl *template.Template
	tmpl, err = template.ParseFS(shared.TemplateFS, "template/otp.html")
	if err != nil {
		return res,  shared.Internal("Failed to parse template otp", err)
	}

	var bodyBuf bytes.Buffer
	err = tmpl.Execute(&bodyBuf, OTPTemplateData{OTP: otp, ExpiresIn: 5})
	if err != nil {
		return res,  shared.Internal("Failed to execute template otp", err)
	}

	smtpHost := s.Config.String("SMTP_HOST")
	smtpPort := s.Config.Int("SMTP_PORT")
	senderName := s.Config.String("SENDER_NAME")
	senderEmail := s.Config.String("SENDER_EMAIL")
	senderPassword := s.Config.String("SENDER_PASSWORD")
	err = shared.SendEmail(ctx,smtpHost, smtpPort, senderName, senderEmail, senderPassword, req.Email, "Register OTP Verification Code", bodyBuf.String())
	if err != nil {
		return res,  shared.Internal("Failed to send email", err)
	}

	err = s.Repository.SetSignupSession(ctx, sessionId, req.Email, string(hashedPassword),req.Fullname,otpHash, otpExpiresAt)
	if err != nil {
		return res, err
	}

	err = s.Repository.SetSignupEmailSession(ctx, sessionId, req.Email)
	if err != nil {
		return res, err
	}

	return res, nil
}


