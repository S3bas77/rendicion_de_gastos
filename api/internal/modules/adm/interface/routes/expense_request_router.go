package routes

import (
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/adm/interface/rest"
	mastersapplication "GoTest/internal/modules/masters/application/usecase"
	masterrepo "GoTest/internal/modules/masters/infrastructure/repository"
	repositoryMasters "GoTest/internal/modules/masters/infrastructure/repository"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func RequestRoutes(router chi.Router, db *gorm.DB) {
	repositoryCodeForm := repository.NewCodigoFormRepository(db)
	repositoryStatusRequests := repositoryMasters.NewStatusRequestRepository(db)
	respositoryFlowDefinitions := repository.NewFlowDefinitionRepository(db)
	repositoryEventRequest := repository.NewRequestEventsRepository(db)
	userPort := repository.NewUsuarioRepository(db)
	employePort := masterrepo.NewEmployeeRepository(db)
	customerPort := masterrepo.NewSapCustomerRepository(db)
	accountBank := masterrepo.NewBankAccountRepositoryPG(db)

	repository := repository.NewRequestRepository(db)
	service := usecase.NewRequestService(repository, repositoryEventRequest, repositoryCodeForm, repositoryStatusRequests, respositoryFlowDefinitions, userPort, employePort, customerPort, accountBank)

	desembolsoRepository := repositoryMasters.NewExpenseDisbursementRepo(db)
	desembolsoService := mastersapplication.NewExpenseDisbursementService(desembolsoRepository)
	handler := rest.NewSolicitudHandler(service, desembolsoService)

	router.Route("/solicitudes", func(r chi.Router) {
		r.Post("/", handler.Create)
		r.Put("/{id}", handler.Update)
		r.Put("/map/{id}", handler.UpdateMap)
		r.Get("/", handler.GetAll)
		r.Get("/{id}", handler.GetByID)
		//r.Get("/validate/{id}", handler.ValidarSolicitud)
		r.Get("/requestNumber/{requestNumber}", handler.GetByRequestNumber)
		r.Get("/grupo", handler.GetByGroup)
		r.Get("/owner", handler.GetByOwner)
		r.Get("/asigned", handler.GetAsignation)
		r.Get("/requestNumber/{requestNumber}", handler.GetByRequestNumber)
		r.Get("/all", handler.GetAllExpenseRequestsPaginated)
		r.Delete("/delete/{id}", handler.Delete)
	})
}
