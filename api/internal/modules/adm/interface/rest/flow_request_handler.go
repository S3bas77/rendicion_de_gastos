package rest

import (
	"GoTest/internal/modules/adm/application/usecase"

	"GoTest/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type FlowRequestHandler struct {
	service *usecase.FlowRequestService
}

func NewFlowRequestHandler(service *usecase.FlowRequestService) *FlowRequestHandler {
	return &FlowRequestHandler{service: service}
}

// ValidarSolicitud godoc
// @Summary      Valida una solicitud de gastos
// @Description  Ejecuta reglas de validación y devuelve el resultado.
// @Tags         Solicitudes
// @Param        id   path      int  true  "ID de la solicitud"
// @Produce      json
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router       /admin/process/validate/{id} [get]
func (h *FlowRequestHandler) ValidarSolicitud(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idParam := chi.URLParam(r, "id")

	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Error("ID inválido")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	result, err2 := h.service.ValidarSolicitud(uint(id), nil)
	if err2 != nil {
		logrus.WithFields(logrus.Fields{"func": "ValidarSolicitud", "error": err2}).Error("Error al validar la solicitud")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Error al validar la solicitud", []utils.ErrorDetail{
			{Field: "id", Message: err2.Error()},
		})), http.StatusNotFound)
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Validación de solicitud exitosamente", result)
}

// ValidarClienteMonto godoc
// @Summary      Valida monto y mora de un cliente
// @Description  Valida si el monto solicitado y la mora del cliente cumplen las condiciones.
// @Tags         Solicitudes
// @Accept       json
// @Produce      json
// @Param        body  body  map[string]interface{}  true  "Datos de validación (cliente_id y monto)"
// @Success      200  {object}  map[string]interface{}
// @Failure      400  {object}  map[string]interface{}
// @Failure      500  {object}  map[string]interface{}
// @Router       /admin/process/validate-client [post]
func (h *FlowRequestHandler) ValidarClienteMonto(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req struct {
		ClienteID  uint    `json:"cliente_id"`
		EmpleadoID uint    `json:"empleado_id"`
		Monto      float64 `json:"monto"`
	}

	// Decodificar JSON del cuerpo
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		logrus.WithFields(logrus.Fields{"func": "ValidarClienteMonto", "error": err}).Error("Error al decodificar el cuerpo JSON")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Cuerpo de solicitud inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Validaciones básicas de entrada
	if req.ClienteID == 0 || req.Monto <= 0 {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Parámetros incompletos", []utils.ErrorDetail{
			{Field: "cliente_id", Message: "Debe indicar un cliente válido"},
			{Field: "monto", Message: "Debe indicar un monto mayor que cero"},
		})), http.StatusBadRequest)
		return
	}

	// Llamar al servicio
	details, err := h.service.ValidarClienteMonto(req.ClienteID, req.EmpleadoID, req.Monto)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "ValidarClienteMonto", "error": err}).Error("Error al ejecutar validación")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error al validar el cliente", []utils.ErrorDetail{
			{Field: "cliente_id", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	// Armar respuesta
	response := map[string]interface{}{
		"valid":   len(*details) == 0,
		"details": details,
	}

	utils.RespondJSON(w, http.StatusOK, "Validación de cliente ejecutada correctamente", response)
}

