package routes

import (
	"net/http"

	"GoTest/internal/config"
	"GoTest/internal/modules/gastos/application/usecase"
	"GoTest/internal/modules/gastos/infrastructure/repository"
	httpkpi "GoTest/internal/modules/gastos/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

func KPIRoutes(r chi.Router, conf *config.Config, db *gorm.DB) {
    // existente
    repo := repository.NewKPIRepository(db)
    svc := usecase.NewKPIService(repo)
    h := httpkpi.NewKPIHandler(svc)

    // nuevo
    rendRepo := repository.NewRendicionKPIRepository(db)
    rendSvc := usecase.NewRendicionKPIService(rendRepo)
    rendH := httpkpi.NewRendicionKPIHandler(rendSvc)

    r.Route("/kpis", func(rt chi.Router) {
        rt.MethodFunc(http.MethodGet,  "/resumen",           h.GetResumenTipoKPIGlobal)
        rt.MethodFunc(http.MethodPost, "/resumen",           h.PostResumenTipoKPIGlobal)

        rt.MethodFunc(http.MethodGet,  "/rendicion-resumen", rendH.GetRendicionResumen)
        rt.MethodFunc(http.MethodPost, "/rendicion-resumen", rendH.PostRendicionResumen)
    })
}
