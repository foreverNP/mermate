package main

import (
	stdctx "context"
	"os"
	"os/signal"
	"syscall"
	"time"

	_ "mermate/docs"
	"mermate/internal/config"
	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"
	"mermate/internal/repositories/mongo"
	"mermate/internal/repositories/redis"
	"mermate/internal/services/ai"
	"mermate/internal/services/auth"
	"mermate/internal/services/chat"
	"mermate/internal/services/message"
	"mermate/internal/services/user"
	"mermate/internal/transport/rest"
	"mermate/internal/transport/rest/handlers"
	"mermate/internal/transport/rest/middleware"
)

// @title Mermate API
// @version 1.0
// @description This is the API documentation for the Mermate application.

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	log := logger.New(context.FromContext(stdctx.Background()))
	defer logger.CleanUp()

	cfg := config.LoadConfig()

	mongoDB, err := mongo.NewMongoDatabase(cfg.Mongo)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to MongoDB")
	}

	chatRepo := mongo.NewChatMongoRepository(mongoDB)
	userRepo := mongo.NewUserMongoRepository(mongoDB)
	settingsRepo := mongo.NewSettingsMongoRepository(mongoDB)
	messageRepo := mongo.NewMessageMongoRepository(mongoDB)

	tokenRepo, err := redis.NewTokenRepo(cfg.Redis)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to Redis")
	}
	defer tokenRepo.Close()

	aiService := ai.NewAIService(cfg.AIService)
	authService := auth.NewAuthService(userRepo, tokenRepo, cfg.Auth)
	userService := user.NewUserService(userRepo, settingsRepo, cfg.User)
	chatService := chat.NewChatService(chatRepo)
	messageService := message.NewMessageService(messageRepo, chatService, aiService)

	authHandler := handlers.NewAuthHandler(authService, userService)
	userHandler := handlers.NewUserHandler(userService)
	chatHandler := handlers.NewChatHandler(chatService)
	messageHandler := handlers.NewMessageHandler(messageService)

	authMiddleware := middleware.NewAuthMiddleware(authService)

	app := rest.NewServer(authHandler, userHandler, chatHandler, messageHandler, authMiddleware)
	app.RegisterRoutes()

	go func() {
		if err := app.Start("0.0.0.0:8080"); err != nil {
			log.Fatal().Err(err).Msg("Failed to start server")
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	ctx, cancel := stdctx.WithTimeout(stdctx.Background(), 10*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(context.FromContext(ctx)); err != nil {
		log.Fatal().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exiting")
}
