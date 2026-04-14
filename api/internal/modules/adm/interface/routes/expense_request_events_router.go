package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ExpenseRequestEventsRoutes(router chi.Router, db *gorm.DB, cfg *config.Config) {
	repositoryEventRequest := repository.NewRequestEventsRepository(db)
	service := usecase.NewRequestEventsService(repositoryEventRequest)
	handler := rest.NewExpenseRequestEventHandler(service, cfg)

	router.Route("/expenseRequestEvent", func(r chi.Router) {
		r.Post("/", handler.Create)
		r.Put("/{id}", handler.Update)
		r.Get("/{id}", handler.GetByID)
		r.Get("/all", handler.GetAllExpenseRequestsEventPaginated)
		r.Get("/pending/{requestNumber}", handler.GetPendingByRequest)
		r.Put("/{id}/presentation", handler.UpdatePresentation)

	})
}
