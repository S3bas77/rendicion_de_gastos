package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"
	kieexternal "GoTest/internal/modules/kieserver/infrastructure/externalapi"

	"github.com/go-chi/chi/v5"
	"github.com/streadway/amqp"
	"gorm.io/gorm"
)

func Routes(router chi.Router, db *gorm.DB, rabbitMQChannel *amqp.Channel, cfg *config.Config) {
	kieClient := kieexternal.NewProcessAndTaskDefinitionsServerAPIClient()
	processVariablesRepo := repository.NewProcessVariableRepository(db)
	processVariablesService := usecase.NewSyncProcessVariablesService(processVariablesRepo, kieClient)
	processVariablesRepoHandler := rest.NewSyncVariablesInputsOutputsHandler(processVariablesService, cfg)

	taskInputOutputRepo := repository.NewTaskInputOutputRepository(db)
	taskInputOutputService := usecase.NewSyncInputsOutputsTaskService(taskInputOutputRepo, kieClient)
	taskInputOutputHandler := rest.NewSyncTaskInputsOutputsHandler(taskInputOutputService, cfg)

	defitionsRepo := repository.NewFlowDefinitionRepository(db)
	definitionService := usecase.NewOperacionesService(defitionsRepo)
	_ = definitionService.AutoMigrate()

	definitionHandler := rest.NewFlowDefinitionHandler(definitionService)

	router.Get("/process/variables/sync", processVariablesRepoHandler.GetAllVariables)
	router.Get("/process/variables", processVariablesRepoHandler.GetVariableByProcessId)
	router.Put("/variables/update/all", processVariablesRepoHandler.UpdateAllVariables)
	router.Put("/variables/update", processVariablesRepoHandler.UpdateVariable)

	router.Get("/task/input_output/sync", taskInputOutputHandler.GetAllInputsOutputs)
	router.Get("/task/output", taskInputOutputHandler.GetInputsOutputsByProcessId)
	router.Put("/task/input_output/update", taskInputOutputHandler.UpdateInputsOutputs)

	router.Post("/definitions", definitionHandler.Crear)
	router.Put("/definitions", definitionHandler.Actualizar)
	router.Get("/definitions", definitionHandler.ObtenerTodos)
	router.Get("/definitions/{id}", definitionHandler.ObtenerPorID)

}
