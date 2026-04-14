package rest

import (
	"net/http"
	"strconv"

	"GoTest/internal/logger"
	"GoTest/internal/modules/gastos/application/usecase"
	"github.com/go-chi/chi/v5"
)

type ReportHandler struct {
	Svc *usecase.ReportPDFService
}

func NewReportHandler(svc *usecase.ReportPDFService) *ReportHandler {
	return &ReportHandler{Svc: svc}
}

// GetExpenseRequestPDF godoc
// @Summary      Descargar PDF de Solicitud de Gastos
// @Description  Genera un PDF (wkhtmltopdf) desde la plantilla HTML para la solicitud indicada
// @Tags         Reportes
// @Produce      application/pdf
// @Produce      application/json
// @Param        id   path      int  true  "ID de la solicitud (ExpenseRequest)"
// @Success      200  {file}    file  "PDF generado"
// @Failure      400  {object}  utils.ErrorResponse
// @Failure      404  {object}  utils.ErrorResponse
// @Failure      500  {object}  utils.ErrorResponse
// @Router       /gastos/reports/expense-request/{id} [get]
func (h *ReportHandler) GetExpenseRequestPDF(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil || id <= 0 {
		http.Error(w, "id inválido", http.StatusBadRequest)
		return
	}

	pdfBytes, err := h.Svc.GenerateExpenseRequestPDF(r.Context(), id)
	if err != nil {
		logger.Log.Errorf("generando PDF id=%d: %v", id, err)
		http.Error(w, "no se pudo generar el PDF", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=solicitud_"+idStr+".pdf")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(pdfBytes)
}
