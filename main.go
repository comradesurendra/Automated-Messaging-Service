package main

import (
	"os"
	"time"

	"automated-messaging-service/config"
	"automated-messaging-service/data"
	"automated-messaging-service/handlers"
	"automated-messaging-service/middleware"
	"automated-messaging-service/services"
	"automated-messaging-service/utils"

	_ "automated-messaging-service/docs"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title Automated Messaging Service API
// @version 1.0
// @description A messaging service with PostgreSQL and Redis integration
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name x-ins-auth-key

// @tag.name messages
// @tag.description Message management endpoints

// @tag.name auto-send
// @tag.description Automatic message sending endpoints

func main() {
	logger := utils.MainLogger

	logger.Info("Starting Automated Messaging Service")
	cfg, err := config.Load()
	if err != nil {
		logger.Fatal("Failed to load configuration: %v", err)
	}

	// Connect to DB
	db, err := config.InitDB(cfg)
	if err != nil {
		logger.Fatal("Failed to connect to database: %v", err)
	}

	// Connect to Redis
	rdb, err := config.InitRedis(cfg)
	if err != nil {
		logger.Fatal("Failed to connect to Redis: %v", err)
	}

	// Wire up the layers
	messageRepo := data.NewMessageRepository(db)
	messageService := services.NewMessageService(messageRepo, rdb, cfg.WebhookURL, cfg.AuthSecret)
	messageHandler := handlers.NewMessageHandler(messageService)

	// Setup router
	if cfg.Environment == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()

	// Add basic middleware (no auth needed)
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	// Health check endpoint
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "healthy"})
	})

	// Swagger endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API v1 routes with auth middleware
	v1 := r.Group("/api/v1")
	v1.Use(middleware.AuthMiddleware(cfg.AuthSecret)) // Apply auth to all v1 routes
	{
		// Automatic message sending routes
		autoSend := v1.Group("/auto-send")
		{
			autoSend.POST("/start", messageHandler.StartAutomaticSending)
			autoSend.POST("/stop", messageHandler.StopAutomaticSending)
		}

		// Message routes
		messages := v1.Group("/messages")
		{
			messages.GET("/sent", messageHandler.GetSentMessages)
		}
	}

	// Start the background message processor
	go func() {
		time.Sleep(2 * time.Second) // wait for server to boot

		messageService.StartAutomaticSending() // ignore error for now

		ticker := time.NewTicker(2 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				messageService.SendUnsentMessages() // fire and forget
			}
		}
	}()

	// Fire it up
	port := os.Getenv("PORT")
	if port == "" {
		port = cfg.Port
	}

	logger.Info("Server starting on port %s", port)
	r.Run(":" + port)
}
