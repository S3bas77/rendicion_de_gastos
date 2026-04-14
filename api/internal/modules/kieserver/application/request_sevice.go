package application

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/domain/models"
	request "GoTest/internal/modules/adm/domain/ports"
	repository_db "GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/modules/kieserver/domain/ports"
	"GoTest/internal/utils"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
)

var statusTask = map[string]string{
	"claimed":   "Reclamar",
	"started":   "Iniciar",
	"stopped":   "Detener",
	"suspended": "Supender",
	"released":  "Liberar"}

type RequestService struct {
	port             ports.RequestPort
	requestPort      request.RequestPort
	requestEventPort request.RequestEventsPort
}

func NewRequestService(port ports.RequestPort) *RequestService {
	requestPort := repository_db.NewRequestRepository(config.DB)
	requestEventPort := repository_db.NewRequestEventsRepository(config.DB)
	return &RequestService{port: port, requestPort: requestPort, requestEventPort: requestEventPort}
}

func (r *RequestService) Start(containerId, processId, correlationKey, apiKey string, params map[string]interface{}) utils.Errors {
	processInstanceId, err := r.port.StartRequest(containerId, processId, correlationKey, apiKey, params)
	if processInstanceId == 0 || err != nil {
		return utils.Errors{Description: "Error al iniciar la instancia" + err.Error(), ErrorApp: true, Status: 400}
	}
	// EN SEGUNDO PLANO: registrar tareas en otra base de datos
	go r.execute(correlationKey, containerId, apiKey, processInstanceId)
	return utils.Errors{}
}

func (r *RequestService) GetTaskByGroup(groupName, apiKey string) (map[string]interface{}, utils.Errors) {
	tasks, err := r.port.GetTaskByGroup(groupName, apiKey)

	if err != nil {
		return nil, utils.Errors{Description: "Error al completar la tarea", ErrorApp: true}
	}
	return tasks, utils.Errors{}
}

func (r *RequestService) UpdateTask(containerId, status string, apiKey string, taskInstanceId int, variables map[string]interface{}) utils.Errors {
	if status == "completed" {
		var requestBody io.Reader
		if variables != nil {
			jsonData, err := json.Marshal(variables)
			if err != nil {
				return utils.Errors{ErrorApp: true, Status: 400, Message: "Request body no valido"}
			}
			requestBody = bytes.NewBuffer(jsonData)
		}
		err := r.port.UpdateTask(containerId, fmt.Sprintf("%d", taskInstanceId), status, apiKey, requestBody)
		if err != nil {
			return utils.Errors{Description: "Error al" + statusTask[status] + " la tarea", ErrorApp: true}
		}
	} else {
		err := r.port.UpdateTask(containerId, fmt.Sprintf("%d", taskInstanceId), status, apiKey, nil)
		if err != nil {
			return utils.Errors{Description: "Error al" + statusTask[status] + " la tarea", ErrorApp: true}
		}
	}
	return utils.Errors{}
}

type EventoTarea struct {
	TipoEvento  string
	Descripcion string
	Status      string
	StatusJbpm  string
}

func (r *RequestService) execute(correlationKey, containerId, apiKey string, processInstanceId int) {
	// obtener tarea actual desde JBPM
	task, errTaskId := r.taskId(processInstanceId, containerId, apiKey)
	if errTaskId.Message == "err" {
		//	return errTaskId
		log.Println(errTaskId)
	}

	taskInstanceId := task["taskId"].(int)
	// Se actualiza la tarea en JBPM a esta started
	err := r.port.UpdateTask(containerId, fmt.Sprintf("%d", taskInstanceId), "started", apiKey, nil)
	if err != nil {
		//return utils.Errors{Description: "Error al " + statusTask["started"] + " la tarea"}
		log.Println("Error al " + statusTask["started"] + " la tarea")
	}

	// Se actualiza la tarea en JBPM a completed
	err = r.port.UpdateTask(containerId, fmt.Sprintf("%d", taskInstanceId), "completed", apiKey, nil)
	if err != nil {
		//return utils.Errors{Description: "Error al " + statusTask["completed"] + " la tarea"}
		log.Println("Error al " + statusTask["completed"] + " la tarea")
	}
	// obtener tarea actual desde JBPM
	task1, errTaskId1 := r.taskId(processInstanceId, containerId, apiKey)
	if errTaskId1.Message == "err" {
		//	return errTaskId
		log.Println(errTaskId)
	}
	// Se actualiza campos en base de datos solicitud de gastos
	_, errUpdate := r.updateRequest(correlationKey, processInstanceId, task1)
	if errUpdate != nil {
		//return utils.Errors{Description: "Error al actualizar el estado"}
		log.Println("Error al actualizar el estado")
	}
}

func (r *RequestService) updateRequest(requestCode string, processInstanceId int, dataTask map[string]interface{}) (int, error) {
	//return r.requestPort.UpdateRequest(requestCode, processInstanceId, dataTask)
	panic("")
}
func (r *RequestService) createTask(requestId, taskId int, eventType, description, user, status string) utils.Errors {
	var teskEvent = &models.ExpenseRequestEvents{}

	errCreateTask := r.requestEventPort.Create(teskEvent)
	if errCreateTask != nil {
		return utils.Errors{Description: "Error al crear la tarea en la base de datos" + errCreateTask.Error(), Message: "err"}
	}
	return utils.Errors{}
}
func (r *RequestService) taskId(processInstanceId int, containerId, user string) (map[string]interface{}, utils.Errors) {

	instance, err := r.port.GetRequest(containerId, fmt.Sprintf("%d", processInstanceId), user)

	if err != nil {
		return nil, utils.Errors{Description: "Error al obtener la instancia, no se puedo obtener el task-id", Message: "err"}
	}
	var taskId = 0
	var requestStatus = 0
	var asignedTo = ""
	var owner = instance["initiator"]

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
			}
			if atualOwner, ok := firstTask["task-actual-owner"].(string); !ok {
				asignedTo = atualOwner
			}
		}
	}
	data := map[string]interface{}{
		"requestStatus": requestStatus,
		"taskId":        taskId,
		"asignedTo":     asignedTo,
		"owner":         owner,
	}

	return data, utils.Errors{}
}
