package handlers

import (
	"time"

	"mermate/internal/domain"
	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"
	"mermate/internal/services/user"
	"mermate/internal/transport/rest/dtos"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	userService *user.UserService
}

func NewUserHandler(userService *user.UserService) *UserHandler {
	return &UserHandler{
		userService: userService,
	}
}

// GetProfile
// @Summary Get user profile
// @Tags User
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dtos.UserResponse
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 404 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /api/v1/user [get]
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	userId := ctx.GetUserId()

	user, err := h.userService.GetById(ctx, userId)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("GetProfile: failed to get user by id")
		if err == domain.ErrUserNotFound {
			return c.Status(fiber.StatusNotFound).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeNotFound,
				Title:  dtos.ErrTitleNotFound,
				Detail: "User not found",
			})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Internal server error",
		})
	}

	return c.JSON(dtos.UserToResponse(*user))
}

// GetSettings
// @Summary Get user settings
// @Tags User
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dtos.SettingsResponse
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /api/v1/user/settings [get]
func (h *UserHandler) GetSettings(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	userId := ctx.GetUserId()

	settings, err := h.userService.GetSettings(ctx, userId)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("GetSettings: failed to get settings for user")
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Internal server error",
		})
	}

	return c.JSON(dtos.SettingsToResponse(*settings))
}

// UpdateSettings
// @Summary Update user settings
// @Tags User
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param input body dtos.SettingsUpdateRequest true "Settings update data"
// @Success 200 {object} dtos.SettingsResponse
// @Failure 404 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /api/v1/user/settings [put]
func (h *UserHandler) UpdateSettings(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	userId := ctx.GetUserId()

	var req dtos.SettingsUpdateRequest
	if err := c.BodyParser(&req); err != nil {
		logger.New(ctx).Error().Err(err).Msg("UpdateSettings: invalid request body")
		return c.Status(fiber.StatusBadRequest).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeBadRequest,
			Title:  dtos.ErrTitleBadRequest,
			Detail: "Invalid request body",
		})
	}

	newSettings := domain.Settings{
		UserId:    userId,
		Language:  req.Language,
		Theme:     req.Theme,
		UpdatedAt: time.Now(),
	}

	err := h.userService.UpdateSettings(ctx, userId, newSettings)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("UpdateSettings: failed to update settings for user")
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Internal server error",
		})
	}

	updatedSettings, err := h.userService.GetSettings(ctx, userId)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("UpdateSettings: failed to retrieve updated settings for user")
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Internal server error",
		})
	}

	return c.JSON(dtos.SettingsToResponse(*updatedSettings))
}
