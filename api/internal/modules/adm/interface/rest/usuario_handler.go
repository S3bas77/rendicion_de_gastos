package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils"
	emailtpl "GoTest/internal/utils/email_credentials.go"
	"GoTest/internal/utils/filter"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type UsuarioHandler struct {
	Service    *usecase.UsuarioService
	Config     *config.Config
	EmailSvc   usecase.EmailService // 👈 usa tu interfaz (SMTPEmailService cumple)
	ConfigProv ports.RedisConfigProvider
}

func NewUsuarioHandler(service *usecase.UsuarioService, cfg *config.Config) *UsuarioHandler {
	return &UsuarioHandler{Service: service, Config: cfg}
}

func (h *UsuarioHandler) SetEmailService(s usecase.EmailService) { // 👈 opcional: inyección sin romper constructores
	h.EmailSvc = s
}
func (h *UsuarioHandler) SetConfigProvider(p ports.RedisConfigProvider) { // 👈 NUEVO
	h.ConfigProv = p
}

// CreateUser godoc
// @Summary     Crea un usuario
// @Tags        Usuarios
// @Accept      json
// @Produce     json
// @Param       usuario  body      models.Usuario   true  "Datos de entrada"
// @Success     201      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/usuario [post]

func (h *UsuarioHandler) CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var usr models.Usuario
	if err := json.NewDecoder(r.Body).Decode(&usr); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest, "Request inválido",
			[]utils.ErrorDetail{{Field: "body", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	// Normalizar
	usr.Username = strings.TrimSpace(strings.ToLower(usr.Username))
	usr.Correo = strings.TrimSpace(strings.ToLower(usr.Correo))
	usr.NombreCompleto = strings.TrimSpace(usr.NombreCompleto)

	if exists, err := h.Service.ExistsByUserCodeSap(usr.UserCodeSap, 0); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError, "Error verificando código SAP",
			[]utils.ErrorDetail{{Field: "user_code_sap", Message: err.Error()}}),
		), http.StatusInternalServerError)
		return
	} else if exists {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusConflict, "Código SAP ya registrado",
			[]utils.ErrorDetail{{Field: "user_code_sap", Message: "Ya existe un usuario con este código SAP"}}),
		), http.StatusConflict)
		return
	}

	// Validaciones mínimas
	var vErrs []utils.ErrorDetail
	if usr.Username == "" {
		vErrs = append(vErrs, utils.ErrorDetail{Field: "username", Message: "El username es obligatorio"})
	}
	if usr.Correo == "" {
		vErrs = append(vErrs, utils.ErrorDetail{Field: "correo", Message: "El correo es obligatorio"})
	}
	if len(vErrs) > 0 {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest, "Validación fallida", vErrs,
		)), http.StatusBadRequest)
		return
	}

	// Defaults negocio
	if strings.TrimSpace(usr.Tipo) == "" {
		usr.Tipo = "system"
	}
	if strings.TrimSpace(usr.Estado) == "" {
		usr.Estado = "A"
	}
	// usr.MustChangePassword = true // si tu modelo lo soporta

	/*	if existingByEmail, err := h.Service.GetByEmail(usr.Correo); err != nil {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusInternalServerError, "Error verificando correo",
				[]utils.ErrorDetail{{Field: "correo", Message: err.Error()}},
			)), http.StatusInternalServerError)
			return
		} else if existingByEmail != nil {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusConflict, "Ya existe un usuario con ese correo",
				[]utils.ErrorDetail{{Field: "correo", Message: "Correo ya registrado"}},
			)), http.StatusConflict)
			return
		}*/

	// Dupes: username
	if existingByUser, err := h.Service.GetByUsername(usr.Username); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError, "Error verificando username",
			[]utils.ErrorDetail{{Field: "username", Message: err.Error()}},
		)), http.StatusInternalServerError)
		return
	} else if existingByUser != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusConflict, "El username ya está en uso",
			[]utils.ErrorDetail{{Field: "username", Message: "Username ya registrado"}},
		)), http.StatusConflict)
		return
	}

	// Crear usuario (el service retorna la contraseña en claro)
	plainPwd, err := h.Service.Create(&usr)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "CreateUser", "error": err}).Error("Error creando usuario")
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError, "Error creando usuario",
			[]utils.ErrorDetail{{Field: "create", Message: err.Error()}},
		)), http.StatusInternalServerError)
		return
	}

	// Envío de correo (best-effort)
	to := strings.TrimSpace(usr.Correo)
	if h.EmailSvc != nil && to != "" {
		log := logrus.WithFields(logrus.Fields{
			"func": "CreateUser",
			"to":   to,
			"uid":  usr.ID,
		})

		// Branding unificado desde parámetros EMAIL_*
		appName := strings.TrimSpace(h.Config.AppName)
		branding := emailtpl.LoadBranding(h.ConfigProv, appName, log)

		// Login URL desde parámetros (reutilizable)
		loginURL := h.getParam("EMAIL_LOGIN_URL", "")

		// Datos de la plantilla de credenciales
		data := emailtpl.CredTplData{
			AppName:          branding.AppName,
			Nombre:           usr.NombreCompleto,
			Usuario:          usr.Username,
			Password:         plainPwd,
			LoginURL:         loginURL,
			LogoURL:          branding.LogoURL,
			Direccion:        branding.Direccion,
			Telefono:         branding.Telefono,
			EmailContacto:    branding.EmailContacto,
			Year:             time.Now().Year(),
			ColorHeaderBG:    branding.ColorHeaderBG,
			ColorAccent:      branding.ColorAccent,
			ColorFooterText:  branding.ColorFooterText,
			ColorFooterMuted: branding.ColorFooterMuted,
			ColorBodyBG:      branding.ColorBodyBG,
		}

		// Render con plantilla desde parámetros (fallback al default)
		body, berr := emailtpl.RenderFromParam(
			h.ConfigProv,
			emailtpl.ParamEmailCredTemplate,     // "EMAIL_TEMPLATE_CREDENCIALES"
			emailtpl.DefaultCredentialsTemplate, // fallback incorporado
			data,
			log,
		)
		if berr != nil {
			log.WithError(berr).Warn("Render plantilla credenciales falló; usando fallback mínimo")
			body = "<p>Tu cuenta fue creada correctamente.</p>"
			if loginURL != "" {
				body += `<p>Puedes ingresar aquí: <a href="` + loginURL + `">` + loginURL + `</a></p>`
			}
			body += `<p>Usuario: <b>` + usr.Username + `</b><br/>Contraseña temporal: <b>` + plainPwd + `</b></p>`
		}

		// Asunto
		subject := emailtpl.BuildSubject(branding.AppName)

		// Enviar (asincrónico para no bloquear la respuesta)
		go func() {
			if err := emailtpl.Send(h.EmailSvc, to, subject, body); err != nil {
				logrus.WithFields(logrus.Fields{"func": "CreateUser", "warn": "usuario creado; email no enviado", "err": err}).Warn("SendEmail falló")
			}
		}()
	} else {
		logrus.WithFields(logrus.Fields{"func": "CreateUser", "info": "email no enviado (EmailSvc nulo o correo vacío)"}).Info("Skip email send")
	}

	// No exponer hash
	usr.Pass = ""
	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Usuario creado exitosamente", usr))
}

