package rest

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	kpiusecase "GoTest/internal/modules/gastos/application/usecase"
	kpidomain "GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/utils"

	"github.com/sirupsen/logrus"
)

type RendicionKPIHandler struct {
	Service kpiusecase.RendicionService
}

func NewRendicionKPIHandler(s kpiusecase.RendicionService) *RendicionKPIHandler {
	return &RendicionKPIHandler{Service: s}
}

// ===================== DTOs para Swagger =====================

// RendicionKPIResponse representa lo que devuelve el endpoint.
type RendicionKPIResponse struct {
	KPIPct                  float64 `json:"kpi_pct"`
	KPIClientePct           float64 `json:"kpi_cliente_pct"`
	MontoPendiente          float64 `json:"monto_pendiente"`
	ReembolsoPendiente      float64 `json:"reembolso_pendiente"`
	Pendientes              int     `json:"pendientes"`
	EnPlazo                 int     `json:"en_plazo"`
	Vencidos                int     `json:"vencidos"`
	Rechazados              int     `json:"rechazados"`
	CntReembolsoPendiente   int     `json:"cnt_reembolso_pendiente"`
	MaxVencidaRequestNumber string  `json:"max_vencida_request_number"`
	MaxVencidaTaskName      string  `json:"max_vencida_task_name"`
	MaxVencidaDeadline      string  `json:"max_vencida_deadline"`
	MaxVencidaDias          int     `json:"max_vencida_dias"`
}

// RendicionKPIRequest es SOLO para el POST, porque swag no soporta el struct inline.
type RendicionKPIRequest struct {
	UsuarioID *int     `json:"usuario_id"`
	Hoy       *string  `json:"hoy,omitempty"`
	TaskNames []string `json:"task_names,omitempty"`
}

// ===================== Handlers =====================

// GetRendicionResumen godoc
// @Summary     KPI de rendición (plazo contabilidad, plazo cliente, montos y contadores)
// @Description Devuelve KPIs generales, reembolsos y la tarea más vencida.
// @Tags        KPIs
// @Produce     json
// @Param       usuario_id  query     int     false  "ID del usuario (NULL = todos)" example(3)
// @Param hoy    query string false "Fecha de corte (YYYY-MM-DD). Si se omite, se usa la fecha actual."
// @Param desde  query string false "Fecha inicial del rango (YYYY-MM-DD). Si se omite, no se filtra por inicio."
// @Param hasta  query string false "Fecha final del rango (YYYY-MM-DD). Si se omite, no se filtra por fin."
// @Param       task_names  query     string  false  "CSV de tasks para contadores"
// @Success     200 {object} utils.SuccessResponse{data=rest.RendicionKPIResponse}
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /gastos/kpis/rendicion-resumen [get]
func (h *RendicionKPIHandler) GetRendicionResumen(w http.ResponseWriter, r *http.Request) {
	var p kpidomain.RendicionParams

	if v := r.URL.Query().Get("usuario_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			writeRawJSON(w, http.StatusBadRequest, utils.JSONErrorResponse(http.StatusBadRequest, "usuario_id inválido", nil))
			return
		}
		p.UsuarioID = &id
	}

	if v := r.URL.Query().Get("hoy"); v != "" {
		p.Hoy = &v
	}

	var taskNames []string
	if v := r.URL.Query().Get("task_names"); v != "" {
		for _, t := range strings.Split(v, ",") {
			if s := strings.TrimSpace(t); s != "" {
				taskNames = append(taskNames, s)
			}
		}
	}

	if v := r.URL.Query().Get("desde"); v != "" {
		p.Desde = &v
	}
	if v := r.URL.Query().Get("hasta"); v != "" {
		p.Hasta = &v
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	data, err := h.Service.GetRendicionKPIResumen(ctx, p, taskNames)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.kpi.rendicion",
			"func":   "GET",
			"error":  err,
		}).Error("Error KPI rendición")
		writeRawJSON(w, http.StatusInternalServerError, utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo KPI", nil))
		return
	}

	writeRawJSON(w, http.StatusOK, utils.JSONResponse(http.StatusOK, true, "KPI calculado", data))
}

// PostRendicionResumen godoc
// @Summary     KPI de rendición (body JSON)
// @Description Igual que GET pero recibe los parámetros en el body.
// @Tags        KPIs
// @Accept      json
// @Produce     json
// @Param       body  body  rest.RendicionKPIRequest  true  "Parámetros"
// @Success     200 {object} utils.SuccessResponse{data=rest.RendicionKPIResponse}
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /gastos/kpis/rendicion-resumen [post]
func (h *RendicionKPIHandler) PostRendicionResumen(w http.ResponseWriter, r *http.Request) {
	var body RendicionKPIRequest
	defer r.Body.Close()

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		writeRawJSON(w, http.StatusBadRequest, utils.JSONErrorResponse(http.StatusBadRequest, "JSON inválido", nil))
		return
	}

	p := kpidomain.RendicionParams{
		UsuarioID: body.UsuarioID,
		Hoy:       body.Hoy,
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	data, err := h.Service.GetRendicionKPIResumen(ctx, p, body.TaskNames)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.kpi.rendicion",
			"func":   "POST",
			"error":  err,
		}).Error("Error KPI rendición")
		writeRawJSON(w, http.StatusInternalServerError, utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo KPI", nil))
		return
	}

	writeRawJSON(w, http.StatusOK, utils.JSONResponse(http.StatusOK, true, "KPI calculado", data))
}
