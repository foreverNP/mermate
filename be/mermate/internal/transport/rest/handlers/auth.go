package handlers

import (
	"errors"
	"time"

	"mermate/internal/domain"
	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"
	"mermate/internal/services/auth"
	"mermate/internal/services/user"
	"mermate/internal/transport/rest/dtos"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService *auth.AuthService
	userService *user.UserService
}

func NewAuthHandler(authService *auth.AuthService, userService *user.UserService) *AuthHandler {
	return &AuthHandler{
		authService: authService,
		userService: userService,
	}
}

// Register
// @Summary User registration
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body dtos.UserRegisterRequest true "User registration data"
// @Success 201
// @Failure 400 {object} dtos.ErrorResponse
// @Failure 409 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /auth/register [post]
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	var req dtos.UserRegisterRequest
	if err := c.BodyParser(&req); err != nil {
		logger.New(ctx).Error().Err(err).Msg("Register: invalid request body")
		return c.Status(fiber.StatusBadRequest).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeBadRequest,
			Title:  dtos.ErrTitleBadRequest,
			Detail: "Invalid request body",
		})
	}

	// TODO: _
	_, err := h.userService.Register(ctx, req.Email, req.Email, req.Password)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("Register: failed to register user")
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			return c.Status(fiber.StatusConflict).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeConflict,
				Title:  dtos.ErrTitleConflict,
				Detail: "User already exists",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Failed to register user",
		})
	}

	return c.SendStatus(fiber.StatusCreated)
}

// Login
// @Summary User login
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body dtos.UserLoginRequest true "Data for login"
// @Success 200 {object} dtos.TokenResponse
// @Failure 400 {object} dtos.ErrorResponse
// @Failure 401 {object} dtos.ErrorResponse
// @Router /auth/login [post]
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	var req dtos.UserLoginRequest
	if err := c.BodyParser(&req); err != nil {
		logger.New(ctx).Error().Err(err).Msg("Login: invalid request body")
		return c.Status(fiber.StatusBadRequest).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeBadRequest,
			Title:  dtos.ErrTitleBadRequest,
			Detail: "Invalid request body",
		})
	}

	token, err := h.authService.Login(ctx, req.Email, req.Password)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("Login: authentication failed")
		return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeUnauthorized,
			Title:  dtos.ErrTitleUnauthorized,
			Detail: "Invalid credentials",
		})
	}

	response := dtos.TokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresAt:    token.ExpiresAt.Format(time.RFC3339),
	}

	return c.JSON(response)
}

// RefreshToken
// @Summary Refresh tokens
// @Tags Auth
// @Accept json
// @Produce json
// @Param input body dtos.TokenRefreshRequest true "Refresh token"
// @Success 200 {object} dtos.TokenResponse
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /auth/refresh [post]
func (h *AuthHandler) RefreshToken(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	var req dtos.TokenRefreshRequest
	if err := c.BodyParser(&req); err != nil {
		logger.New(ctx).Error().Err(err).Msg("RefreshToken: invalid request body")
		return c.Status(fiber.StatusBadRequest).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeBadRequest,
			Title:  dtos.ErrTitleBadRequest,
			Detail: "Invalid request body",
		})
	}

	token, err := h.authService.RefreshToken(ctx, req.RefreshToken)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("RefreshToken: failed to refresh token")
		return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeUnauthorized,
			Title:  dtos.ErrTitleUnauthorized,
			Detail: "Failed to refresh token",
		})
	}

	response := dtos.TokenResponse{
		AccessToken:  token.AccessToken,
		RefreshToken: token.RefreshToken,
		ExpiresAt:    token.ExpiresAt.Format(time.RFC3339),
	}

	return c.JSON(response)
}

// Logout
// @Summary User logout
// @Tags Auth
// @Security BearerAuth
// @Produce json
// @Success 200
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /auth/logout [post]
func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	token := c.Get("Authorization")
	if token == "" {
		logger.New(ctx).Warn().Msg("Logout: missing Authorization header")
		return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeUnauthorized,
			Title:  dtos.ErrTitleUnauthorized,
			Detail: "Missing token",
		})
	}

	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	} else {
		logger.New(ctx).Warn().Msg("Logout: invalid token format")
		return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeUnauthorized,
			Title:  dtos.ErrTitleUnauthorized,
			Detail: "Invalid token format. Please use Bearer token",
		})
	}

	err := h.authService.RevokeToken(ctx, token)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("Logout: failed to revoke token")
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Failed to logout",
		})
	}

	return c.SendStatus(fiber.StatusOK)
}
