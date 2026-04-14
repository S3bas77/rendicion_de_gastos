// internal/modules/adm/application/usecase/jwt_service.go
package usecase

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils"

	"github.com/golang-jwt/jwt"
)

const resetBlacklistPrefix = "pwdreset:blacklist:"

type JWTService struct {
	redis ports.RedisConfigProvider
	kv    ports.RedisKVPort // 👈 para blacklist de reset tokens
}

// Constructor existente (sigue válido para access/refresh y reset sin blacklist)
func NewJWTService(config ports.RedisConfigProvider) ports.TokenServicePort {
	return &JWTService{redis: config}
}

// Constructor con KV para habilitar invalidación de reset
func NewJWTServiceWithKV(config ports.RedisConfigProvider, kv ports.RedisKVPort) ports.TokenServicePort {
	return &JWTService{redis: config, kv: kv}
}

// Helpers
func (s *JWTService) getString(key string) (string, error) { return s.redis.GetString(key) }
func (s *JWTService) getInt64(key string) (int64, error)   { return s.redis.GetInt64(key) }

// =========================
// Access / Refresh (igual que ya tenías)
// =========================

func (s *JWTService) GenerateToken(user *models.Usuario) (string, error) {
	secret, err := s.getString(utils.JWTSecret)
	if err != nil {
		return "", fmt.Errorf("error al obtener jwt_secret: %w", err)
	}

	issuer, err := s.getString(utils.JWTIssuer)
	if err != nil {
		return "", fmt.Errorf("error al obtener jwt_issuer: %w", err)
	}

	expMin, err := s.getInt64(utils.JWTExpirationMinutes)
	if err != nil {
		return "", fmt.Errorf("error al obtener jwt_expiration_minutes: %w", err)
	}

	claims := &models.JwtClaims{
		UserID: uint(user.ID),
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Duration(expMin) * time.Minute).Unix(),
			Issuer:    issuer,
			Subject:   fmt.Sprint(user.ID),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(secret))
}

func (s *JWTService) ValidateToken(tokenStr string) (*models.Usuario, error) {
	secret, err := s.getString(utils.JWTSecret)
	if err != nil {
		return nil, fmt.Errorf("error al obtener jwt_secret: %w", err)
	}

	token, err := jwt.ParseWithClaims(tokenStr, &models.JwtClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma inesperado")
		}
		return []byte(secret), nil
	})
	if err != nil || !token.Valid {
		return nil, errors.New("token inválido")
	}

	claims, ok := token.Claims.(*models.JwtClaims)
	if !ok {
		return nil, errors.New("no se pudieron extraer claims")
	}
	return &models.Usuario{ID: int(claims.UserID)}, nil
}

