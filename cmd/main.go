package main

import (
	"fmt"
	"net/http"

	"github.com/joho/godotenv"
	"github.com/julienschmidt/httprouter"
	"github.com/lakeside763/pismo/internal/handler"
	"github.com/lakeside763/pismo/internal/infra/db"
	"github.com/lakeside763/pismo/internal/repository"
	"github.com/lakeside763/pismo/internal/route"
	"github.com/lakeside763/pismo/internal/service"
	"github.com/lakeside763/pismo/pkg/config"
	"github.com/lakeside763/pismo/pkg/logger"
	log "github.com/sirupsen/logrus"
)

func init() {
	err := godotenv.Load()
	if err != nil {
		log.Println("Error loading .env file")
	}
}

func main() {
	logger.Init()
	log := logger.Log
	
	log.Info("Starting the application...")

	// Load configuration
	cfg := config.NewConfig()

	// Initialize database connection
	db, err := db.Connect(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Could not connect to the database: %v", err)
	}
	defer db.Close()

	// Initialize Account Repositories, Services, and Handlers
	accountRepo := repository.NewAccountRepository(db)
	accountService := service.NewAccountService(accountRepo)
	accountHandler := handler.NewAccountHandler(accountService)

	// Initialize Transaction Repositories, Services, and Handlers
	transactionRepo := repository.NewTransactionRepository(db)
	transactionService := service.NewTransactionService(transactionRepo)
	transactionHandler := handler.NewTransactionHandler(transactionService)

	// Setup routes and start the server here
	router := httprouter.New()
	route.NewAccountRoute(router, accountHandler)
	route.NewTransactionRoute(router, transactionHandler)
	route.NewDocsRoute(router) // Add Swagger documentation routes

	log.Info("API documentation available at:")
	log.Infof("  - OpenAPI Spec: http://localhost:%d/openapi.yaml", cfg.Port)
	log.Infof("  - Swagger UI: http://localhost:%d/swagger/", cfg.Port)

	log.Infof("Application started successfully on port: %d", cfg.Port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), router))
}
