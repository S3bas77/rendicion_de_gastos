package config

import (
	"fmt"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

// GetDB retorna la conexión a la base de datos
func GetDatabaseConnection(cfg *Config) *gorm.DB {
	//DBDSN := "host="+conf.DBHost + " " + "user="+cfg.DBUser + " " + "password="+cfg.DBPassword + " " + "dbname="+cfg.DBName + " " + "port="+strconv.Itoa(cfg.DBPort)

	// Data Source Name
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=disable",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName,
	)

	//db, err := sqlx.Open("postgres", dsn)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		log.Fatalf("❌ Failed to connect to the database: %v", err)
	}

	// Verify the connection
	/* if err := db.Ping(); err != nil {
		log.Fatalf("❌ Database connection failed: %v", err)
	} */
	DB = db
	log.Println("✅ Database connection established successfully")
	return db
}
