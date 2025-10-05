package middleware

import (
	"errors"

	"mermate/internal/domain"
	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"
	"mermate/internal/services/auth"
	"mermate/internal/transport/rest/dtos"

	"github.com/gofiber/fiber/v2"
)

type AuthMiddleware struct {
	authService *auth.AuthService
}

func NewAuthMiddleware(authService *auth.AuthService) *AuthMiddleware {
	return &AuthMiddleware{
		authService: authService,
	}
}

func (m *AuthMiddleware) Authenticate() fiber.Handler {
	return func(c *fiber.Ctx) error {
		ctx := context.FromContext(c.UserContext())

		token := c.Get("Authorization")
		if token == "" {
			logger.New(ctx).Error().Msg("authMiddleware: missing Authorization header")
			return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeUnauthorized,
				Title:  dtos.ErrTitleUnauthorized,
				Detail: "Missing or invalid token",
			})
		}

		if len(token) > 7 && token[:7] == "Bearer " {
			token = token[7:]
		} else {
			logger.New(ctx).Error().Msg("authMiddleware: invalid token format")

			return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeUnauthorized,
				Title:  dtos.ErrTitleUnauthorized,
				Detail: "Invalid token format. Please use Bearer token",
			})
		}

		userId, err := m.authService.ValidateToken(ctx, token, "access")
		if err != nil {
			logger.New(ctx).Error().Err(err).Msg("authMiddleware: invalid token")
			if errors.Is(err, domain.ErrExpiredToken) {
				return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
					Code:   dtos.ErrCodeUnauthorized,
					Title:  dtos.ErrTitleUnauthorized,
					Detail: "Token expired",
				})
			}
			return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeUnauthorized,
				Title:  dtos.ErrTitleUnauthorized,
				Detail: "Invalid token",
			})
		}

		ctx.SetUserId(userId)
		c.SetUserContext(ctx)

		return c.Next()
	}
}
