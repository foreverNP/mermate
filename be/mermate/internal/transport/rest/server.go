package rest

import (
	stdctx "context"

	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"
	"mermate/internal/transport/rest/handlers"
	"mermate/internal/transport/rest/middleware"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/recover"

	fiberSwagger "github.com/swaggo/fiber-swagger"
)

type Server struct {
	App            *fiber.App
	AuthHandler    *handlers.AuthHandler
	UserHandler    *handlers.UserHandler
	ChatHandler    *handlers.ChatHandler
	MessageHandler *handlers.MessageHandler
	AuthMiddleware *middleware.AuthMiddleware
}

func NewServer(
	authHandler *handlers.AuthHandler, userHandler *handlers.UserHandler,
	chatHandler *handlers.ChatHandler, messageHandler *handlers.MessageHandler,
	authMiddleware *middleware.AuthMiddleware,
) *Server {
	app := fiber.New()

	// Middleware
	app.Use(recover.New())
	app.Use(cors.New())
	app.Use(middleware.RequestLogger())

	return &Server{
		App:            app,
		AuthHandler:    authHandler,
		UserHandler:    userHandler,
		ChatHandler:    chatHandler,
		MessageHandler: messageHandler,
		AuthMiddleware: authMiddleware,
	}
}

func (s *Server) RegisterRoutes() {
	// Service routes
	s.App.Get("/swagger/*", fiberSwagger.WrapHandler)
	s.App.Get("/healthz", func(c *fiber.Ctx) error {
		return c.SendString("OK")
	})

	// Auth
	s.App.Post("/auth/register", s.AuthHandler.Register)
	s.App.Post("/auth/login", s.AuthHandler.Login)
	s.App.Post("/auth/refresh", s.AuthHandler.RefreshToken)
	s.App.Post("/auth/logout", s.AuthHandler.Logout)

	api := s.App.Group("/api", s.AuthMiddleware.Authenticate())

	// Users
	api.Get("/v1/user", s.UserHandler.GetProfile)
	api.Get("/v1/user/settings", s.UserHandler.GetSettings)
	api.Put("/v1/user/settings", s.UserHandler.UpdateSettings)

	// Chats
	api.Post("/v1/chats", s.ChatHandler.CreateChat)
	api.Get("/v1/chats", s.ChatHandler.GetChats)
	api.Delete("/v1/chats/:id", s.ChatHandler.DeleteChat)

	// Messages
	api.Post("/v1/chats/:chatId/messages", s.MessageHandler.SendMessage)
	api.Get("/v1/chats/:chatId/messages", s.MessageHandler.GetMessages)
}

func (s *Server) Start(addr string) error {
	logger.New(context.FromContext(stdctx.Background())).Info().Msgf("Starting server on %s", addr)
	return s.App.Listen(addr)
}

func (s *Server) ShutdownWithContext(ctx context.Context) error {
	logger.New(ctx).Info().Msg("Initiating graceful shutdown...")
	return s.App.ShutdownWithContext(ctx)
}
