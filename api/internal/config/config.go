package config

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/spf13/viper"
)

// Config almacena las configuraciones globales
type Config struct {
	// DB
	DBHost     string `mapstructure:"DB_HOST"`
	DBPort     int    `mapstructure:"DB_PORT"`
	DBUser     string `mapstructure:"DB_USER"`
	DBPassword string `mapstructure:"DB_PASSWORD"`
	DBName     string `mapstructure:"DB_NAME"`

	// Email
	EmailHost     string `mapstructure:"EMAIL_HOST"`
	EmailPort     int    `mapstructure:"EMAIL_PORT"`
	EmailUser     string `mapstructure:"EMAIL_USER"`
	EmailPassword string `mapstructure:"EMAIL_PASSWORD"`
	EmailFrom     string `mapstructure:"EMAIL_FROM"`

	// JWT
	JWTSecret string        `mapstructure:"JWT_SECRET"`
	JWTIssuer string        `mapstructure:"JWT_ISSUER"`
	JWTExpiry time.Duration `mapstructure:"JWT_EXPIRY"`

	// RabbitMQ
	RabbitMQHost     string `mapstructure:"RABBITMQ_HOST"`
	RabbitMQPort     int    `mapstructure:"RABBITMQ_PORT"`
	RabbitMQUser     string `mapstructure:"RABBITMQ_USER"`
	RabbitMQPassword string `mapstructure:"RABBITMQ_PASSWORD"`

	// KIE
	KiesBaseUrl          string        `mapstructure:"KIESERVER_BASEURL"`
	KieserverPath        string        `mapstructure:"KIESERVER_PATH"`
	KieserverservciePath string        `mapstructure:"KIESERVER_SERVICE_PATH"`
	KieserverUser        string        `mapstructure:"KIESERVER_USER"`
	KieserverPass        string        `mapstructure:"KIESERVER_PASS"`
	KieTimeout           time.Duration `mapstructure:"KIESERVER_TIMEOUT"`
	KieContainer         string        `mapstructure:"KIESERVER_SERVICE_PATH_CONTAINER"`
	KieQueries           string        `mapstructure:"KIESERVER_SERVICE_PATH_QUERIES"`

	// SAP B1
	SapBusinessOneBaseUrl          string `mapstructure:"SAP_BUSINESS_ONE_BASEURL"`
	SapBusinessOneBasePathMora     string `mapstructure:"SAP_BUSINESS_ONE_PATH_MORA"`
	SapBusinessOneBasePathCliente  string `mapstructure:"SAP_BUSINESS_ONE_PATH_CLIENTE"`
	SapBusinessOneBasePathEmpleado string `mapstructure:"SAP_BUSINESS_ONE_PATH_EMPLEADO"`

	// Redis
	RedisHost     string        `mapstructure:"REDIS_HOST"`
	RedisPort     int           `mapstructure:"REDIS_PORT"`
	RedisPassword string        `mapstructure:"REDIS_PASSWORD"`
	RedisDB       int           `mapstructure:"REDIS_DB"`
	RedisTTL      time.Duration `mapstructure:"REDIS_TTL"`

	// MinIO (S3)
	MinioEndpoint       string `mapstructure:"MINIO_ENDPOINT"`        // ej: "minio:9000"
	MinioAccessKey      string `mapstructure:"MINIO_ACCESS_KEY"`      // ej: "appuser"
	MinioSecretKey      string `mapstructure:"MINIO_SECRET_KEY"`      // ej: "appsecret123"
	MinioUseSSL         bool   `mapstructure:"MINIO_USE_SSL"`         // false en local
	MinioBucket         string `mapstructure:"MINIO_BUCKET"`          // ej: "adjuntos"
	PublicMinioEndpoint string `mapstructure:"PUBLIC_MINIO_ENDPOINT"` // ej: "http://localhost:9000"
	MinioRegion         string `mapstructure:"MINIO_REGION"`          // ej: "http://localhost:9000"

	// Otros
	AppName           string `mapstructure:"APP_NAME"`
	OpenIDUserInfoURL string `mapstructure:"OPENID_USERINFO_URL"`
	GotenbergURL      string `mapstructure:"GOTENBERG_URL"`
	TemplatesDir      string `mapstructure:"TEMPLATES_DIR"`

	//AUTH
	AUTH_ENDPOINT     string `mapstructure:"AUTH_ENDPOINT"`
	AUTH_AUTORIZATION string `mapstructure:"AUTH_AUTORIZATION"`
	AUTH_METHOD       string `mapstructure:"AUTH_METHOD"`

	// SAP DESEMBOLSOS
	SAP_DISBURSEMENT_PATH        string `mapstructure:"SAP_DISBURSEMENT_PATH"`
	SAP_DISBURSEMENT_METHOD      string `mapstructure:"SAP_DISBURSEMENT_METHOD"`
	SAP_DISBURSEMENT_FORMAT_DATE string `mapstructure:"SAP_DISBURSEMENT_FORMAT_DATE"`

	// SAP JOURNAL ENTRIES
	SAP_JOURNAL_ENTRIES_PATH        string `mapstructure:"SAP_JOURNAL_ENTRIES_PATH"`
	SAP_JOURNAL_ENTRIES_METHOD      string `mapstructure:"SAP_JOURNAL_ENTRIES_METHOD"`
	SAP_JOURNAL_ENTRIES_FORMAT_DATE string `mapstructure:"SAP_JOURNAL_ENTRIES_FORMAT_DATE"`

	SAP_CANCEL_DISBURSEMENT_PATH   string `mapstructure:"SAP_CANCEL_DISBURSEMENT_PATH"`
	SAP_CANCEL_DISBURSEMENT_METHOD string `mapstructure:"SAP_CANCEL_DISBURSEMENT_METHOD"`

	OPENTELEMETRY_COLLECTOR_URL string `mapstructure:"OPENTELEMETRY_COLLECTOR_URL"`

	SAP_INCOMINGPAYMENTS_PATH   string `mapstructure:"SAP_INCOMINGPAYMENTS_PATH"`
	SAP_INCOMINGPAYMENTS_METHOD string `mapstructure:"SAP_INCOMINGPAYMENTS_METHOD"`
}

