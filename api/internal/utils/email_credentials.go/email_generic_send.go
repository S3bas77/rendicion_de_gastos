// internal/modules/adm/interface/mailutil/mailutil.go
package emailtpl

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"html/template"
	"strings"
	"time"

	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/ports"

	"github.com/sirupsen/logrus"
)

// Branding unificado (reutiliza EMAIL_*)
type Branding struct {
	AppName          string
	LogoURL          string
	ColorHeaderBG    string
	ColorAccent      string
	ColorFooterText  string
	ColorFooterMuted string
	ColorBodyBG      string
	Direccion        string
	Telefono         string
	EmailContacto    string
	Year             int
}

// Carga branding desde parametros EMAIL_* (con defaults seguros)
func LoadBranding(cfg ports.RedisConfigProvider, appName string, log *logrus.Entry) Branding {
	get := func(key, def string) string {
		if cfg == nil {
			return def
		}
		v, _ := cfg.GetString(key)
		v = strings.TrimSpace(v)
		if v == "" {
			return def
		}
		return v
	}
	if strings.TrimSpace(appName) == "" {
		appName = get("EMAIL_APP_NAME", "Portal")
	}
	return Branding{
		AppName:          appName,
		LogoURL:          get("EMAIL_LOGO_URL", ""),
		ColorHeaderBG:    get("EMAIL_COLOR_HEADER_BG", "#0e1a2b"),
		ColorAccent:      get("EMAIL_COLOR_ACCENT", "#CBA135"),
		ColorFooterText:  get("EMAIL_COLOR_FOOTER_TEXT", "#ffffff"),
		ColorFooterMuted: get("EMAIL_COLOR_FOOTER_MUTED", "#bfc6d1"),
		ColorBodyBG:      get("EMAIL_COLOR_BODY_BG", "#f4f6f8"),
		Direccion:        get("EMAIL_FOOTER_ADDRESS", ""),
		Telefono:         get("EMAIL_FOOTER_PHONE", ""),
		EmailContacto:    get("EMAIL_FOOTER_EMAIL", ""),
		Year:             time.Now().Year(),
	}
}

// Renderiza: lee tpl desde parametros (tplParamCode), si vacío usa defaultTpl.
// data puede ser cualquier struct que tu template espere (CredTplData, ResetTplData, etc).
func RenderFromParam(cfg ports.RedisConfigProvider, tplParamCode, defaultTpl string, data any, log *logrus.Entry) (string, error) {
	var tplStr string
	if cfg != nil {
		tplStr, _ = cfg.GetString(tplParamCode)
	}
	if strings.TrimSpace(tplStr) == "" {
		tplStr = defaultTpl
	} else if log != nil {
		sum := sha256.Sum256([]byte(tplStr))
		preview := tplStr
		if len(preview) > 160 {
			preview = preview[:160] + "…"
		}
		log.WithFields(logrus.Fields{
			"param":     tplParamCode,
			"len":       len(tplStr),
			"sha256":    hex.EncodeToString(sum[:]),
			"preview80": preview,
		}).Info("Plantilla leída de parametros")
	}

	tpl, err := template.New("email_tpl").Parse(tplStr)
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// Envía el correo con el servicio inyectado
func Send(svc usecase.EmailService, to, subject, body string) error {
	if svc == nil || strings.TrimSpace(to) == "" {
		return nil
	}
	return svc.SendEmail(usecase.EmailRequest{
		To:      to,
		Subject: subject,
		Body:    body,
	})
}
