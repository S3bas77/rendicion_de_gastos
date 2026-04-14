package routes

import (
    "GoTest/internal/config"
    "GoTest/internal/modules/gastos/application/usecase"
    "GoTest/internal/modules/gastos/infrastructure/repository"
    "GoTest/internal/modules/gastos/interface/rest"

    "github.com/go-chi/chi/v5"
    "gorm.io/gorm"
)

func GastoSubcategoriaRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
    repo := repository.NewGastoSubcategoriaRepository(db)
    service := usecase.NewGastoSubcategoriaService(repo)
    handler := rest.NewGastoSubcategoriaHandler(service, cfg)

    // CRUD básico
    router.Get("/gastoSubcategorias", handler.Listar)
    router.Post("/gastoSubcategoria", handler.Create)
    router.Get("/gastoSubcategoria/{id}", handler.GetByID)
    router.Put("/gastoSubcategoria/{id}", handler.Update)
    router.Delete("/gastoSubcategoria/{id}", handler.Delete)

    // Extras
    router.Get("/gastoSubcategorias/categoria/{categoriaID}", handler.FindByCategoriaID)
    router.Get("/gastoSubcategorias/cuenta/{cuentaID}", handler.FindByCuentaContableID)
    router.Get("/gastoSubcategorias/categoria/{categoriaID}/activos", handler.GetActiveByCategoriaID)
    router.Get("/gastoSubcategoria/categoria/{categoriaID}/name/{name}", handler.GetByNameInCategoria)
    router.Get("/gastoSubcategoria/categoria/{categoriaID}/exists/{name}", handler.ExistsByNameInCategoria)
    router.Get("/gastoSubcategoria/{id}/with-joins", handler.GetByIDWithJoins)
}
