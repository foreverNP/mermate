package chat

import (
	"context"
	"fmt"
	"time"

	"mermate/internal/domain"
)

type ChatRepository interface {
	CreateChat(ctx context.Context, chat domain.Chat) (domain.Chat, error)
	GetChatsByUserId(ctx context.Context, userId string) ([]domain.Chat, error)
	GetChatById(ctx context.Context, chatId string) (*domain.Chat, error)
	DeleteChat(ctx context.Context, chatId string) error
}

type ChatService struct {
	chatRepo ChatRepository
	// logger   logger.LoggerInterface
}

func NewChatService(chatRepo ChatRepository) *ChatService {
	return &ChatService{
		chatRepo: chatRepo,
	}
}

func (s *ChatService) CreateChat(ctx context.Context, userId string, title string) (domain.Chat, error) {
	op := "[ChatService:CreateChat]"
	chat := domain.Chat{
		UserId:    userId,
		Title:     title,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	chat, err := s.chatRepo.CreateChat(ctx, chat)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("%s failed to create chat: %w", op, err)
	}
	return chat, nil
}

func (s *ChatService) GetChatsByUserId(ctx context.Context, userId string) ([]domain.Chat, error) {
	op := "[ChatService:GetChatsByUserId]"
	chats, err := s.chatRepo.GetChatsByUserId(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s failed to retrieve chats for userId=%s: %w", op, userId, err)
	}
	return chats, nil
}

func (s *ChatService) GetChatById(ctx context.Context, chatId, userId string) (*domain.Chat, error) {
	op := "[ChatService:GetChatById]"
	chat, err := s.chatRepo.GetChatById(ctx, chatId)
	if err != nil {
		return nil, fmt.Errorf("%s failed to retrieve chatId=%s: %w", op, chatId, err)
	}
	if chat == nil {
		return nil, domain.ErrChatNotFound
	}
	if chat.UserId != userId {
		return nil, fmt.Errorf("%s unauthorized access to chatId=%s by userId=%s: %w", op, chatId, userId, domain.ErrUnauthorized)
	}

	return chat, nil
}

func (s *ChatService) DeleteChat(ctx context.Context, chatId, userId string) error {
	op := "[ChatService:DeleteChat]"
	chat, err := s.chatRepo.GetChatById(ctx, chatId)
	if err != nil {
		return fmt.Errorf("%s failed to retrieve chatId=%s for deletion: %w", op, chatId, err)
	}
	if chat == nil {
		return domain.ErrChatNotFound
	}
	if chat.UserId != userId {
		return fmt.Errorf("%s unauthorized deletion attempt for chatId=%s by userId=%s: %w", op, chatId, userId, domain.ErrUnauthorized)
	}
	err = s.chatRepo.DeleteChat(ctx, chatId)
	if err != nil {
		return fmt.Errorf("%s failed to delete chatId=%s: %w", op, chatId, err)
	}
	return nil
}
