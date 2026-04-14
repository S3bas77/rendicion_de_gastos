package usecase

// Compare this snippet from internal/modules/adm/domain/models/user.go:
// package models
import (
	"GoTest/internal/ctxkeys"
	"GoTest/internal/logger"
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/modules/adm/domain/states"
	masterport "GoTest/internal/modules/masters/domain/ports"
	portsMasters "GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"
	"time"
)

type RequestService struct {
	port               ports.RequestPort
	portEvent          ports.RequestEventsPort
	portCodeFrom       ports.CodeFormPort
	portStatusRequest  portsMasters.StatusRequestPort
	portFlowDefinition ports.FlowDefinitionPort
	userPort           ports.UsuarioPort
	employePort        masterport.EmployeePort
	clientePort        masterport.SapCustomerPort
	bankAccount        masterport.BankAccountRepository
}

func NewRequestService(port ports.RequestPort, portEvent ports.RequestEventsPort, portCodeFrom ports.CodeFormPort, portStatusRequest portsMasters.StatusRequestPort, portFlowDefinition ports.FlowDefinitionPort, userPort ports.UsuarioPort, employePort masterport.EmployeePort, clientePort masterport.SapCustomerPort, bankAccount masterport.BankAccountRepository) *RequestService {
	return &RequestService{port: port, portEvent: portEvent, portCodeFrom: portCodeFrom, portStatusRequest: portStatusRequest, portFlowDefinition: portFlowDefinition, userPort: userPort, employePort: employePort, clientePort: clientePort, bankAccount: bankAccount}
}

func (s *RequestService) Create(model *models.ExpenseRequest, codeMod string) utils.Errors {

	if model == nil {
		log.Println("ERROR: "+fmt.Sprintf("%s-%s", "Model", "Solicitud"), "model cannot be nil")
		return utils.Errors{ErrorApp: true, Status: 400, Message: "model cannot be nil"}
	}

	flowDefinition, err := s.portFlowDefinition.GetByCodeMod(codeMod)

	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Modulo de gastos no encontrado para la solicitud", Description: err.Error()}
	}

	statusId, err := s.portStatusRequest.GetByOrder("EDITING")
	if err != nil {
		return utils.Errors{ErrorApp: true, Status: 400, Message: "Estado EDITING para registro no encontrado", Description: err.Error()}
	}
	log.Println("statusId", statusId)

	model.JBPMContainerId = &flowDefinition.ContainerID
	model.JBPMDefinitionId = &flowDefinition.ProcessID

	now := time.Now()
	model.RegisterDate = &now
	/* codForm := fmt.Sprintf("%s-%06d", formType, seq)
	   model.RequestNumber = &codForm*/
	zero := 0
	model.JBPMProcessId = &zero
	model.JBPMTaskId = &zero
	group := 2 // Grupo solicitantes
	model.GroupID = &group
	model.Status = "A"
	/* var title = ""
	if model.ExpenseType == "Reembolsable" {
		filtros := []filter.FieldSearch{
			{Field: "id", Value: uint(*model.ClientID), Type: filter.Integer, Operator: "eq"},
		}
		cliente, err := s.clientePort.GetCustomer(context.Background(), filtros)
		if err != nil {
			log.Println("ERROR: "+fmt.Sprintf("%s-%s", "Create", "Solicitud"), err.Error())
			return utils.Errors{ErrorApp: true, Status: 500, Message: err.Error()}
		}
		title = cliente.CustomerName+ " - " + *model.Title
	}else{
		idEmp := model.EmployeeID
		employee, err := s.employePort.GetByID(uint(idEmp))
		if err != nil {
			log.Println("ERROR: "+fmt.Sprintf("%s-%s", "Create", "Solicitud"), err.Error())
			return utils.Errors{ErrorApp: true, Status: 500, Message: err.Error()}
		}
		title = employee.FullName + " - " + *model.Title
	}
	model.Title = &title */

	accountBanc, errs := s.bankAccount.GetDefaultAccountForUnit(model.BusinessUnitID)
	if errs != nil {
		log.Println("ERROR: "+fmt.Sprintf("%s-%s", "Create", "Solicitud"), errs.Error())
		return utils.Errors{ErrorApp: true, Status: 500, Message: errs.Error()}
	} else {
		model.BusinessUnitBankAccount = accountBanc
	}

	errs = s.port.Create(model)
	if errs != nil {
		log.Println("ERROR: "+fmt.Sprintf("%s-%s", "Create", "Solicitud"), errs.Error())
		return utils.Errors{ErrorApp: true, Status: 500, Message: errs.Error()}
	}

	/*Crear tarea con tarea 0*/
	var teskEvent = &models.ExpenseRequestEvents{
		RequestNumber:   model.RequestNumber,
		RequestStatusId: int(statusId.ID),
		//UserAction:        *model.UserCreated,
		CreatedDate:       now,
		StartDate:         &now,
		GroupId:           group,
		UsuarioAsignadoID: int(model.UsuarioAsignadoID),
	}
	errs = s.portEvent.Create(teskEvent)
	if errs != nil {
		log.Println("ERROR: "+fmt.Sprintf("%s-%s", "Create", "Solicitud"), "Error al crear la tarea en la base de datos: "+errs.Error())
		return utils.Errors{Description: "Error al crear la tarea en la base de datos" + errs.Error(), Message: "err"}
	}

	return utils.Errors{}
}

