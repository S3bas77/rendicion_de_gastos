package routes

import (
	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	persistence "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/masters/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func BankAccountRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	repo := persistence.NewBankAccountRepositoryPG(db)
	svc := application.NewBankAccountService(repo)
	h := rest.NewBankAccountHandler(svc)

	// Rutas relacionadas con cuentas bancarias
	router.Route("/bank-accounts", func(r chi.Router) {
		r.Post("/", h.Create)       // Crear cuenta bancaria
		r.Get("/", h.GetAll)        // Obtener todas las cuentas bancarias
		r.Get("/{id}", h.GetByID)   // Obtener cuenta bancaria por ID
		r.Put("/{id}", h.Update)    // Actualizar cuenta bancaria
		r.Delete("/{id}", h.Delete) // Eliminar cuenta bancaria
	})
}
