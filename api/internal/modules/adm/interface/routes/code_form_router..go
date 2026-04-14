package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func CodeFormRoutes(router chi.Router, db *gorm.DB, cfg *config.Config) {
	repoParams := repository.NewParametrosRepository(db)
	repository := repository.NewCodigoFormRepository(db)
	application := usecase.NewCodeFormService(repository, repoParams)
	handler := rest.NewCodeFormHandler(application, cfg)

	router.Get("/code/{formType}", handler.GetSecuence)

}