func (s *RequestService) UpdateByID(model *models.ExpenseRequest) utils.Errors {
	errs := s.port.UpdateByID(model)
	if errs != nil {
		return utils.Errors{ErrorApp: true, Status: 500, Message: "Error al actualizar la solicitud", Description: errs.Error()}
	}

	return utils.Errors{}
}
func (s *RequestService) UpdateStatusDelete(id int) utils.Errors {
	request, errReq := s.port.GetByID(uint(id))
	if errReq != nil {
		return utils.Errors{ErrorApp: true, Status: 500, Message: "Error al eliminar", Description: "Solicitud no encontrada para eliminación"}
	}
	event, err := s.portEvent.GetPendingByRequestNumber(request.RequestNumber)
	if err != nil {
		log.Println("Error1:")
		return utils.Errors{ErrorApp: true, Status: 500, Message: "Error al eliminar", Description: "Error al intentar encontrar la solicitud"}
	}

	statusID := uint(9)
	if event != nil {
		event.RequestStatusId = int(*request.RequestStatusID)
		event.TaskName = "Solicitud cancelada"
		event.ActionEvent = "Canceled"
		event.RequestStatusId = int(statusID)
		now := time.Now()
		event.EndDate = &now
		errUp := s.portEvent.Update(event)

		if errUp != nil {
			return utils.Errors{ErrorApp: true, Status: 500, Message: "Error al eliminar", Description: "Error al eliminar la solicitud"}
		}

		request.RequestStatusID = &statusID
		request.TaskName = "Solicitud cancelada"
		stateStr := states.STATE_ABORTED.String()
		request.JBPMInstanceState = &stateStr
		request.DueDate = &now
		errs := s.port.UpdateByID(request)
		if errs != nil {
			return utils.Errors{ErrorApp: true, Status: 500, Message: "Error al eliminar la solicitud", Description: errs.Error()}
		}
	}

	return utils.Errors{}
}

func (s *RequestService) UpdateByIDMap(model *models.ExpenseRequest, dataTask map[string]interface{}) utils.Errors {
	_, errs := s.port.UpdateRequestID(model, dataTask)
	if errs != nil {
		return utils.Errors{ErrorApp: true, Status: 500, Message: "Error al actualizar la solicitud", Description: errs.Error()}
	}

	return utils.Errors{}
}

