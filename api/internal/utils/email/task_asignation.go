package email

import (
	"GoTest/internal/modules/adm/domain/ports"
	"bytes"
	"fmt"
	"github.com/sirupsen/logrus"
	"html/template"
	"strings"
	"time"
)

// TaskTplData contiene los datos que se inyectarán en la plantilla HTML de la notificación de tarea.
// Se usan como {{.Campo}} dentro del template.
type TaskTplData struct {
	AppName          string
	Nombre           string
	TareaNombre      string
	Descripcion      string
	FechaVencimiento string
	LinkTarea        string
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
	NumeroSolicitud  string
	MontoSolicitud   float64
	MoraActual       int
	MoraPermitida    string
	MontoPermitido   string

	FechaDesembolso      string
	ReferenciaDesembolso string
	CuentaDesembolso     string

	FechaPresentacion string
}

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

// Código del parámetro en tu tabla `parametros` que guarda la PLANTILLA HTML para la tarea.
// Ej: SELECT valor FROM parametros WHERE codigo = 'EMAIL_TEMPLATE_TASK';
const ParamEmailTaskTemplate = "EMAIL_TEMPLATE_TASK"

// BuildTaskSubject arma el asunto con el nombre de la app.
func BuildTaskSubject(appName string) string {
	appName = strings.TrimSpace(appName)
	if appName == "" {
		return "Tarea asignada"
	}
	return fmt.Sprintf("[%s] Tarea asignada", appName)
}

// RenderTaskEmailHTML recibe la plantilla HTML (tplStr) y los datos (data) para la notificación de tarea.
// Si tplStr viene vacío, usa DefaultTaskTemplate como fallback.
func RenderTaskEmailHTML(tplStr string, data TaskTplData) (string, error) {
	if strings.TrimSpace(tplStr) == "" {
		tplStr = DefaultTaskTemplate
	}
	tpl, err := template.New("email_task").Parse(tplStr)
	if err != nil {
		return "", fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := tpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute template: %w", err)
	}
	return buf.String(), nil
}