// Start inicia una nueva instancia de proceso en KIE Server.
// @Summary Iniciar instancia de proceso
// @Description Inicia una nueva instancia de proceso en KIE Server con los datos proporcionados.
// @Tags FlowRequest
// @Accept json
// @Produce json
// @Param x-containerId header string true "ID del contenedor"
// @Param x-processId header string true "ID del proceso"
// @Param x-correlationKey header string false "Correlation Key"
// @Param x-userkie header string true "API Key de usuario KIE"
// @Param variables body object true "Variables del proceso"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /admin/process/request/start [post]
func (h *FlowRequestHandler) Start(w http.ResponseWriter, r *http.Request) {
	correlationKey := r.Header.Get("x-correlationKey")
	apiKey := r.Header.Get("x-userkie")
	flow_state_str := r.Header.Get("x-flow-state")
	group_id_str := r.Header.Get("x-groupId")

	groupId, err := strconv.Atoi(group_id_str)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "groupId inválido", "")
		return
	}

	flow_state, err := strconv.Atoi(flow_state_str)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "flow_state inválido", "")
		return
	}

	var variables map[string]interface{}

	// 1️⃣ Leer el body JSON que envió el frontend
	err = json.NewDecoder(r.Body).Decode(&variables)
	if err != nil {
		http.Error(w, "Body inválido", http.StatusBadRequest)
		return
	}
	//variables["correlationkey"] = correlationKey
	//variables["dbCurrentState"] = "Solicitud"
	//variables["dbNextState"] = "Pendiente de aprobación"
	w.Header().Set("Content-Type", "application/json")

	requestResponse, errs := h.service.Start(r.Context(),correlationKey, apiKey, variables, flow_state, groupId)
	if errs.ErrorApp == true {
		logrus.WithFields(logrus.Fields{
			"func":  "Start",
			"error": errs.Message,
		}).Error("Error al inciar instancia del flujo")
		logrus.WithFields(logrus.Fields{"func": "Start"}).Error(errs.Message)
		utils.RespondError(w, errs.Status, errs.Message, errs.Description)
		return
	}
	logrus.WithFields(logrus.Fields{
		"func": "Start",
	}).Info("Instancia iniciada")
	utils.RespondJSON(w, http.StatusOK, "Operación exitosa", requestResponse)
}

// GetTaskByGroup obtiene las tareas asignadas a un grupo.
// @Summary Obtener tareas por grupo
// @Description Obtiene las tareas asignadas a un grupo específico en KIE Server.
// @Tags FlowRequest
// @Accept json
// @Produce json
// @Param x-groupName header string true "Solicitantes,Responsables-Areas,Responsables-Proyectos, Autorizador-Direccion,Tesoreria,Contabilidad,Cliente"
// @Param x-userkie header string true "API Key de usuario KIE"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /admin/process/tasks/group [get]
func (h *FlowRequestHandler) GetTaskByGroup(w http.ResponseWriter, r *http.Request) {
	groupName := r.Header.Get("x-groupName")
	apiKey := r.Header.Get("x-userkie")

	w.Header().Set("Content-Type", "application/json")
	result, errs := h.service.GetTaskByGroup(groupName, apiKey)
	if errs.ErrorApp == true {
		logrus.WithFields(logrus.Fields{
			"func":  "GetTaskByGroup",
			"error": errs.Message,
		}).Error("Error al obtener las tareas")

		utils.RespondError(w, http.StatusBadRequest, errs.Description, "")
		return
	}
	logrus.WithFields(logrus.Fields{
		"func":     "GetTaskByGroup",
		"cantidad": len(result),
	}).Info("Instancia iniciada")
	utils.RespondJSON(w, http.StatusOK, "Operación exitosa", result)

}

