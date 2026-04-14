package usecase

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/utils"

	"github.com/sirupsen/logrus"
)

// --- errores sentinela para mapear a códigos HTTP ---
var (
	ErrGoogleUserNotRegistered = errors.New("usuario no registrado para login con Google")
	ErrUserInactive            = errors.New("usuario inactivo")
)

// Respuesta oficial de Google /userinfo
type googleUserInfo struct {
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
	Sub     string `json:"sub"`
}

// Valida el access_token consultando userinfo (URL parametrizada en s.oidcUserInfoURL)
func (s *UsuarioService) FetchGoogleUserInfo(accessToken string) (*googleUserInfo, error) {
	start := time.Now()

	url := strings.TrimSpace(s.oidcUserInfoURL)
	if url == "" {
		url = "https://openidconnect.googleapis.com/v1/userinfo" // fallback seguro
	}

	logrus.WithFields(logrus.Fields{
		"func": "FetchGoogleUserInfo",
		"url":  url,
	}).Info("Llamando a endpoint OIDC userinfo")

	req, _ := http.NewRequest("GET", url, nil)
	// NUNCA loguear tokens
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(accessToken))

	client := &http.Client{Timeout: 5 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func": "FetchGoogleUserInfo",
			"err":  err,
			"ms":   time.Since(start).Milliseconds(),
		}).Error("Fallo al invocar userinfo")
		return nil, err
	}
	defer res.Body.Close()

	logrus.WithFields(logrus.Fields{
		"func":   "FetchGoogleUserInfo",
		"status": res.StatusCode,
		"ms":     time.Since(start).Milliseconds(),
	}).Info("Respuesta de userinfo")

	if res.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"func":   "FetchGoogleUserInfo",
			"status": res.StatusCode,
		}).Warn("userinfo devolvió código no OK")
		return nil, fmt.Errorf("userinfo status %d", res.StatusCode)
	}

	var ui googleUserInfo
	if err := json.NewDecoder(res.Body).Decode(&ui); err != nil {
		logrus.WithFields(logrus.Fields{
			"func": "FetchGoogleUserInfo",
			"err":  err,
		}).Error("No se pudo decodificar JSON de userinfo")
		return nil, err
	}

	logrus.WithFields(logrus.Fields{
		"func":  "FetchGoogleUserInfo",
		"email": ui.Email,
		"sub":   ui.Sub,
		"ms":    time.Since(start).Milliseconds(),
	}).Info("userinfo validado correctamente")

	return &ui, nil
}

// Login con Google SIN crear usuarios:
// busca por email (o username=email) y solo si existe y está ACTIVO emite TU JWT.
func (s *UsuarioService) LoginExistingGoogleAndIssueToken(email string) (*dto.AuthResponse, error) {
	start := time.Now()

	em := strings.TrimSpace(strings.ToLower(email))
	if em == "" {
		logrus.WithFields(logrus.Fields{
			"func": "LoginExistingGoogleAndIssueToken",
		}).Warn("Email vacío recibido")
		return nil, fmt.Errorf("email vacío")
	}

	logrus.WithFields(logrus.Fields{
		"func":  "LoginExistingGoogleAndIssueToken",
		"email": em,
	}).Info("Intentando login Google para usuario existente")

	// 1) Buscar por email (case-insensitive)
	u, err := s.api.GetByEmail(em)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func":  "LoginExistingGoogleAndIssueToken",
			"email": em,
			"err":   err,
		}).Error("Error consultando GetByEmail")
		return nil, err
	}

	foundBy := "email"
	// 2) Fallback: si no hay por email, intentar username = email
	if u == nil {
		u, err = s.api.GetByUserName(em)
		if err != nil {
			logrus.WithFields(logrus.Fields{
				"func":  "LoginExistingGoogleAndIssueToken",
				"email": em,
				"err":   err,
			}).Error("Error consultando GetByUserName")
			return nil, err
		}
		foundBy = "username"
	}

	if u == nil {
		logrus.WithFields(logrus.Fields{
			"func":  "LoginExistingGoogleAndIssueToken",
			"email": em,
		}).Warn("Usuario no registrado para login con Google")
		return nil, ErrGoogleUserNotRegistered
	}

	logrus.WithFields(logrus.Fields{
		"func":    "LoginExistingGoogleAndIssueToken",
		"email":   em,
		"foundBy": foundBy,
		"userID":  u.ID,
		"estado":  u.Estado,
	}).Info("Usuario encontrado para login Google")

	if strings.ToUpper(strings.TrimSpace(u.Estado)) != "A" {
		logrus.WithFields(logrus.Fields{
			"func":   "LoginExistingGoogleAndIssueToken",
			"userID": u.ID,
			"email":  em,
			"estado": u.Estado,
		}).Warn("Usuario inactivo; acceso denegado")
		return nil, ErrUserInactive
	}

	// 4) Emitir tus tokens (como en Authenticate/Refresh)
	accessToken, err := s.tokenPort.GenerateToken(u)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func":   "LoginExistingGoogleAndIssueToken",
			"userID": u.ID,
			"err":    err,
		}).Error("Error generando access token")
		return nil, fmt.Errorf("error generando token: %w", err)
	}
	refreshToken, err := s.tokenPort.GenerateRefreshToken(u)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func":   "LoginExistingGoogleAndIssueToken",
			"userID": u.ID,
			"err":    err,
		}).Error("Error generando refresh token")
		return nil, fmt.Errorf("error generando refresh: %w", err)
	}

	// 5) Expiraciones desde Redis/parametrización
	accessExpMin, err := s.redis.GetInt64(utils.JWTExpirationMinutes)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func": "LoginExistingGoogleAndIssueToken",
			"err":  err,
		}).Error("No se pudo leer jwt_expiration_minutes")
		return nil, err
	}
	refreshExpMin, err := s.redis.GetInt64(utils.JWTRefreshExpirationMinutes)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"func": "LoginExistingGoogleAndIssueToken",
			"err":  err,
		}).Error("No se pudo leer jwt_refresh_expiration_minutes")
		return nil, err
	}
	if len(u.UsuarioGrupo) == 0 {
		if grupposAsignados, err := s.grupos.GetByUserID(uint(u.ID), true); err == nil {
			u.UsuarioGrupo = grupposAsignados
		} else {
			logrus.WithFields(logrus.Fields{
			"err":  err,
		}).Error("No se pudieron cargar los grupos")
		}
	}
	// No devolver hash
	u.Pass = ""

	resp := BuildAuthResponse(
		u,
		accessToken,
		refreshToken,
		time.Duration(accessExpMin)*time.Minute,
		time.Duration(refreshExpMin)*time.Minute,
	)

	logrus.WithFields(logrus.Fields{
		"func":   "LoginExistingGoogleAndIssueToken",
		"userID": u.ID,
		"email":  em,
		"ms":     time.Since(start).Milliseconds(),
		"expMin": accessExpMin,
		"refMin": refreshExpMin,
	}).Info("Login Google (usuario existente) OK; tokens emitidos")

	return resp, nil
}
