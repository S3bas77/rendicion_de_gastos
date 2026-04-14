package routes

import (
    "GoTest/internal/config"
    "GoTest/internal/modules/gastos/application/usecase"
    "GoTest/internal/modules/gastos/infrastructure/repository"
    "GoTest/internal/modules/gastos/interface/rest"

    "github.com/go-chi/chi/v5"
    "gorm.io/gorm"
)

func GastoCategoriaRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
    repo := repository.NewGastoCategoriaRepository(db)
    service := usecase.NewGastoCategoriaService(repo)
    handler := rest.NewGastoCategoriaHandler(service, cfg)

    // CRUD básico
    router.Get("/gastoCategorias", handler.Listar)
    router.Post("/gastoCategoria", handler.Create)
    router.Get("/gastoCategoria/{id}", handler.GetByID)
    router.Put("/gastoCategoria/{id}", handler.Update)
    router.Delete("/gastoCategoria/{id}", handler.Delete)

    // Extras
    router.Get("/gastoCategoria/name/{name}", handler.GetByName)
    router.Get("/gastoCategoria/exists/{name}", handler.ExistsByName)
    router.Get("/gastoCategorias/activos", handler.GetActive)
}
