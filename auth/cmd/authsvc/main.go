package main

import (
	"context"
	"crypto/tls"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	"myapps/authsvc/internal/authx"
	"myapps/authsvc/internal/authx/utils"
)

func main() {
	_ = godotenv.Load()

	// --- PostgreSQL ---
	dsn := mustEnv("DATABASE_URL")
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("DB: %v", err)
	}

	// --- Redis ---
	raddr := getenv("REDIS_ADDR", "localhost:6379")
	ruser := os.Getenv("REDIS_USERNAME")
	rpass := os.Getenv("REDIS_PASSWORD")
	rdb := atoi(getenv("REDIS_DB", "0"))
	rds := redis.NewClient(&redis.Options{
		Addr:     raddr,
		Username: ruser,
		Password: rpass,
		DB:       rdb,
	})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := rds.Ping(ctx).Err(); err != nil {
		log.Fatalf("Redis: %v", err)
	}

	// --- Inyección ---
	repo := authx.NewRepo(db)
	store := authx.NewSessionStore(rds)
	mgr := authx.NewManager(repo, store)
	hdl := authx.NewHandlers(mgr) // tus handlers existentes

	metrics := authx.NewMetrics(rds)
	admin := authx.NewAdminHandlers(metrics)

	// --- Router ---
	r := gin.Default()
	r.Use(utils.RequestIDMiddleware())
	r.GET("/health", hdl.Health)

	secured := r.Group("/")
	secured.Use(authx.BasicAuthMulti()) // <--- ahora multi-usuario
	secured.Use(metrics.Middleware())   // <--- registra consumo

	// endpoints existentes
	secured.POST("/auth/headers", hdl.PostAuthHeaders)

	// CRUD de fuentes (si ya los tienes montados)
	secured.GET("/auth/sources", hdl.ListSources)
	secured.GET("/auth/sources/:id", hdl.GetSource)
	secured.POST("/auth/sources", hdl.CreateSource)
	secured.PUT("/auth/sources/:id", hdl.UpdateSource)
	secured.DELETE("/auth/sources/:id", hdl.DeleteSource)
	secured.POST("/auth/sources/:id/test", hdl.TestSource)

	// Admin métricas
	secured.GET("/admin/consumption", admin.GetConsumption)

	// --- HTTP/HTTPS toggle ---
	port := getenv("PORT", "8080")
	httpsEnabled := strings.EqualFold(getenv("HTTPS_ENABLED", "false"), "true")
	httpsAddr := getenv("HTTPS_ADDR", ":8443")
	certFile := os.Getenv("TLS_CERT_FILE")
	keyFile := os.Getenv("TLS_KEY_FILE")

	if httpsEnabled {
		if certFile == "" || keyFile == "" {
			log.Fatal("HTTPS_ENABLED=true pero faltan TLS_CERT_FILE/TLS_KEY_FILE")
		}
		srv := &http.Server{
			Addr:    httpsAddr,
			Handler: r,
			TLSConfig: &tls.Config{
				MinVersion: tls.VersionTLS12,
			},
		}
		log.Printf("🔒 HTTPS habilitado en %s", httpsAddr)
		log.Fatal(srv.ListenAndServeTLS(certFile, keyFile))
	} else {
		log.Printf("🚀 HTTP en :%s", port)
		log.Fatal(r.Run(":" + port))
	}
}

func getenv(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
func mustEnv(k string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	log.Fatalf("missing env %s", k)
	return ""
}
func atoi(s string) int { i, _ := strconv.Atoi(s); return i }
