package authx

import (
	"myapps/authsvc/internal/authx/utils"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type AdminHandlers struct {
	Metrics *Metrics
}

func NewAdminHandlers(metrics *Metrics) *AdminHandlers {
	return &AdminHandlers{Metrics: metrics}
}

func (a *AdminHandlers) GetConsumption(c *gin.Context) {
	day := c.Query("date")
	if day == "" {
		tot, err := a.Metrics.Totals(c.Request.Context())
		if err != nil {
			utils.RespondError(c, http.StatusInternalServerError, "Error obteniendo consumo",
				utils.ErrorDetail{Field: "redis", Message: err.Error()},
			)
			return
		}
		utils.RespondOK(c, "Consumo total",
			gin.H{"scope": "total", "as_of": time.Now().Format(time.RFC3339), "totals": tot})
		return
	}
	tot, err := a.Metrics.TotalsByDay(c.Request.Context(), day)
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "Error obteniendo consumo por día",
			utils.ErrorDetail{Field: "redis", Message: err.Error()},
		)
		return
	}
	utils.RespondOK(c, "Consumo diario",
		gin.H{"scope": "day", "day": day, "totals": tot})
}
