package handlers

import (
	"errors"

	"mermate/internal/domain"
	"mermate/internal/lib/context"
	"mermate/internal/lib/logger"
	"mermate/internal/services/message"
	"mermate/internal/transport/rest/dtos"

	"github.com/gofiber/fiber/v2"
)

type MessageHandler struct {
	messageService *message.MessageService
}

func NewMessageHandler(messageService *message.MessageService) *MessageHandler {
	return &MessageHandler{
		messageService: messageService,
	}
}

// SendMessage
// @Summary Send a message in a chat
// @Tags Messages
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param chatId path string true "Chat Id"
// @Param input body dtos.MessageSendRequest true "Message details"
// @Success 201 {object} dtos.MessageResponse
// @Failure 400 {object} dtos.ErrorResponse
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 404 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /api/v1/chats/{chatId}/messages [post]
func (h *MessageHandler) SendMessage(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	userId := ctx.GetUserId()
	chatId := c.Params("chatId")

	var req dtos.MessageSendRequest
	if err := c.BodyParser(&req); err != nil {
		logger.New(ctx).Error().Err(err).Msg("SendMessage: invalid request body")
		return c.Status(fiber.StatusBadRequest).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeBadRequest,
			Title:  dtos.ErrTitleBadRequest,
			Detail: "Invalid request body",
		})
	}

	message, err := h.messageService.SendMessage(ctx, chatId, userId, req.Text)
	if err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			logger.New(ctx).Warn().Msgf("SendMessage: chat not found: %s", chatId)
			return c.Status(fiber.StatusNotFound).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeNotFound,
				Title:  dtos.ErrTitleNotFound,
				Detail: "Chat not found",
			})
		}
		if errors.Is(err, domain.ErrUnauthorized) {
			logger.New(ctx).Warn().Msgf("SendMessage: unauthorized attempt to send message to chat %s by user %s", chatId, userId)
			return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeUnauthorized,
				Title:  dtos.ErrTitleUnauthorized,
				Detail: "Unauthorized",
			})
		}
		logger.New(ctx).Error().Err(err).Msgf("SendMessage: failed to send message in chat %s", chatId)
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Failed to send message",
		})
	}

	return c.Status(fiber.StatusCreated).JSON(dtos.MessageToResponse(*message))
}

// GetMessages
// @Summary Get messages in a chat
// @Tags Messages
// @Security BearerAuth
// @Produce json
// @Param chatId path string true "Chat Id"
// @Success 200 {object} dtos.MessageListResponse
// @Failure 401 {object} dtos.ErrorResponse
// @Failure 404 {object} dtos.ErrorResponse
// @Failure 500 {object} dtos.ErrorResponse
// @Router /api/v1/chats/{chatId}/messages [get]
func (h *MessageHandler) GetMessages(c *fiber.Ctx) error {
	ctx := context.FromContext(c.UserContext())

	userId := ctx.GetUserId()
	chatId := c.Params("chatId")

	messages, err := h.messageService.GetMessagesByChatId(ctx, chatId, userId)
	if err != nil {
		if errors.Is(err, domain.ErrChatNotFound) {
			logger.New(ctx).Warn().Msgf("GetMessages: chat not found: %s", chatId)
			return c.Status(fiber.StatusNotFound).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeNotFound,
				Title:  dtos.ErrTitleNotFound,
				Detail: "Chat not found",
			})
		}
		if errors.Is(err, domain.ErrUnauthorized) {
			logger.New(ctx).Warn().Msgf("GetMessages: unauthorized attempt to get messages from chat %s by user %s", chatId, userId)
			return c.Status(fiber.StatusUnauthorized).JSON(dtos.ErrorResponse{
				Code:   dtos.ErrCodeUnauthorized,
				Title:  dtos.ErrTitleUnauthorized,
				Detail: "Unauthorized",
			})
		}
		logger.New(ctx).Error().Err(err).Msgf("GetMessages: failed to get messages for chat %s", chatId)
		return c.Status(fiber.StatusInternalServerError).JSON(dtos.ErrorResponse{
			Code:   dtos.ErrCodeInternalServer,
			Title:  dtos.ErrTitleInternalServer,
			Detail: "Failed to retrieve messages",
		})
	}

	return c.JSON(dtos.MessagesToResponse(messages))
}
