// internal/modules/adm/interface/handlers/usuario_handler_reset.go
package rest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/utils"
	emailtpl "GoTest/internal/utils/email_credentials.go"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
)

type PasswordResetRequest struct {
	// Email de la cuenta a restablecer
	// example: usuario@dominio.com
	Email string `json:"email"`
}

type PasswordApplyRequest struct {
	// Token de restablecimiento recibido por email
	// example: eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
	Token string `json:"token"`
	// Nueva contraseña (mínimo 8 caracteres)
	// example: S3gura123!
	Password string `json:"password"`
	// Confirmación de la nueva contraseña (debe coincidir con password)
	// example: S3gura123!
	Confirm string `json:"confirm"`
}

// ForgotPassword godoc
// @Summary     Solicitar restablecimiento de contraseña
// @Description Envía un email con enlace para restablecer la contraseña. **Siempre** responde 200 para evitar enumeración de usuarios.
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body  body      PasswordResetRequest  true  "Email del usuario"
// @Success     200   {object}  utils.SuccessResponse "Siempre 200 con mensaje genérico"
// @Failure     400   {object}  utils.ErrorResponse   "JSON inválido"
// @Router      /admin/auth/password-reset/request [post]
func (h *UsuarioHandler) ForgotPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	traceID := r.Header.Get("X-Trace-Id")
	if strings.TrimSpace(traceID) == "" {
		traceID = uuid.NewString()
	}
	log := logrus.WithFields(logrus.Fields{
		"trace_id": traceID,
		"func":     "ForgotPassword",
	})

	// --- 1) Parsear request
	var req PasswordResetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		log.WithError(err).Warn("JSON inválido")
		utils.WriteJSONError(w, http.StatusBadRequest, "JSON inválido", nil)
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	log.WithField("email", email).Info("Solicitud de reset recibida")

	// --- 2) Generar token
	token, user, err := h.Service.RequestPasswordReset(email)
	if err != nil {
		log.WithError(err).Warn("RequestPasswordReset falló (respuesta genérica)")
		w.Write(utils.JSONResponse(http.StatusOK, true,
			"Si el email existe, se enviará un enlace de reseteo",
			map[string]any{"ts": time.Now(), "trace_id": traceID}))
		return
	}

	// --- 3) Validar condiciones para envío
	if user == nil {
		log.Warn("user=nil, no se envía email")
	} else if strings.TrimSpace(user.Correo) == "" {
		log.WithField("user_id", user.ID).Warn("Usuario sin correo, no se envía email")
	} else if strings.TrimSpace(token) == "" {
		log.WithField("user_id", user.ID).Warn("Token vacío, no se envía email")
	} else if h.EmailSvc == nil {
		log.WithField("user_id", user.ID).Error("EmailSvc nulo, no se envía email")
	} else {
		// --- 4) Construir link
		resetBase := h.getParam("PASSWORD_RESET_URL", "https://miapp.com/reset-password")
		link := fmt.Sprintf("%s?token=%s", resetBase, token)

		// --- 5) Branding y textos
		appName := strings.TrimSpace(h.Config.AppName)
		branding := emailtpl.LoadBranding(h.ConfigProv, appName, log)

		data := emailtpl.ResetTplData{
			// Branding
			AppName:          branding.AppName,
			LogoURL:          branding.LogoURL,
			ColorHeaderBG:    branding.ColorHeaderBG,
			ColorAccent:      branding.ColorAccent,
			ColorFooterText:  branding.ColorFooterText,
			ColorFooterMuted: branding.ColorFooterMuted,
			ColorBodyBG:      branding.ColorBodyBG,
			Direccion:        branding.Direccion,
			Telefono:         branding.Telefono,
			EmailContacto:    branding.EmailContacto,
			Year:             branding.Year,

			// Contenido dinámico
			Nombre:   user.NombreCompleto,
			ResetURL: link,

			// Textos parametrizables
			IntroTitle:     h.getParam("EMAIL_RESET_INTRO_TITLE", "Restablecer tu contraseña"),
			IntroText:      h.getParam("EMAIL_RESET_INTRO_TEXT", "para continuar, haz clic en el siguiente botón."),
			ButtonText:     h.getParam("EMAIL_RESET_BUTTON_TEXT", "Restablecer contraseña"),
			SecurityText:   h.getParam("EMAIL_RESET_SECURITY_TEXT", "Si no solicitaste este cambio, ignora este mensaje."),
			DisclaimerText: h.getParam("EMAIL_RESET_DISCLAIMER_TEXT", "Este mensaje puede contener información confidencial. Si no eres el destinatario, elimina el correo y notifícanos."),
		}

		// --- 6) Render de plantilla
		body, rerr := emailtpl.RenderFromParam(
			h.ConfigProv,
			emailtpl.ParamEmailResetTemplate, // "EMAIL_TEMPLATE_RESET_PASSWORD"
			emailtpl.DefaultResetTemplate,    // fallback
			data,
			log,
		)
		if rerr != nil {
			log.WithError(rerr).Warn("Render reset falló; usando fallback mínimo")
			body = fmt.Sprintf(`
				<p>Hola %s,</p>
				<p>Para restablecer tu contraseña haz clic en el siguiente enlace:</p>
				<p><a href="%s">%s</a></p>
				<p>Si no solicitaste este cambio, ignora este mensaje.</p>
			`, user.NombreCompleto, link, link)
		}

		// --- 7) Enviar
		subject := emailtpl.BuildResetSubject(branding.AppName)
		reqMail := usecase.EmailRequest{
			To:      user.Correo,
			Subject: subject,
			Body:    body,
		}

		log = log.WithFields(logrus.Fields{
			"user_id": user.ID,
			"to":      user.Correo,
			"url":     resetBase,
		})
		log.Info("Intentando enviar email de restablecimiento...")

		if err := h.EmailSvc.SendEmail(reqMail); err != nil {
			log.WithError(err).Error("Fallo enviando email de restablecimiento")
		} else {
			log.Info("Email de restablecimiento enviado correctamente")
		}
	}

	// --- 8) Respuesta genérica
	debugFlag := h.getParam("PASSWORD_RESET_DEBUG", "false")
	dataResp := map[string]any{
		"ts":       time.Now(),
		"trace_id": traceID,
	}
	if strings.EqualFold(debugFlag, "true") {
		dataResp["debug_sent"] = (user != nil && token != "" &&
			h.EmailSvc != nil && strings.TrimSpace(user.Correo) != "")
	}
	w.Write(utils.JSONResponse(http.StatusOK, true,
		"Si el email existe, se enviará un enlace de reseteo", dataResp))
}

