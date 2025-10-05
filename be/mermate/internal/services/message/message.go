package message

import (
	"context"
	"fmt"
	"sync"
	"time"

	"mermate/internal/domain"
	myctx "mermate/internal/lib/context"
)

type AIService interface {
	GenerateAIResponse(ctx myctx.Context, input string) (description string, diagram string, err error)
}

type ChatService interface {
	GetChatById(ctx context.Context, chatId, userId string) (*domain.Chat, error)
}

type MessageRepository interface {
	CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error)
	GetMessagesByChatId(ctx context.Context, chatId string) ([]domain.Message, error)
}

type MessageService struct {
	messageRepo MessageRepository
	chatService ChatService
	aiService   AIService

	cl        *sync.Mutex
	chatInFly map[string]struct{}
}

func NewMessageService(messageRepo MessageRepository, chatService ChatService, aiService AIService) *MessageService {
	return &MessageService{
		messageRepo: messageRepo,
		chatService: chatService,
		aiService:   aiService,

		cl:        &sync.Mutex{},
		chatInFly: make(map[string]struct{}),
	}
}

func (s *MessageService) SendMessage(ctx context.Context, chatId, userId string, text string) (*domain.Message, error) {
	op := "[MessageService:SendMessage]"

	s.cl.Lock()
	if _, ok := s.chatInFly[chatId]; ok {
		s.cl.Unlock()
		return nil, fmt.Errorf("%s chat is already in progress", op)
	}
	s.chatInFly[chatId] = struct{}{}
	defer func() {
		s.cl.Lock()
		defer s.cl.Unlock()
		delete(s.chatInFly, chatId)
	}()
	s.cl.Unlock()

	// Check if chat exists and belongs to the user
	_, err := s.chatService.GetChatById(ctx, chatId, userId)
	if err != nil {
		return nil, fmt.Errorf("%s error retrieving chat: %w", op, err)
	}

	message := domain.Message{
		ChatId:    chatId,
		Sender:    domain.UserSender,
		Text:      text,
		CreatedAt: time.Now(),
	}

	_, err = s.messageRepo.CreateMessage(ctx, message)
	if err != nil {
		return nil, fmt.Errorf("%s error sending message: %w", op, err)
	}

	description, diagram, err := s.aiService.GenerateAIResponse(myctx.FromContext(ctx), text)
	if err != nil {
		return nil, fmt.Errorf("%s error generating diagram: %w", op, err)
	}

	botMessage := domain.Message{
		ChatId:    chatId,
		Sender:    domain.BotSender,
		Text:      description,
		Diagram:   &diagram,
		CreatedAt: time.Now(),
	}

	botMessage, err = s.messageRepo.CreateMessage(ctx, botMessage)
	if err != nil {
		return nil, fmt.Errorf("%s error creating bot message: %w", op, err)
	}

	return &botMessage, nil
}

func (s *MessageService) GetMessagesByChatId(ctx context.Context, chatId, userId string) ([]domain.Message, error) {
	op := "[MessageService:GetMessagesByChatId]"
	_, err := s.chatService.GetChatById(ctx, chatId, userId)
	if err != nil {
		return nil, fmt.Errorf("%s error retrieving chat: %w", op, err)
	}

	messages, err := s.messageRepo.GetMessagesByChatId(ctx, chatId)
	if err != nil {
		return nil, fmt.Errorf("%s error retrieving messages: %w", op, err)
	}
	return messages, nil
}
