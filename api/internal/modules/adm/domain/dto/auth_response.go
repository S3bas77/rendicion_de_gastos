package dto

import models "GoTest/internal/modules/adm/domain/models"

type AuthResponse struct {
	AccessToken      string          `json:"access_token"`
	RefreshToken     string          `json:"refresh_token"`
	TokenType        string          `json:"token_type"` // normalmente "Bearer"
	ExpiresIn        int64           `json:"expires_in"` // en segundos
	RefreshExpiresIn int64           `json:"refresh_expires_in"`
	Usuario          *models.Usuario `json:"usuario"`
}
