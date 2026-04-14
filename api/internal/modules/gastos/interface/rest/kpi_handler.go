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

// Alias local para que Swagger encuentre el schema del body.
// @name KPIGlobalParams
type KPIGlobalParams = kpidomain.Params

// Estructura y constructor
type KPIHandler struct {
	Service kpiusecase.Service
}

func NewKPIHandler(s kpiusecase.Service) *KPIHandler { return &KPIHandler{Service: s} }

// valores por defecto para flow_states
var defaultFlowStates = []string{
	"Revision y aprobacion Direccion",
	"Revision y Aprobacion - Ant Corp",
}

// GetResumenTipoKPIGlobal godoc
// @Summary     KPI de aprobación por tipo (mismo % global por usuario)
// @Description Devuelve Pendientes, En plazo (aprobadas en plazo), Vencidos (aprobadas fuera de plazo), Rechazadas por tipo (GastoCliente/GastoInterno), y el % de cumplimiento global por usuario.
// @Tags        KPIs
// @Produce     json
// @Param       usuario_id  query     int      false  "ID del usuario (NULL = todos)"
// @Param       flow_states query     []string false  "Estados de etapa de aprobación (CSV: A,B,C)"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /gastos/kpis/aprobacion [get]
func (h *KPIHandler) GetResumenTipoKPIGlobal(w http.ResponseWriter, r *http.Request) {
	var p kpidomain.Params

	// usuario_id
	if v := r.URL.Query().Get("usuario_id"); v != "" {
		id, err := strconv.Atoi(v)
		if err != nil {
			writeRawJSON(w, http.StatusBadRequest, utils.JSONErrorResponse(
				http.StatusBadRequest, "usuario_id inválido",
				[]utils.ErrorDetail{{Field: "usuario_id", Message: err.Error()}},
			))
			return
		}
		p.UsuarioID = &id
	}

	// flow_states CSV
	if fs := r.URL.Query().Get("flow_states"); fs != "" {
		for _, s := range strings.Split(fs, ",") {
			if t := strings.TrimSpace(s); t != "" {
				p.FlowStates = append(p.FlowStates, t)
			}
		}
	}
	if len(p.FlowStates) == 0 {
		p.FlowStates = append([]string(nil), defaultFlowStates...)
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	data, err := h.Service.GetResumenTipoKPIGlobal(ctx, p)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.kpi", "func": "GET", "error": err,
		}).Error("Error KPI")
		writeRawJSON(w, http.StatusInternalServerError, utils.JSONErrorResponse(
			http.StatusInternalServerError, "Error obteniendo KPI", nil,
		))
		return
	}

	writeRawJSON(w, http.StatusOK, utils.JSONResponse(http.StatusOK, true, "KPI calculado", data))
}

// PostResumenTipoKPIGlobal godoc
// @Summary     KPI de aprobación por tipo (body JSON)
// @Description Igual que GET pero recibe parámetros en el body.
// @Tags        KPIs
// @Accept      json
// @Produce     json
// @Param       body  body  KPIGlobalParams  true  "Parámetros (usuario_id opcional, flow_states opcional)"
// @Success     200 {object} utils.SuccessResponse
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /gastos/kpis/aprobacion [post]
func (h *KPIHandler) PostResumenTipoKPIGlobal(w http.ResponseWriter, r *http.Request) {
	var p kpidomain.Params

	defer r.Body.Close()
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		writeRawJSON(w, http.StatusBadRequest, utils.JSONErrorResponse(
			http.StatusBadRequest, "JSON inválido",
			[]utils.ErrorDetail{{Field: "body", Message: err.Error()}},
		))
		return
	}
	if len(p.FlowStates) == 0 {
		p.FlowStates = append([]string(nil), defaultFlowStates...)
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	data, err := h.Service.GetResumenTipoKPIGlobal(ctx, p)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "gastos.kpi", "func": "POST", "error": err,
		}).Error("Error KPI")
		writeRawJSON(w, http.StatusInternalServerError, utils.JSONErrorResponse(
			http.StatusInternalServerError, "Error obteniendo KPI", nil,
		))
		return
	}

	writeRawJSON(w, http.StatusOK, utils.JSONResponse(http.StatusOK, true, "KPI calculado", data))
}
