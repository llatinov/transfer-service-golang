package main

import (
	"log"
	"os"
	"transfer-service-golang/internal/api"
	"transfer-service-golang/internal/db"
	"transfer-service-golang/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "postgres://postgres:password@localhost:5432/transferdb?sslmode=disable"
	}

	dbConn, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect DB: %v", err)
	}
	if err := db.AutoMigrate(dbConn); err != nil {
		log.Fatalf("migration failed: %v", err)
	}

	svc := &service.TransferService{
		Repo:      service.NewGormAccountRepository(dbConn),
		Publisher: &service.MockPublisher{},
	}

	handler := &api.Handler{TransferService: svc}

	r := gin.Default()
	handler.RegisterRoutes(r)

	log.Println("Server started on :8080")
	r.Run(":8080")
}
