package auth

import (
	"bytes"
	"context"
	"crypto/subtle"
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
	Log        *zap.Logger
	Config     *koanf.Koanf
}

func NewService(repository *Repository, log *zap.Logger, config *koanf.Koanf) *Service {
	return &Service{
		Repository: repository,
		Log:        log,
		Config:     config,
	}
}

func (s Service) StartSignup(ctx context.Context, req StartSignupRequest) (StartSignupResponse, error) {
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
	sessionId := uuid.NewV4().String()
	otpExpiresAt := time.Now().Add(OTPExpiresDuration).Unix()

	res.SessionId = sessionId
	res.OtpExpiresAt = otpExpiresAt

	var tmpl *template.Template
	tmpl, err = template.ParseFS(shared.TemplateFS, "template/registration.html")
	if err != nil {
		return res, shared.Internal("Failed to parse template otp", err)
	}

	var bodyBuf bytes.Buffer
	err = tmpl.Execute(&bodyBuf, OTPTemplateData{OTP: otp, ExpiresIn: 5})
	if err != nil {
		return res, shared.Internal("Failed to execute template otp", err)
	}

	smtpHost := s.Config.String("SMTP_HOST")
	smtpPort := s.Config.Int("SMTP_PORT")
	senderName := s.Config.String("SENDER_NAME")
	senderEmail := s.Config.String("SENDER_EMAIL")
	senderPassword := s.Config.String("SENDER_PASSWORD")
	err = shared.SendEmail(ctx, smtpHost, smtpPort, senderName, senderEmail, senderPassword, req.Email, "Register OTP Verification Code", bodyBuf.String())
	if err != nil {
		return res, shared.Internal("Failed to send email", err)
	}

	err = s.Repository.SetSignupSession(ctx, sessionId, req.Email, string(hashedPassword), req.Fullname, otpHash, otpExpiresAt)
	if err != nil {
		return res, err
	}

	err = s.Repository.SetSignupEmailSession(ctx, sessionId, req.Email)
	if err != nil {
		return res, err
	}

	return res, nil
}

func (s Service) VerifyOTP(ctx context.Context, req VerifyOTPRequest) (VerifyOTPResponse, error) {
	res := VerifyOTPResponse{}

	err := shared.Validate(req)
	if err != nil {
		return res, err
	}

	if req.Type == "register" {
		otp, err := s.Repository.GetOTPSignupSessionData(ctx, req.SessionId)
		if err != nil {
			return res, err
		}

		if otp.Step == "" {
			return res, shared.NotFound(shared.FieldError{Field: "sessionId", Code: shared.ERR_NOT_FOUND_CODE})
		}

		if otp.Step != SignupStepStart {
			return res, shared.BadRequest(shared.FieldError{Field: "sessionId", Code: shared.ERR_INVALID_STEP_CODE})
		}

		if otp.OTP == "" || time.Now().Unix() > otp.ExpiresAt {
			return res, shared.BadRequest(shared.FieldError{Field: "otp", Code: shared.ERR_EXPIRED_CODE})
		}

		if subtle.ConstantTimeCompare([]byte(otp.OTP), []byte(shared.HashSHA256(req.OTP))) != 1 {
			return res, shared.BadRequest(shared.FieldError{Field: "otp", Code: shared.ERR_NOT_MATCH_CODE})
		}

		err = s.Repository.DeleteOTPState(ctx, req.SessionId)
		if err != nil {
			return res, err
		}

		verifiedAt := time.Now().UTC().Unix()
		err = s.Repository.SetVerificationOTPState(ctx, req.SessionId, verifiedAt)
		if err != nil {
			return res, err
		}

		res.NextStep = SignupStepSelectRole
	} else if req.Type == "forgot_password" {
		session, err := s.Repository.GetForgotPasswordStatus(ctx, req.SessionId)
		if err != nil {
			return res, err
		}

		if session == nil {
			return res, shared.NotFound(shared.FieldError{
				Field: "sessionId",
				Code:  shared.ERR_NOT_FOUND_CODE,
			})
		}

		if session.Status == "verified" {
			return res, shared.BadRequest(shared.FieldError{
				Field: "sessionId",
				Code:  shared.ERR_INVALID_STEP_CODE,
			})
		}

		if time.Now().Unix() > session.ExpiresAt {
			return res, shared.BadRequest(shared.FieldError{
				Field: "otp",
				Code:  shared.ERR_EXPIRED_CODE,
			})
		}

		if subtle.ConstantTimeCompare([]byte(session.OTP), []byte(shared.HashSHA256(req.OTP))) != 1 {
			return res, shared.BadRequest(shared.FieldError{
				Field: "otp",
				Code:  shared.ERR_NOT_MATCH_CODE,
			})
		}

		err = s.Repository.DeletePasswordOTPState(ctx, req.SessionId)
		if err != nil {
			return res, err
		}

		verifiedAt := time.Now().UTC().Unix()
		status := "verified"
		err = s.Repository.SetPasswordVerificationOTPState(ctx, req.SessionId, verifiedAt, status)
		if err != nil {
			return res, err
		}

		res.NextStep = "create_password"
	}

	return res, nil
}