func (s *RequestService) GetAll(page int, pageSize int, tipoSolicitud string) (dto.PagedResponse[models.ExpenseRequest], utils.Errors) {
	solicitudes, total, err := s.port.GetAll(page, pageSize, tipoSolicitud)
	if err != nil {
		return dto.PagedResponse[models.ExpenseRequest]{}, utils.Errors{Message: err.Error()}
	}
	var expenses []dto.ExpenseResponseDto
	for _, value := range solicitudes {
		expenses = append(expenses, modelToDto(&value))

	}

	return dto.PagedResponse[models.ExpenseRequest]{Data: solicitudes, TotalRecords: total, Page: page, PageSize: pageSize}, utils.Errors{}
}
func (s *RequestService) GetByID(id uint) (*models.ExpenseRequest, error) {
	logger.Log.Info("Inicio GetByID ExpenseRequest Service")
	// Obtener la solicitud por ID
	row, err := s.port.GetByID(id)
	if err != nil {
		log.Printf("Error al obtener ExpenseRequest con ID %d: %v", id, err)
		return nil, err
	}

	// Si no hay resultado, devolver nil sin error
	if row == nil {
		log.Printf("ExpenseRequest con ID %d no encontrado", id)
		return nil, nil
	}

	// Verificar que JBPMTaskId y RequestNumber existan para buscar eventos relacionados
	if row.JBPMTaskId != nil && row.RequestNumber != "" {
		filtros := []filter.FieldSearch{
			{Field: "request_number", Value: row.RequestNumber, Type: filter.String, Operator: "eq"},
		}
		eventos, _, err := s.portEvent.ListAll(context.Background(), filtros, filter.Pagination{PageSize: 100, SortBy: "id", SortDesc: true})
		if err != nil {
			log.Printf("Error al obtener evento para taskID %d y requestNumber %s: %v", *row.JBPMTaskId, row.RequestNumber, err)
			//return nil, err
			return row, nil
		}
		// Asignar el evento relacionado
		row.ExpenseRequestEvents = eventos
	}

	return row, nil
}

func (s *RequestService) GetByGroup(groupId int, tipoSolicitud string, page int, pageSize int) (dto.PagedResponse[models.ExpenseRequest], utils.Errors) {
	solicitudes, total, err := s.port.GetByGroup(groupId, tipoSolicitud, page, pageSize)
	if err != nil {
		return dto.PagedResponse[models.ExpenseRequest]{}, utils.Errors{Message: err.Error()}
	}

	var expenses []dto.ExpenseResponseDto
	for _, value := range solicitudes {
		expenses = append(expenses, modelToDto(&value))

	}

	return dto.PagedResponse[models.ExpenseRequest]{Data: solicitudes, TotalRecords: total, Page: page, PageSize: pageSize}, utils.Errors{}
}

func (s *RequestService) GetByOwner(owner string, tipoSolicitud string, page int, pageSize int) (dto.PagedResponse[models.ExpenseRequest], utils.Errors) {
	solicitudes, total, err := s.port.GetByOwner(owner, tipoSolicitud, page, pageSize)
	if err != nil {
		return dto.PagedResponse[models.ExpenseRequest]{}, utils.Errors{Message: err.Error()}
	}

	var expenses []dto.ExpenseResponseDto
	for _, value := range solicitudes {
		expenses = append(expenses, modelToDto(&value))

	}

	return dto.PagedResponse[models.ExpenseRequest]{Data: solicitudes, TotalRecords: total, Page: page, PageSize: pageSize}, utils.Errors{}
}

func (s *RequestService) GetByRequestNumber(id string) (*models.ExpenseRequest, error) {
	return s.port.GetByRequestNumber(id)
}

