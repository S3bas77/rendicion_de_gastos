package usecase

import (
	"GoTest/internal/config"
	"GoTest/internal/logger"
	emailtpl "GoTest/internal/utils/email"
	"GoTest/internal/utils/filter"
	"context"
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/sirupsen/logrus"

	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/modules/adm/domain/states"
	"GoTest/internal/modules/adm/infrastructure/repository"
	masterport "GoTest/internal/modules/masters/domain/ports"
	masterrepo "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/utils"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
)

type FlowRequestService struct {
	port                  ports.FlowRequestPort
	requestPort           ports.RequestPort
	requestEventPort      ports.RequestEventsPort
	groupPort             ports.GrupoPort
	statusPort            masterport.StatusRequestPort
	userPort              ports.UsuarioPort
	employePort           masterport.EmployeePort
	clientePort           masterport.SapCustomerPort
	rulesPort             ports.ExpenseAssignmentRulePort
	UsuarioGrupoPort      ports.UsuarioGrupoPort
	BankAccountRepository masterport.BankAccountRepository
	ParametrosPort        ports.ParametrosPort
	EmailSvc              EmailService // 👈 usa tu interfaz (SMTPEmailService cumple)
	ConfigProv            ports.RedisConfigProvider
	Config                *config.Config
}

func NewFlowRequestService(port ports.FlowRequestPort, email EmailService, redis ports.RedisConfigProvider, configuracion *config.Config) *FlowRequestService {
	requestPort := repository.NewRequestRepository(config.DB)
	requestEventPort := repository.NewRequestEventsRepository(config.DB)
	groupPort := repository.NewGrupoRepository(config.DB)
	statuRepo := masterrepo.NewStatusRequestRepository(config.DB)
	userPort := repository.NewUsuarioRepository(config.DB)
	employePort := masterrepo.NewEmployeeRepository(config.DB)
	clientePort := masterrepo.NewSapCustomerRepository(config.DB)
	rulesPort := repository.NewExpenseAssignmentRuleRepository(config.DB)
	UsuarioGrupoPort := repository.NewUsuarioGrupoRepository(config.DB)
	bankAccountRepository := masterrepo.NewBankAccountRepositoryPG(config.DB)
	parametrosPort := repository.NewParametrosRepository(config.DB)
	return &FlowRequestService{port: port, requestPort: requestPort, requestEventPort: requestEventPort, groupPort: groupPort, statusPort: statuRepo, userPort: userPort, employePort: employePort, clientePort: clientePort, rulesPort: rulesPort, UsuarioGrupoPort: UsuarioGrupoPort, BankAccountRepository: bankAccountRepository, ParametrosPort: parametrosPort, EmailSvc: email, ConfigProv: redis, Config: configuracion}
}

func (r *FlowRequestService) Start(ctx context.Context, correlationKey, apiKey string, params map[string]interface{}, flow_state, groupId int) (*models.ExpenseRequest, utils.Errors) {
	//Buscar solicitud de gastos por requestNumber
	requestResult, err := r.requestPort.GetByRequestNumber(correlationKey)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Solicitud no encontrada.", Description: err.Error()}
	}
	if requestResult.ExpenseType == "Reembolsable" {
		dataClient, errClient := r.clientePort.GetByID(uint(*requestResult.ClientID))
		if errClient != nil {
			logger.Error(ctx, fmt.Sprintf("Error al obtener datos del cliente: %d", requestResult.ClientID), err, logrus.Fields{
				"module": "flow_request_service",
				"func":   "Start",
				"id":     requestResult.ClientID,
			})
			return nil, utils.Errors{ErrorApp: true, Status: 400, Message: fmt.Sprintf("Error al obtener datos del cliente: %d", requestResult.ClientID)}
		}

		params["vpMoraCliente"] = dataClient.CfgMoraLimitDays
	}

	//validar si la solicitud ya inicio
	if *requestResult.JBPMTaskId != 0 {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "La Solicitud ya fue iniciada."}
	}
	validar, err := r.ValidarSolicitud(uint(requestResult.ID), nil)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Solicitud no validada.", Description: err.Error()}
	}

	if !validar.Valid {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Solicitud no validada.", Description: validar.Observations[0]}
	}

	// obtener estados de flujo de sistema de gastos
	currentStatus, err := r.statusPort.GetByOrder(requestResult.RequestStatus.Orden)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Estado no encontrado", Description: err.Error()}
	}
	params["vpCurrentState"] = requestResult.RequestStatus.Orden
	params["vpNextState"] = requestResult.RequestStatus.Next

	var cfg = r.ConfigProv
	get := func(key, def string) string {
		if cfg == nil {
			return def
		}
		v, _ := cfg.GetString(key)
		v = strings.TrimSpace(v)
		if v == "" {
			return def
		}
		return v
	}
	var expenseType = params["vpTipoGasto"].(string)
	if expenseType == "Reembolsable" {
		params["vpMontoPermitido"] = get("amount_limit_fc", "")
		//gasto acumulado por el cliente
		params["vpLimiteGasto"], _ = r.ObtenerGastoAcumulado(*requestResult.ClientID, "client_id")
		params["vpLimiteGastoCliente"] = requestResult.Client.CfgExpenseLimit
		//gasto acumulado por el empleado
		acumSol, _ := r.ObtenerGastoAcumulado(requestResult.EmployeeID, "employee_id")
		amountRequested := params["vpMontoSolicitado"].(float64)
		params["vpMontoAcumSol"] = acumSol + amountRequested
		params["vpLimiteGastoSol"] = requestResult.Employee.CfgExpenseLimit
	}
	if expenseType == "NoReembolsable" {
		params["vpMontoPermitido"] = get("amount_limit_fi", "")
	}

	// incia instancia en JBPM
	processInstanceId, err := r.port.StartRequest(*requestResult.JBPMContainerId, *requestResult.JBPMDefinitionId, correlationKey, apiKey, params)

	if processInstanceId == 0 || err != nil {
		if strings.Contains(err.Error(), "Unauthorized") {
			return nil, utils.Errors{ErrorApp: true, Status: 401, Message: "Usuario (" + apiKey + ") no autorizado", Description: err.Error()}
		}
		if strings.Contains(err.Error(), "Conflict") {
			return nil, utils.Errors{ErrorApp: true, Status: 409, Message: err.Error(), Description: ""}
		}
		if strings.Contains(err.Error(), "CorrelationPropertyInfo") && strings.Contains(err.Error(), "already exists") {
			return nil, utils.Errors{Description: "Id de Solicitud " + correlationKey + " ya existe en ejecucion", ErrorApp: true, Status: 400, Message: "ERROR"}
		}
		return nil, utils.Errors{Description: "Error al iniciar la instancia" + err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}
	// obtener tarea actual desde JBPM
	task, errTaskId := r.getInstanceData(processInstanceId, *requestResult.JBPMContainerId, apiKey)
	if errTaskId.Message == "ERROR" {
		log.Println("getInstanceData ERROR: ", errTaskId)
		return nil, utils.Errors{Description: errTaskId.Message, ErrorApp: true, Status: 400, Message: "ERROR"}
	}
	taskInstanceId := task["taskId"].(int)
	log.Println(" 1taskId: ", taskInstanceId)

	// Se actualiza la tarea en JBPM a iniciada
	err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", taskInstanceId), string(states.TaskStarted), apiKey, "", nil)
	if err != nil {
		log.Println("UpdateTask ERROR: ", err)
		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}

	// Se optiene el estado siguiente para actualizar la tarea
	currentStatus, err = r.statusPort.GetByOrder(task["vpNextState"].(string))
	if err != nil {
		log.Println("GetByOrder ERROR: ", err)
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Estado " + task["vpNextState"].(string) + " para registro no encontrado", Description: err.Error()}
	}
	var paramsTask = make(map[string]interface{})
	paramsTask["frmCurrentState"] = currentStatus.Orden
	paramsTask["frmNextState"] = currentStatus.Next

	var requestBody io.Reader

	jsonData, err := json.Marshal(paramsTask)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
	}
	requestBody = bytes.NewBuffer(jsonData)

	// Se actualiza la tarea en JBPM a completada
	err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", taskInstanceId), string(states.TaskCompleted), apiKey, "", requestBody)
	if err != nil {
		log.Println(" UpdateTask ERROR: ", err)
		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}

	//Obtener datos del Owner
	owner, err := r.userPort.GetByID(requestResult.UsuarioOwnerID)
	if err != nil {
		return nil, utils.Errors{Description: "Error al obtener el owner" + err.Error(), ErrorApp: true, Status: 400}
	}

	//start
	_, utilError := r.updateRequest(owner, *requestResult, processInstanceId, task, owner.Username, string(states.TaskCompleted), requestResult.GroupID)

	if utilError.ErrorApp {
		return nil, utilError
	}
	return r.AsignarTask(*requestResult, processInstanceId, owner.Username, requestBody)
}

