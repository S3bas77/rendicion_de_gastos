package routes

import (
    "GoTest/internal/config"
    "GoTest/internal/modules/gastos/application/usecase"
    "GoTest/internal/modules/gastos/interface/rest"
    "github.com/go-chi/chi/v5"
    "gorm.io/gorm"

    admrepo "GoTest/internal/modules/adm/infrastructure/repository"
)

func ReportRoutes(r chi.Router, conf *config.Config, db *gorm.DB) {
    reqRepo := admrepo.NewRequestRepository(db)
    bpRepo  := admrepo.NewViewRepository(db)

    svc := usecase.NewReportPDFServiceWithRepos(db, conf.TemplatesDir, conf.GotenbergURL, reqRepo, bpRepo)
    
    h := rest.NewReportHandler(svc)
    r.Get("/reports/expense-request/{id}", h.GetExpenseRequestPDF)
}





