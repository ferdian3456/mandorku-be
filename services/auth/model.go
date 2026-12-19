package auth

import (
	"time"

	"github.com/bytedance/sonic"
)

const (
	SignupStepStart       = "start_signup"
	SignupStepVerifyOTP = "verify_otp"
	SignupStepSelectRole = "select_role"
	AccessTokenDuration     = 15 * time.Minute
	RefreshTokenDuration    = 7 * 24 * time.Hour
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

type VerifyOTPRequest struct {
	SessionId string `json:"sessionId" validate:"required,notblank,uuid4"`
	OTP string `json:"otp" validate:"required,notblank,len=6"`
}

type VerifyOTPResponse struct {
	NextStep string `json:"nextStep"`
}

type OTPSignupData struct {
	Step      string
	OTP       string
	ExpiresAt int64
}

type SelectRoleRequest struct {
	SessionId string `json:"sessionId" validate:"required,notblank,uuid4"`
	Role string `json:"role" validate:"required,notblank,oneof=owner foreman"`
}

type SelectRoleResponse struct {
	UserId  string `json:"userId"`
	Fullname string `json:"fullname"`
	Email     string `json:"email"`
	Settings  sonic.NoCopyRawMessage `json:"settings"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	AccessToken           string `json:"accessToken"`
	AccessTokenExpiresIn  int    `json:"accessTokenExpiresIn"`
	RefreshToken          string `json:"refreshToken"`
	RefreshTokenExpiresIn int    `json:"refreshTokenExpiresIn"`
	TokenType             string `json:"tokenType"`
}

type SignupSessionData struct {
	Step      string
	Email string
	Password string
	Fullname string
}

type SignInRequest struct {
	Email string `json:"email" validate:"required,notblank,min=10,max=255"`
	Password string `json:"password" validate:"required,notblank,min=5,max=20"`
}

type SignInResponse struct {
	AccessToken           string `json:"accessToken"`
	AccessTokenExpiresIn  int    `json:"accessTokenExpiresIn"`
	RefreshToken          string `json:"refreshToken"`
	RefreshTokenExpiresIn int    `json:"refreshTokenExpiresIn"`
	TokenType             string `json:"tokenType"`
}

type User struct {
	Id        int
	PublicId  string
	Fullname string
	Email     string
	Role string 
	Password  string
	Settings  []byte
	CreatedAt time.Time
	UpdatedAt time.Time
	CreatedBy string
	UpdatedBy string
}
