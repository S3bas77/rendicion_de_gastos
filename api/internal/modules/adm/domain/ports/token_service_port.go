package ports

import (
	"time"

	"GoTest/internal/modules/adm/domain/models"
)

type TokenServicePort interface {
	// Access / Refresh (ya existentes)
	GenerateToken(user *models.Usuario) (string, error)
	ValidateToken(tokenStr string) (*models.Usuario, error)
	GenerateRefreshToken(user *models.Usuario) (string, error)

	// 🔽 NUEVOS: token de reseteo de contraseña (scope = "pwdreset")
	GenerateResetToken(user *models.Usuario, ttl time.Duration) (string, error)
	// Devuelve el userID (o el usuario) asociado al token de reseteo
	ValidateResetToken(tokenStr string) (uint, error)
	InvalidateResetToken(tokenStr string) error
}