func LoadBrandingAsignation(cfg ports.RedisConfigProvider, appName string, log *logrus.Entry) Branding {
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
		appName = get("EMAIL_APP_NAME", appName)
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

// --- Plantilla por defecto para la notificación de tarea (Go template con {{.Campo}}) ---
const DefaultTaskTemplate = `<!doctype html>
<html lang="es"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.AppName}} – Notificación de tarea</title>
<style>@media (max-width:620px){.container{width:100% !important}.p-24{padding:20px !important}.h1{font-size:22px !important;line-height:28px !important}}</style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
         style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
   <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:20px 24px;" align="left">
      {{if .LogoURL}}<img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">{{else}}
      <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>{{end}}
    </td></tr>
    <tr><td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:#0e1a2b;">
        Tarea asignada en {{.AppName}}
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, se te ha asignado una nueva tarea en {{.AppName}}. Aquí están los detalles:
      </p>
    </td></tr>
    <tr><td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Nombre de la tarea</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.TareaNombre}}</strong></td></tr>
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Titulo</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.Descripcion}}</strong></td></tr>
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Descripción</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.FechaVencimiento}}</strong></td></tr>
          </table>
        </td></tr>
      </table>


    </td></tr>
<br/><br/>
    <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:#ffffff;">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:#bfc6d1;">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td></tr>
  </table>
</td></tr>
</table>
</body></html>`

const SolicitudCorreccionTemplate = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.AppName}} – Solicitud Requiere Corrección</title>
  <style>
    @media (max-width:620px){
      .container{width:100% !important}
      .p-24{padding:20px !important}
      .h1{font-size:22px !important;line-height:28px !important}
    }
  </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
    style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;
           box-shadow:0 4px 18px rgba(0,0,0,.06);">

    <!-- Header -->
    <tr>
      <td style="background:#b91c1c;padding:20px 24px;" align="left">
        {{if .LogoURL}}
          <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
        {{else}}
          <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">
            {{.AppName}}
          </div>
        {{end}}
      </td>
    </tr>

    <!-- Title & Message -->
    <tr>
      <td class="p-24" style="padding:28px 32px 8px 32px;">
        <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;
                              font-size:24px;line-height:32px;color:#b91c1c;">
          Solicitud requiere corrección
        </h1>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Hola <strong>{{.Nombre}}</strong>, durante la revisión de tu solicitud hemos identificado que se requieren
          <strong>ajustes o información adicional</strong> antes de continuar con el proceso.
        </p>
        <p style="margin-top:12px;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Por favor revisa los detalles a continuación y realiza las correcciones necesarias.
        </p>
      </td>
    </tr>

    <!-- Details Table -->
    <tr>
      <td class="p-24" style="padding:8px 32px 0 32px;">
        <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%"
          style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
          <tr><td style="padding:16px 20px;">
            <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;width:200px;">Número de solicitud</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td>
              </tr>
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Monto solicitado</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.MontoSolicitud}}</strong></td>
              </tr>
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Observaciones del revisor</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#b91c1c;
                           padding:4px 0;"><strong>{{.Descripcion}}</strong></td>
              </tr>
            </table>
          </td></tr>
        </table>
      </td>
    </tr>

    <!-- Footer Note -->
    <tr>
      <td class="p-24" style="padding:20px 32px 24px 32px;">
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Una vez realizadas las correcciones, podrás reenviar la solicitud para su evaluación.
          Si tienes dudas sobre el proceso, comunícate con el área correspondiente.
        </p>
      </td>
    </tr>

    <!-- Footer -->
    <tr>
      <td style="background:#b91c1c;padding:18px 24px;" align="left">
        <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;
                  line-height:18px;color:#ffffff;">{{.AppName}}</p>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;
                  line-height:18px;color:#f3f4f6;">
          {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
        </p>
      </td>
    </tr>
  </table>
</td></tr>
</table>
</body>
</html>`

const SolicitudDesembolsoTemplate = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.AppName}} – Desembolso Realizado</title>
  <style>
    @media (max-width:620px){
      .container{width:100% !important}
      .p-24{padding:20px !important}
      .h1{font-size:22px !important;line-height:28px !important}
    }
  </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
    style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;
           box-shadow:0 4px 18px rgba(0,0,0,.06);">

    <!-- Header -->
    <tr>
      <td style="background:#b91c1c;padding:20px 24px;" align="left">
        {{if .LogoURL}}
          <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
        {{else}}
          <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">
            {{.AppName}}
          </div>
        {{end}}
      </td>
    </tr>

    <!-- Title & Message -->
    <tr>
      <td class="p-24" style="padding:28px 32px 8px 32px;">
        <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;
                              font-size:24px;line-height:32px;color:#b91c1c;">
          Desembolso realizado
        </h1>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Hola <strong>{{.Nombre}}</strong>, nos complace informarte que el desembolso correspondiente
          a tu solicitud ha sido <strong>procesado exitosamente</strong>.
        </p>
        <p style="margin-top:12px;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          A continuación se detallan los datos del desembolso realizado:
        </p>
      </td>
    </tr>

    <!-- Details Table -->
    <tr>
      <td class="p-24" style="padding:8px 32px 0 32px;">
        <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%"
          style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
          <tr><td style="padding:16px 20px;">
            <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;width:200px;">Número de solicitud</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td>
              </tr>
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Monto desembolsado</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.MontoSolicitud}}</strong></td>
              </tr>
              {{if .FechaDesembolso}}
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Fecha de desembolso</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.FechaDesembolso}}</strong></td>
              </tr>
              {{end}}
              {{if .ReferenciaDesembolso}}
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Referencia / Transacción</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.ReferenciaDesembolso}}</strong></td>
              </tr>
              {{end}}
              {{if .CuentaDesembolso}}
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Cuenta destino</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.CuentaDesembolso}}</strong></td>
              </tr>
              {{end}}
            </table>
          </td></tr>
        </table>
      </td>
    </tr>

    <!-- Footer Note -->
    <tr>
      <td class="p-24" style="padding:20px 32px 24px 32px;">
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Si necesitas verificar el estado o descargar el comprobante del desembolso, puedes hacerlo desde tu cuenta
          o contactarte con el área administrativa.
        </p>
      </td>
    </tr>

    <!-- Footer -->
    <tr>
      <td style="background:#b91c1c;padding:18px 24px;" align="left">
        <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;
                  line-height:18px;color:#ffffff;">{{.AppName}}</p>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;
                  line-height:18px;color:#f3f4f6;">
          {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
        </p>
      </td>
    </tr>
  </table>
</td></tr>
</table>
</body>
</html>`

const SolicitudReprogramadaTemplate = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.AppName}} – Reprogramación de Presentación</title>
  <style>
    @media (max-width:620px){
      .container{width:100% !important}
      .p-24{padding:20px !important}
      .h1{font-size:22px !important;line-height:28px !important}
    }
  </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
    style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;
           box-shadow:0 4px 18px rgba(0,0,0,.06);">

    <!-- Header -->
    <tr>
      <td style="background:#b91c1c;padding:20px 24px;" align="left">
        {{if .LogoURL}}
          <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
        {{else}}
          <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">
            {{.AppName}}
          </div>
        {{end}}
      </td>
    </tr>

    <!-- Title & Message -->
    <tr>
      <td class="p-24" style="padding:28px 32px 8px 32px;">
        <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;
                              font-size:24px;line-height:32px;color:#b91c1c;">
          Reprogramación de presentación
        </h1>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Hola <strong>{{.Nombre}}</strong>, hemos verificado que la <strong>rendición correspondiente</strong> a tu solicitud
          no fue presentada dentro del plazo establecido.
        </p>
        <p style="margin-top:12px;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Por este motivo, la presentación ha sido <strong>reprogramada para el próximo mes</strong>.
          Te pedimos completar la rendición en la nueva fecha indicada.
        </p>
      </td>
    </tr>

    <!-- Details Table -->
    <tr>
      <td class="p-24" style="padding:8px 32px 0 32px;">
        <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%"
          style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
          <tr><td style="padding:16px 20px;">
            <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;width:200px;">Número de solicitud</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td>
              </tr>
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Monto desembolsado</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.MontoSolicitud}}</strong></td>
              </tr>

              {{if .FechaPresentacion}}
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Dia de presentación</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#b91c1c;
                           padding:4px 0;"><strong>{{.FechaPresentacion}}</strong></td>
              </tr>
              {{end}}
            </table>
          </td></tr>
        </table>
      </td>
    </tr>

    <!-- Footer Note -->
    <tr>
      <td class="p-24" style="padding:20px 32px 24px 32px;">
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Te recordamos que la rendición es un paso obligatorio para cerrar tu solicitud.
          Si ya enviaste los documentos, por favor ignora este mensaje o contacta con el área correspondiente para confirmar la recepción.
        </p>
      </td>
    </tr>

    <!-- Footer -->
    <tr>
      <td style="background:#b91c1c;padding:18px 24px;" align="left">
        <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;
                  line-height:18px;color:#ffffff;">{{.AppName}}</p>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;
                  line-height:18px;color:#f3f4f6;">
          {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
        </p>
      </td>
    </tr>
  </table>
</td></tr>
</table>
</body>
</html>`

const SolicitudAprobadaTemplate = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.AppName}} – Solicitud Aprobada</title>
  <style>
    @media (max-width:620px){
      .container{width:100% !important}
      .p-24{padding:20px !important}
      .h1{font-size:22px !important;line-height:28px !important}
    }
  </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
    style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;
           box-shadow:0 4px 18px rgba(0,0,0,.06);">

    <!-- Header -->
    <tr>
      <td style="background:#b91c1c;padding:20px 24px;" align="left">
        {{if .LogoURL}}
          <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
        {{else}}
          <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">
            {{.AppName}}
          </div>
        {{end}}
      </td>
    </tr>

    <!-- Title & Message -->
    <tr>
      <td class="p-24" style="padding:28px 32px 8px 32px;">
        <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;
                              font-size:24px;line-height:32px;color:#b91c1c;">
          Solicitud aprobada
        </h1>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Hola <strong>{{.Nombre}}</strong>, nos complace informarte que tu solicitud ha sido
          <strong>aprobada exitosamente</strong> tras la evaluación correspondiente.
        </p>
        <p style="margin-top:12px;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          A continuación te mostramos el resumen de la solicitud aprobada:
        </p>
      </td>
    </tr>

    <!-- Details Table -->
    <tr>
      <td class="p-24" style="padding:8px 32px 0 32px;">
        <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%"
          style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
          <tr><td style="padding:16px 20px;">
            <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;width:200px;">Número de solicitud</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td>
              </tr>
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Monto aprobado</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.MontoSolicitud}}</strong></td>
              </tr>
              {{if .Descripcion}}
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Comentario</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#b91c1c;
                           padding:4px 0;"><strong>{{.Descripcion}}</strong></td>
              </tr>
              {{end}}
            </table>
          </td></tr>
        </table>
      </td>
    </tr>

    <!-- Footer Note -->
    <tr>
      <td class="p-24" style="padding:20px 32px 24px 32px;">
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          En caso de requerir pasos adicionales o documentación complementaria, el equipo responsable se pondrá en contacto contigo.
          Agradecemos tu confianza en <strong>{{.AppName}}</strong> y tu colaboración durante el proceso.
        </p>
      </td>
    </tr>

    <!-- Footer -->
    <tr>
      <td style="background:#b91c1c;padding:18px 24px;" align="left">
        <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;
                  line-height:18px;color:#ffffff;">{{.AppName}}</p>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;
                  line-height:18px;color:#f3f4f6;">
          {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
        </p>
      </td>
    </tr>
  </table>
</td></tr>
</table>
</body>
</html>`

const SolicitudRechazadaTemplate = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.AppName}} – Solicitud Rechazada</title>
  <style>
    @media (max-width:620px){
      .container{width:100% !important}
      .p-24{padding:20px !important}
      .h1{font-size:22px !important;line-height:28px !important}
    }
  </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
    style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;
           box-shadow:0 4px 18px rgba(0,0,0,.06);">

    <!-- Header -->
    <tr>
      <td style="background:#b91c1c;padding:20px 24px;" align="left">
        {{if .LogoURL}}
          <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
        {{else}}
          <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">
            {{.AppName}}
          </div>
        {{end}}
      </td>
    </tr>

    <!-- Title & Message -->
    <tr>
      <td class="p-24" style="padding:28px 32px 8px 32px;">
        <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;
                              font-size:24px;line-height:32px;color:#b91c1c;">
          Solicitud rechazada
        </h1>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Hola <strong>{{.Nombre}}</strong>, tras la revisión del equipo correspondiente, te informamos que tu solicitud
          <strong>no ha sido aprobada</strong>.
        </p>
        <p style="margin-top:12px;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          A continuación te mostramos el detalle de la solicitud evaluada:
        </p>
      </td>
    </tr>

    <!-- Details Table -->
    <tr>
      <td class="p-24" style="padding:8px 32px 0 32px;">
        <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%"
          style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
          <tr><td style="padding:16px 20px;">
            <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;width:200px;">Número de solicitud</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td>
              </tr>
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Monto solicitado</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.MontoSolicitud}}</strong></td>
              </tr>
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Motivo</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#b91c1c;
                           padding:4px 0;"><strong>{{.Descripcion}}</strong></td>
              </tr>
            </table>
          </td></tr>
        </table>
      </td>
    </tr>

    <!-- Footer Note -->
    <tr>
      <td class="p-24" style="padding:20px 32px 24px 32px;">
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Si consideras que existe un error o necesitas más información sobre el resultado,
          por favor comunícate con el área encargada o con tu responsable directo.
        </p>
      </td>
    </tr>

    <!-- Footer -->
    <tr>
      <td style="background:#b91c1c;padding:18px 24px;" align="left">
        <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;
                  line-height:18px;color:#ffffff;">{{.AppName}}</p>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;
                  line-height:18px;color:#f3f4f6;">
          {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
        </p>
      </td>
    </tr>
  </table>
</td></tr>
</table>
</body>
</html>`

const MoraOMontoTemplate = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.AppName}} – Solicitud No Aprobada</title>
  <style>
    @media (max-width:620px){
      .container{width:100% !important}
      .p-24{padding:20px !important}
      .h1{font-size:22px !important;line-height:28px !important}
    }
  </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container" style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
   <tr>
     <td style="background:#b91c1c;padding:20px 24px;" align="left">
      {{if .LogoURL}}
        <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
      {{else}}
        <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>
      {{end}}
    </td>
   </tr>
   <tr>
     <td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:#b91c1c;">
        Solicitud no aprobada
    </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, lamentamos informarte que no podemos continuar con tu solicitud en este momento.
        Durante el proceso de revisión inicial, identificamos que una o más condiciones relacionadas con tu perfil o solicitud
        no cumplen con los parámetros establecidos por nuestras políticas internas.
      </p>
      <p style="margin-top:12px;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        A continuación te mostramos el detalle de tu solicitud y los valores asociados:
      </p>
    </td>
   </tr>
   <tr>
     <td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:200px;">Número de solicitud</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td>
            </tr>
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;">Monto solicitado</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#b91c1c;padding:4px 0;"><strong>{{.MontoSolicitud}}</strong></td>
            </tr>
            {{if and .MontoSolicitud .MontoPermitido}}
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;">Monto máximo permitido</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#059669;padding:4px 0;"><strong>{{.MontoPermitido}}</strong></td>
            </tr>
            {{end}}
            {{if and .MoraActual .MoraPermitida}}
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;">Mora actual del cliente</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#b91c1c;padding:4px 0;"><strong>{{.MoraActual}}</strong></td>
            </tr>
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;">Mora máxima permitida</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#059669;padding:4px 0;"><strong>{{.MoraPermitida}}</strong></td>
            </tr>
            {{end}}
          </table>
        </td></tr>
      </table>
    </td>
   </tr>
   <tr>
     <td class="p-24" style="padding:20px 32px 24px 32px;">
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Te invitamos a regularizar tu situación o ajustar el monto de tu solicitud para que podamos volver a evaluarla más adelante.
        Si ya realizaste los pagos correspondientes o tienes alguna duda, contáctanos a través de nuestros canales de atención.
      </p>
    </td>
   </tr>
   <tr>
     <td style="background:#b91c1c;padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:#ffffff;">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:#f3f4f6;">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td>
   </tr>
  </table>
</td></tr>
</table>
</body>
</html>`

const MoraExcedidaTemplate = `<!doctype html>
<html lang="es">
<head>
    <meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
    <title>{{.AppName}} – Solicitud No Aprobada</title>
    <style>
      @media (max-width:620px){
        .container{width:100% !important}
        .p-24{padding:20px !important}
        .h1{font-size:22px !important;line-height:28px !important}
      }
    </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container" style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
   <tr>
     <td style="background:#b91c1c;padding:20px 24px;" align="left">
      {{if .LogoURL}}
        <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
      {{else}}
        <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>
      {{end}}
    </td>
   </tr>
   <tr>
     <td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:#b91c1c;">
        Solicitud no aprobada
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, lamentamos informarte que no podemos continuar con tu solicitud en este momento.
        Hemos detectado que tu <strong>nivel de mora supera el límite permitido</strong> por nuestras políticas internas.
      </p>
      <p style="margin-top:12px;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        A continuación te mostramos el detalle de tu solicitud y los valores de mora correspondientes:
      </p>
    </td>
   </tr>
   <tr>
     <td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:200px;">Número de solicitud</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td>
            </tr>
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;">Monto solicitado</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.MontoSolicitud}}</strong></td>
            </tr>
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;">Mora actual del cliente</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#b91c1c;padding:4px 0;"><strong>{{.MoraActual}}</strong></td>
            </tr>
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;">Mora máxima permitida</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#059669;padding:4px 0;"><strong>{{.MoraPermitida}}</strong></td>
            </tr>
          </table>
        </td></tr>
      </table>
    </td>
   </tr>
   <tr>
     <td class="p-24" style="padding:20px 32px 24px 32px;">
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Te invitamos a regularizar tu situación para que podamos volver a evaluar tu solicitud más adelante.
        Si ya realizaste tus pagos o tienes alguna duda, por favor contáctanos a través de nuestros canales de atención.
      </p>
    </td>
   </tr>
   <tr>
     <td style="background:#b91c1c;padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:#ffffff;">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:#f3f4f6;">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td>
   </tr>
  </table>
</td></tr>
</table>
</body>
</html>`

const DefaultDesembolsoTemplate = `<!doctype html>
<html lang="es">
<head>
    <meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
    <title>{{.AppName}} – Desembolso Realizado</title>
    <style>@media (max-width:620px){.container{width:100% !important}.p-24{padding:20px !important}.h1{font-size:22px !important;line-height:28px !important}}</style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container" style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
   <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:20px 24px;" align="left">
      {{if .LogoURL}}<img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">{{else}}<div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>{{end}}
    </td></tr>
    <tr><td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:#0e1a2b;">
        Desembolso realizado
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, el desembolso de tu solicitud ha sido realizado correctamente. Los detalles del desembolso son los siguientes:
      </p>
    </td></tr>
    <tr><td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Monto desembolsado</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.MontoDesembolsado}}</strong></td></tr>
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Número de solicitud</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td></tr>
          </table>
        </td></tr>
      </table>
    </td></tr>
    <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:#ffffff;">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:#bfc6d1;">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td></tr>
  </table>
</td></tr>
</table>
</body></html>
`

const DefaultNotificarMontoMayorTemplate = `<!doctype html>
<html lang="es">
<head>
    <meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
    <title>{{.AppName}} – Monto Mayor a lo Permitido</title>
    <style>@media (max-width:620px){.container{width:100% !important}.p-24{padding:20px !important}.h1{font-size:22px !important;line-height:28px !important}}</style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container" style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
   <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:20px 24px;" align="left">
      {{if .LogoURL}}<img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">{{else}}<div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>{{end}}
    </td></tr>
    <tr><td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:#0e1a2b;">
        Monto Mayor a lo Permitido
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, el monto de tu solicitud excede el límite permitido. Por favor, revisa el siguiente detalle:
      </p>
    </td></tr>
    <tr><td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Monto solicitado</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.Monto}}</strong></td></tr>
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Monto permitido</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.MontoPermitido}}</strong></td></tr>
          </table>
        </td></tr>
      </table>
    </td></tr>
    <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:#ffffff;">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:#bfc6d1;">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td></tr>
  </table>
</td></tr>
</table>
</body></html>`

const DefaultSolicitudRechazadaTemplate = `<!doctype html>
<html lang="es">
<head>
    <meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
    <title>{{.AppName}} – Solicitud Rechazada</title>
    <style>@media (max-width:620px){.container{width:100% !important}.p-24{padding:20px !important}.h1{font-size:22px !important;line-height:28px !important}}</style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container" style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
   <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:20px 24px;" align="left">
      {{if .LogoURL}}<img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">{{else}}<div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>{{end}}
    </td></tr>
    <tr><td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:#0e1a2b;">
        La solicitud fue rechazada
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, tu solicitud ha sido rechazada. Motivo: <strong>{{.MotivoRechazo}}</strong>. Te proporcionamos los detalles a continuación:
      </p>
    </td></tr>
    <tr><td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Motivo de rechazo</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.MotivoRechazo}}</strong></td></tr>
          </table>
        </td></tr>
      </table>
    </td></tr>
    <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:#ffffff;">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:#bfc6d1;">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td></tr>
  </table>
</td></tr>
</table>
</body></html>
`

const RecordatorioTemplate = `<!doctype html>
<html lang="es"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.AppName}} – Notificación de vencimiento de solicitud</title>
<style>@media (max-width:620px){.container{width:100% !important}.p-24{padding:20px !important}.h1{font-size:22px !important;line-height:28px !important}}</style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
         style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
   <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:20px 24px;" align="left">
      {{if .LogoURL}}<img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">{{else}}
      <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>{{end}}
    </td></tr>
    <tr><td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:#0e1a2b;">
        Recordatorio: Solicitud próxima a vencer
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, te recordamos que tienes una solicitud pendiente que está próxima a vencer. Aquí están los detalles:
      </p>
    </td></tr>
    <tr><td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Nombre de la solicitud</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.TareaNombre}}</strong></td></tr>
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Titulo</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.Descripcion}}</strong></td></tr>
            <tr><td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Fecha de vencimiento</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.FechaVencimiento}}</strong></td></tr>
          </table>
        </td></tr>
      </table>
    </td></tr>
<br/><br/>
    <tr><td style="background:{{if .ColorHeaderBG}}{{.ColorHeaderBG}}{{else}}#0e1a2b{{end}};padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:#ffffff;">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:#bfc6d1;">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td></tr>
  </table>
</td></tr>
</table>
</body></html>`

const CierreSolicituTempleate = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.AppName}} – Solicitud Aprobada</title>
  <style>
    @media (max-width:620px){
      .container{width:100% !important}
      .p-24{padding:20px !important}
      .h1{font-size:22px !important;line-height:28px !important}
    }
  </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
    style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;
           box-shadow:0 4px 18px rgba(0,0,0,.06);">

    <!-- Header -->
    <tr>
      <td style="background:#b91c1c;padding:20px 24px;" align="left">
        {{if .LogoURL}}
          <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
        {{else}}
          <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">
            {{.AppName}}
          </div>
        {{end}}
      </td>
    </tr>

    <!-- Title & Message -->
    <tr>
      <td class="p-24" style="padding:28px 32px 8px 32px;">
        <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;
                              font-size:24px;line-height:32px;color:#b91c1c;">
          Solicitud Completada
        </h1>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Hola <strong>{{.Nombre}}</strong>, queremos informarte que el proceso de tu <strong>Solicitud y Rendición de Gastos</strong> ha sido completado exitosamente. Ya se registró toda la información correspondiente y el flujo quedó cerrado.
        </p>
        <p style="margin-top:12px;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          A continuación te mostramos el resumen de la solicitud:
        </p>
      </td>
    </tr>

    <!-- Details Table -->
    <tr>
      <td class="p-24" style="padding:8px 32px 0 32px;">
        <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%"
          style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
          <tr><td style="padding:16px 20px;">
            <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;width:200px;">Número de solicitud</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.NumeroSolicitud}}</strong></td>
              </tr>
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Monto aprobado</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;
                           padding:4px 0;"><strong>{{.MontoSolicitud}}</strong></td>
              </tr>
              {{if .Descripcion}}
              <tr>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;
                           padding:4px 0;">Comentario</td>
                <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#b91c1c;
                           padding:4px 0;"><strong>{{.Descripcion}}</strong></td>
              </tr>
              {{end}}
            </table>
          </td></tr>
        </table>
      </td>
    </tr>

    <!-- Footer Note -->
    <tr>
      <td class="p-24" style="padding:20px 32px 24px 32px;">
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Si necesitas revisar algún detalle, realizar una nueva solicitud o tienes alguna consulta, no dudes en contactarnos.
          Agradecemos tu confianza en <strong>{{.AppName}}</strong> y tu colaboración durante el proceso.
        </p>
      </td>
    </tr>

    <!-- Footer -->
    <tr>
      <td style="background:#b91c1c;padding:18px 24px;" align="left">
        <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;
                  line-height:18px;color:#ffffff;">{{.AppName}}</p>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;
                  line-height:18px;color:#f3f4f6;">
          {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
        </p>
      </td>
    </tr>
  </table>
</td></tr>
</table>
</body>
</html>`

const ReembolsoTemplate = `<!doctype html>
<html lang="es">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>{{.AppName}} – Solicitud Aprobada</title>
  <style>
    @media (max-width:620px){
      .container{width:100% !important}
      .p-24{padding:20px !important}
      .h1{font-size:22px !important;line-height:28px !important}
    }
  </style>
</head>
<body style="margin:0;padding:0;background:#f4f6f8;color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f4f6f8;">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
    style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;
           box-shadow:0 4px 18px rgba(0,0,0,.06);">

    <!-- Header -->
    <tr>
      <td style="background:#b91c1c;padding:20px 24px;" align="left">
        {{if .LogoURL}}
          <img src="{{.LogoURL}}" width="140" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">
        {{else}}
          <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">
            {{.AppName}}
          </div>
        {{end}}
      </td>
    </tr>

    <!-- Title & Message -->
    <tr>
      <td class="p-24" style="padding:28px 32px 8px 32px;">
        <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;
                              font-size:24px;line-height:32px;color:#b91c1c;">
          Reembolso de saldo
        </h1>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Hola <strong>{{.Nombre}}</strong>, te informamos que el saldo a tu favor ha sido reembolsado exitosamente.
La transacción ya fue procesada y podrás ver el monto reflejado según los tiempos de tu entidad bancaria.
        </p>
      </td>
    </tr>

    <!-- Footer Note -->
    <tr>
      <td class="p-24" style="padding:20px 32px 24px 32px;">
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;
                  line-height:22px;color:#4a4a4a;">
          Si necesitas verificar algún detalle adicional o tienes alguna consulta, estamos a tu disposición.
          Agradecemos tu confianza en <strong>{{.AppName}}</strong> y tu colaboración durante el proceso.
        </p>
      </td>
    </tr>

    <!-- Footer -->
    <tr>
      <td style="background:#b91c1c;padding:18px 24px;" align="left">
        <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;
                  line-height:18px;color:#ffffff;">{{.AppName}}</p>
        <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;
                  line-height:18px;color:#f3f4f6;">
          {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
        </p>
      </td>
    </tr>
  </table>
</td></tr>
</table>
</body>
</html>`
