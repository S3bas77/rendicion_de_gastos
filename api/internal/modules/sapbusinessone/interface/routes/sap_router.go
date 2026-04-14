package routes

import (
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/modules/adm/infrastructure/repository"
	gastosRepository "GoTest/internal/modules/gastos/infrastructure/repository"
	mastersRepository "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/modules/sapbusinessone/application/usecase"
	infrastructure "GoTest/internal/modules/sapbusinessone/infrastructure/external_api"
	"GoTest/internal/modules/sapbusinessone/interface/rest"

	"gorm.io/gorm"

	"time"

	"github.com/go-chi/chi/v5"
)

func SapRoutes(router chi.Router, db *gorm.DB, cfgProv ports.RedisConfigProvider) {
	// Crear cliente genérico para SAP Service Layer
	client := infrastructure.NewGenericClient(3, 1*time.Second) // 3 reintentos, 1s inicial
	user := repository.NewUsuarioRepository(db)
	areas:= mastersRepository.NewPracticalAreaRepo(db)
	subareas:= mastersRepository.NewSubareaRepo(db)
	solicitud := repository.NewRequestRepository(db)
	desembolso := mastersRepository.NewDisbursementRepository(db)
	rendicion := gastosRepository.NewRendicionCabeceraRepository(db)
	detalle := gastosRepository.NewRendicionDetalleRepository(db)
	regions := mastersRepository.NewRegionalesRepo(db)
	service := usecase.NewSapService(solicitud, *client, desembolso, rendicion, detalle, cfgProv, regions, user,areas,subareas)
	handler := rest.NewSapHandler(service)

	// Endpoint para procesar pagos a proveedore
	router.Post("/sap/vendor-payment", handler.VendorPaymentHandler)
	router.Post("/sap/vendor-payment/cancel", handler.CancelVendorPaymentHandler)

	// Endpoint para rendicion
	router.Post("/journal-entry", handler.JournalEntryHandler)
}
