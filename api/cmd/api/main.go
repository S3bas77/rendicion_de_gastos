// @title API Rendición de Gastos
// @version 1.0
// @description API interna para procesos KIE y SAP
// @host localhost:9092
// @BasePath /api/v1
// @Schemes http
package main

import (
	_ "GoTest/docs"
	"GoTest/internal/config"
	"GoTest/internal/logger"
	"GoTest/internal/middleware"
	miniofx "GoTest/internal/minio"
	usecase "GoTest/internal/modules/adm/application/usecase"
	redisadapter "GoTest/internal/modules/adm/infrastructure/externalapi"
	repository "GoTest/internal/modules/adm/infrastructure/repository"
	webRouter "GoTest/internal/modules/adm/interface/routes"
	gastosRouter "GoTest/internal/modules/gastos/interface/routes"
	kieserverrest "GoTest/internal/modules/kieserver/interface/routes"
	mastersRoutes "GoTest/internal/modules/masters/interface/routes"
	gastoEvolutivoRoute "GoTest/internal/modules/reports/interface/routes"
	sapRouter "GoTest/internal/modules/sapbusinessone/interface/routes"

	// ... imports extra:
	attachmentsRoutes "GoTest/internal/modules/attachments/interface/routes"

	"GoTest/internal/utils"

	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {

	// ==========================
	// Logger
	// ==========================
	logger.InitLogger()

	// ==========================
	// Config
	// ==========================
	conf, err := config.LoadConfig()
	if err != nil {
		logger.Log.Fatal("❌ Error cargando configuración:", err)
	}

	// ==========================
	// DB
	// ==========================
	db := config.GetDatabaseConnection(conf)

	// ==========================
	// RabbitMQ
	// ==========================
	rabbitConn, err := config.GetRabbitMQConnection(conf)
	if err != nil {
		logger.Log.Fatal("❌ No se pudo conectar a RabbitMQ:", err)
	}
	defer rabbitConn.Close()

	rabbitChannel, err := rabbitConn.Channel()
	if err != nil {
		logger.Log.Fatal("❌ No se pudo abrir un canal en RabbitMQ:", err)
	}
	defer rabbitChannel.Close()

	if err := config.EnsureQueueExists(rabbitChannel, "email_queue"); err != nil {
		logger.Log.Fatal("❌ No se pudo asegurar la cola email_queue:", err)
	}

	// ==========================
	// MinIO (cliente + Signer)
	// ==========================
	s3cli, err := config.GetMinioClient(conf)
	if err != nil {
		logger.Log.Fatal("❌ No se pudo crear cliente MinIO:", err)
	}
	s3, err := miniofx.NewS3WithClient(s3cli, miniofx.S3Config{
		Bucket:         conf.MinioBucket,
		PublicEndpoint: conf.PublicMinioEndpoint, // ej. http://localhost:9000 o http://minio:9000
		UseSSL:         conf.MinioUseSSL,
		AccessKey:      conf.MinioAccessKey,
		SecretKey:      conf.MinioSecretKey,
	})
	if err != nil {
		logger.Log.Fatal("❌ Configurando wrapper S3:", err)
	}
	if err := waitBucketReady(s3); err != nil {
		logger.Log.Fatal("❌ No se pudo validar acceso a bucket MinIO:", err)
	}

	// ==========================
	// Redis + parámetros
	// ==========================
	ctx := context.Background()
	r := config.GetRedisClient(conf)
	paramRepo := repository.NewParametrosRepository(db)
	redisManager := utils.NewRedisManager(paramRepo, r, "parametros:")
	if err := redisManager.LoadParamsToRedis(ctx); err != nil {
		logger.Log.Fatal("❌ Error cargando parámetros en Redis:", err)
	}

	// ==========================
	// JWT + Servicios de dominio
	// ==========================
	userRepo := repository.NewUsuarioRepository(db)
	usuarioGrupoRepository := repository.NewUsuarioGrupoRepository(db)
	redisConfigProvider := utils.NewRedisProvider(redisManager, context.Background())

	kvAdapter := redisadapter.NewRedisKVAdapter(r)
	jwtSvc := usecase.NewJWTServiceWithKV(redisConfigProvider, kvAdapter)
	userSvc := usecase.NewUsuarioService(userRepo, jwtSvc, usuarioGrupoRepository, redisConfigProvider, conf.OpenIDUserInfoURL)

	// Email (SMTP)
	smtpSvc := usecase.NewSMTPEmailService(conf)

	// ==========================
	// Router & Middleware
	// ==========================
	router := chi.NewRouter()
	router.Use(middleware.CorsMiddleware)
	router.Use(middleware.JWTMiddleware(jwtSvc)) // <- si quieres JWT global, activa esto
	router.Use(middleware.TraceMiddleware, middleware.LoggingMiddleware)


	// Swagger
	router.Get("/swagger/*", httpSwagger.WrapHandler)

	// ==========================
	// Rutas de negocio
	// ==========================
	// Admin
	router.Route("/api/v1/admin", func(r chi.Router) {
		webRouter.Routes(r, db, rabbitChannel, conf)
		webRouter.FieldTaskRoutes(r, db, conf)
		webRouter.RequestRoutes(r, db)
		webRouter.ExpenseRequestEventsRoutes(r, db, conf)
		webRouter.UsuarioRoutes(r, conf, db, userSvc, smtpSvc, redisConfigProvider)
		webRouter.UsuarioGrupoRoutes(r, conf, db)
		webRouter.PermisosRoutes(r, conf, db)
		webRouter.RolRoutes(r, conf, db)
		webRouter.RolPermisoRoutes(r, conf, db)
		webRouter.GrupoRoutes(r, conf, db)
		webRouter.GrupoRolRoutes(r, conf, db)
		webRouter.ParametrosRoutes(r, conf, db, redisManager)
		webRouter.CodeFormRoutes(r, db, conf)
		webRouter.FlowRequestRoutes(r, conf, smtpSvc, redisConfigProvider)
		webRouter.ViewsRoutes(r, db, conf)
		webRouter.RequestingClientRoutes(r, db)
		webRouter.EmailRoutes(r, conf, rabbitChannel, "email_queue")
		webRouter.ExpenseAssignmentRuleRoutes(r, conf, db)
		webRouter.RequestEmailRoutes(r, conf, smtpSvc, redisConfigProvider)
	})

	// Expense
	router.Route("/api/v1/expense", func(r chi.Router) {
		mastersRoutes.ExpenseDisbursementRoutes(r, conf, db)
		mastersRoutes.ExpenseRequestExecutionRoutes(r, conf, db)
		mastersRoutes.ExpenseRequestModificationRoutes(r, conf, db)
		mastersRoutes.ExpenseRequestLogRoutes(r, conf, db)
	})

	// --------------------------
	// Gastos Routes (API v1 /gastos)
	// --------------------------
	router.Route("/api/v1/gastos", func(r chi.Router) {
		gastosRouter.ExpenseRenditionRoutes(r, conf, db)
		gastosRouter.ExpenseRenditionDetailRoutes(r, conf, db)

		gastosRouter.ReportRoutes(r, conf, db)
		gastosRouter.CuentaContableRoutes(r, conf, db)
		gastosRouter.GastoCategoriaRoutes(r, conf, db)
		gastosRouter.GastoSubcategoriaRoutes(r, conf, db)

		gastosRouter.RendicionRoutes(r, conf, db)
		gastosRouter.ProveedorRoutes(r, conf, db)

		gastosRouter.KPIRoutes(r, conf, db)
	})

	// --------------------------
	// Gastos Routes (API v1 /gastos)
	// --------------------------
	router.Route("/api/v1/reportes", func(r chi.Router) {
		gastoEvolutivoRoute.AnalyticsRoutes(r, conf, db)
	})

	// SAP
	router.Route("/api/v1/sap", func(r chi.Router) {
		sapRouter.MoraRoutes(r, conf)
		sapRouter.ClienteRoutes(r, conf)
		sapRouter.EmployeeRoutes(r, conf)
		sapRouter.SapRoutes(r, db, redisConfigProvider)
	})

	// KIE
	router.Route("/api/v1/kie", func(r chi.Router) {
		kieserverrest.ProcessAndTaskDefinitiosRoutes(r, conf)
		kieserverrest.ProcessImagesRoutes(r, conf)
		kieserverrest.ProcessInstancesRoutes(r, conf)
		kieserverrest.ProcessQueriesRoutes(r, conf)
		kieserverrest.TaskInstancesRoutes(r, conf)
	})

	// Masters
	router.Route("/api/v1/masters", func(r chi.Router) {
		mastersRoutes.BusinessPartnerRoutes(r, conf, db)
		mastersRoutes.StatusRequestRoutes(r, conf, db)
		mastersRoutes.SapCustomerRoutes(r, conf, db)
		mastersRoutes.EmployeeRoutes(r, conf, db)
		mastersRoutes.BusinessUnitRoutes(r, conf, db)
		mastersRoutes.OverduePaymentRoutes(r, conf, db)
		mastersRoutes.CurrencyTypeRoutes(r, conf, db)
		mastersRoutes.PaymentTypeRoutes(r, conf, db)
		mastersRoutes.ProjectRoutes(r, conf, db)
		mastersRoutes.ServiceCatalogRoutes(r, conf, db)
		mastersRoutes.PositionRoutes(r, conf, db)
		mastersRoutes.RegionalesRoutes(r, conf, db)
		mastersRoutes.PracticalAreaRoutes(r, conf, db)
		mastersRoutes.SupplierRoutes(r, conf, db)
		mastersRoutes.BankAccountRoutes(r, conf, db)
		mastersRoutes.DisbursementRoutes(r, conf, db)
		mastersRoutes.SubflowStateRoutes(r, conf, db)
		mastersRoutes.ReferenceCentersRoutes(r, conf, db)
		mastersRoutes.SubareaRoutes(r, conf, db)
	})

	// ==========================
	// Attachments (protegido con JWT)
	// ==========================
	// Ya tienes redisConfigProvider (GetString) que usas en adm/jwt
	router.Route("/api/v1/solicitudes/{id}/attachments", func(r chi.Router) {
		attachmentsRoutes.Routes(r, conf, s3.Cli, db, redisConfigProvider)
	})

	// ==========================
	// Prometheus
	// ==========================
	router.Handle("/metrics", promhttp.Handler())

	// ==========================
	// HTTP Server (único)
	// ==========================
	server := &http.Server{
		Addr:    ":9092",
		Handler: router,
	}

	logger.Log.Info("🚀 Servidor corriendo en http://localhost:9092")
	logger.Log.Fatal(server.ListenAndServe())

}

// espera hasta 2 minutos a que el bucket configurado sea accesible (sin crearlo)
func waitBucketReady(s3 *miniofx.S3) error {
	deadline := time.Now().Add(2 * time.Minute)
	for {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		exists, err := s3.Cli.BucketExists(ctx, s3.Bucket)
		cancel()
		if err == nil && exists {
			logger.Log.Info(fmt.Sprintf("✔️ Bucket %q accesible en MinIO", s3.Bucket))
			return nil
		}
		if time.Now().After(deadline) {
			if err != nil {
				return err
			}
			return fmt.Errorf("bucket %q no existe o no es accesible", s3.Bucket)
		}
		time.Sleep(2 * time.Second)
	}
}
