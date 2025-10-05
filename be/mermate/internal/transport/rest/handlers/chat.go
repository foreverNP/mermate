package handlers

import (
	"errors"

	"mermate/internal/domain"
	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"
	"mermate/internal/services/chat"
	"mermate/internal/transport/rest/dtos"

	"github.com/gofiber/fiber/v2"
)

type ChatHandler struct {
	chatService *chat.ChatService
}

func NewChatHandler(chatService *chat.ChatService) *ChatHandler {
	return &ChatHandler{
		chatService: chatService,
	}
}

// CreateChat
// @Summary Create a new chat
// @Tags Chats
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param input body dtos.ChatCreateRequest true "Details of the chat to create"
// @Success 201 {object} dtos.ChatResponse
// @Failure 400 {object} dtos.ErrorResponse
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /api/v1/chats [post]
func (h *ChatHandler) CreateChat(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	userId := ctx.GetUserId()

	var req dtos.ChatCreateRequest
	if err := c.BodyParser(&req); err != nil {
		logger.New(ctx).Error().Err(err).Msg("CreateChat: invalid request body")
		return c.Status(fiber.StatusBadRequest).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeBadRequest,
			Title:  dtos.ErrTitleBadRequest,
			Detail: "Invalid request body",
		})
	}

	chat, err := h.chatService.CreateChat(ctx, userId, req.Title)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("CreateChat: failed to create chat")
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Failed to create chat",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(dtos.ChatToResponse(chat))
}

// GetChats
// @Summary Get all chats for the user
// @Tags Chats
// @Security BearerAuth
// @Produce json
// @Success 200 {object} dtos.ChatListResponse
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /api/v1/chats [get]
func (h *ChatHandler) GetChats(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	userId := ctx.GetUserId()

	chats, err := h.chatService.GetChatsByUserId(ctx, userId)
	if err != nil {
		logger.New(ctx).Error().Err(err).Msg("GetChats: failed to get chats for user")
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Failed to retrieve chats",
		})
	}

	return c.JSON(dtos.ChatsToResponse(chats))
}

// DeleteChat
// @Summary Delete a chat
// @Tags Chats
// @Security BearerAuth
// @Produce json
// @Param id path string true "Chat ID"
// @Success 200
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 404 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /api/v1/chats/{id} [delete]
func (h *ChatHandler) DeleteChat(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	userId := ctx.GetUserId()
	chatId := c.Params("id")

	err := h.chatService.DeleteChat(ctx, chatId, userId)
	if err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			logger.New(ctx).Warn().Msgf("DeleteChat: chat not found: %s", chatId)
			return c.Status(fiber.StatusNotFound).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeNotFound,
				Title:  dtos.ErrTitleNotFound,
				Detail: "Chat not found",
			})
		}
		if errors.Is(err, domain.ErrUnauthorized) {
			logger.New(ctx).Warn().Msgf("DeleteChat: unauthorized attempt to delete chat %s by user %s", chatId, userId)
			return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeUnauthorized,
				Title:  dtos.ErrTitleUnauthorized,
				Detail: "Unauthorized",
			})
		}
		logger.New(ctx).Error().Err(err).Msgf("DeleteChat: failed to delete chat %s", chatId)
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Failed to delete chat",
		})
	}

	return c.SendStatus(fiber.StatusOK)
}
