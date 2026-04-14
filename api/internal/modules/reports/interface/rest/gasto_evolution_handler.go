package rest

import (
	"GoTest/internal/config"
	app "GoTest/internal/modules/reports/application/usecase"
	"GoTest/internal/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/sirupsen/logrus"
)

type EvolutionHandler struct {
	Service *app.EvolutionService
	Config  *config.Config
}

func NewEvolutionHandler(service *app.EvolutionService, cfg *config.Config) *EvolutionHandler {
	return &EvolutionHandler{Service: service, Config: cfg}
}

type evoQueryRequest struct {
	Range       string
	TZ          string
	ActionEvent string
	//UsuarioID        *uint
	//ClientID         *int
	//ProjectID        *int
	//GroupID          *int
	//ExcludeReembolso bool
	//Status           string
}

func (h *EvolutionHandler) parseQuery(r *http.Request) evoQueryRequest {
	q := r.URL.Query()

	/*parseIntPtr := func(key string) *int {
		if v := q.Get(key); v != "" {
			if n, err := strconv.Atoi(v); err == nil { return &n }
		}
		return nil
	}
	parseUintPtr := func(key string) *uint {
		if v := q.Get(key); v != "" {
			if n, err := strconv.ParseUint(v, 10, 64); err == nil {
				tmp := uint(n); return &tmp
			}
		}
		return nil
	}*/

	return evoQueryRequest{
		Range:       q.Get("range"),
		TZ:          q.Get("tz"),
		ActionEvent: q.Get("action_event"),
		//UsuarioID:        parseUintPtr("usuario_id"),
		//ClientID:         parseIntPtr("client_id"),
		//ProjectID:        parseIntPtr("project_id"),
		//GroupID:          parseIntPtr("group_id"),
		//ExcludeReembolso: q.Get("exclude_reembolso") == "true",
		//Status:           q.Get("status"),
	}
}

// GetEvolution godoc
// @Summary  Serie evolutiva de gastos (labels/values)
// @Tags     Gastos-Analytics
// @Produce  json
// @Param    range              query   string  false  "1M | 3M | 6M | YEAR"  default(YEAR)
// @Param    tz                 query   string  false  "Zona horaria IANA"   default(America/La_Paz)
// @Param    action_event                 query   string  false  "'Registro RG en Sistema contable SAP'"
// @Success  200  {object}  utils.SuccessResponse
// @Failure  500  {object}  utils.ErrorResponse
// @Router   /reportes/analytics/evolution [get]
func (h *EvolutionHandler) GetEvolution(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	q := h.parseQuery(r)

	// --- Logs de entrada ---
	fmt.Printf("[GetEvolution] rawQuery=%q\n", r.URL.RawQuery)
	fmt.Printf("[GetEvolution] ActionEvent(raw)=%q\n", q.ActionEvent)

	normAE := strings.ToLower(strings.TrimSpace(q.ActionEvent))
	fmt.Printf("[GetEvolution] ActionEvent(norm)=%q\n", normAE)

	// --- Inyectar filtro en el contexto (lo que luego lee el repo) ---
	ctx := r.Context()
	if normAE != "" {
		ctx = utils.WithEventsFilter(ctx, &utils.EventsFilter{
			ActionEvent: normAE,
			// TaskNames: []string{...} // si en algún momento decides aceptar ?task=
		})
		fmt.Println("[GetEvolution] EventsFilter injected into context")
	} else {
		fmt.Println("[GetEvolution] No ActionEvent provided; NOT injecting EventsFilter")
	}

	resp, err := h.Service.GetEvolution(ctx, app.EvolutionQuery{
		Range:       app.EvoRange(q.Range),
		TZ:          q.TZ,
		ActionEvent: q.ActionEvent, // opcional
	})
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetEvolution", "error": err}).Error("Error en evolución de gastos")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo evolución", []utils.ErrorDetail{
			{Field: "evolution", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	// éxito
	out := struct {
		Range  string    `json:"range"`
		Labels []string  `json:"labels"`
		Values []float64 `json:"values"`
	}{Range: resp.Range, Labels: resp.Labels, Values: resp.Values}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Evolución de gastos", out))
}

// (opcional) health del submódulo, útil para debug rápido
func (h *EvolutionHandler) Ping(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusOK, true, "ok", map[string]any{"module": "gastos-analytics"}))
}

// Si quieres responder un body de error de ejemplo para tests locales
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
