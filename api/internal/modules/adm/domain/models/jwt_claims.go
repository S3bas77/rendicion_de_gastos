// internal/modules/adm/domain/models/jwt_claims.go

package models

import "github.com/golang-jwt/jwt"

type JwtClaims struct {
	UserID uint `json:"user_id"`
	// puedes añadir más campos, p.ej. Roles, Email, etc.
	jwt.StandardClaims
}