func (s *RequestService) GetAsignation(statusId int, userAsigned string, tipoSolicitud string, page int, pageSize int) (dto.PagedResponse[models.ExpenseRequest], utils.Errors) {
	solicitudes, total, err := s.port.GetAsignation(statusId, userAsigned, tipoSolicitud, page, pageSize)
	if err != nil {
		return dto.PagedResponse[models.ExpenseRequest]{}, utils.Errors{Message: err.Error()}
	}

	var expenses []dto.ExpenseResponseDto
	for _, value := range solicitudes {
		expenses = append(expenses, modelToDto(&value))

	}

	return dto.PagedResponse[models.ExpenseRequest]{Data: solicitudes, TotalRecords: total, Page: page, PageSize: pageSize}, utils.Errors{}
}

func (s *RequestService) AutoMigrate() error {
	return s.port.AutoMigrate()
}

func modelToDto(model *models.ExpenseRequest) dto.ExpenseResponseDto {
	expenseDto := dto.ExpenseResponseDto{
		ID:            model.ID,
		RequestNumber: model.RequestNumber,
		RegisterDate:  model.RegisterDate,
		NameProject:   "",
		CodeProject:   "",
		Title:         *model.Title,
		Amount:        &model.Amount,
		//Owner:         model.Owner,
		//AsignedTo:     model.AsignedTo,
		Expense_type: model.ExpenseType,
		TaskId: func() int {
			if model.JBPMTaskId != nil {
				return *model.JBPMTaskId
			}
			return 0
		}(),
		RequestStatusID: *model.RequestStatusID,
		Priority:        *model.Priority.Level,
	}

	if model.RequestStatus != nil {
		expenseDto.RequestStatus = model.RequestStatus.Descripcion
	}
	/* 	if model.BusinessPartners != nil {
	   	expenseDto.BusinessPartner = model.BusinessPartners.BusinessName
	   } */
	return expenseDto
}

