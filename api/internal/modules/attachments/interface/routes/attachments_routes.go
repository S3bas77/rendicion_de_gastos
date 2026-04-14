// internal/modules/attachments/interface/routes/attachments_routes.go
package routes

import (
	"time"

	"GoTest/internal/config"
	"GoTest/internal/modules/attachments/application/usecase"
	cfgport "GoTest/internal/modules/attachments/domain/port"
	"GoTest/internal/modules/attachments/infrastructure/repository"
	"GoTest/internal/modules/attachments/infrastructure/storage"

	"github.com/go-chi/chi/v5"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

// Routes registra los endpoints bajo el router recibido.
// OJO: el caller debe haber hecho algo como:
// router.Route("/api/v1/solicitudes/{id}/attachments", func(r chi.Router) { routes.Routes(r, ...) })
func Routes(r chi.Router, cfg *config.Config, minioCli *minio.Client, db *gorm.DB, confReader cfgport.StringConfig) {
	// Infra
	store := storage.NewMinioStore(minioCli, cfg.MinioBucket)
	repo := repository.NewPGRepo(db)

	// Caso de uso (TTL 15m + bucket + lector de config/parametros)
	svc := usecase.NewService(store, repo, 15*time.Minute, cfg.MinioBucket, confReader)

	// Handler
	h := &Handler{svc: svc}
	// Rutas
	r.Post("/presign-upload", h.PresignUpload)
	r.Post("/", h.Confirm)
	r.Get("/", h.List)
	r.Post("/{attID}/presign-get", h.PresignGet)
	r.Delete("/{attID}", h.Delete)
}