func (s *JWTService) GenerateRefreshToken(user *models.Usuario) (string, error) {
	secret, err := s.getString(utils.JWTSecret)
	if err != nil {
		return "", fmt.Errorf("error al obtener jwt_secret: %w", err)
	}

	issuer, err := s.getString(utils.JWTIssuer)
	if err != nil {
		return "", fmt.Errorf("error al obtener jwt_issuer: %w", err)
	}

	refreshExpMin, err := s.getInt64(utils.JWTRefreshExpirationMinutes)
	if err != nil {
		return "", fmt.Errorf("error al obtener jwt_refresh_expiration_minutes: %w", err)
	}

	claims := &models.JwtClaims{
		UserID: uint(user.ID),
		StandardClaims: jwt.StandardClaims{
			ExpiresAt: time.Now().Add(time.Duration(refreshExpMin) * time.Minute).Unix(),
			Issuer:    issuer,
			Subject:   fmt.Sprint(user.ID),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return tok.SignedString([]byte(secret))
}

// =========================
// Password Reset (JWT + blacklist en Redis)
// =========================

// ResetClaims separadas para incluir "scope"
type ResetClaims struct {
	UserID uint   `json:"uid"`
	Scope  string `json:"scope"` // siempre "pwdreset"
	jwt.StandardClaims
}

func (s *JWTService) GenerateResetToken(user *models.Usuario, ttl time.Duration) (string, error) {
	// secreto: preferir específico para reset; si no, el general
	resetSecret, err := s.getString(utils.JWTResetSecret)
	if err != nil || resetSecret == "" {
		resetSecret, err = s.getString(utils.JWTSecret)
		if err != nil {
			return "", fmt.Errorf("error al obtener secreto para reset token: %w", err)
		}
	}
	issuer, err := s.getString(utils.JWTIssuer)
	if err != nil {
		return "", fmt.Errorf("error al obtener jwt_issuer: %w", err)
	}

	// TTL: si no vino, intenta jwt_reset_expiration_minutes; fallback 30m
	if ttl <= 0 {
		if mins, e := s.getInt64(utils.JWTResetExpirationMinutes); e == nil && mins > 0 {
			ttl = time.Duration(mins) * time.Minute
		} else {
			ttl = 30 * time.Minute
		}
	}

	now := time.Now()
	jti, _ := randomJTI(16) // id único del token para blacklist

	claims := &ResetClaims{
		UserID: uint(user.ID),
		Scope:  "pwdreset",
		StandardClaims: jwt.StandardClaims{
			Issuer:    issuer,
			IssuedAt:  now.Unix(),
			ExpiresAt: now.Add(ttl).Unix(),
			Subject:   fmt.Sprint(user.ID),
			Id:        jti, // 👈 jti
		},
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return t.SignedString([]byte(resetSecret))
}

func (s *JWTService) ValidateResetToken(tokenStr string) (uint, error) {
	resetSecret, err := s.getString(utils.JWTResetSecret)
	if err != nil || resetSecret == "" {
		resetSecret, err = s.getString(utils.JWTSecret)
		if err != nil {
			return 0, fmt.Errorf("error al obtener secreto para reset token: %w", err)
		}
	}

	tk, err := jwt.ParseWithClaims(tokenStr, &ResetClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma inesperado")
		}
		return []byte(resetSecret), nil
	})
	if err != nil || !tk.Valid {
		return 0, errors.New("token inválido")
	}

	cc, ok := tk.Claims.(*ResetClaims)
	if !ok || cc.Scope != "pwdreset" || cc.UserID == 0 {
		return 0, errors.New("token inválido")
	}

	// 👇 Si hay KV, verifica blacklist por jti
	if s.kv != nil && cc.Id != "" {
		if v, e := s.kv.Get(nil, resetBlacklistPrefix+cc.Id); e == nil && strings.TrimSpace(v) != "" {
			return 0, errors.New("token inválido o expirado") // revocado
		}
	}
	return cc.UserID, nil
}

// InvalidateResetToken: marca el jti como revocado en Redis con TTL hasta expirar
func (s *JWTService) InvalidateResetToken(tokenStr string) error {
	if s.kv == nil {
		// Si no hay KV, no podemos invalidar; no romper flujo
		return nil
	}

	resetSecret, err := s.getString(utils.JWTResetSecret)
	if err != nil || resetSecret == "" {
		resetSecret, err = s.getString(utils.JWTSecret)
		if err != nil {
			return fmt.Errorf("error al obtener secreto para reset token: %w", err)
		}
	}

	tk, err := jwt.ParseWithClaims(tokenStr, &ResetClaims{}, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("método de firma inesperado")
		}
		return []byte(resetSecret), nil
	})
	if err != nil || !tk.Valid {
		return nil // ya inválido; nada que revocar
	}

	cc, ok := tk.Claims.(*ResetClaims)
	if !ok || cc.Id == "" {
		return nil // sin jti, no podemos revocar
	}

	// TTL = tiempo restante hasta exp
	now := time.Now().Unix()
	ttl := time.Duration(0)
	if cc.ExpiresAt > now {
		ttl = time.Duration(cc.ExpiresAt-now) * time.Second
	}

	return s.kv.SetEx(nil, resetBlacklistPrefix+cc.Id, "1", ttl)
}

// util: JTI aleatorio url-safe
func randomJTI(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
