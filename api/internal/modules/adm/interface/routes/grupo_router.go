// internal/modules/adm/interface/routes/grupo_router.go
package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	repo "GoTest/internal/modules/adm/infrastructure/repository" // 👈 alias para no sombrear
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func GrupoRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	// Repositorios
	grupoRepo := repo.NewGrupoRepository(db)       // implements ports.GrupoPort
	grupoRolRepo := repo.NewGrupoRolRepository(db) // implements ports.GrupoRolPort

	// Servicio con inyección de ambos puertos ✅
	service := usecase.NewGrupoService(grupoRepo, grupoRolRepo)

	// Handler
	handler := rest.NewGrupoHandler(service, cfg)

	// Rutas
	router.Get("/grupos", handler.Listar)
	router.Post("/grupo", handler.Create)
	router.Get("/grupo/{id}", handler.GetByID)
	router.Put("/grupo/{id}", handler.Update)
	router.Delete("/grupo/{id}", handler.Delete)

	// (Opcional) endpoint para validación de unicidad desde el front
	// router.Get("/grupo/exists", handler.ExistsByNombre)
}
