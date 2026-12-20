package shared

const (
	ERR_VALIDATION_MESSAGE            = "Validation failed."
	ERR_MALFORMED_REQUEST_MESSAGE     = "The request is invalid or malformed."
	ERR_NOT_FOUND_MESSAGE             = "Resource not found."
	ERR_CONFLICT_MESSAGE              = "Resource already exists."
	ERR_UNAUTHORIZED_MESSAGE          = "Authentication is required."
	ERR_FORBIDDEN_MESSAGE             = "You do not have access to this resource."
	ERR_INTERNAL_SERVER_ERROR_MESSAGE = "Something went wrong. If the problem persists, please contact support."
)

const (
	ERR_REQUIRED_CODE       = "REQUIRED"
	ERR_TOO_SHORT_CODE      = "TOO_SHORT"
	ERR_TOO_LONG_CODE       = "TOO_LONG"
	ERR_TOO_SMALL_CODE      = "TOO_SMALL"
	ERR_TOO_LARGE_CODE      = "TOO_LARGE"
	ERR_INVALID_LENGTH_CODE = "INVALID_LENGTH"
	ERR_INVALID_FORMAT_CODE = "INVALID_FORMAT"
	ERR_INVALID_VALUE_CODE  = "INVALID_VALUE"
	ERR_TOKEN_INVALID_CODE  = "TOKEN_INVALID"
	ERR_ALREADY_EXISTS_CODE = "ALREADY_EXISTS"
	ERR_EXPIRED_CODE        = "EXPIRED"
	ERR_INVALID_STEP_CODE   = "INVALID_STEP"
	ERR_NOT_FOUND_CODE      = "NOT_FOUND"
	ERR_NOT_MATCH_CODE      = "NOT_MATCH"
	ERR_FORBIDDEN_CODE      = "FORBIDDEN"
)

const FIELD_AUTHORIZATION = "authorization"

const MAX_BODY_LOG = 8 << 10
