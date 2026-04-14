package routes

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/gastos/application/usecase"
	"GoTest/internal/modules/gastos/infrastructure/repository"
	"GoTest/internal/modules/gastos/interface/rest"

	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
)

// Registra todas las rutas de Rendición (cabecera + detalle)
func RendicionRoutes(router chi.Router, cfg *config.Config, db *gorm.DB) {
	// ==== Cabecera ====
	cabRepo := repository.NewRendicionCabeceraRepository(db)
	cabSvc := usecase.NewRendicionCabeceraService(cabRepo)
	cabHandler := rest.NewRendicionCabeceraHandler(cabSvc, cfg)

	// CRUD cabeceras
	router.Get("/rendiciones", cabHandler.Listar)
	router.Post("/rendiciones", cabHandler.Create)
	router.Get("/rendiciones/{id}", cabHandler.GetByID)
	router.Put("/rendiciones/{id}", cabHandler.Update)
	router.Delete("/rendiciones/{id}", cabHandler.Delete)

	// Extra: buscar cabecera por request_number
	router.Get("/rendiciones/request/{request_number}", cabHandler.GetByRequestNumber)

	// ==== Detalle ====
	detRepo := repository.NewRendicionDetalleRepository(db)
	detSvc := usecase.NewRendicionDetalleService(detRepo)
	detHandler := rest.NewRendicionDetalleHandler(detSvc, cfg)

	// CRUD detalles
	router.Get("/rendiciones/detalle", detHandler.Listar)
	router.Post("/rendiciones/detalle", detHandler.Create)
	router.Get("/rendiciones/detalle/{id}", detHandler.GetByID)
	router.Put("/rendiciones/detalle/{id}", detHandler.Update)
	router.Delete("/rendiciones/detalle/{id}", detHandler.Delete)
	router.Delete("/rendiciones/detalle/{id}", detHandler.Delete)
	router.Get("/rendiciones/detalle/by-user", detHandler.ListByUserCreated)
    router.Get("/rendiciones/detalle/by-parent", detHandler.ListByParentTipo)          // 👈 nuevo
    router.Get("/rendiciones/detalle/by-user-parent", detHandler.ListByUserAndParent) 

	// Extra: listar detalles por ID de cabecera
	router.Get("/rendiciones/{cabecera_id}/detalles", detHandler.GetByCabeceraID)
}
