package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/utils"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelRule = models.ExpenseAssignmentRule

type ExpenseAssignmentRuleHandler struct {
	Service *usecase.ExpenseAssignmentRuleService
	Config  *config.Config
}

func NewExpenseAssignmentRuleHandler(service *usecase.ExpenseAssignmentRuleService, cfg *config.Config) *ExpenseAssignmentRuleHandler {
	return &ExpenseAssignmentRuleHandler{Service: service, Config: cfg}
}

// Listar godoc
// @Summary      Listar reglas de asignación de gastos
// @Description  Devuelve el catálogo completo de reglas de asignación de gastos.
// @Tags         ExpenseAssignmentRule
// @Accept       json
// @Produce      json
// @Success      200  {array}   models.ExpenseAssignmentRule  "Listado de reglas"
// @Failure      500  {object}  utils.ErrorResponse           "Error interno"
// @Router       /admin/expense-assignment-rules [get]
func (h *ExpenseAssignmentRuleHandler) Listar(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	list, err := h.Service.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Listar", "error": err}).Error("Error listando reglas")
		http.Error(
			w,
			string(utils.JSONErrorResponse(
				http.StatusInternalServerError,
				"Error listando reglas",
				nil,
			)),
			http.StatusInternalServerError,
		)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", list))
}

// GetByID godoc
// @Summary      Obtener una regla de asignación de gastos por ID
// @Description  Busca una regla por su identificador interno.
// @Tags         ExpenseAssignmentRule
// @Accept       json
// @Produce      json
// @Param        id   path      int  true  "ID de la regla de asignación de gastos"
// @Success      200  {object}  models.ExpenseAssignmentRule  "Regla encontrada"
// @Failure      400  {object}  utils.ErrorResponse           "ID inválido"
// @Failure      404  {object}  utils.ErrorResponse           "Regla no encontrada"
// @Router       /admin/expense-assignment-rule/{id} [get]
func (h *ExpenseAssignmentRuleHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := chi.URLParam(r, "id")
	id64, err := strconv.ParseUint(idStr, 10, 32)
	if err != nil {
		http.Error(
			w,
			string(utils.JSONErrorResponse(
				http.StatusBadRequest,
				"ID inválido",
				[]utils.ErrorDetail{{Field: "id", Message: err.Error()}},
			)),
			http.StatusBadRequest,
		)
		return
	}
	id := int(id64)

	obj, err := h.Service.GetByID(id)
	if err != nil {
		http.Error(
			w,
			string(utils.JSONErrorResponse(
				http.StatusNotFound,
				"Regla no encontrada",
				[]utils.ErrorDetail{{Field: "id", Message: err.Error()}},
			)),
			http.StatusNotFound,
		)
		return
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "Regla encontrada", obj))
}