// Listar godoc
// @Summary     Lista usuarios
// @Tags        Usuarios
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /admin/usuarios [get]
func (h *UsuarioHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	userList, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "ListarUsuarios", "error": err}).Error("Error obteniendo lista de usuarios")
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error obteniendo usuarios",
			[]utils.ErrorDetail{{Field: "list", Message: err.Error()}})), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", userList))
}

// DeleteUser godoc
// @Summary     Eliminar usuario
// @Tags        Usuarios
// @Produce     json
// @Param       id  path      int  true  "ID del usuario"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Failure     500 {object}  utils.ErrorResponse
// @Router      /admin/usuario/{id} [delete]
func (h *UsuarioHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	// Validar existencia antes de eliminar
	_, err = h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusNotFound,
			"Usuario no encontrado",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}},
		)), http.StatusNotFound)
		return
	}

	if err := h.Service.Delete(uint(id)); err != nil {
		logrus.WithFields(logrus.Fields{"func": "DeleteUser", "error": err}).Error("Error eliminando usuario")
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error eliminando usuario",
			[]utils.ErrorDetail{{Field: "delete", Message: err.Error()}},
		)), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Usuario eliminado correctamente", map[string]uint{"id": uint(id)}))
}

// GetByID godoc
// @Summary     Obtener usuario por ID
// @Tags        Usuarios
// @Produce     json
// @Param       id  path      int  true  "ID del usuario"
// @Success     200 {object}  utils.SuccessResponse
// @Failure     400 {object}  utils.ErrorResponse
// @Failure     404 {object}  utils.ErrorResponse
// @Router      /admin/usuario/{id} [get]
func (h *UsuarioHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusBadRequest)
		return
	}

	usuario, err := h.Service.GetByID(uint(id))
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusNotFound,
			"No encontrado",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusNotFound)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Encontrado", usuario))
}