// UpdateTask actualiza el estado de una tarea.
// @Summary Actualizar tarea
// @Description Actualiza el estado de una tarea específica en KIE Server.
// @Tags FlowRequest
// @Accept json
// @Produce json
// @Param x-containerId header string true "ID del contenedor"
// @Param x-taskInstanceId header int true "ID de la instancia de tarea"
// @Param x-status header string true "claimed,started,stopped,suspended,released"
// @Param x-api-key header string true "API Key"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /admin/process/tasks/update [put]
func (h *FlowRequestHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "id inválido", "")
		return
	}
	/* 	taskInstanceIdStr := r.Header.Get("x-taskInstanceId")
	   	requestNumber := r.Header.Get("x-requestNumber") */

	action := chi.URLParam(r, "status")

	apiKey := r.Header.Get("x-userkie")
	/* 	asignedTo := r.Header.Get("x-asignedTo")
	   	flow_state_str := r.Header.Get("x-flow-state") */
	group_id_str := r.Header.Get("x-groupId")

	groupId, err := strconv.Atoi(group_id_str)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "groupId inválido", "")
		return
	}

	/* flow_state, err := strconv.Atoi(flow_state_str)
	   if err != nil {
	   	utils.RespondError(w, http.StatusBadRequest, "flow_state inválido", "")
	   	return
	   } */

	//status := chi.URLParam(r, "status")

	/* 	taskInstanceId, err := strconv.Atoi(taskInstanceIdStr)
	   	if err != nil {
	   		utils.RespondError(w, http.StatusBadRequest, "taskInstanceId inválido", "")
	   		return
	   	} */
	variables := make(map[string]interface{})
	//if action == string(states.Approved) {
	errbody := json.NewDecoder(r.Body).Decode(&variables)
	if errbody != nil {
		utils.RespondError(w, http.StatusBadRequest, "Body requesst inválido", "")
		return
	}
	//}
	result, errs := h.service.UpdateTask(id, apiKey, action, variables, groupId)

	if errs.ErrorApp == true {
		logrus.WithFields(logrus.Fields{"func": "UpdateTask", "error": errs.Message}).Error(errs.Description)
		utils.RespondError(w, http.StatusBadRequest, errs.Description, "")
		return
	}
	logrus.WithFields(logrus.Fields{"func": "UpdateTask", "taskId": ""}).Info("Tarea actualizada exitosamente")

	utils.RespondJSON(w, http.StatusOK, "Tarea actualizada exitosamente", result)

}
func (h *FlowRequestHandler) UpdateTaskObserved(w http.ResponseWriter, r *http.Request) {
	traceId := r.Header.Get("x-trace-id")
	idParam := chi.URLParam(r, "id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "id inválido", "")
		return
	}
	action := chi.URLParam(r, "status")
	apiKey := r.Header.Get("x-userkie")
	group_id_str := r.Header.Get("x-groupId")

	groupId, err := strconv.Atoi(group_id_str)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "groupId inválido", "")
		return
	}
	variables := make(map[string]interface{})
	errbody := json.NewDecoder(r.Body).Decode(&variables)
	if errbody != nil {
		utils.RespondError(w, http.StatusBadRequest, "Body requesst inválido", "")
		return
	}
	result, errs := h.service.UpdateTaskObserved(traceId, id, apiKey, action, variables, groupId)
	if errs.ErrorApp == true {
		logrus.WithFields(logrus.Fields{"traceId": traceId, "func": "UpdateTaskObserved", "error": errs.Message}).Error(errs.Description)
		utils.RespondError(w, http.StatusBadRequest, errs.Description, "")
		return
	}
	logrus.WithFields(logrus.Fields{"traceId": traceId, "func": "UpdateTaskObserved", "taskId": ""}).Info("Tarea actualizada exitosamente")
	utils.RespondJSON(w, http.StatusOK, "Tarea actualizada exitosamente", result)
}

// GetAprobadoresHandler devuelve los usuarios aprobadores según la solicitud y reglas
// @Summary Obtener aprobadores por reasignación
// @Description Devuelve la lista de usuarios que pueden aprobar una solicitud según reglas y grupo
// @Tags FlowRequest
// @Accept json
// @Produce json
// @Param id path int true "ID de la solicitud"
// @Success 200 {array} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /admin/process/aprobadores/{id} [get]
func (h *FlowRequestHandler) GetAprobadoresHandler(w http.ResponseWriter, r *http.Request) {
	// Obtener ID de la URL
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "id inválido", "")
		return
	}

	// Llamar al servicio para obtener usuarios aprobadores
	listaUsuarios, taskname, err := h.service.ObtenerAprobadorPorReasignacion(id)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	// Retornar la lista de usuarios en JSON
	utils.RespondJSON(w, http.StatusOK, "Usuarios aprobadores obtenidos para: "+*taskname, listaUsuarios)
}

