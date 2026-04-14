package utils

const (
	JWTSecret                   = "jwt_secret"
	JWTAlgorithm                = "jwt_algorithm"
	JWTExpirationMinutes        = "jwt_expiration_minutes"
	JWTRefreshExpirationMinutes = "jwt_refresh_expiration_minutes"
	JWTIssuer                   = "jwt_issuer"
	JWTAudience                 = "jwt_audience"
	// 👇 nuevas claves para reset password
	JWTResetSecret            = "jwt_reset_secret"
	JWTResetExpirationMinutes = "jwt_reset_expiration_minutes"
	PasswordResetTTLMinutes   = "password_reset_ttl_minutes"

	AdminRoleCode = "admin_role_code"
	UserRoleCode  = "user_role_code"
)
