package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func ViewsRoutes(router chi.Router, db *gorm.DB, cfg *config.Config) {
	repository := repository.NewViewRepository(db)
	application := usecase.NewViewService(repository)
	handler := rest.NewViewsHandler(application, cfg)

	router.Get("/views/business-partners", handler.GetBusinessPartners)
	router.Get("/views/business-partners/paginado", handler.GetAll)
}