// ultimo paso asignar tarea reclamed
func (r *FlowRequestService) AsignarTask(solicitud models.ExpenseRequest, processInstanceId int, user string, requestBody io.Reader) (*models.ExpenseRequest, utils.Errors) {

	//Obtencion Validacion
	validar, err := r.ValidarSolicitud(uint(solicitud.ID), nil)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Solicitud no validada.", Description: err.Error()}
	}
	//Obtencion Solicitud desde Bd(solo para obtener la tarea actualizada)
	requestResult, err := r.requestPort.GetByRequestNumber(solicitud.RequestNumber)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Solicitud no encontrada.", Description: err.Error()}
	}
	//actualizar tarea a nivel de bd approbed
	_, err = r.requestEventPort.UpdateByTaskId(*requestResult.JBPMTaskId, requestResult.RequestNumber, string(states.TaskCompleted))
	if err != nil {
		return nil, utils.Errors{Description: "Error al actualizar el evento" + err.Error(), ErrorApp: true, Status: 400}
	}

	log.Println("segunda llamada JBPM")

	//obtener solicitud de jbpm
	task2, errTaskId1 := r.getInstanceData(processInstanceId, *requestResult.JBPMContainerId, user)
	if errTaskId1.Message == "ERROR" {
		return nil, utils.Errors{Description: errTaskId1.Message, ErrorApp: true, Status: 400}
	}

	estado := task2["requestStatus"].(int)
	//si es estado 1 el flujo sigue activo
	if estado != 1 {

		///	return &solicitud, utils.Errors{}

		//asignar task
		return r.updateRequest(&solicitud.UsuarioOwner, solicitud, processInstanceId, task2, user, string(states.TaskCompleted), solicitud.GroupID)
	}

	//tarea
	taskName := task2["taskName"].(string)
	//obtener aprobador
	aprobador, grupo, err := r.ObtenerAprobadorPorTaskName(taskName, validar, *requestResult)
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Tarea no validada.", Description: err.Error()}
	}
	log.Printf("Grupo de la tarea: Nombre: %s, ID: %d\n", grupo.Nombre, grupo.ID)

	user = aprobador.NombreCompleto
	taskInstanceId := task2["taskId"].(int)
	// Se actualiza campos en base de datos solicitud de gastos
	task2["asignedTo"] = user

	//volver a llamar,para reclamar la tarea en jbpm
	log.Println("Reclamar Tarea")
	err = r.port.UpdateTask(*solicitud.JBPMContainerId, fmt.Sprintf("%d", taskInstanceId), string(states.TaskStarted), user, "", requestBody)
	if err != nil {
		return nil, utils.Errors{Description: "Error al actualizar el evento" + err.Error(), ErrorApp: true, Status: 400}
	}
	//Obtener instancia de JPPM(solicitud)
	task2, errTaskId2 := r.getInstanceData(processInstanceId, *solicitud.JBPMContainerId, user)
	if errTaskId2.Message == "ERROR" {
		return nil, utils.Errors{Description: errTaskId1.Message, ErrorApp: true, Status: 400}
	}
	//asignar task
	return r.updateRequest(aprobador, solicitud, processInstanceId, task2, user, string(states.TaskCompleted), &grupo.ID)
}

