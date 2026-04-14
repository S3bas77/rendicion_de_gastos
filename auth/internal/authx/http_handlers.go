package authx

import (
	"myapps/authsvc/internal/authx/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Handlers struct {
	mgr *Manager
	// ... (si tienes otros deps)
}

func NewHandlers(mgr *Manager) *Handlers { return &Handlers{mgr: mgr} }

func (h *Handlers) Health(c *gin.Context) {
	utils.RespondOK(c, "ok", gin.H{"service": "authsvc"})
}

// POST /auth/headers
func (h *Handlers) PostAuthHeaders(c *gin.Context) {
	var req HeadersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "JSON inválido",
			utils.ErrorDetail{Field: "body", Message: err.Error()},
		)
		return
	}
	resp, err := h.mgr.GetHeaders(c.Request.Context(), &req)
	if err != nil {
		utils.RespondError(c, http.StatusBadRequest, "No se pudieron obtener headers",
			utils.ErrorDetail{Field: "auth", Message: err.Error()},
		)
		return
	}
	utils.RespondOK(c, "Headers generados", resp)
}
