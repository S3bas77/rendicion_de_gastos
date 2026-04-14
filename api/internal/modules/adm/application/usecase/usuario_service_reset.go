// internal/modules/adm/application/usecase/usuario_service_reset.go
package usecase

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"

	"github.com/sirupsen/logrus"
	"golang.org/x/crypto/bcrypt"
)

// devuelve token y el usuario (si existe y activo). Si no existe, ( "", nil, nil ).
func (s *UsuarioService) RequestPasswordReset(email string) (string, *models.Usuario, error) {
	em := strings.TrimSpace(strings.ToLower(email))
	if em == "" {
		return "", nil, fmt.Errorf("email vacío")
	}

	u, err := s.api.GetByEmail(em)
	if err != nil {
		return "", nil, err
	}
	if u == nil || strings.ToUpper(strings.TrimSpace(u.Estado)) != "A" {
		// No revelamos existencia/inactividad
		logrus.WithFields(logrus.Fields{
			"func":  "RequestPasswordReset",
			"email": em,
		}).Info("Solicitud reset para usuario inexistente o inactivo (respuesta genérica)")
		return "", nil, nil
	}

	// TTL desde redis (o 30m por defecto)
	ttlMin, _ := s.redis.GetInt64(utils.PasswordResetTTLMinutes)
	if ttlMin <= 0 {
		ttlMin = 30
	}
	tok, err := s.tokenPort.GenerateResetToken(u, time.Duration(ttlMin)*time.Minute)
	if err != nil {
		return "", nil, fmt.Errorf("no se pudo generar reset token: %w", err)
	}

	return tok, u, nil
}

func (s *UsuarioService) ValidateResetToken(token string) (uint, error) {
	uid, err := s.tokenPort.ValidateResetToken(strings.TrimSpace(token))
	if err != nil || uid == 0 {
		return 0, errors.New("token inválido o expirado")
	}
	return uid, nil
}

func (s *UsuarioService) ResetPasswordWithToken(token, newPass string) error {
	uid, err := s.ValidateResetToken(token)
	if err != nil {
		return err
	}
	if len(newPass) < 8 {
		return fmt.Errorf("la nueva contraseña debe tener al menos 8 caracteres")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(newPass), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("no se pudo encriptar la contraseña: %w", err)
	}

	// 1) Actualiza contraseña
	if err := s.api.SetPassword(int(uid), string(hashed), false); err != nil {
		return err
	}

	// 2) Invalida el token (revoca el jti en Redis)
	_ = s.tokenPort.InvalidateResetToken(strings.TrimSpace(token))

	return nil
}