// ReasignarTareaHandler permite reasignar un usuario a una solicitud específica
// @Summary Reasignar tarea
// @Description Reasigna la tarea de un usuario a otro
// @Tags FlowRequest
// @Accept json
// @Produce json
// @Param id path int true "ID de la solicitud"
// @Param body body map[string]interface{} true "usuario_id y comentario"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /admin/process/solicitudes/{id}/reasignar [put]
func (h *FlowRequestHandler) ReasignarTareaHandler(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idParam)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", "")
		return
	}

	var body struct {
		UsuarioID  int    `json:"usuario_id"`
		Comentario string `json:"comentario"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Body inválido", "")
		return
	}

	// Llamar al servicio
	err = h.service.ReasignarTarea(id, body.UsuarioID, body.Comentario)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Tarea reasignada exitosamente", nil)
}

// ModificarComentarioEventoHandler maneja la actualización del comentario del último evento de una solicitud
// @Summary Modificar comentario del último evento
// @Description Modifica el comentario del último evento relacionado con una solicitud
// @Tags FlowRequest
// @Accept json
// @Produce json
// @Param id path int true "ID de la solicitud"
// @Param body body map[string]interface{} true "comentario"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /admin/process/solicitudes/{id}/evento/comentario [put]
func (h *FlowRequestHandler) ModificarComentarioEventoHandler(w http.ResponseWriter, r *http.Request) {
	// Obtener ID de la solicitud desde la URL
	idParam := chi.URLParam(r, "id")
	solicitudID, err := strconv.Atoi(idParam)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "ID de solicitud inválido", "")
		return
	}

	// Decodificar el cuerpo de la solicitud para obtener el nuevo comentario
	var body struct {
		Comentario string `json:"comentario"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.RespondError(w, http.StatusBadRequest, "Cuerpo de la solicitud inválido", "")
		return
	}

	// Llamar al servicio para modificar el comentario del último evento
	err = h.service.ModificarComentarioEvento(solicitudID, body.Comentario)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	// Responder con éxito
	utils.RespondJSON(w, http.StatusOK, "Comentario del evento actualizado exitosamente", nil)
}

// ObtenerImagenInstanciaHandler devuelve la imagen del diagrama (Data URI base64)
// @Summary Obtener imagen del diagrama de una instancia
// @Description Devuelve la imagen (Data URI base64) del diagrama BPMN de la instancia en KIE Server
// @Tags FlowRequest
// @Produce json
// @Param containerId path string true "ID del contenedor (por ejemplo: Solicitud_Anticipo_Rendicion_Gastos_1.0.0-SNAPSHOT)"
// @Param instanceId  path string true "ID de la instancia de proceso (por ejemplo: 93)"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Router /admin/process/containers/{containerId}/instances/{instanceId}/image [get]
func (h *FlowRequestHandler) ObtenerImagenInstanciaHandler(w http.ResponseWriter, r *http.Request) {
	containerID := chi.URLParam(r, "containerId")
	instanceID := chi.URLParam(r, "instanceId")

	if containerID == "" || instanceID == "" {
		utils.RespondError(w, http.StatusBadRequest, "Parámetros inválidos: containerId y instanceId son requeridos", "")
		return
	}

	// Llama a tu servicio (usa PNG por defecto según tu implementación)
	dataURI, contentType, err := h.service.ObtenerImagen(containerID, instanceID)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, err.Error(), "")
		return
	}

	payload := map[string]interface{}{
		"dataUri":     dataURI,     // listo para <img src="...">
		"contentType": contentType, // p.ej. "image/png"
		"containerId": containerID,
		"instanceId":  instanceID,
	}

	utils.RespondJSON(w, http.StatusOK, "Imagen generada correctamente", payload)
}
func (h *FlowRequestHandler) RejectReportHandler(w http.ResponseWriter, r *http.Request) {
	traceId := r.Header.Get("x-trace-id")
	//ctx :=context.WithValue( r.Context(), "traceId", traceId)
	ctx := utils.SetTraceID(r.Context(), traceId)
	idParam := chi.URLParam(r, "id")

	id, err := strconv.Atoi(idParam)
	if err != nil {
		utils.RespondError(w, http.StatusBadRequest, "id inválido", "")
		return
	}
	dataURI, errs := h.service.RejectReport(ctx, id)
	if errs.ErrorApp == true {
		utils.RespondError(w, http.StatusBadRequest, errs.Message, "")
		return
	}

	utils.RespondJSON(w, http.StatusOK, "Rendicion rechazada exitosamente", dataURI)
}