// GetByEmail godoc
// @Summary     Obtener usuario por correo
// @Description Retorna un usuario usando su correo electrónico como identificador
// @Tags        Usuarios
// @Produce     json
// @Param       email path      string true  "Correo del usuario"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Router      /admin/usuario/email/{email} [get]
// handler
func (h *UsuarioHandler) GetByEmail(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	rawEmail := chi.URLParam(r, "email")
	// decodificar %40 -> @
	decodedEmail, err := url.QueryUnescape(rawEmail)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "Email inválido", []utils.ErrorDetail{
			{Field: "email", Message: "No se pudo decodificar el email"},
		})
		return
	}

	email := strings.TrimSpace(decodedEmail)
	if email == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Email inválido", []utils.ErrorDetail{
			{Field: "email", Message: "El email no puede estar vacío"},
		})
		return
	}

	usuario, err := h.Service.GetByEmail(email)
	if err != nil {
		utils.WriteJSONError(w, http.StatusNotFound, "No encontrado", []utils.ErrorDetail{
			{Field: "email", Message: err.Error()},
		})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Usuario encontrado", usuario))
}

// UpdateByID godoc
// @Summary     Actualizar usuario por ID
// @Tags        Usuarios
// @Accept      json
// @Produce     json
// @Param       id    path      int            true  "ID del usuario"
// @Param       data  body      models.Usuario true  "Datos actualizados"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /admin/usuario/{id} [put]
func (h *UsuarioHandler) UpdateByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"ID inválido",
			[]utils.ErrorDetail{{Field: "id", Message: err.Error()}})), http.StatusBadRequest)
		return
	}

	var usr models.Usuario
	if err := json.NewDecoder(r.Body).Decode(&usr); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"Request inválido",
			[]utils.ErrorDetail{{Field: "body", Message: err.Error()}})), http.StatusBadRequest)
		return
	}

	usr.ID = int(id)

	if usr.UserCodeSap != "" {
		exists, err := h.Service.ExistsByUserCodeSap(usr.UserCodeSap, uint(id)) // Excluir el ID actual del chequeo
		if err != nil {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusInternalServerError,
				"Error verificando código SAP",
				[]utils.ErrorDetail{{Field: "user_code_sap", Message: err.Error()}})), http.StatusInternalServerError)
			return
		}
		if exists {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusConflict,
				"El código SAP ya está registrado",
				[]utils.ErrorDetail{{Field: "user_code_sap", Message: "Código SAP duplicado"}})), http.StatusConflict)
			return
		}
	}

	if err := h.Service.Update(&usr); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error actualizando usuario",
			[]utils.ErrorDetail{{Field: "update", Message: err.Error()}})), http.StatusInternalServerError)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Usuario actualizado correctamente", usr))
}