var GlobalConfig *Config

// LoadConfig carga variables de entorno y .env (si existe), aplica defaults y normaliza.
func LoadConfig() (*Config, error) {
	v := viper.New()

	// Para que X.Y se lea como X_Y, y case-insensitive
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	// Defaults útiles
	v.SetDefault("MINIO_USE_SSL", false)
	v.SetDefault("REDIS_DB", 0)
	v.SetDefault("JWT_EXPIRY", "24h")
	v.SetDefault("REDIS_TTL", "1h")

	// .env opcional (si existe lo carga)
	v.SetConfigFile(".env")
	_ = v.ReadInConfig() // si falla, seguimos con env

	// Bind explícito de claves críticas (sobre todo MINIO_*)
	for _, k := range []string{
		// DB
		"DB_HOST", "DB_PORT", "DB_USER", "DB_PASSWORD", "DB_NAME",
		// Email
		"EMAIL_HOST", "EMAIL_PORT", "EMAIL_USER", "EMAIL_PASSWORD", "EMAIL_FROM",
		// JWT
		"JWT_SECRET", "JWT_ISSUER", "JWT_EXPIRY",
		// Rabbit
		"RABBITMQ_HOST", "RABBITMQ_PORT", "RABBITMQ_USER", "RABBITMQ_PASSWORD",
		// Redis
		"REDIS_HOST", "REDIS_PORT", "REDIS_PASSWORD", "REDIS_DB", "REDIS_TTL",
		// KIE (si no las usas, igual es inocuo)
		"KIESERVER_BASEURL", "KIESERVER_PATH", "KIESERVER_SERVICE_PATH",
		"KIESERVER_USER", "KIESERVER_PASS", "KIESERVER_TIMEOUT",
		"KIESERVER_SERVICE_PATH_CONTAINER", "KIESERVER_SERVICE_PATH_QUERIES",
		// SAP
		"SAP_BUSINESS_ONE_BASEURL", "SAP_BUSINESS_ONE_PATH_MORA",
		"SAP_BUSINESS_ONE_PATH_CLIENTE", "SAP_BUSINESS_ONE_PATH_EMPLEADO",
		// MinIO
		"MINIO_ENDPOINT", "MINIO_ACCESS_KEY", "MINIO_SECRET_KEY",
		"MINIO_USE_SSL", "MINIO_BUCKET", "PUBLIC_MINIO_ENDPOINT",
		// Otros
		"APP_NAME", "OPENID_USERINFO_URL", "GOTENBERG_URL", "TEMPLATES_DIR",
	} {
		_ = v.BindEnv(k)
	}

	// Compatibilidad: si existe MINIO_SECURE y no MINIO_USE_SSL, úsalo
	if v.IsSet("MINIO_SECURE") && !v.IsSet("MINIO_USE_SSL") {
		v.Set("MINIO_USE_SSL", v.GetBool("MINIO_SECURE"))
	}

	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	// Validaciones mínimas para MinIO
	if cfg.MinioEndpoint == "" || cfg.MinioAccessKey == "" || cfg.MinioSecretKey == "" || cfg.MinioBucket == "" {
		return nil, fmt.Errorf("faltan variables de MinIO: MINIO_ENDPOINT, MINIO_ACCESS_KEY, MINIO_SECRET_KEY, MINIO_BUCKET")
	}

	GlobalConfig = &cfg
	log.Println("✅ Config cargada")
	return &cfg, nil
}