func (s *RequestService) ListAll(
	ctx context.Context,
	filters []filter.FieldSearch,
	pagination filter.Pagination,
) (dto.PagedResponse[models.ExpenseRequest], error) {

	// 1) Modificar filtros y resolver groupName (ahora usando ctx)
	newFilters, groupName := s.modifyFilters(ctx, filters)

	// 2) Traer base paginada desde el puerto (repo)
	solicitudesPtr, total, err := s.port.ListAll(ctx, newFilters, groupName, pagination)
	if err != nil {
		return dto.PagedResponse[models.ExpenseRequest]{}, fmt.Errorf("error al obtener solicitudes: %w", err)
	}

	// 3) Pasar de []*T a []T
	solicitudes := make([]models.ExpenseRequest, 0, len(solicitudesPtr))
	requestNumbers := make(map[string]struct{}, len(solicitudesPtr))
	for _, ptr := range solicitudesPtr {
		if ptr == nil {
			continue
		}
		solicitudes = append(solicitudes, *ptr)
		if ptr.RequestNumber != "" {
			requestNumbers[ptr.RequestNumber] = struct{}{}
		}
	}

	// 4) Enriquecimiento: eventos por solicitud
	if len(requestNumbers) > 0 {
		evFilters := make([]filter.FieldSearch, 0, len(requestNumbers))
		for rn := range requestNumbers {
			evFilters = append(evFilters, filter.FieldSearch{
				Field:    "request_number",
				Value:    rn,
				Type:     filter.String,
				Operator: filter.OpEQ,
			})
		}

		eventos, _, err := s.portEvent.ListAll(ctx, evFilters, filter.Pagination{
			Page:     1,
			PageSize: len(requestNumbers) * 50,
			SortBy:   "id",
			SortDesc: true,
		})
		if err != nil {
			log.Printf("[ListAll] warning: no se pudieron cargar eventos: %v", err)
		} else {
			byRN := make(map[string][]*models.ExpenseRequestEvents, len(requestNumbers))
			lastOpenByRN := make(map[string]*models.ExpenseRequestEvents, len(requestNumbers))

			for _, ev := range eventos {
				if ev == nil || ev.RequestNumber == "" {
					continue
				}
				rn := ev.RequestNumber
				byRN[rn] = append(byRN[rn], ev)
				if ev.EndDate == nil && ev.ID != 0 {
					if curr, ok := lastOpenByRN[rn]; !ok || ev.ID > curr.ID {
						lastOpenByRN[rn] = ev
					}
				}
			}

			for i := range solicitudes {
				rn := solicitudes[i].RequestNumber
				if rn == "" {
					continue
				}
				if slice, ok := byRN[rn]; ok {
					solicitudes[i].ExpenseRequestEvents = slice
					if last := lastOpenByRN[rn]; last != nil {
						solicitudes[i].ExpenseRequestEvent = last
					}
				}
			}
		}
	}

	// 5) Respuesta paginada
	return dto.PagedResponse[models.ExpenseRequest]{
		Data:         solicitudes,
		TotalRecords: total,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}

func resolveGroupName(user *models.Usuario) string {
	if user == nil || len(user.UsuarioGrupo) == 0 {
		return ""
	}

	hasAdmin := false
	var firstNonEmpty string

	for _, ug := range user.UsuarioGrupo {
		if ug.Grupo.Nombre == "" {
			continue
		}
		name := strings.TrimSpace(ug.Grupo.Nombre)

		if firstNonEmpty == "" {
			firstNonEmpty = name
		}
		if name == "GRUPO_ADMIN" {
			hasAdmin = true
		}
	}

	if hasAdmin {
		return "GRUPO_ADMIN"
	}
	return firstNonEmpty
}

// modifyFilters removes filters for "usuario_owner_id" and "usuario_asignado_id" if their value is "1"
// modifyFilters ahora:
// - NO toca los filtros originales (los devuelve tal cual vienen).
// - SOLO resuelve groupName usando el usuario de EventsFilterFrom(ctx), si existe.
func (s *RequestService) modifyFilters(
	ctx context.Context,
	filters []filter.FieldSearch,
) ([]filter.FieldSearch, string) {

	result := filters
	groupName := ""

	// 1) Intentar sacar el userID del contexto (si ya usas ctxkeys.WithUserID)
	if uid, ok := ctxkeys.UserID(ctx); ok && uid > 0 {
		user, err := s.userPort.GetByID(uint(uid))
		if err != nil {
			return result, groupName
		}
		groupName = resolveGroupName(user)
		return result, groupName
	}

	// 2) Intentar con EventsFilterFrom(ctx)
	if ef, ok := utils.EventsFilterFrom(ctx); ok && ef != nil && ef.UsuarioAsignadoID != nil {
		userID := int(*ef.UsuarioAsignadoID)
		if userID > 0 {
			user, err := s.userPort.GetByID(uint(userID))
			if err != nil {

				return result, groupName
			}
			groupName = resolveGroupName(user)

			return result, groupName
		}
	}

	// 3) Fallback: usar usuario_asignado_id de query o filtros
	var userID int

	// 3.1) Desde query-string (?usuario_asignado_id=...)
	if n, ok := utils.QueryInt(ctx, "usuario_asignado_id"); ok && n > 0 {
		userID = n

	}

	// 3.2) Desde filtros (usuario_asignado_id / usuario_owner_id)
	if userID == 0 {
		for _, f := range filters {
			if !strings.EqualFold(f.Field, "usuario_asignado_id") &&
				!strings.EqualFold(f.Field, "usuario_owner_id") {
				continue
			}

			switch v := f.Value.(type) {
			case int:
				userID = v
			case int32:
				userID = int(v)
			case int64:
				userID = int(v)
			case float64:
				userID = int(v)
			case string:
				if n, err := strconv.Atoi(strings.TrimSpace(v)); err == nil {
					userID = n
				}
			}

			if userID > 0 {
				break
			}
		}
	}

	if userID <= 0 {

		return result, groupName
	}

	// 3.3) Resolver usuario y grupos
	userAsigned, err := s.userPort.GetByID(uint(userID))
	if err != nil {

		return result, groupName
	}

	groupName = resolveGroupName(userAsigned)


	return result, groupName
}