// Login godoc
// @Summary     Autentica un usuario
// @Tags        Usuarios
// @Accept      json
// @Produce     json
// @Param       credentials  body      object{username=string,password=string}  true  "Credenciales"
// @Success     200          {object}  utils.SuccessResponse
// @Failure     400          {object}  utils.ErrorResponse
// @Failure     401          {object}  utils.ErrorResponse
// @Failure     403          {object}  utils.ErrorResponse
// @Failure     500          {object}  utils.ErrorResponse
// @Router      /admin/usuario/login [post]
func (h *UsuarioHandler) Login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var creds struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&creds); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusBadRequest,
			"JSON inválido",
			[]utils.ErrorDetail{{Field: "body", Message: err.Error()}},
		)), http.StatusBadRequest)
		return
	}

	authResponse, err := h.Service.Authenticate(creds.Username, creds.Password)
	if err != nil {
		// aquí mantengo tu lógica anterior
		if err.Error() == "credenciales inválidas" {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusUnauthorized,
				"Credenciales inválidas",
				[]utils.ErrorDetail{{Field: "login", Message: "Usuario o contraseña incorrectos"}},
			)), http.StatusUnauthorized)
			return
		}

		logrus.WithFields(logrus.Fields{"func": "Login", "error": err}).Error("Error autenticando usuario")
		http.Error(w, string(utils.JSONErrorResponse(
			http.StatusInternalServerError,
			"Error interno al autenticar",
			[]utils.ErrorDetail{{Field: "login", Message: err.Error()}},
		)), http.StatusInternalServerError)
		return
	}

	// ------------------------------------------------------------------
	// Validación de usuario inactivo
	// ------------------------------------------------------------------
	// authResponse en este punto NO es interface{}, es *dto.AuthResponse
	// por eso se accede directo, sin type assertion.
	if authResponse != nil && authResponse.Usuario != nil {
		if authResponse.Usuario.Estado == "I" {
			http.Error(w, string(utils.JSONErrorResponse(
				http.StatusForbidden,
				"Usuario inactivo. Comuníquese con el administrador.",
				[]utils.ErrorDetail{{Field: "login", Message: "El usuario está inactivo"}},
			)), http.StatusForbidden)
			return
		}
	}

	// respuesta ok
	w.WriteHeader(http.StatusOK)
	w.Write(utils.JSONResponse(
		http.StatusOK,
		true,
		"Autenticación exitosa",
		authResponse,
	))
}

