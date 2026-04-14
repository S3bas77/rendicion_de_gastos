-- +goose Up
-- +goose StatementBegin
INSERT INTO parametros
  (grupo, codigo, descripcion, valor, tipo, editable, estado, user_created)
VALUES
('EMAIL','EMAIL_TEMPLATE_CREDENCIALES','Plantilla HTML de credenciales con colores parametrizados',
$EMAIL$
<!doctype html>
<html lang="es"><head>
<meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>{{.AppName}} – Credenciales</title>
<style>@media (max-width:620px){.container{width:100% !important}.p-24{padding:20px !important}.h1{font-size:22px !important;line-height:28px !important}}</style>
</head>
<body style="margin:0;padding:0;background:{{.ColorBodyBG}};color:#1c1c1c;">
<table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:{{.ColorBodyBG}};">
<tr><td align="center" style="padding:24px;">
  <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="600" class="container"
         style="width:600px;max-width:600px;background:#ffffff;border-radius:12px;overflow:hidden;box-shadow:0 4px 18px rgba(0,0,0,.06);">
    <!-- Header con marca -->
    <tr><td style="background:{{.ColorHeaderBG}};padding:20px 24px;" align="left">
      {{if .LogoURL}}<img src="{{.LogoURL}}" width="70" alt="{{.AppName}}" style="display:block;border:0;max-width:100%">{{else}}
      <div style="font-family:Arial,Helvetica,sans-serif;font-size:16px;font-weight:bold;color:#fff;">{{.AppName}}</div>{{end}}
    </td></tr>

    <!-- Título + saludo -->
    <tr><td class="p-24" style="padding:28px 32px 8px 32px;">
      <h1 class="h1" style="margin:0 0 8px 0;font-family:Arial,Helvetica,sans-serif;font-size:24px;line-height:32px;color:{{.ColorHeaderBG}};">
        Bienvenido(a) a {{.AppName}}
      </h1>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:14px;line-height:22px;color:#4a4a4a;">
        Hola <strong>{{.Nombre}}</strong>, tu cuenta ha sido creada. A continuación, te compartimos tus credenciales temporales:
      </p>
    </td></tr>

    <!-- Credenciales -->
    <tr><td class="p-24" style="padding:8px 32px 0 32px;">
      <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%" style="background:#f9fafb;border:1px solid #e6e8eb;border-radius:8px;">
        <tr><td style="padding:16px 20px;">
          <table role="presentation" cellpadding="0" cellspacing="0" border="0" width="100%">
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Usuario</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.Usuario}}</strong></td>
            </tr>
            <tr>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:13px;color:#6b7280;padding:4px 0;width:160px;">Contraseña temporal</td>
              <td style="font-family:Arial,Helvetica,sans-serif;font-size:14px;color:#111827;padding:4px 0;"><strong>{{.Password}}</strong></td>
            </tr>
          </table>
        </td></tr>
      </table>

      <p style="margin:12px 0 0 0;font-family:Arial,Helvetica,sans-serif;font-size:13px;line-height:20px;color:#4a4a4a;">
        Por seguridad, deberás <strong>cambiar tu contraseña</strong> en tu primer inicio de sesión.
      </p>
      <br/>
      {{if .LoginURL}}
      <div style="padding:16px 0 8px 0">
        <a href="{{.LoginURL}}" style="display:inline-block;background:{{.ColorAccent}};border:1px solid {{.ColorAccent}};color:{{.ColorFooterText}};text-decoration:none;
           font-family:Arial,Helvetica,sans-serif;font-size:14px;font-weight:bold;line-height:44px;height:44px;padding:0 20px;border-radius:8px;">
          Ingresar al sistema
        </a>
      </div>
      {{end}}

      <p style="margin:8px 0 0 0;font-family:Arial,Helvetica,sans-serif;font-size:13px;line-height:20px;color:#4a4a4a;">
        Si no solicitaste esta cuenta o crees que recibiste este correo por error, por favor contáctanos de inmediato.
      </p>
      <p style="margin:8px 0 0 0;font-family:Arial,Helvetica,sans-serif;font-size:13px;line-height:20px;color:#4a4a4a;">
        Este mensaje puede contener información confidencial. Si no eres el destinatario, elimina el correo y notifícanos.
      </p>
      <br/>
      <br/>
      <br/>
      <br/>
    </td></tr>

    <!-- Footer (NO QUITAR) -->
    <tr><td style="background:{{.ColorHeaderBG}};padding:18px 24px;" align="left">
      <p style="margin:0 0 6px 0;font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:18px;color:{{.ColorFooterText}};">{{.AppName}}</p>
      <p style="margin:0;font-family:Arial,Helvetica,sans-serif;font-size:11px;line-height:18px;color:{{.ColorFooterText}};">
        {{.Direccion}}{{if .Telefono}} · Tel. {{.Telefono}}{{end}}{{if .EmailContacto}} · {{.EmailContacto}}{{end}} · © {{.Year}} {{.AppName}}
      </p>
    </td></tr>

  </table>
</td></tr>
</table>
</body></html>
$EMAIL$,
'HTML','S','A','admin');
-- +goose StatementEnd

-- +goose Down
DELETE FROM parametros
WHERE grupo='EMAIL' AND codigo='EMAIL_TEMPLATE_CREDENCIALES';