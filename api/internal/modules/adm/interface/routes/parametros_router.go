package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"

	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"
	"GoTest/internal/utils"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// ParametroRoutes configura las rutas para la entidad Parametro
func ParametrosRoutes(router chi.Router, cfg *config.Config, db *gorm.DB, redis *utils.RedisManager) {
	repository := repository.NewParametrosRepository(db)
	service := usecase.NewParametrosService(repository, redis)
	handler := rest.NewParametrosHandler(service, cfg)

	router.Get("/parametros", handler.Listar) // Listar todos los parámetros
	router.Get("/parametros/grupo/{grupo}", handler.GetByGrupo)
	router.Post("/parametro", handler.Create)        // Crear un nuevo parámetro
	router.Get("/parametro/{id}", handler.GetByID)   // Obtener un parámetro por ID
	router.Put("/parametro/{id}", handler.Update)    // Actualizar un parámetro
	router.Delete("/parametro/{id}", handler.Delete) // Eliminar un parámetro
	router.Get("/parametros/codigo/{codigo}", handler.GetByCode)
}
