package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/utils"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type CodeFormHandler struct {
	service *usecase.CodeFormService
	config  *config.Config
}

func NewCodeFormHandler(service *usecase.CodeFormService, cfg *config.Config) *CodeFormHandler {
	return &CodeFormHandler{service: service, config: cfg}
}

// GetSecuence godoc
// @Summary     Obtener codigo secuencial
// @Tags        SequentialCode
// @Description Obtiene el código secuencial para un tipo de formulario específico.
// @Produce     json
// @Param       formType   path      string  true  "formType tipo de formulario 'S' o 'R'"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /admin/code/{formType} [get]
func (h *CodeFormHandler) GetSecuence(w http.ResponseWriter, r *http.Request) {
	formType := chi.URLParam(r, "formType")
	seq, err := h.service.GetSecuence(formType)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetSecuence", "error": err.Description}).Error("No generado")
		utils.RespondError(w, http.StatusBadRequest, "Error al obtener numero secuencial de solicitud", err.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByID", "secuencia": seq}).Info("Numero secuencial generada")
	utils.RespondJSON(w, http.StatusOK, "Generado", seq)

}