func (s Service) SelectRole(ctx context.Context, req SelectRoleRequest) (SelectRoleResponse, error) {
	res := SelectRoleResponse{}

	err := shared.Validate(req)
	if err != nil {
		return res, err
	}

	session, err := s.Repository.GetSignupSession(ctx, req.SessionId)
	if err != nil {
		return res, err
	}

	if session == nil || session.Step != SignupStepSelectRole {
		return res, shared.BadRequest(shared.FieldError{
			Field: "sessionId",
			Code:  shared.ERR_INVALID_STEP_CODE,
		})
	}

	userUUID := uuid.NewV4().String()
	now := time.Now()
	user := User{
		PublicId:  userUUID,
		Fullname:  session.Fullname,
		Email:     session.Email,
		Role:      req.Role,
		Password:  session.Password,
		CreatedAt: now,
		UpdatedAt: now,
		CreatedBy: userUUID,
		UpdatedBy: userUUID,
	}

	err = s.Repository.Register(ctx, user)
	if err != nil {
		return res, err
	}

	accessToken := uuid.NewV4().String()
	refreshToken := uuid.NewV4().String()

	err = s.Repository.CreateSession(ctx, userUUID, accessToken, refreshToken)
	if err != nil {
		return res, err
	}

	err = s.Repository.DeleteEmailSession(ctx, req.SessionId)
	if err != nil {
		return res, err
	}

	err = s.Repository.DeleteSignupEmailSession(ctx, session.Email)
	if err != nil {
		return res, err
	}

	res.AccessToken = accessToken
	res.AccessTokenExpiresIn = int(AccessTokenDuration.Seconds())
	res.RefreshToken = refreshToken
	res.RefreshTokenExpiresIn = int(RefreshTokenDuration.Seconds())
	res.TokenType = "Bearer"
	res.Email = user.Email
	res.UserId = user.PublicId
	res.Fullname = user.Fullname
	res.CreatedAt = user.CreatedAt
	res.UpdatedAt = user.UpdatedAt

	return res, nil
}

func (s Service) SignIn(ctx context.Context, req SignInRequest) (SignInResponse, error) {
	res := SignInResponse{}

	err := shared.Validate(req)
	if err != nil {
		return res, err
	}

	var userUUID, passwordHash string
	userUUID, passwordHash, err = s.Repository.GetUserAuthByEmail(ctx, req.Email)
	if err != nil {
		return res, err
	}

	err = bcrypt.CompareHashAndPassword([]byte(passwordHash), []byte(req.Password))
	if err != nil {
		return res, shared.BadRequest(shared.FieldError{
			Field: "password",
			Code:  shared.ERR_NOT_MATCH_CODE,
		})
	}

	accessToken := uuid.NewV4().String()
	refreshToken := uuid.NewV4().String()

	err = s.Repository.CreateSession(ctx, userUUID, accessToken, refreshToken)
	if err != nil {
		return res, err
	}

	res.AccessToken = accessToken
	res.AccessTokenExpiresIn = int(AccessTokenDuration.Seconds())
	res.RefreshToken = refreshToken
	res.RefreshTokenExpiresIn = int(RefreshTokenDuration.Seconds())
	res.TokenType = "Bearer"

	return res, nil
}

