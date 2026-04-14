package routes

import (
    "GoTest/internal/config"
    "GoTest/internal/modules/gastos/application/usecase"
    "GoTest/internal/modules/gastos/infrastructure/repository"
    "GoTest/internal/modules/gastos/interface/rest"

    "github.com/go-chi/chi/v5"
    "gorm.io/gorm"
)

func CuentaContableRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
    repo := repository.NewCuentaContableRepository(db)
    service := usecase.NewCuentaContableService(repo)
    handler := rest.NewCuentaContableHandler(service, cfg)

    // CRUD básico
    router.Get("/cuentaContables", handler.Listar)
    router.Post("/cuentaContable", handler.Create)
    router.Get("/cuentaContable/{id}", handler.GetByID)
    router.Put("/cuentaContable/{id}", handler.Update)
    router.Delete("/cuentaContable/{id}", handler.Delete)

    // Extras por código
    router.Get("/cuentaContable/code/{code}", handler.GetByCode)
    router.Get("/cuentaContable/exists/{code}", handler.ExistsByCode)
}
