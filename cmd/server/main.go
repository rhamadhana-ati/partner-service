package main

import (
	"context"
	"log"

	"partner-service/internal/infrastructure/config"
	"partner-service/internal/infrastructure/persistence"
	"partner-service/internal/interface/http"
	"partner-service/internal/usecase"

	echojwt "github.com/labstack/echo-jwt/v4"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	_ "partner-service/docs" // Import generated docs

	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Partner Service API
// @version 1.0
// @description This is a sample service for managing partners.
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @host localhost:8080
// @BasePath /
func main() {
	// 1. Load Config
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// 2. Connect to MongoDB
	ctx := context.Background()
	_, db, err := persistence.NewMongoClient(ctx, cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer func() {
		// In a real app we might better manage the client lifecycle
		// But here we just let it run.
		// client.Disconnect(ctx)
	}()

	// Ensure we have a valid db connection (NewMongoClient does ping)
	log.Println("Connected to MongoDB!")

	// 3. Init Layers
	partnerRepo := persistence.NewPartnerRepository(db)
	partnerUsecase := usecase.NewPartnerUsecase(partnerRepo)
	partnerHandler := http.NewPartnerHandler(partnerUsecase)

	// Message Templates
	mtRepo := persistence.NewMessageTemplateRepository(db)
	mtUsecase := usecase.NewMessageTemplateUsecase(mtRepo, partnerRepo)
	// 4. Init Echo
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	// Init Handlers with Echo dependency
	mtHandler := http.NewMessageTemplateHandler(e, mtUsecase)
	healthHandler := http.NewHealthHandler(db)
	authHandler := http.NewAuthHandler(cfg)

	// Swagger
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	// Public Routes
	e.GET("/health", healthHandler.HealthCheck)
	e.POST("/login", authHandler.Login)

	// Protected Routes
	// Apply JWT middleware to a sub-group
	r := e.Group("")
	r.Use(echojwt.WithConfig(echojwt.Config{
		SigningKey: []byte(cfg.JWTSecret),
	}))

	partnerHandler.RegisterRoutes(r)
	mtHandler.RegisterRoutes(r)

	// 5. Start Server
	log.Printf("Starting server on port %s", cfg.Port)
	if err := e.Start(":" + cfg.Port); err != nil {
		e.Logger.Fatal(err)
	}
}