// RefreshToken godoc
// @Summary     Renueva el access token usando un refresh token válido
// @Tags        Usuarios
// @Accept      json
// @Produce     json
// @Param       refresh  body  object{refresh_token=string}  true  "Refresh token"
// @Success     200      {object}  utils.SuccessResponse
// @Failure     400      {object}  utils.ErrorResponse
// @Failure     401      {object}  utils.ErrorResponse
// @Failure     500      {object}  utils.ErrorResponse
// @Router      /admin/usuario/refresh [post]
func (h *UsuarioHandler) RefreshToken(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req struct {
		RefreshToken string `json:"refresh_token"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.RefreshToken == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Refresh token requerido", []utils.ErrorDetail{
			{Field: "refresh_token", Message: "Debe enviar el refresh_token"},
		})
		return
	}

	newTokens, err := h.Service.RefreshToken(req.RefreshToken)
	if err != nil {
		utils.WriteJSONError(w, http.StatusUnauthorized, "Token inválido o expirado", []utils.ErrorDetail{
			{Field: "refresh_token", Message: err.Error()},
		})
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Write(utils.JSONResponse(http.StatusOK, true, "Tokens renovados correctamente", newTokens))
}

// GetAll godoc
// @Summary     Listar usuarios con filtros y paginación
// @Description Devuelve una lista de usuarios aplicando filtros y paginación.
//
//	Se pueden utilizar filtros como el nombre, correo, tipo de usuario, etc.
//
// @Tags        Usuarios
// @Produce     json
// @Param       page query int false "Página"
// @Param       pageSize query int false "Tamaño de página"
// @Param       sortBy query string false "Campo para ordenar"
// @Param       sortDesc query bool false "Orden descendente"
// @Param       id query int false "ID del usuario"
// @Param       tipo query string false "Tipo de usuario (e.g., 'system')"
// @Param       sap_codigo_empleado query string false "Código SAP del empleado"
// @Param       username query string false "Nombre de usuario"
// @Param       nombre_completo query string false "Nombre completo del usuario"
// @Param       correo query string false "Correo electrónico"
// @Param       fecha_validez query string false "Fecha de validez del usuario"
// @Param       ultimo_inicio query string false "Último inicio de sesión"
// @Param       estado query string false "Estado del usuario ('A' para activo)"
// @Param       date_created query string false "Fecha de creación del registro"
// @Param       date_updated query string false "Fecha de la última actualización"
// @Param       user_updated query string false "Usuario que realizó la última actualización"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/usuarios/paginado [get]
func (h *UsuarioHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	// Mapa de campos permitidos, incluyendo todos los nuevos campos de empleados
	fieldMap := map[string]filter.FieldType{
		"id":                   filter.Integer, // ID de usuario
		"tipo":                 filter.String,  // Tipo de usuario (e.g., "system")
		"sap_codigo_empleado":  filter.String,  // Código SAP del empleado
		"username":             filter.String,  // Nombre de usuario
		"nombre_completo":      filter.String,  // Nombre completo del usuario
		"correo":               filter.String,  // Correo electrónico
		"fecha_validez":        filter.Date,    // Fecha de validez del usuario
		"ultimo_inicio":        filter.Date,    // Último inicio de sesión
		"estado":               filter.String,  // Estado del usuario (e.g., 'A' para activo)
		"date_created":         filter.Date,    // Fecha de creación del registro
		"date_updated":         filter.Date,    // Fecha de la última actualización
		"user_updated":         filter.String,  // Usuario que realizó la última actualización
		"must_change_password": filter.Boolean,
	}

	// Parsear filtros y paginación desde la solicitud HTTP
	var filters []filter.FieldSearch = filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	// Obtener los resultados filtrados
	results, err := h.Service.ListAll(context.Background(), filters, pagination)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al listar", err.Error())
		return
	}

	// Responder con los resultados
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", results))
}

// GetUsuario godoc
// @Summary     Obtener un solo usuario con filtros
// @Description Devuelve un solo usuario aplicando filtros, como correo, tipo, estado, etc.
// @Tags        Usuarios
// @Produce     json
// @Param       tipo query string false "Tipo de usuario (e.g., 'system')"
// @Param       correo query string false "Correo electrónico del usuario"
// @Param       estado query string false "Estado del usuario (e.g., 'A' para activo)"
// @Param       username query string false "Nombre de usuario"
// @Param       id query int false "ID del usuario"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     404   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /admin/usuario/filtros [get]
func (h *UsuarioHandler) GetUsuario(w http.ResponseWriter, r *http.Request) {

	// Mapa de campos permitidos, incluyendo todos los nuevos campos de empleados
	fieldMap := map[string]filter.FieldType{
		"id":                   filter.Integer, // ID de usuario
		"tipo":                 filter.String,  // Tipo de usuario (e.g., "system")
		"sap_codigo_empleado":  filter.String,  // Código SAP del empleado
		"username":             filter.String,  // Nombre de usuario
		"nombre_completo":      filter.String,  // Nombre completo del usuario
		"correo":               filter.String,  // Correo electrónico
		"fecha_validez":        filter.Date,    // Fecha de validez del usuario
		"ultimo_inicio":        filter.Date,    // Último inicio de sesión
		"estado":               filter.String,  // Estado del usuario (e.g., 'A' para activo)
		"date_created":         filter.Date,    // Fecha de creación del registro
		"date_updated":         filter.Date,    // Fecha de la última actualización
		"user_updated":         filter.String,  // Usuario que realizó la última actualización
		"must_change_password": filter.Boolean,
	}

	// Parsear filtros y paginación desde la solicitud HTTP
	var filters []filter.FieldSearch = filter.ParseFiltersFromRequestExtra(r, fieldMap)

	// Obtener los resultados filtrados
	results, err := h.Service.GetUsuario(context.Background(), filters)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al listar", err.Error())
		return
	}

	// Responder con los resultados
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", results))
}

type ChangePasswordRequest struct {
	Current  string `json:"current" example:"MiClaveActual123"`
	Password string `json:"password" example:"NuevaClaveSegura456"`
	Confirm  string `json:"confirm" example:"NuevaClaveSegura456"`
}

// ChangePassword godoc
// @Summary      Cambiar contraseña del usuario autenticado
// @Description  Cambia la contraseña del usuario. Requiere **Bearer JWT**. Valida:
// @Description  - 400: JSON inválido / las contraseñas no coinciden
// @Description  - 401: contraseña actual incorrecta / no autenticado
// @Description  - 409: nueva contraseña igual a la actual
// @Description  - 422: nueva contraseña no cumple requisitos mínimos (≥ 8 chars)
// @Tags         Usuarios
// @Accept       json
// @Produce      json
// @Security     Bearer
// @Param        body  body      ChangePasswordRequest  true  "Payload de cambio de contraseña"
// @Success      200   {object}  utils.SuccessResponse        "Contraseña actualizada"
// @Failure      400   {object}  utils.ErrorResponse          "JSON inválido / no coinciden / otros"
// @Failure      401   {object}  utils.ErrorResponse          "No autenticado / contraseña actual incorrecta"
// @Failure      409   {object}  utils.ErrorResponse          "Nueva contraseña igual a la actual"
// @Failure      422   {object}  utils.ErrorResponse          "No cumple requisitos mínimos"
// @Router       /admin/usuario/change-password [post]
func (h *UsuarioHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Debe venir del middleware JWT en el contexto
	userID, ok := utils.UserIDFromContext(r.Context())
	if !ok || userID == 0 {
		utils.WriteJSONError(w, http.StatusUnauthorized, "No autenticado", nil)
		return
	}

	// Leer body
	var req ChangePasswordRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "JSON inválido", nil)
		return
	}

	// Validaciones previas (400 y 422)
	if req.Password != req.Confirm {
		utils.WriteJSONError(w, http.StatusBadRequest, "Las contraseñas no coinciden", nil)
		return
	}
	if len(req.Password) < 8 {
		utils.WriteJSONError(w, http.StatusUnprocessableEntity, "La nueva contraseña debe tener al menos 8 caracteres", nil)
		return
	}

	// Lógica de negocio → service (devuelve errores sentinela)
	if err := h.Service.ChangePassword(r.Context(), userID, req.Current, req.Password); err != nil {
		switch {
		case errors.Is(err, usecase.ErrCurrentPasswordInvalid):
			// 401 → contraseña actual incorrecta
			utils.WriteJSONError(w, http.StatusUnauthorized, "La contraseña actual no es correcta", nil)
			return
		case errors.Is(err, usecase.ErrNewPasswordSame):
			// 409 → nueva = actual
			utils.WriteJSONError(w, http.StatusConflict, "La nueva contraseña no puede ser igual a la actual", nil)
			return
		default:
			// fallback → 400 con el mensaje del service
			utils.WriteJSONError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
	}

	// OK → 200
	w.WriteHeader(http.StatusOK)
	w.Write(utils.JSONResponse(http.StatusOK, true, "Contraseña actualizada", map[string]any{
		"changed_at": time.Now(),
	}))
}

func (h *UsuarioHandler) JWTAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if !strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			utils.WriteJSONError(w, http.StatusUnauthorized, "Falta token Bearer", nil)
			return
		}
		token := strings.TrimSpace(auth[len("Bearer "):])
		if token == "" {
			utils.WriteJSONError(w, http.StatusUnauthorized, "Token vacío", nil)
			return
		}

		claims, err := h.Service.ValidateAccessToken(token)
		if err != nil {
			utils.WriteJSONError(w, http.StatusUnauthorized, "Token inválido o expirado", nil)
			return
		}

		// Guarda datos en el contexto
		ctx := utils.WithUserID(r.Context(), uint(claims.ID))
		if claims.Username != "" {
			ctx = utils.WithUsername(ctx, claims.Username)
		}
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// @Summary     Buscar usuario por código SAP
// @Description Retorna el usuario cuyo `sap_codigo_empleado` coincide exactamente.
// @Tags        Usuarios
// @Produce     json
// @Param       sap_codigo_empleado query string true "Código SAP"
// @Success     200 {object} utils.SuccessResponse "Usuario encontrado"
// @Failure     400 {object} utils.ErrorResponse   "Parámetro requerido"
// @Failure     404 {object} utils.ErrorResponse   "No encontrado"
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/usuario/search [get]
func (h *UsuarioHandler) GetBySapCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	code := strings.TrimSpace(r.URL.Query().Get("sap_codigo_empleado"))
	if code == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Debe enviar sap_codigo_empleado", []utils.ErrorDetail{
			{Field: "sap_codigo_empleado", Message: "requerido"},
		})
		return
	}

	u, err := h.Service.FindBySapCode(code)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "Error buscando usuario", []utils.ErrorDetail{
			{Field: "sap_codigo_empleado", Message: err.Error()},
		})
		return
	}
	if u == nil {
		utils.WriteJSONError(w, http.StatusNotFound, "No encontrado", []utils.ErrorDetail{
			{Field: "sap_codigo_empleado", Message: "no existe un usuario con ese código"},
		})
		return
	}

	// por seguridad
	u.Pass = ""
	w.Write(utils.JSONResponse(http.StatusOK, true, "Usuario encontrado", u))
}

// @Summary     Verificar existencia por código SAP
// @Description Devuelve `exists: true/false`. Puedes excluir un ID (caso edición) con `exclude_id`.
// @Tags        Usuarios
// @Produce     json
// @Param       sap_codigo_empleado query string true  "Código SAP"
// @Param       exclude_id          query int    false "ID a excluir de la verificación"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/usuario/exists [get]
func (h *UsuarioHandler) ExistsBySapCode(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	code := strings.TrimSpace(r.URL.Query().Get("sap_codigo_empleado"))
	if code == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Debe enviar sap_codigo_empleado", []utils.ErrorDetail{
			{Field: "sap_codigo_empleado", Message: "requerido"},
		})
		return
	}

	var excludeID uint
	if v := strings.TrimSpace(r.URL.Query().Get("exclude_id")); v != "" {
		if n, err := strconv.ParseUint(v, 10, 32); err == nil {
			excludeID = uint(n)
		}
	}

	exists, err := h.Service.ExistsBySapCode(code, excludeID)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "Error verificando existencia", []utils.ErrorDetail{
			{Field: "sap_codigo_empleado", Message: err.Error()},
		})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "OK", map[string]any{
		"exists":     exists,
		"exclude_id": excludeID,
	}))
}

func (h *UsuarioHandler) GetUsuariosPorGrupo(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	groupIdStr := chi.URLParam(r, "groupId")
	businessUnitIdStr := chi.URLParam(r, "businessUnitId")

	groupId, err := strconv.Atoi(groupIdStr)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "groupId inválido", []utils.ErrorDetail{
			{Field: "groupId", Message: "Debe ser un número entero"},
		})
		return
	}
	businessUnitId, err := strconv.Atoi(businessUnitIdStr)
	if err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "businessUnitId inválido", []utils.ErrorDetail{
			{Field: "businessUnitId", Message: "Debe ser un número entero"},
		})
		return
	}

	users, err := h.Service.GetUsuariosPorGrupo(groupId, businessUnitId)
	if err != nil {
		utils.WriteJSONError(w, http.StatusInternalServerError, "Error obteniendo usuarios por grupo", []utils.ErrorDetail{
			{Field: "GetUsuariosPorGrupo", Message: err.Error()},
		})
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Usuarios obtenidos correctamente", users))
}
