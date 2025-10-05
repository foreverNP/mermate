package dtos

import (
	"time"

	"mermate/internal/domain"
)

func UserToResponse(user domain.User) UserResponse {
	return UserResponse{
		Id:        user.Id,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.Format(time.RFC3339),
	}
}

func ChatToResponse(chat domain.Chat) ChatResponse {
	return ChatResponse{
		Id:        chat.Id,
		UserId:    chat.UserId,
		Title:     chat.Title,
		CreatedAt: chat.CreatedAt.Format(time.RFC3339),
		UpdatedAt: chat.UpdatedAt.Format(time.RFC3339),
	}
}

func ChatsToResponse(chats []domain.Chat) ChatListResponse {
	var chatResponses []ChatResponse
	for _, chat := range chats {
		chatResponses = append(chatResponses, ChatToResponse(chat))
	}
	return ChatListResponse{Chats: chatResponses}
}

func MessageToResponse(message domain.Message) MessageResponse {
	return MessageResponse{
		Id:        message.Id,
		ChatId:    message.ChatId,
		Sender:    message.Sender,
		Text:      message.Text,
		Diagram:   message.Diagram,
		CreatedAt: message.CreatedAt.Format(time.RFC3339),
	}
}

func MessagesToResponse(messages []domain.Message) MessageListResponse {
	var messageResponses []MessageResponse
	for _, message := range messages {
		messageResponses = append(messageResponses, MessageToResponse(message))
	}
	return MessageListResponse{Messages: messageResponses}
}

func SettingsToResponse(settings domain.Settings) SettingsResponse {
	return SettingsResponse{
		UserId:    settings.UserId,
		Language:  settings.Language,
		Theme:     settings.Theme,
		UpdatedAt: settings.UpdatedAt.Format(time.RFC3339),
	}
}
