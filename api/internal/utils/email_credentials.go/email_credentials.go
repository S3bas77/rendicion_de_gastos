package emailtpl

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"
)

// CredTplData contiene los datos que se inyectarán en la plantilla HTML.
// Se usan como {{.Campo}} dentro del template.
type CredTplData struct {
	AppName          string
	Nombre           string
	Usuario          string
	Password         string
	LoginURL         string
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
}

// Código del parámetro en tu tabla `parametros` que guarda la PLANTILLA HTML.
// Ej: SELECT valor FROM parametros WHERE codigo = 'EMAIL_TEMPLATE_CREDENCIALES';
const ParamEmailCredTemplate = "EMAIL_TEMPLATE_CREDENCIALES"

// BuildSubject arma el asunto con el nombre de la app si viene.
func BuildSubject(appName string) string {
	appName = strings.TrimSpace(appName)
	if appName == "" {
		return "Credenciales de acceso"
	}
	return fmt.Sprintf("[%s] Credenciales de acceso", appName)
}

// RenderCredentialsEmailHTML recibe la plantilla HTML (tplStr) y los datos (data).
// Si tplStr viene vacío, usa DefaultCredentialsTemplate como fallback.
func RenderCredentialsEmailHTML(tplStr string, data CredTplData) (string, error) {
	if strings.TrimSpace(tplStr) == "" {
		tplStr = DefaultCredentialsTemplate
	}
	tpl, err := template.New("email_creds").Parse(tplStr)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

// --- Plantilla por defecto (Go template con {{.Campo}}) ---
const DefaultCredentialsTemplate = `<!doctype html>
<html lang="es"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.AppName}} – Credenciales</title>
<style>@media (max-width:620px){.container{width:100% !important}.p-24{padding:20px !important}.h1{font-size:22px !important;line-height:28px !important}}</style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
         style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
    <tr><td style="background:#0e1a2b;padding:20px 24px;" align="left">
      {{if .LogoURL}}<img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">{{else}}
      <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>{{end}}
    </td></tr>
    <tr><td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:#0e1a2b;">
        Bienvenido(a) a {{.AppName}}
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, tu cuenta ha sido creada. Tus credenciales temporales son:
      </p>
    </td></tr>
    <tr><td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Usuario</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.Usuario}}</strong></td></tr>
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Contraseña temporal</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.Password}}</strong></td></tr>
          </table>
        </td></tr>
      </table>
      <p style="margin:12px 0 0 0;font-family:Arial,Helvetica,sans-serif;font-size:13px;line-height:20px;color:#4a4a4a;">
        Por seguridad, cambia tu contraseña en tu primer inicio de sesión.
      </p>
      {{if .LoginURL}}
      <div style="padding:16px 0 8px 0">
        <a href="{{.LoginURL}}" style="display:inline-block;background:#CBA135;border:1px solid #CBA135;color:#0e1a2b;text-decoration:none;
           font-family:Arial,Helvetica,sans-serif;font-size:14px;font-weight:bold;line-height:44px;height:44px;padding:0 20px;border-radius:8px;">
          Ingresar al sistema
        </a>
      </div>
      {{end}}
    </td></tr>
    <tr><td style="background:#0e1a2b;padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:#ffffff;">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:#bfc6d1;">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td></tr>
  </table>
</td></tr>
</table>
</body></html>`