func (s Service) ForgotPassword(ctx context.Context, req ForgotPasswordRequest) (ForgotPasswordResponse, error) {
	res := ForgotPasswordResponse{}

	err := shared.Validate(req)
	if err != nil {
		return res, err
	}

	userId, err := s.Repository.GetUserIdByEmail(ctx, req.Email)
	if err != nil {
		return res, err
	}

	otp, err := shared.GenerateOTP()
	if err != nil {
		return res, shared.Internal("Failed to generate otp", err)
	}

	otpHash := shared.HashSHA256(otp)
	otpExpiresIn := int(OTPExpiresDuration.Seconds())
	otpExpiresAt := time.Now().Add(OTPExpiresDuration).Unix()
	forgotPasswordSession := uuid.NewV4().String()

	var tmpl *template.Template
	tmpl, err = template.ParseFS(shared.TemplateFS, "template/forgot_password.html")
	if err != nil {
		return res, shared.Internal("Failed to parse template otp", err)
	}

	var bodyBuf bytes.Buffer
	err = tmpl.Execute(&bodyBuf, OTPTemplateData{OTP: otp, ExpiresIn: 5})
	if err != nil {
		return res, shared.Internal("Failed to execute template otp", err)
	}

	smtpHost := s.Config.String("SMTP_HOST")
	smtpPort := s.Config.Int("SMTP_PORT")
	senderName := s.Config.String("SENDER_NAME")
	senderEmail := s.Config.String("SENDER_EMAIL")
	senderPassword := s.Config.String("SENDER_PASSWORD")
	err = shared.SendEmail(ctx, smtpHost, smtpPort, senderName, senderEmail, senderPassword, req.Email, "Forgot Password OTP Verification Code", bodyBuf.String())
	if err != nil {
		return res, shared.Internal("Failed to send email", err)
	}

	err = s.Repository.SetForgotPasswordSession(ctx, forgotPasswordSession, otpHash, otpExpiresAt, userId)
	if err != nil {
		return res, err
	}

	res.SessionId = forgotPasswordSession
	res.OTPExpiresIn = otpExpiresIn

	return res, nil
}

func (s Service) CreatePassword(ctx context.Context, req CreatePasswordRequest) (CreatePasswordResponse, error) {
	var res CreatePasswordResponse

	err := shared.Validate(req)
	if err != nil {
		return res, err
	}

	session, err := s.Repository.GetForgotPasswordStatusOnly(ctx, req.SessionId)
	if err != nil {
		return res, err
	}

	if session == nil {
		return res, shared.NotFound(shared.FieldError{
			Field: "sessionId",
			Code:  shared.ERR_NOT_FOUND_CODE,
		})
	}

	if session.Status != "verified" {
		return res, shared.BadRequest(shared.FieldError{
			Field: "sessionId",
			Code:  shared.ERR_INVALID_STEP_CODE,
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return res, shared.Internal("Failed to hash password", err)
	}

	err = s.Repository.UpdatePassword(ctx, session.UserID, string(hashedPassword))
	if err != nil {
		return res, err
	}

	err = s.Repository.DeleteForgotPasswordSession(ctx, req.SessionId)
	if err != nil {
		return res, err
	}

	res.Message = "Password has been reset. Please log in with your new password."

	return res, nil
}

func (s Service) GetSignupStatus(ctx context.Context, req GetSignupStepRequest) (GetSignupStepResponse, error) {
	var res GetSignupStepResponse

	err := shared.Validate(req)
	if err != nil {
		return res, err
	}

	step, err := s.Repository.GetSignupStep(ctx, req.SessionId)
	if err != nil {
		return res, err
	}

	if step == "" {
		return res, shared.NotFound(shared.FieldError{
			Field: "sessionId",
			Code:  shared.ERR_NOT_FOUND_CODE,
		})
	}

	res.SessionId = req.SessionId
	res.Step = step

	return res, nil
}