// ValidateResetToken godoc
// @Summary     Validar token de restablecimiento
// @Description Valida si el token de restablecimiento está vigente.
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       token  query     string  true  "Token de restablecimiento"
// @Success     200    {object}  map[string]interface{}  "Ej: {\"success\":true,\"message\":\"Token válido\",\"data\":{\"user_id\":123}}"
// @Failure     400    {object}  utils.ErrorResponse      "Falta token"
// @Failure     401    {object}  utils.ErrorResponse      "Token inválido o expirado"
// @Router      /admin/auth/password-reset/verify [get]
func (h *UsuarioHandler) ValidateResetToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	tok := strings.TrimSpace(r.URL.Query().Get("token"))
	if tok == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Falta token", nil)
		return
	}
	uid, err := h.Service.ValidateResetToken(tok)
	if err != nil || uid == 0 {
		utils.WriteJSONError(w, http.StatusUnauthorized, "Token inválido o expirado", nil)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Token válido", map[string]any{"user_id": uid}))
}

// ResetPassword godoc
// @Summary     Aplicar nuevo password usando token
// @Description Verifica token, valida contraseñas y actualiza el password del usuario.
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body  body      PasswordApplyRequest  true  "Token + nueva contraseña"
// @Success     200   {object}  utils.SuccessResponse         "Contraseña actualizada"
// @Failure     400   {object}  utils.ErrorResponse           "Errores de validación o negocio"
// @Failure     401   {object}  utils.ErrorResponse           "Token inválido o expirado"
// @Failure     422   {object}  utils.ErrorResponse           "Password no cumple requisitos"
// @Router      /admin/auth/password-reset/confirm [post]
func (h *UsuarioHandler) ResetPassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req PasswordApplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "JSON inválido", nil)
		return
	}
	if strings.TrimSpace(req.Token) == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Falta token", []utils.ErrorDetail{{Field: "token", Message: "Token requerido"}})
		return
	}
	if req.Password != req.Confirm {
		utils.WriteJSONError(w, http.StatusBadRequest, "Las contraseñas no coinciden", []utils.ErrorDetail{{Field: "confirm", Message: "Debe coincidir con password"}})
		return
	}
	if len(req.Password) < 8 {
		utils.WriteJSONError(w, http.StatusUnprocessableEntity, "La nueva contraseña debe tener al menos 8 caracteres", []utils.ErrorDetail{{Field: "password", Message: "Mínimo 8 caracteres"}})
		return
	}

	if err := h.Service.ResetPasswordWithToken(req.Token, req.Password); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "token inválido") {
			utils.WriteJSONError(w, http.StatusUnauthorized, "Token inválido o expirado", nil)
			return
		}
		utils.WriteJSONError(w, http.StatusBadRequest, err.Error(), nil)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Contraseña actualizada", map[string]any{"changed_at": time.Now()}))
}

func (h *UsuarioHandler) getParam(key, def string) string {
	if h.ConfigProv == nil {
		return def
	}
	v, _ := h.ConfigProv.GetString(key)
	v = strings.TrimSpace(v)
	if v == "" {
		return def
	}
	return v
}
