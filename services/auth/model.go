package auth

import "time"

const (
	SignupStepStart       = "start_signup"
	SignupStepOTPVerified = "otp_verified"
	SignupStepSelectRole = "select_role"
)

type StartSignupRequest struct {
	Fullname string `json:"fullname" validate:"required,notblank,min=10,max=255"`
	Email string `json:"email" validate:"required,notblank,min=10,max=255"`
	Password string `json:"password" validate:"required,notblank,min=5,max=20"`
}

type StartSignupResponse struct {
	SessionId string `json:"sessionId"`
	OtpExpiresAt int64 `json:"otpExpiresAt"`
}

type OTPTemplateData struct {
	OTP       string
	ExpiresIn int64
}

type User struct {
	Id        int
	PublicId  string
	Fullname string
	Email     string
	Password  string
	Settings  []byte
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy string
	UpdatedBy string
}
