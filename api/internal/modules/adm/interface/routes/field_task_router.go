package routes

import (
	"GoTest/internal/config"

	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	rest "GoTest/internal/modules/adm/interface/rest"
	kieexternal "GoTest/internal/modules/kieserver/infrastructure/externalapi"

	"github.com/go-chi/chi/v5"

	"gorm.io/gorm"
)

func FieldTaskRoutes(router chi.Router, db *gorm.DB, cfg *config.Config) {
	kieClient := kieexternal.NewProcessInstancesServerAPIClient()
	processVariablesRepo := repository.NewProcessVariableRepository(db)
	taskService := usecase.NewFieldTaskService(kieClient, processVariablesRepo)
	taskHandler := rest.NewFieldTaskHandler(taskService)

	router.Get("/field/task", taskHandler.GetFieldTask)
}
