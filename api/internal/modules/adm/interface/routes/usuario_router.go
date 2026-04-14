package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/interface/rest"

	ports "GoTest/internal/modules/adm/domain/ports"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// Ahora recibe el servicio como cuarto parámetro
func UsuarioRoutes(r chi.Router, cfg *config.Config, db *gorm.DB, userSvc *usecase.UsuarioService, emailSvc usecase.EmailService, cfgProv ports.RedisConfigProvider) {
	h := rest.NewUsuarioHandler(userSvc, cfg)
	h.SetEmailService(emailSvc)
	h.SetConfigProvider(cfgProv)

	r.Post("/auth/google", h.GoogleExchange)
	r.With(h.JWTAuth).Post("/usuario/change-password", h.ChangePassword)
	r.Get("/usuarios", h.Listar)
	r.Post("/usuario", h.CreateUser)
	r.Get("/usuario/{id}", h.GetByID)    // Obtener por ID
	r.Put("/usuario/{id}", h.UpdateByID) // Actualizar por ID
	r.Delete("/usuario/{id}", h.Delete)
	r.Post("/usuario/login", h.Login)
	r.Post("/usuario/refresh", h.RefreshToken)
	r.Get("/usuario/email/{email}", h.GetByEmail)
	r.Get("/usuario/paginado", h.GetAll)
	r.Get("/usuario/filtros", h.GetUsuario)
	r.Post("/auth/password-reset/request", h.ForgotPassword)
	r.Get("/auth/password-reset/verify", h.ValidateResetToken)
	r.Post("/auth/password-reset/confirm", h.ResetPassword)
	r.Get("/usuario/search", h.GetBySapCode)
	r.Get("/usuario/exists", h.ExistsBySapCode)
	r.Get("/usuario/group/{groupId}/business-unit/{businessUnitId}", h.GetUsuariosPorGrupo)
}
