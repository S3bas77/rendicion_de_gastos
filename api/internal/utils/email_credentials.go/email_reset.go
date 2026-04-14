// internal/.../emailtpl/reset.go
package emailtpl

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

// Campo para leer el HTML desde la tabla parametros (igual al de credenciales)
const ParamEmailResetTemplate = "EMAIL_TEMPLATE_RESET_PASSWORD"

// ResetTplData: reutiliza los mismos campos de branding que CredTplData
// + datos específicos del flujo de reset.
type ResetTplData struct {
	AppName          string
	Nombre           string
	ResetURL         string
	LogoURL          string
	Direccion        string
	Telefono         string
	EmailContacto    string
	Year             int
	ColorHeaderBG    string
	ColorAccent      string
	ColorFooterText  string
	ColorFooterMuted string
	ColorBodyBG      string

	// Textos (opcionales). Si vienen vacíos, el template default trae copys por defecto.
	IntroTitle     string // ej: "Restablecer tu contraseña"
	IntroText      string // ej: "haz clic en el siguiente botón…"
	ButtonText     string // ej: "Restablecer contraseña"
	SecurityText   string // ej: "Si no solicitaste este cambio…"
	DisclaimerText string // ej: "Este mensaje puede contener…"
}

// Asunto sugerido
func BuildResetSubject(appName string) string {
	appName = strings.TrimSpace(appName)
	if appName == "" {
		return "Restablecer contraseña"
	}
	return fmt.Sprintf("[%s] Restablecer contraseña", appName)
}

// RenderResetEmailHTML renderiza el HTML usando tplStr (desde DB) o el default.
func RenderResetEmailHTML(tplStr string, data ResetTplData) (string, error) {
	if strings.TrimSpace(tplStr) == "" {
		tplStr = DefaultResetTemplate
	}
	tpl, err := template.New("email_reset").Parse(tplStr)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

const DefaultResetTemplate = `<!doctype html>
<html lang="es"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.AppName}} – Restablecer contraseña</title>
<style>@media (max-width:620px){.container{width:100% !important}.p-24{padding:20px !important}.h1{font-size:22px !important;line-height:28px !important}}</style>
</head>
<body style="margin:0;padding:0;background:{{if .ColorBodyBG}}{{.ColorBodyBG}}{{else}}#f4f6f8{{end}};color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:{{if .ColorBodyBG}}{{.ColorBodyBG}}{{else}}#f4f6f8{{end}};">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
         style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
    <!-- Header -->
    <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:20px 24px;" align="left">
      {{if .LogoURL}}<img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">{{else}}
      <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>{{end}}
    </td></tr>

    <!-- Title + intro -->
    <tr><td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};">
        {{if .IntroTitle}}{{.IntroTitle}}{{else}}Restablecer tu contraseña{{end}}
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, {{if .IntroText}}{{.IntroText}}{{else}}para continuar, haz clic en el siguiente botón.{{end}}
      </p>
    </td></tr>

    <!-- CTA -->
    <tr><td class="p-24" style="padding:8px 32px 0 32px;">
      <div style="padding:16px 0 8px 0">
        <a href="{{.ResetURL}}" style="display:inline-block;background:{{if .ColorAccent}}{{.ColorAccent}}{{else}}#CBA135{{end}};border:1px solid {{if .ColorAccent}}{{.ColorAccent}}{{else}}#CBA135{{end}};color:{{if .ColorFooterText}}{{.ColorFooterText}}{{else}}#0e1a2b{{end}};text-decoration:none;
           font-family:Arial,Helvetica,sans-serif;font-size:14px;font-weight:bold;line-height:44px;height:44px;padding:0 20px;border-radius:8px;">
          {{if .ButtonText}}{{.ButtonText}}{{else}}Restablecer contraseña{{end}}
        </a>
      </div>

      <p style="margin:12px 0 0 0;font-family:Arial,Helvetica,sans-serif;font-size:13px;line-height:20px;color:#4a4a4a;">
        {{if .SecurityText}}{{.SecurityText}}{{else}}Si no solicitaste este cambio, ignora este mensaje.{{end}}
      </p>
      <p style="margin:8px 0 0 0;font-family:Arial,Helvetica,sans-serif;font-size:13px;line-height:20px;color:#4a4a4a;">
        {{if .DisclaimerText}}{{.DisclaimerText}}{{else}}Este mensaje puede contener información confidencial. Si no eres el destinatario, elimina el correo y notifícanos.{{end}}
      </p>
      <br/><br/><br/><br/>
    </td></tr>

    <!-- Footer -->
    <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:{{if .ColorFooterText}}{{.ColorFooterText}}{{else}}#ffffff{{end}};">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:{{if .ColorFooterMuted}}{{.ColorFooterMuted}}{{else}}#bfc6d1{{end}};">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td></tr>
  </table>
</td></tr>
</table>
</body></html>`