// completar tarea
func (r *FlowRequestService) UpdateTask(id uint64, apiKey, action string, variables map[string]interface{}, groupId int) (*models.ExpenseRequest, utils.Errors) {
	fmt.Printf("### UPDATE FLOW REQUEST: %s ..................................", strings.ToUpper(action))
	// Obtenr la solicitud de gastos por ID
	requestResult, err := r.requestPort.GetByID(uint(id))
	if err != nil {
		log.Println("Error al obtener la solicitud", err)
		return nil, utils.Errors{Description: "Error al obtener la solicitud", ErrorApp: true}
	}
	fmt.Printf("### UPDATE FLOW REQUEST: %d, REQUEST NUMBER: %s", id, requestResult.RequestNumber)

	approveDirection, errval := r.validateDirectionApprove(*requestResult)
	if errval.ErrorApp {
		return nil, errval
	}
	var isObserved = false
	//completado y observado
	if action == string(states.TaskCompleted) || action == string(states.Observed) {
		currentStatus, err := r.statusPort.GetByID(*requestResult.RequestStatusID)
		if err != nil {
			return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Estado no encontrado", Description: err.Error()}
		}
		if approveDirection {
			currentStatus.ID = *requestResult.RequestStatusID
			currentStatus.Next = "PENDING_APPROVAL"
		}
		if requestResult.TaskName == "Revision de la Solicitud de Anticipo" {
			currentStatus.ID = *requestResult.RequestStatusID
			currentStatus.Next = "PROCESSING_PAY"
		}
		if requestResult.TaskName == "Validar Rendicion de Gastos y Documentos" {
			currentStatus.ID = *requestResult.RequestStatusID
			currentStatus.Next = "REVIEW_REPORT"
		}
		if action == string(states.Observed) {
			//variables["vpStatusTask"] = string(states.Observed)
			variables["frmCurrentState"] = "OBSERVED"
			variables["frmStatusTask"] = string(states.Observed)
			variables["frmNextState"] = "OBSERVED"
			isObserved = true
		} else {
			log.Println("SOLICITUD--", *requestResult)
			variables["frmNextState"] = currentStatus.Next
			variables["frmStatusTask"] = string(states.Approved)
			variables["vpStatusTask"] = string(states.Approved)
			//vpFechaPresentacionMinima, vpFechaPresentacionMaxima, err := r.ObtenerFechaPresentacion(*requestResult)
			//Fecha maximas y minimas, comentadas enviar solo true, a decicion de solicitante
			//if err == nil {
			variables["vpFechaPresentacionMinima"] = true
			variables["vpFechaPresentacionMaxima"] = true
			//}

		}

		var requestBody io.Reader
		if variables != nil {
			jsonData, err := json.Marshal(variables)
			logrus.WithFields(logrus.Fields{"func": "UpdateTask", "variables": variables}).Info("Actualizando variables")
			if err != nil {
				return nil, utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
			}
			requestBody = bytes.NewBuffer(jsonData)
		}
		//actulaizar variables
		//	if action == string(states.Observed) {
		err = r.port.UpdateTaskVariables(*requestResult.JBPMContainerId, fmt.Sprintf("%d", *requestResult.JBPMProcessId), requestBody)
		if err != nil {
			log.Println("ERROR: ", err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}
		//}

		var requestBody2 io.Reader
		if variables != nil {
			jsonData, err := json.Marshal(variables)
			if err != nil {
				return nil, utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
			}
			requestBody2 = bytes.NewBuffer(jsonData)
		}

		fmt.Printf("### UPDATE REQUEST, NEW STATUS: %s, TO: %s", states.TaskCompleted, action)
		err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", *requestResult.JBPMTaskId), string(states.TaskCompleted), apiKey, "", requestBody2)
		if err != nil {
			log.Println("ERROR: ", err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}

	} else if action == string(states.Rejected) {

		variables["frmCurrentState"] = "REJECT"
		variables["vpStatusTask"] = string(states.Rejected)
		variables["frmNextState"] = "REJECT"

		var requestBody4 io.Reader
		if variables != nil {
			jsonData, err := json.Marshal(variables)
			logrus.WithFields(logrus.Fields{"func": "UpdateTask", "variables": variables}).Info("Actualizando variables")
			if err != nil {
				return nil, utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
			}
			requestBody4 = bytes.NewBuffer(jsonData)
		}
		//actulaizar variables
		//	if action == string(states.Observed) {
		err = r.port.UpdateTaskVariables(*requestResult.JBPMContainerId, fmt.Sprintf("%d", *requestResult.JBPMProcessId), requestBody4)
		if err != nil {
			log.Println("ERROR: ", err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}

		var requestBody3 io.Reader
		if variables != nil {
			jsonData, err := json.Marshal(variables)
			if err != nil {
				return nil, utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
			}
			requestBody3 = bytes.NewBuffer(jsonData)
		}
		// entran anulados y rechazados
		err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", *requestResult.JBPMTaskId), string(states.TaskCompleted), apiKey, "", requestBody3)
		if err != nil {
			log.Println("ERROR: ", err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}
	} else if action == string(states.TaskDelegated) {
		log.Println("3")
		// entran reasignaciones
		err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", requestResult.JBPMTaskId), string(states.TaskDelegated), apiKey, "", nil)
		if err != nil {
			log.Println("ERROR: ", err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}
	} else {
		log.Println("4")
		//Actualiza flujo en jbpm
		err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", *requestResult.JBPMTaskId), action, apiKey, "", nil)
		if err != nil {
			log.Println("ERROR: ", err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}
	}
	// Actualizar tarea del sistema
	_, err = r.requestEventPort.UpdateByTaskId(*requestResult.JBPMTaskId, requestResult.RequestNumber, action)
	if err != nil {
		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}
	var taskInstance = make(map[string]interface{})

	fmt.Printf("### GET INSTANCE DATE FROM JBPM")
	// obtener tarea actual desde JBPM
	taskInstance, errTaskId := r.getInstanceData(*requestResult.JBPMProcessId, *requestResult.JBPMContainerId, apiKey)

	if errTaskId.Message == "ERROR" {
		return nil, utils.Errors{Description: errTaskId.Description, ErrorApp: true, Status: 400, Message: "ERROR"}
	}
	fmt.Printf("### TASK INSTANCE: %+v", taskInstance)
	fmt.Printf("### TASK NAME %s", taskInstance["taskName"].(string))
	//cambiar a usuario designado (area/cliente,etc) a Modificar
	validacion, err := r.ValidarSolicitud(uint(requestResult.ID), nil)
	if err != nil {
		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}

	estado := taskInstance["requestStatus"].(int)
	if action == string(states.Rejected) {
		taskInstance["taskName"] = "Solicitud rechazada"
		estado = 1
		taskInstance["requestStatus"] = 1
	}
	//si es estado 1 el flujo sigue activo
	if estado == 1 {
		log.Println("5")
		// Se obtiene el grupo de la tarea
		usuario, grupo, err := r.ObtenerAprobadorPorTaskName(taskInstance["taskName"].(string), validacion, *requestResult)
		if err != nil {
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
		}
		logger.Log.Infof("Grupo de la tarea: Nombre: %s, ID: %d\n", grupo.Nombre, grupo.ID)
		//requestResult.RequestStatusID
		// Se actualiza campos en base de datos solicitud de gastos
		//return r.updateRequest(*usuario, *requestResult, *requestResult.JBPMProcessId, taskInstance, usuario.NombreCompleto, action, grupo.ID)
		//update  task
		if action == string(states.Rejected) {
			//variables["vpStatusTask"] = string(states.Observed)
			taskInstance["vpNextState"] = "REJECT"
		}
		if isObserved {
			taskInstance["jbpmInstanceStatesId"] = "EDIT"
		} else {
			taskInstance["jbpmInstanceStatesId"] = nil
		}

		response, utilError := r.updateRequest(usuario, *requestResult, *requestResult.JBPMProcessId, taskInstance, usuario.NombreCompleto, action, &grupo.ID)
		if utilError.ErrorApp {
			log.Println("6")
			return nil, utilError
		}
		//processInstanceId := taskInstance["taskId"].(int)
		//  return r.AsignarTask2(*requestResult, *requestResult.JBPMProcessId, usuario.NombreCompleto, nil)

		//Reclamar Tarea  en jbpm
		if action != string(states.Rejected) {
			nuevaTarea := taskInstance["taskId"].(int)
			err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", nuevaTarea), string(states.TaskStarted), apiKey, "", nil)
			if err != nil {
				log.Println("7")
				return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
			}
		}
		return response, utilError
	}

	taskInstance["taskId"] = *requestResult.JBPMTaskId

	return r.updateRequest(nil, *requestResult, *requestResult.JBPMProcessId, taskInstance, apiKey, action, nil)

}

func (r *FlowRequestService) UpdateTaskObserved(traceId string, id uint64, apiKey, action string, variables map[string]interface{}, groupId int) (*models.ExpenseRequest, utils.Errors) {
	logrus.WithFields(logrus.Fields{
		"func":   "UpdateTaskObserved",
		"accion": action,
	}).Info("INICIANDO TAREA OBSERVADA")

	requestResult, err := r.requestPort.GetByID(uint(id))
	if err != nil {
		log.Println("Error al obtener la solicitud", err)
		return nil, utils.Errors{Description: "Error al obtener la solicitud", ErrorApp: true}
	}
	//completado y observado
	if action == string(states.TaskCompleted) {
		currentStatus, err := r.statusPort.GetByID(*requestResult.RequestStatusID)
		if err != nil {
			return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Estado no encontrado", Description: err.Error()}
		}
		//logger.Log.Infof("SOLICITUD--", *requestResult)
		variables["frmNextState"] = currentStatus.Next
		variables["frmStatusTask"] = string(states.Approved)
		variables["vpStatusTask"] = string(states.Approved)
		//vpFechaPresentacionMinima, vpFechaPresentacionMaxima, err := r.ObtenerFechaPresentacion(*requestResult)
		//Fecha maximas y minimas, comentadas enviar solo true, a decicion de solicitante
		//if err == nil {
		variables["vpFechaPresentacionMinima"] = true
		variables["vpFechaPresentacionMaxima"] = true
		//}

		var requestBody io.Reader
		if variables != nil {
			jsonData, err := json.Marshal(variables)
			logrus.WithFields(logrus.Fields{"func": "UpdateTask", "variables": variables}).Info("Actualizando variables")
			if err != nil {
				return nil, utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
			}
			requestBody = bytes.NewBuffer(jsonData)
		}

		validacion, err := r.ValidarSolicitud(uint(requestResult.ID), nil)
		if err != nil {
			logger.Log.Infof("traceId %s,ERROR %s: ", traceId, err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
		}
		if !validacion.Valid {
			return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Solicitud no validada.", Description: validacion.Observations[0]}
		}

		//actulaizar variables
		//	if action == string(states.Observed) {
		err = r.port.UpdateTaskVariables(*requestResult.JBPMContainerId, fmt.Sprintf("%d", *requestResult.JBPMProcessId), requestBody)
		if err != nil {
			logger.Log.Infof("traceId %s,ERROR %s: ", traceId, err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}
		//}

		var requestBody2 io.Reader
		if variables != nil {
			jsonData, err := json.Marshal(variables)
			if err != nil {
				return nil, utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
			}
			requestBody2 = bytes.NewBuffer(jsonData)
		}

		logger.Log.Infof("### UPDATE REQUEST, NEW STATUS: %s, TO: %s", states.TaskCompleted, action)
		err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", *requestResult.JBPMTaskId), string(states.TaskCompleted), apiKey, "", requestBody2)
		if err != nil {
			logger.Log.Infof("traceId %s, ERROR %s: ", traceId, err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}

	} else {
		logger.Log.Infof("4")
		//Actualiza flujo en jbpm
		err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", *requestResult.JBPMTaskId), action, apiKey, "", nil)
		if err != nil {
			logger.Log.Infof("traceId %s,ERROR %s: ", traceId, err)
			return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
		}
	}
	// Actualizar tarea del sistema
	_, err = r.requestEventPort.UpdateByTaskId(*requestResult.JBPMTaskId, requestResult.RequestNumber, action)
	if err != nil {
		logger.Log.Infof("traceId %s,ERROR %s: ", traceId, err)
		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}
	var taskInstance = make(map[string]interface{})

	logger.Log.Infof("### GET INSTANCE DATE FROM JBPM")
	// obtener tarea actual desde JBPM
	taskInstance, errTaskId := r.getInstanceData(*requestResult.JBPMProcessId, *requestResult.JBPMContainerId, apiKey)

	if errTaskId.Message == "ERROR" {
		logger.Log.Infof("traceId %s,ERROR %s: ", traceId, errTaskId.Message)
		return nil, utils.Errors{Description: errTaskId.Description, ErrorApp: true, Status: 400, Message: "ERROR"}
	}
	//iniciar la siguiente tarea
	/* 	err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", taskInstance["taskId"]), string(states.TaskStarted), apiKey, "", nil)
	   	if err != nil {
	   		logger.Log.Infof("traceId %s, ERROR %s: ", traceId, err)
	   		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
	   	}
	   	logger.Log.Infof("TRACE_ID %s:, TASK_ID %d:. TAREA INICIADA", traceId, taskInstance["taskId"]) */

	logger.Log.Infof("### TASK INSTANCE: %+v", taskInstance)
	logger.Log.Infof("### TASK NAME %s", taskInstance["taskName"].(string))
	//cambiar a usuario designado (area/cliente,etc) a Modificar
	validacion, err := r.ValidarSolicitud(uint(requestResult.ID), nil)
	if err != nil {
		logger.Log.Infof("traceId %s,ERROR %s: ", traceId, err)
		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}

	estado := taskInstance["requestStatus"].(int)
	if action == string(states.Rejected) {
		taskInstance["taskName"] = "Solicitud rechazada"
		estado = 1
		taskInstance["requestStatus"] = 1
	}
	//si es estado 1 el flujo sigue activo
	if estado == 1 {
		logger.Log.Infof("5")
		// Se obtiene el grupo de la tarea
		usuario, grupo, err := r.ObtenerAprobadorPorTaskName(taskInstance["taskName"].(string), validacion, *requestResult)
		if err != nil {
			logger.Log.Infof("traceId %s,ERROR %s: ", traceId, err)
			/* variables["frmCurrentState"] = "OBSERVED"
			variables["frmStatusTask"] = string(states.Observed)
			variables["frmNextState"] = "OBSERVED"
			var requestBody2 io.Reader
			if variables != nil {
				jsonData, err := json.Marshal(variables)
				if err != nil {
					return nil, utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
				}
				requestBody2 = bytes.NewBuffer(jsonData)
			}
			err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", taskInstance["taskId"]), string(states.TaskCompleted), apiKey, "", requestBody2)
			*/return nil, utils.Errors{Description: "No tiene aprobador asignado", ErrorApp: true, Status: 400, Message: "ERROR"}
		}
		logger.Log.Infof("Grupo de la tarea: Nombre: %s, ID: %d\n", grupo.Nombre, grupo.ID)

		response, utilError := r.updateRequest(usuario, *requestResult, *requestResult.JBPMProcessId, taskInstance, usuario.NombreCompleto, action, &grupo.ID)
		if utilError.ErrorApp {
			logger.Log.Infof("traceId %s,ERROR %s: ", traceId, utilError.Message)
			return nil, utilError
		}
		//processInstanceId := taskInstance["taskId"].(int)
		//  return r.AsignarTask2(*requestResult, *requestResult.JBPMProcessId, usuario.NombreCompleto, nil)

		//Reclamar Tarea  en jbpm
		if action != string(states.Rejected) {
			nuevaTarea := taskInstance["taskId"].(int)
			err = r.port.UpdateTask(*requestResult.JBPMContainerId, fmt.Sprintf("%d", nuevaTarea), string(states.TaskStarted), apiKey, "", nil)
			if err != nil {
				log.Println("7")
				return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Message: "ERROR"}
			}
		}
		return response, utilError
	}

	taskInstance["taskId"] = *requestResult.JBPMTaskId

	return r.updateRequest(nil, *requestResult, *requestResult.JBPMProcessId, taskInstance, apiKey, action, nil)

}

func (r *FlowRequestService) validateDirectionApprove(requestResult models.ExpenseRequest) (bool, utils.Errors) {
	var cfg = r.ConfigProv
	get := func(key, def string) string {
		if cfg == nil {
			return def
		}
		v, _ := cfg.GetString(key)
		v = strings.TrimSpace(v)
		if v == "" {
			return def
		}
		return v
	}
	if requestResult.ExpenseType == "Reembolsable" && requestResult.TaskName == "Revision y Aprobacion - Ant Reem" {
		var amountLimitFC = get("amount_limit_fc", "")
		amountLimitFCFloat, err := strconv.ParseFloat(amountLimitFC, 64)
		if err != nil {
			return false, utils.Errors{ErrorApp: true, Status: 400, Description: "Monto limite no valido para gasto cliente.", Message: "ERROR CONFIG"}
		}
		if requestResult.Amount > amountLimitFCFloat {
			return true, utils.Errors{}
		}
	}
	if requestResult.ExpenseType == "NoReembolsable" && requestResult.TaskName == "Revision y Aprobacion - Ant Corp" {
		var amountLimitFI = get("amount_limit_fi", "")
		amountLimitFIFloat, err := strconv.ParseFloat(amountLimitFI, 64)
		if err != nil {
			return false, utils.Errors{ErrorApp: true, Status: 400, Description: "Monto limite no valido para gasto interno.", Message: "ERROR CONFIG"}
		}
		if requestResult.Amount > amountLimitFIFloat {
			return true, utils.Errors{}
		}
	}
	return false, utils.Errors{}
}

func (r *FlowRequestService) GetTaskByGroup(groupName, apiKey string) (map[string]interface{}, utils.Errors) {
	tasks, err := r.port.GetTaskByGroup(groupName, apiKey)

	if err != nil {
		return nil, utils.Errors{Description: "Error al completar la tarea", ErrorApp: true}
	}
	return tasks, utils.Errors{}
}

type EventoTarea struct {
	TipoEvento  string
	Descripcion string
	Status      string
	StatusJbpm  string
}

/*
	 func (r *FlowRequestService) getGroup(jBPMContainerId, processIdStr, user, password string) (map[string]interface{}, utils.Errors) {
		definitionGroup, err := r.port.GetGroups(jBPMContainerId, processIdStr, user, password)
		if err != nil {
			return nil, utils.Errors{Description: "Error al obtener grupos desde jbpm" + err.Error(), Type: true, Status: 400}
		}
		associatedEntities := definitionGroup["associatedEntities"].(map[string]interface{})

		return associatedEntities, utils.Errors{}

}
*/

func (r *FlowRequestService) updateRequest(asignado *models.Usuario, request models.ExpenseRequest, processInstanceId int, instanceProcess map[string]interface{}, user, statusJbpm string, groupId *int) (*models.ExpenseRequest, utils.Errors) {
	requestStatus := instanceProcess["requestStatus"].(int)
	vpCurrentState := instanceProcess["vpNextState"].(string)
	var isDesembolso = false
	var asignadoID = uint(0)
	if requestStatus == 1 {
		//obtener estado flujo

		switch instanceProcess["taskName"].(string) {
		case "Revision y Aprobacion - Ant Corp":
			instanceProcess["request_status_id"] = 3
			instanceProcess["group"] = 3
			statusID := uint(3)
			request.RequestStatusID = &statusID
		case "Revision y Aprobacion - Ant Reem":
			instanceProcess["request_status_id"] = 3
			instanceProcess["group"] = 4
			statusID := uint(3)
			request.RequestStatusID = &statusID
		case "Revision y aprobacion Direccion":
			instanceProcess["request_status_id"] = 3
			instanceProcess["group"] = 5
			statusID := uint(3)
			request.RequestStatusID = &statusID
		case "Revision de la Solicitud de Anticipo":
			instanceProcess["request_status_id"] = 4
			instanceProcess["group"] = 6
			statusID := uint(4)
			request.RequestStatusID = &statusID
		case "Desembolsar Anticipo":
			instanceProcess["request_status_id"] = 4
			instanceProcess["group"] = 6
			statusID := uint(4)
			request.RequestStatusID = &statusID
		case "Registro de Gastos":
			instanceProcess["request_status_id"] = 5
			instanceProcess["group"] = 2
			statusID := uint(5)
			request.RequestStatusID = &statusID
		case "Rendicion de Gastos":
			instanceProcess["request_status_id"] = 5
			instanceProcess["group"] = 2
			statusID := uint(5)
			request.RequestStatusID = &statusID
		case "Validar Rendicion de Gastos y Documentos":
			instanceProcess["request_status_id"] = 6
			instanceProcess["group"] = 7
			statusID := uint(6)
			request.RequestStatusID = &statusID
		case "Registro RG en Sistema contable SAP":
			instanceProcess["request_status_id"] = 6
			instanceProcess["group"] = 7
			statusID := uint(6)
			request.RequestStatusID = &statusID
		case "Reembolso":
			instanceProcess["request_status_id"] = 6
			instanceProcess["group"] = 7
			statusID := uint(6)
			request.RequestStatusID = &statusID
			isDesembolso = true
			asignadoID = request.UsuarioAsignadoID
		default:
			currentStatus, err := r.statusPort.GetByOrder(vpCurrentState)
			if err != nil {
				return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Estado " + vpCurrentState + " para registro no encontrado", Description: err.Error()}
			}
			instanceProcess["request_status_id"] = currentStatus.ID
			instanceProcess["group"] = groupId
			request.RequestStatusID = &currentStatus.ID
		}
	}

	//actualizar solicitud

	if asignado != nil && isDesembolso == false {
		asignadoID = uint(asignado.ID) // Convertir int a uint
		request.UsuarioAsignadoID = asignadoID
		//request.AsignedTo = asignado.NombreCompleto
	}

	if groupId != nil {
		request.GroupID = groupId
	}

	taskID := instanceProcess["taskId"].(int)

	// Crear un puntero a string
	var requestStatusPuntero string
	requestStatusPuntero = states.GetEstadoString(requestStatus)

	request.JBPMProcessId = &processInstanceId
	request.JBPMTaskId = &taskID
	request.TaskName = instanceProcess["taskName"].(string)

	if instanceProcess["jbpmInstanceStatesId"] != nil {
		statusID := uint(1)
		request.RequestStatusID = &statusID
		estado := states.GetEstadoString(5)
		request.JBPMInstanceState = &estado
	} else {
		request.JBPMInstanceState = &requestStatusPuntero
	}

	err := r.requestPort.UpdateByID(&request)
	if err != nil {
		log.Println("ERROR: ", err)
		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}
	// obtener solicitud por id
	expenseRequestData, err := r.requestPort.GetByID(uint(request.ID))
	if err != nil {
		log.Println("ERROR: ", err)
		return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
	}

	if requestStatus == 1 {
		if statusJbpm == string(states.TaskStarted) {
			_, err = r.requestEventPort.UpdateByTaskId(*expenseRequestData.JBPMTaskId, expenseRequestData.RequestNumber, statusJbpm)
			if err != nil {
				log.Println("ERROR: ", err)
				return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
			}
		} else {
			//teskEvent.RequestStatusId = 3
			var taskName = instanceProcess["taskName"].(string)
			if vpCurrentState == "OBSERVED" {
				taskName = "Solicitud observada"
			}
			if vpCurrentState == "REJECT" {
				taskName = "Solicitud rechazada"
			}
			var teskEvent = &models.ExpenseRequestEvents{
				RequestNumber:   expenseRequestData.RequestNumber,
				RequestStatusId: int(*request.RequestStatusID),
				//int(currentStatus.ID),
				//UserAction:  user,
				CreatedDate: time.Now(),
				// StartDate: time.Now(),
				//	TaskId:          *expenseRequestData.JBPMTaskId,
				TaskId:            instanceProcess["taskId"].(int),
				TaskName:          taskName,
				GroupId:           *groupId,
				UsuarioAsignadoID: int(asignadoID),
			}
			err = r.requestEventPort.Create(teskEvent)
			if err != nil {
				log.Println("ERROR: ", err)
				return nil, utils.Errors{Description: err.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
			}
		}
	}
	requestResult, err := r.requestPort.GetByRequestNumber(request.RequestNumber)
	if err != nil {
		log.Println("Error al obtener la solicitud", err)
		return nil, utils.Errors{Description: "Error al obtener la solicitud" + err.Error(), ErrorApp: true, Status: 400}
	}
	if requestStatus == 1 {
		log := logrus.WithFields(logrus.Fields{
			"func": "SomeMethodToHandleRequest",
		})
		err = r.SendTaskNotificationEmail(*requestResult, instanceProcess["taskName"].(string), log)
		if err != nil {
			log.Println("ERROR: ", err)
		}
	}
	return requestResult, utils.Errors{}
}

// getInstanceData
func (r *FlowRequestService) getInstanceData(processInstanceId int, containerId, user string) (map[string]interface{}, utils.Errors) {

	instance, err := r.port.GetRequest(containerId, fmt.Sprintf("%d", processInstanceId), user)

	if err != nil {
		return nil, utils.Errors{Description: "Error al obtener la instancia, no se puedo obtener el task-id", Message: "ERROR"}
	}
	var taskId = 0
	var requestStatus = 0
	var asignedTo = ""
	var taskName = ""
	var vpCurrentState = ""
	var vpNextState = ""
	var owner = instance["initiator"]
	var processId = instance["process-id"]

	// Verificar y asignar requestStatus desde instance
	// Mapeo del estado numérico 'process-instance-state' a un nombre
	processInstanceState, ok := instance["process-instance-state"].(float64)
	if !ok {
		log.Println("process-instance-state no está presente o no es un número válido")
	} else {
		requestStatus = int(processInstanceState)
	}
	if activeTasks, ok := instance["active-user-tasks"].(map[string]interface{}); ok {
		if taskList, ok := activeTasks["task-summary"].([]interface{}); ok && len(taskList) > 0 {
			firstTask := taskList[0].(map[string]interface{})
			if taskID, ok := firstTask["task-id"].(float64); ok {
				taskId = int(taskID)
			} else {
				log.Fatalf("Error al obtener el task-id")
			}
			if flowTaskName, ok := firstTask["task-name"].(string); ok {
				taskName = flowTaskName
			} else {
				log.Fatalf("Error al obtener el task-name")
			}
			if atualOwner, ok := firstTask["task-actual-owner"].(string); ok {
				asignedTo = atualOwner
			}
		}
		if variblesInstances, ok := instance["process-instance-variables"].(interface{}); ok {
			//vpCurrentState = variblesInstances.(map[string]interface{})["vpCurrentState"].(string)
			//vpNextState = variblesInstances.(map[string]interface{})["vpNextState"].(string)

			// Obtener vpCurrentState de manera segura
			vpCurrentState, ok = variblesInstances.(map[string]interface{})["vpCurrentState"].(string)
			if !ok {
				// Si la clave no existe o no es de tipo string, asignar valor por defecto o manejarlo de otra forma
				vpCurrentState = "" // Valor por defecto o puedes asignar nil si lo prefieres
				log.Println("vpCurrentState no está presente o no es un string")
			}

			// Obtener vpNextState de manera segura
			vpNextState, ok = variblesInstances.(map[string]interface{})["vpNextState"].(string)
			if !ok {
				// Si la clave no existe o no es de tipo string, asignar valor por defecto o manejarlo de otra forma
				vpNextState = "" // Valor por defecto o puedes asignar nil si lo prefieres
				log.Println("vpNextState no está presente o no es un string")
			}

		}

	}

	data := map[string]interface{}{
		"requestStatus":  requestStatus,
		"taskId":         taskId,
		"taskName":       taskName,
		"asignedTo":      asignedTo,
		"owner":          owner,
		"processId":      processId,
		"vpCurrentState": vpCurrentState,
		"vpNextState":    vpNextState,
	}

	return data, utils.Errors{}
}

func (r *FlowRequestService) ObtenerFechaPresentacion(row models.ExpenseRequest) (bool, bool, error) {
	if row.ExpenseType == "NoReembolsable" {
		return true, false, nil
	}
	loc, err := time.LoadLocation("America/La_Paz")
	if err != nil {
		return false, false, fmt.Errorf("tz: %w", err)
	}

	minDay := 1 // si en el futuro te dan uno real, cámbialo aquí
	//maxDay := row.Client.CfgMoraLimitDays
	maxDay := row.Client.CfgDiaMesRendition
	minOK, maxReached, err := CalcPresentacionFlags(minDay, maxDay, loc)
	if err != nil {
		return false, false, err
	}
	return minOK, maxReached, nil
}

func CalcPresentacionFlags(minDay, maxDay int, loc *time.Location) (minOK bool, maxReached bool, err error) {
	if loc == nil {
		loc = time.Local
	}
	if minDay < 1 {
		minDay = 1
	}
	now := time.Now().In(loc)

	// Último día válido del mes actual
	lastDay := time.Date(now.Year(), now.Month()+1, 0, 0, 0, 0, 0, loc).Day()

	// Clamp y validaciones
	if maxDay < 1 {
		return false, false, fmt.Errorf("maxDay inválido: %d", maxDay)
	}
	if maxDay > lastDay {
		maxDay = lastDay
	}
	if minDay > maxDay {
		// Política: o devolvemos error, o ajustamos minDay=maxDay.
		// Aquí optamos por error para no esconder un dato mal cargado.
		return false, false, fmt.Errorf("minDay (%d) no puede ser > maxDay (%d)", minDay, maxDay)
	}

	// Solo nos interesa el día del mes (se ignoran horas)
	day := now.Day()

	minOK = day <= minDay
	maxReached = day <= maxDay

	return minOK, maxReached, nil
}

func (r *FlowRequestService) ObtenerGastoCliente(row models.ExpenseRequest) (float64, error) {
	limiteGasto, err := r.ParametrosPort.GetByCodigo("limite_monto_registro_gasto_cliente_bs")
	if err != nil || limiteGasto == nil {
		log.Printf("Error al obtener el parámetro limite_monto_registro_gasto_cliente_bs: %v", err)
		return 0, errors.New("Error al obtener el parámetro limite_monto_registro_gasto_cliente_bs")
	}
	// Crear un mapa de filtros dinámicos
	filters := map[string]interface{}{
		"expense_type":        row.ExpenseType, // Filtro por tipo de gasto
		"jbpm_instance_state": "STATE_ACTIVE",  // Filtro por estado
		"client_id":           row.ClientID,    // Filtro por client_id
	}

	// Obtener el total para el cliente
	totalCliente, err := r.requestPort.GetTotalWithFilters(filters)
	if err != nil {
		return 0, fmt.Errorf("error al obtener el total para el cliente: %v", row.ClientID)
	}

	return totalCliente, nil

}

func (r *FlowRequestService) ValidarClienteMonto(clientID uint, employeID uint, amountInput float64) (*[]string, error) {
	var details []string

	// 🔹 Obtener datos del cliente

	cliente, err := r.clientePort.GetByID(clientID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener cliente: %w", err)
	}

	// 🔹 Obtener datos del empleado
	empleado, err := r.employePort.GetByID(employeID)
	if err != nil {
		return nil, fmt.Errorf("error al obtener empleado: %w", err)
	}

	// 🔹 Obtener parámetro global de límite de mora
	limiteMora, err := r.ParametrosPort.GetByCodigo("dias_mora_maxima_cliente")

	if err != nil {
		return nil, fmt.Errorf("error al obtener parámetro dias_mora_maxima_cliente: %w", err)
	}

	//monto maximo permitido solo para reembolsables  "monto_aprobacion_automatica_max_bs"
	montoMaxPermitido, err := r.ParametrosPort.GetByCodigo("monto_aprobacion_automatica_max_bs")
	if err != nil {
		return nil, fmt.Errorf("error al obtener parámetro monto_aprobacion_automatica_max_bs: %w", err)
	}

	limiteMontoMax, err := strconv.Atoi(montoMaxPermitido.Valor)
	if err != nil {
		return nil, fmt.Errorf("error al convertir limiteMontoMax a número: %w", err)
	}
	logrus.WithFields(logrus.Fields{
		"module":           "flow_request_service",
		"func":             "ValidarClienteMonto",
		"Monto solicitado": amountInput,
		"Limite de monto":  limiteMontoMax,
	}).Info("VALIDACION: MONTO SOLICITADO VS LIMITE DE MONTO POR SOLICITUD")
	// 🔹 Validar monto solicitado frente al límite del cliente
	if int(amountInput) > limiteMontoMax {
		details = append(details, fmt.Sprintf(
			//"El monto solicitado (%v) supera el monto permitido para transacciones sin Aprobación de Gerencia (%v).",
			//amountInput, limiteMontoMax,
			//	"Alerta..!!: CLIENTE supero límite de gasto asignado (%v). Si desea continuar solicite excepción a  Responsable de Proyecto", limiteMontoMax,
			"Alerta: Solicitud de gasto supera el límite (Bs. %v). Requiere excepción del Responsable del Proyecto.", limiteMontoMax,
		))
	}

	limiteMoraInt, err := strconv.Atoi(limiteMora.Valor)
	if err != nil {
		return nil, fmt.Errorf("error al convertir limiteMora.Valor a número: %w", err)
	}
	logrus.WithFields(logrus.Fields{
		"module":                 "flow_request_service",
		"func":                   "ValidarClienteMonto",
		"Mora cliente":           cliente.CfgMoraLimitDays,
		"Limite de mora sistema": limiteMoraInt,
	}).Info("VALIDACION: MORA CLIENTE VS LIMITE DE MORA SISTEMA")

	// 🔹 Validar mora del cliente
	if cliente.CfgMoraLimitDays > limiteMoraInt {
		details = append(details, fmt.Sprintf(
			//"La mora actual del cliente (%d días) supera el límite permitido (%d días).",
			"Alerta: Cliente en mora: %d (límite: %d). Requiere excepción del Responsable del Proyecto.",
			cliente.CfgMoraLimitDays, limiteMoraInt,
		))
	}

	montoAcumuladoCliente, err := r.ObtenerGastoAcumulado(int(clientID), "client_id")
	if err != nil {
		return nil, fmt.Errorf("error al obtener el gasto acumulado del cliente: %w", err)
	}
	montoAcumuladoCliente += amountInput
	// 🔹 Validar monto solicitado frente al límite del cliente
	if montoAcumuladoCliente > cliente.CfgExpenseLimit {
		if cliente.CfgExpenseLimit <= 0 {
			details = append(details, fmt.Sprintf(
				//"El monto solicitado (%.2f) supera el límite permitido para el cliente (%.2f).",
				//amountInput, cliente.CfgExpenseLimit,
				"Alerta: Cliente sin crédito de gasto asignado (Bs. %.2f). Requiere excepción del Responsable del Proyecto.",
				cliente.CfgExpenseLimit,
			))
		} else {
			details = append(details, fmt.Sprintf(
				//"El monto solicitado (%.2f) supera el límite permitido para el cliente (%.2f).",
				//amountInput, cliente.CfgExpenseLimit,
				"Alerta: Cliente superó su límite de gasto acumulado (Bs. %.2f). Requiere excepción del Responsable del Proyecto.",
				cliente.CfgExpenseLimit,
			))
		}

	}

	montoAcumuladoEmploye, err := r.ObtenerGastoAcumulado(int(employeID), "employee_id")
	if err != nil {
		return nil, fmt.Errorf("error al obtener el gasto acumulado del empleado: %w", err)
	}
	montoAcumuladoEmploye += amountInput
	// 🔹 Validar monto solicitado frente al límite del cliente
	var intToFloatCfgExpenseLimit = float64(*empleado.CfgExpenseLimit)
	if montoAcumuladoEmploye > intToFloatCfgExpenseLimit {
		details = append(details, fmt.Sprintf(
			//"El monto solicitado (%.2f) supera el límite permitido para el cliente (%.2f).",
			//amountInput, cliente.CfgExpenseLimit,
			//"Alerta..!!: HA SUPERADO el límite de gasto asignado (%.2f). Si desea continuar solicite excepción a  Responsable de Proyecto",
			"Alerta: Solicitante superó su límite de gasto acumulado (Bs. %.2f). Requiere excepción del Responsable del Proyecto.",
			intToFloatCfgExpenseLimit,
		))
	}

	// Resultado

	return &details, nil
}

func (r *FlowRequestService) ObtenerGastoAcumulado(id int, tipo string) (float64, error) {
	limiteGasto, err := r.ParametrosPort.GetByCodigo("limite_monto_registro_gasto_cliente_bs")
	if err != nil || limiteGasto == nil {
		log.Printf("Error al obtener el parámetro limite_monto_registro_gasto_cliente_bs: %v", err)
		return 0, errors.New("Error al obtener el parámetro limite_monto_registro_gasto_cliente_bs")
	}
	// Crear un mapa de filtros dinámicos
	filters := map[string]interface{}{
		//"expense_type":        row.ExpenseType, // Filtro por tipo de gasto
		"jbpm_instance_state": "STATE_ACTIVE", // Filtro por estado
		//"client_id":           clienteId,      // Filtro por client_id
		tipo: id,
	}

	// Obtener el total para el cliente
	totalCliente, err := r.requestPort.GetTotalWithFilters(filters)
	if err != nil {
		return 0, fmt.Errorf("error al obtener el total para el %v: %v", tipo, id)
	}

	return totalCliente, nil

}

func (r *FlowRequestService) ValidarSolicitud(id uint, taskname *string) (*dto.ValidationResponse, error) {
	var obs []string
	var aprobadores []dto.Aprobadores
	var response dto.ValidationResponse
	//armar filtros
	var filtros []filter.FieldSearch
	// Obtener la solicitud por ID
	row, err := r.requestPort.GetByID(id)
	if err != nil {
		log.Printf("Error al obtener ExpenseRequest con ID %d: %v", id, err)
		return nil, err
	}

	// Si no hay resultado, devolver nil sin error
	if row == nil {
		log.Printf("ExpenseRequest con ID %d no encontrado", id)
		return nil, errors.New("ExpenseRequest con ID %d no encontrado")
	}
	/*
		if row.ExpenseType == "Reembolsable" {

			//VALIDAR MORA
			// Obtener los parámetros
			limiteMora, err := r.ParametrosPort.GetByCodigo("dias_mora_maxima_cliente")
			if err != nil || limiteMora == nil {
				log.Printf("Error al obtener el parámetro dias_mora_maxima_cliente: %v", err)
				return nil, errors.New("Error al obtener el parámetro dias_mora_maxima_cliente")
			}

			// Convertir el valor de limiteMora.Valor a int
			limiteMoraInt, err := strconv.Atoi(limiteMora.Valor)
			if err != nil {
				log.Printf("Error al convertir limiteMora.Valor (%s) a int: %v", limiteMora.Valor, err)
				return nil, errors.New("Error al convertir el valor del límite de mora a número")
			}

			// Comparar los valores
			if row.Client.CfgMoraLimitDays > (limiteMoraInt) {
				log.Printf("Mora del cliente %v es superior al limite %d", row.Client.CfgMoraLimitDays, limiteMoraInt)
				return nil, fmt.Errorf("Mora del cliente %v es superior al limite %d", row.Client.CfgMoraLimitDays, limiteMoraInt)
			}

		}

		/*
			// Crear un mapa de filtros dinámicos
			filters := map[string]interface{}{
				"usuario_owner":       row.UsuarioOwnerID, // Filtro por usuario_owner
				"expense_type":        row.ExpenseType,    // Filtro por tipo de gasto
				"jbpm_instance_state": "STATE_ACTIVE",     // Filtro por estado
				//	"client_id":           row.ClientID,       // Filtro por client_id
			}
			totalEmpleado, err := r.requestPort.GetTotalWithFilters(filters)
			if err != nil {
				obs = append(obs, fmt.Sprintf("Error al obtener total para el empleado: %v ", row.Owner))
			}

			//obtener limite empleado
			filtros = []filter.FieldSearch{
				{Field: "employee_sap_code", Value: row.UsuarioOwner.SapCodigoEmpleado, Type: filter.String, Operator: "eq"},
			}
			empleado, err := r.employePort.GetEmpleado(context.Background(), filtros)
			if err != nil {
				obs = append(obs, fmt.Sprintf("Error al obtener empleado con employee_sap_code: %v", row.UsuarioOwner.SapCodigoEmpleado))
			} else {
				if totalEmpleado > float64(*empleado.CfgExpenseLimit) {
					obs = append(obs, fmt.Sprintf("Limite del empleado: %v superado monto actual: %v limite definido: %v", empleado.FullName, totalEmpleado, float64(*empleado.CfgExpenseLimit)))
				}
			}

			//obtener limite cliente

			// Crear un mapa de filtros dinámicos
			filters = map[string]interface{}{
				// "usuario_owner":       row.UsuarioOwnerID, // Filtro por usuario_owner
				"expense_type":        row.ExpenseType, // Filtro por tipo de gasto
				"jbpm_instance_state": "STATE_ACTIVE",  // Filtro por estado
				"client_id":           row.ClientID,    // Filtro por client_id
			}

			totalCliente, err := r.requestPort.GetTotalWithFilters(filters)
			if err != nil {
				obs = append(obs, fmt.Sprintf("Error al obtener total para el cliente: %v ", row.ClientID))
			}

			filtros = []filter.FieldSearch{
				{Field: "customer_sap_code", Value: strconv.Itoa(*row.ClientID), Type: filter.String, Operator: "eq"},
			}
			cliente, err := r.clientePort.GetCustomer(context.Background(), filtros)
			if err != nil {
				obs = append(obs, fmt.Sprintf("Error al obtener cliente con customer_sap_code: &v ", row.ClientID))
			} else {
				if totalCliente > cliente.CfgExpenseLimit {
					obs = append(obs, fmt.Sprintf("Limite del cliente: %v superado monto actual: %v limite definido: %v", cliente.CustomerName, totalCliente, cliente.CfgExpenseLimit))
				}
			}

	*/

	if taskname != nil && *taskname != "" {
		log.Println("taskname es diferente a nil: ", *taskname)
		filtros = []filter.FieldSearch{
			{Field: "task_name", Value: *taskname, Type: filter.String, Operator: "eq"},
		}
	} else {
		filtros = []filter.FieldSearch{}
		log.Println("Procesando todos los task_name")
		// Si taskname no tiene valor, procesar todos los valores
		// Aquí puedes dejar filtros vacíos o aplicar alguna lógica predeterminada
	}

	//validar si la unidad de negocio tiene una cuenta por defecto o unica

	_, err = r.BankAccountRepository.GetDefaultAccountForUnit(row.BusinessUnitID)
	if err != nil {
		obs = append(obs, fmt.Sprintf("Error al obtener la cuenta bancaria por defecto para la unidad de negocio ID: %v", row.BusinessUnitID))
	}
	filtros = []filter.FieldSearch{
		{Field: "status", Value: "A", Type: filter.String, Operator: "eq"},
	}
	//Obtener Reglas de asignacion de gastos
	rules, _, err := r.rulesPort.ListAll(context.Background(), filtros, filter.Pagination{PageSize: 100})
	if err != nil {
		return nil, err
	}
	if len(rules) > 0 {
		for _, rule := range rules {
			aprobador, err := r.ObtenerUsuarioAprobador(*row, rule.TaskName, rule.Group)
			if err != nil {
				obs = append(obs, err.Error())
			} else {
				aprobadores = append(aprobadores, dto.Aprobadores{
					TaskName:     rule.TaskName,
					KeepAssignee: rule.KeepAssignee,
					Aprobador:    aprobador,
					Grupo:        &rule.Group,
				})
			}
		}
	} else {
		obs = append(obs, "Reglas no encontradas")
	}

	response.Valid = len(obs) == 0
	response.Observations = obs
	response.Aprobadores = aprobadores

	return &response, nil
}

func (r *FlowRequestService) ObtenerUsuarioAprobador(solicitud models.ExpenseRequest, taskName string, group models.Grupo) (*models.Usuario, error) {
	var filtros []filter.FieldSearch
	// obtener Usuaria Owner
	usuario, err := r.userPort.GetByID(solicitud.UsuarioOwnerID)
	if err != nil {
		return nil, err
	}
	if solicitud.ExpenseType == "Reembolsable" {

		switch group.ID {
		case 2:
			//Registro de solicitud de anticipo
			//Retornar solicitante
			return usuario, nil

		case 4:

			//Revision y Aprobacion - Ant Reem
			//Retornar Encargado de Proyecto GR

			if solicitud.Project.ResponsibleID != nil {

				responsible := int(*solicitud.Project.ResponsibleID)
				filtros = []filter.FieldSearch{
					{Field: "employee_tm_code", Value: strconv.Itoa(responsible), Type: filter.String, Operator: "eq"},
				}
				logger.Log.Info(fmt.Printf("Empleado filtro %+v\n", filtros))
				empleado, err := r.employePort.GetEmpleado(context.Background(), filtros)
				if err != nil {
					return nil, fmt.Errorf("No se encuentra el empleado responsable del proyecto employee_tm_code:  %v", responsible)
				}
				if empleado.Manager == nil {
					return nil, fmt.Errorf("Empleado %v no tiene supervisor", empleado.FullName)
				}
				filtros = []filter.FieldSearch{
					{Field: "sap_codigo_empleado", Value: empleado.EmployeeSAPCode, Type: filter.String, Operator: "eq"},
				}
				//obtenemos al jefe del empleado
				return r.ValidateUserByGroup(context.Background(), filtros, group)
			} else {
				return nil, fmt.Errorf("No se encuentra el empleado responsable del proyecto: %v", *solicitud.Project.Name)
			}

		/* case 8:
		logger.Log.Info("--------------------------------8")
		//Revisa Solicitud de Excepcion de Fecha tope de presentacion RG
		//Retornar Cliente
		if solicitud.ExpenseType == "Reembolsable" {
			filtros = []filter.FieldSearch{

				{Field: "sap_codigo_empleado", Value: solicitud.Client.CustomerSAPCode, Type: filter.String, Operator: "eq"},
			}
			return r.ValidateUserByGroup(context.Background(), filtros, group)
		} */

		default:

			//Retornar usuario con menos asignaciones (tesoreria,contabilidad, aprobador de direccion )
			grupoUsuario, err := r.UsuarioGrupoPort.GetUsuarioConMenosAsignaciones(uint(group.ID))
			if err != nil {
				return nil, err
			}
			if grupoUsuario != nil && grupoUsuario.Usuario != nil {
				return grupoUsuario.Usuario, nil
			} else {
				return nil, fmt.Errorf("No se encuentra usuario para el grupo id: %v, taskname: %v", group.Nombre, taskName)
			}
		}
	} else if solicitud.ExpenseType == "NoReembolsable" {
		switch group.ID {
		case 2:

			//Registro de solicitud de anticipo
			//Retornar solicitante
			return usuario, nil

		case 3:

			//Revision y Aprobacion - Ant Reem
			//Retornar Encargado de Proyecto GR

			//Revision y Aprobacion - Ant Corp
			// Retornar Supervisor GI
			//if solicitud.ExpenseType == "NoReembolsable" {
			//obtenemos al empleado

			empleado, err := r.employePort.GetByID(uint(solicitud.EmployeeID))
			if err != nil {
				return nil, err
			}
			if empleado != nil && empleado.Manager != nil {
				filtros = []filter.FieldSearch{
					{Field: "sap_codigo_empleado", Value: empleado.Manager.EmployeeSAPCode, Type: filter.String, Operator: "eq"},
				}
				return r.ValidateUserByGroup(context.Background(), filtros, group)
			} else {
				return nil, fmt.Errorf("El empleado %v no tiene supervisor con grupo: %v", empleado.FullName, group.ID)
			}
		default:

			//Retornar usuario con menos asignaciones (tesoreria,contabilidad, aprobador de direccion )
			grupoUsuario, err := r.UsuarioGrupoPort.GetUsuarioConMenosAsignaciones(uint(group.ID))
			if err != nil {
				return nil, err
			}
			if grupoUsuario != nil && grupoUsuario.Usuario != nil {
				return grupoUsuario.Usuario, nil
			} else {
				return nil, fmt.Errorf("No se encuentra usuario para el grupo id: %v, taskname: %v", group.Nombre, taskName)
			}
		}
	}

	//return usuario, nil
	return nil, fmt.Errorf("No se encuentra usuario para el grupo id: %v, taskname: %v", group.Nombre, taskName)
}

// FUncion para validar grupo y s
func (r *FlowRequestService) ValidateUserByGroup(ctx context.Context, filtros []filter.FieldSearch, group models.Grupo) (*models.Usuario, error) {
	// Obtener usuario
	usuario, err := r.userPort.GetUsuario(ctx, filtros)
	if err != nil {
		return nil, fmt.Errorf("No se encontro al usuario: %v, para el grupo %v:%v", filtros, group.ID, group.Nombre)
	}
	if usuario == nil {
		return nil, fmt.Errorf("user not found with provided filters")
	}

	// Verificar relación usuario-grupo
	rel, err := r.UsuarioGrupoPort.GetByUserAndGroup(uint(usuario.ID), uint(group.ID), false)
	if err != nil {
		return nil, fmt.Errorf(" Error El usuario: %v , no tiene el grupo %v asignado", usuario.ID, group.Nombre)
	}
	if rel == nil {
		return nil, fmt.Errorf("El usuario: %v , no tiene el grupo %v:%v asignado", usuario.Username, group.ID, group.Nombre)
		//return nil, fmt.Errorf("user %v does not belong to group %v", usuario.ID, group.Nombre)
	}

	return usuario, nil
}

// Función que recibe ValidationResponse y un taskName, y devuelve el aprobador correspondiente
func (r FlowRequestService) ObtenerAprobadorPorTaskName(taskName string, vr *dto.ValidationResponse, solicitud models.ExpenseRequest) (*models.Usuario, *models.Grupo, error) {
	// Recorrer la lista de aprobadores para buscar el taskName

	for _, aprobador := range vr.Aprobadores {
		if aprobador.TaskName == taskName {

			if aprobador.KeepAssignee {
				return &solicitud.UsuarioAsignado, aprobador.Grupo, nil
			}
			// Si el TaskName coincide, devolver el Aprobador correspondiente
			if aprobador.Aprobador != nil {
				return aprobador.Aprobador, aprobador.Grupo, nil
			}
			return nil, nil, fmt.Errorf("Aprobador no encontrado para el taskName: %s", taskName)
		}
	}
	// Si no se encuentra el taskName, devolver un error
	return nil, nil, fmt.Errorf("No se encontró el taskName: %s en los aprobadores", taskName)
}

func (r FlowRequestService) ObtenerAprobadorPorReasignacion(id int) (usuarios []*models.Usuario, taskname *string, err error) {
	// Inicializar variables de retorno
	var listaUsuarios []*models.Usuario
	taskname = nil

	// Obtener solicitud
	solicitud, err := r.requestPort.GetByID(uint(id))
	if err != nil {
		return nil, nil, err
	}

	// Verificar que la solicitud esté activa
	if solicitud.JBPMInstanceState == nil || *solicitud.JBPMInstanceState != states.GetEstadoString(int(states.STATE_ACTIVE)) {
		return nil, nil, fmt.Errorf("la solicitud %v no está en estado activo", id)
	}

	// Obtener el último evento de la solicitud
	filtros := []filter.FieldSearch{
		{Field: "task_id", Value: *solicitud.JBPMTaskId, Type: filter.Integer, Operator: "eq"},
	}
	ultimoEvento, err := r.requestEventPort.GetEvento(context.Background(), filtros)
	if err != nil {
		return nil, nil, fmt.Errorf("no se encontró el último evento: %v", *solicitud.JBPMTaskId)
	}

	taskname = &ultimoEvento.TaskName

	// Obtener reglas según el último evento
	filtros = []filter.FieldSearch{
		{Field: "task_name", Value: ultimoEvento.TaskName, Type: filter.String, Operator: "eq"},
	}
	rule, err := r.rulesPort.GetRules(context.Background(), filtros)
	if err != nil {
		return nil, taskname, fmt.Errorf("no se encontraron reglas para: %s", ultimoEvento.TaskName)
	}

	// Función auxiliar para reducir repetición
	obtenerYAgregar := func() error {
		u, err := r.ObtenerUsuarioAprobador(*solicitud, *taskname, *solicitud.Group)
		if err != nil {
			return err
		}
		listaUsuarios = append(listaUsuarios, u)
		return nil
	}

	// Determinar usuarios según GroupID
	switch rule.GroupID {
	case 2:
		// Retornar solicitante
		listaUsuarios = append(listaUsuarios, &solicitud.UsuarioOwner)
		return listaUsuarios, taskname, nil
	case 3, 4, 8:
		// Supervisor GI, encargado de proyecto o cliente
		if err := obtenerYAgregar(); err != nil {
			var msg string
			switch rule.GroupID {
			case 3:
				msg = fmt.Sprintf("no se encontró supervisor para el usuario: %d", solicitud.UsuarioOwnerID)
			case 4:
				msg = fmt.Sprintf("no se encontró responsable del proyecto: %s", *solicitud.Project.Name)
			case 8:
				msg = fmt.Sprintf("no se encontró cliente: %d", solicitud.ClientID)
			}
			return nil, taskname, errors.New(msg)
		}
		return listaUsuarios, taskname, nil
	default:
		// Usuarios por grupo (tesorería, contabilidad, aprobador de dirección, etc.)
		usuariosGrupo, err := r.userPort.GetUsuariosPorGrupo(rule.GroupID, solicitud.BusinessUnitID)
		if err != nil {
			return nil, taskname, err
		}
		listaUsuarios = append(listaUsuarios, usuariosGrupo...)
	}

	return listaUsuarios, taskname, nil
}

func (r FlowRequestService) ReasignarTarea(solicitudID int, nuevoUsuarioID int, comentario string) error {
	// 1. Obtener la solicitud
	solicitud, err := r.requestPort.GetByID(uint(solicitudID))
	if err != nil {
		return fmt.Errorf("error al obtener solicitud: %v", err)
	}

	// 2. Obtener info del nuevo usuario

	nuevoUsuario, err := r.userPort.GetUsuarioPorGrupo(nuevoUsuarioID, *solicitud.GroupID)
	if err != nil {
		return fmt.Errorf("usuario no encontrado o no pertenece al grupo: %v", *solicitud.GroupID)
	}

	// 3. Actualizar la solicitud con el nuevo usuario
	usuarioID := uint(nuevoUsuario.ID) // Valor tipo uint
	solicitud.UsuarioAsignadoID = usuarioID
	//solicitud.AsignedTo = nuevoUsuario.NombreCompleto
	if err := r.requestPort.UpdateByID(solicitud); err != nil {
		return fmt.Errorf("error actualizando la solicitud: %v", err)
	}

	// 4. Obtener el último evento de la solicitud
	ultimoEvento, err := r.getUltimoEvento(*solicitud.JBPMTaskId)
	if err != nil {
		return fmt.Errorf("error al obtener el último evento: %v", err)
	}
	ultimoEvento.UsuarioAsignadoID = int(usuarioID)
	// 5. Crear el nuevo evento de reasignación
/* 	if err := r.crearEventoReasignacion(ultimoEvento); err != nil {
		return fmt.Errorf("error registrando evento: %v", err)
	}
 */
	// 6. Modificar el evento antiguo con los comentarios y fecha
	if err := r.modificarEventoAntiguo(ultimoEvento, comentario); err != nil {
		return fmt.Errorf("error actualizando evento antiguo: %v", err)
	}

	return nil
}

// Función para obtener el último evento de la solicitud
func (r FlowRequestService) getUltimoEvento(taskID int) (*models.ExpenseRequestEvents, error) {
	filtros := []filter.FieldSearch{
		{Field: "task_id", Value: taskID, Type: filter.Integer, Operator: "eq"},
	}
	return r.requestEventPort.GetEvento(context.Background(), filtros)
}

// Función para crear un nuevo evento de reasignación
func (r FlowRequestService) crearEventoReasignacion(ultimoEvento *models.ExpenseRequestEvents) error {
	evento := &models.ExpenseRequestEvents{
		RequestNumber:     ultimoEvento.RequestNumber,
		TaskId:            ultimoEvento.TaskId,
		TaskName:          ultimoEvento.TaskName,
		RequestStatusId:   ultimoEvento.RequestStatusId,
		UsuarioAsignadoID: ultimoEvento.UsuarioAsignadoID,
		GroupId:           ultimoEvento.GroupId,
		//UserAction:      usuarioNombre,
		CreatedDate: time.Now(),
	}
	return r.requestEventPort.Create(evento)
}

// Función para modificar el evento antiguo
func (r FlowRequestService) modificarEventoAntiguo(ultimoEvento *models.ExpenseRequestEvents, comentario string) error {
	ultimoEvento.Comment = comentario
//	ultimoEvento.ActionEvent = string(states.TaskDelegated)
	//endDate := time.Now()
	//ultimoEvento.EndDate = &endDate
	return r.requestEventPort.Update(ultimoEvento)
}

// ModificarComentarioEvento modifica el campo Comentario del último evento de una solicitud
func (r FlowRequestService) ModificarComentarioEvento(solicitudID int, comentario string) error {
	// 1. Obtener la solicitud
	solicitud, err := r.requestPort.GetByID(uint(solicitudID))
	if err != nil {
		return fmt.Errorf("error al obtener solicitud: %v", err)
	}

	//2. validar Solicitud
	if solicitud.JBPMInstanceState == nil || *solicitud.JBPMInstanceState != states.GetEstadoString(int(states.STATE_ACTIVE)) {
		return fmt.Errorf("la solicitud %v no está en estado activo", solicitudID)
	}

	// 3. Obtener el último evento de la solicitud
	ultimoEvento, err := r.getUltimoEvento(*solicitud.JBPMTaskId)
	if err != nil {
		return fmt.Errorf("error al obtener el último evento: %v", err)
	}

	// 3. Modificar el comentario en el último evento
	ultimoEvento.Comment = comentario

	// 4. Actualizar el evento con el nuevo comentario
	if err := r.requestEventPort.Update(ultimoEvento); err != nil {
		return fmt.Errorf("error actualizando evento: %v", err)
	}

	return nil
}

// SendTaskNotificationEmail construye y envía un correo de notificación sobre la asignación de una tarea
func (r *FlowRequestService) SendTaskNotificationEmail(solicitud models.ExpenseRequest, taskID string, log *logrus.Entry) error {
	// Construir el enlace de la tarea

	// Datos de branding y tarea
	branding := emailtpl.LoadBrandingAsignation(r.ConfigProv, r.Config.AppName, log)

	data := emailtpl.TaskTplData{
		AppName:          branding.AppName,
		Nombre:           solicitud.UsuarioAsignado.NombreCompleto,
		TareaNombre:      solicitud.TaskName,     // Ejemplo
		Descripcion:      *solicitud.Title,       // Ejemplo
		FechaVencimiento: *solicitud.Description, // Ejemplo
		LinkTarea:        "",
		LogoURL:          branding.LogoURL,
		Direccion:        branding.Direccion,
		Telefono:         branding.Telefono,
		EmailContacto:    branding.EmailContacto,
		Year:             branding.Year,
		ColorHeaderBG:    branding.ColorHeaderBG,
		ColorAccent:      branding.ColorAccent,
		ColorFooterText:  branding.ColorFooterText,
		ColorFooterMuted: branding.ColorFooterMuted,
		ColorBodyBG:      branding.ColorBodyBG,
	}

	// Renderizar el correo
	body, err := emailtpl.RenderTaskEmailHTML("", data)
	if err != nil {
		return fmt.Errorf("error al renderizar la plantilla de tarea: %v", err)
	}

	// Crear el correo
	subject := emailtpl.BuildTaskSubject(branding.AppName)
	reqMail := EmailRequest{
		To: solicitud.UsuarioAsignado.Correo,
		//To:      "mbprueba@myapps.bo",
		Subject: subject,
		Body:    body,
	}

	// Enviar el correo
	if err := r.EmailSvc.SendEmail(reqMail); err != nil {
		return fmt.Errorf("error al enviar el correo de notificación de tarea: %v", err)
	}

	return nil
}

func (r *FlowRequestService) ObtenerImagen(containerId string, instanceId string) (string, string, error) {
	data, ctype, err := r.port.GetProcessInstanceImage(containerId, instanceId, true) // <-- pide SVG
	if err != nil {
		return "", "", err
	}

	// Detecta SVG aunque el server mande "application/xml"
	sniff := string(data)
	if strings.Contains(sniff, "<svg") {
		ctype = "image/svg+xml"
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return "data:" + ctype + ";base64," + b64, ctype, nil
}

func (r *FlowRequestService) RejectReport(ctx context.Context, id int) (string, utils.Errors) {

	traceId := utils.GetTraceID(ctx)
	log.Printf("[TRACEID=%s] RejectReport (id=%d)\n", traceId, id)
	request, errReq := r.requestPort.GetByID(uint(id))
	if errReq != nil {
		logger.Log.Error(traceId, errReq.Error())
		return "", utils.Errors{ErrorApp: true, Status: 500, Message: "Error al eliminar", Description: "Solicitud no encontrada para eliminación"}
	}
	event, errPending := r.requestEventPort.GetPendingByRequestNumber(request.RequestNumber)
	if errPending != nil {
		logger.Log.Error(traceId, errPending.Error())
		return "", utils.Errors{ErrorApp: true, Status: 500, Message: "Error al eliminar", Description: "Error al intentar encontrar la solicitud"}
	}

	//COMPLETE TASK IN JBPM
	variables := make(map[string]interface{})
	variables["frmCurrentState"] = "OBSERVED"
	variables["frmStatusTask"] = string(states.Observed)
	variables["frmNextState"] = "OBSERVED"

	var requestBody io.Reader
	jsonData, err := json.Marshal(variables)
	if err != nil {
		logger.Log.Error(traceId, err.Error())
		return "", utils.Errors{ErrorApp: true, Status: 400, Description: "Request body no valido", Message: "ERROR"}
	}
	requestBody = bytes.NewBuffer(jsonData)

	errCompleted := r.port.UpdateTask(*request.JBPMContainerId, fmt.Sprintf("%d", *request.JBPMTaskId), string(states.TaskCompleted), "", "", requestBody)
	if errCompleted != nil {
		logger.Log.Error(traceId, errCompleted.Error())
		return "", utils.Errors{ErrorApp: true, Message: "ERROR", Description: "Error al intentar actualizar"}
	}

	statusID := uint(5)
	if event != nil {
		event.RequestStatusId = int(*request.RequestStatusID)
		//event.TaskName = "Solicitud cancelada"
		event.ActionEvent = "observed"
		//event.RequestStatusId = int(statusID)
		now := time.Now()
		event.EndDate = &now
		errUp := r.requestEventPort.Update(event)

		if errUp != nil {
			logger.Log.Error(traceId, errUp.Error())
			return "", utils.Errors{ErrorApp: true, Status: 500, Message: "Error al actualizar", Description: "Error al actualizar la solicitud"}
		}

		//GET NEW TASK FROM INSTANCE
		taskInstance, errTaskId := r.getInstanceData(*request.JBPMProcessId, *request.JBPMContainerId, "")

		if errTaskId.Message == "ERROR" {
			logger.Log.Error(traceId, errTaskId.Description)
			return "", utils.Errors{Description: errTaskId.Description, ErrorApp: true, Status: 400, Message: "ERROR"}
		}

		errClaim := r.port.UpdateTask(*request.JBPMContainerId, fmt.Sprintf("%d", taskInstance["taskId"]), string(states.TaskClaimed), "", "", nil)
		if errClaim != nil {
			logger.Log.Error(traceId, errClaim.Error())
			return "", utils.Errors{ErrorApp: true, Message: "ERROR", Description: "Error al intentar actualizar"}
		}
		errStart := r.port.UpdateTask(*request.JBPMContainerId, fmt.Sprintf("%d", taskInstance["taskId"]), string(states.TaskStarted), "", "", nil)
		if errStart != nil {
			logger.Log.Error(traceId, errStart.Error())
			return "", utils.Errors{ErrorApp: true, Message: "ERROR", Description: "Error al intentar actualizar"}
		}

		//CREATE NEW TASK IN DATABASE
		var teskEvent = &models.ExpenseRequestEvents{
			RequestNumber:     request.RequestNumber,
			RequestStatusId:   5,
			CreatedDate:       time.Now(),
			TaskId:            taskInstance["taskId"].(int),
			TaskName:          taskInstance["taskName"].(string),
			GroupId:           2,
			UsuarioAsignadoID: int(request.UsuarioOwnerID),
		}
		errCreate := r.requestEventPort.Create(teskEvent)
		if errCreate != nil {
			logger.Log.Error(traceId, errCreate.Error())
			return "", utils.Errors{Description: errCreate.Error(), ErrorApp: true, Status: 400, Message: "ERROR"}
		}

		request.RequestStatusID = &statusID
		taskID := taskInstance["taskId"].(int)
		request.JBPMTaskId = &taskID
		request.TaskName = taskInstance["taskName"].(string)
		stateStr := states.STATE_ACTIVE.String()
		request.JBPMInstanceState = &stateStr
		//request.DueDate = &now
		groupID := 2
		request.GroupID = &groupID
		request.UsuarioAsignadoID = request.UsuarioOwnerID
		errs := r.requestPort.UpdateByID(request)
		if errs != nil {
			logger.Log.Error(traceId, errs.Error())
			return "", utils.Errors{ErrorApp: true, Status: 500, Message: "Error al eliminar la solicitud", Description: errs.Error()}
		}
	}

	return "", utils.Errors{}
}
