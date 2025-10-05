package dtos

import (
	"mermate/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

func UserToDTO(user domain.User) (*User, error) {
	// Convert the ID from string to primitive.ObjectID
	// if user.Id is not a valid ObjectID, return an NilObjectID
	objectId, _ := primitive.ObjectIDFromHex(user.Id)

	return &User{
		Id:           objectId,
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}, nil
}

func UserFromDTO(user User) domain.User {
	return domain.User{
		Id:           user.Id.Hex(),
		Email:        user.Email,
		PasswordHash: user.PasswordHash,
		CreatedAt:    user.CreatedAt,
		UpdatedAt:    user.UpdatedAt,
	}
}

func ChatToDTO(chat domain.Chat) (*Chat, error) {
	objectId, _ := primitive.ObjectIDFromHex(chat.Id)
	userObjectId, _ := primitive.ObjectIDFromHex(chat.UserId)

	return &Chat{
		Id:        objectId,
		UserId:    userObjectId,
		Title:     chat.Title,
		CreatedAt: chat.CreatedAt,
		UpdatedAt: chat.UpdatedAt,
	}, nil
}

func ChatFromDTO(chat Chat) domain.Chat {
	return domain.Chat{
		Id:        chat.Id.Hex(),
		UserId:    chat.UserId.Hex(),
		Title:     chat.Title,
		CreatedAt: chat.CreatedAt,
		UpdatedAt: chat.UpdatedAt,
	}
}

func MessageToDTO(message domain.Message) (*Message, error) {
	objectId, _ := primitive.ObjectIDFromHex(message.Id)
	chatObjectId, _ := primitive.ObjectIDFromHex(message.ChatId)

	return &Message{
		Id:        objectId,
		ChatId:    chatObjectId,
		Sender:    message.Sender,
		Text:      message.Text,
		Diagram:   message.Diagram,
		CreatedAt: message.CreatedAt,
	}, nil
}

func MessageFromDTO(message Message) domain.Message {
	return domain.Message{
		Id:        message.Id.Hex(),
		ChatId:    message.ChatId.Hex(),
		Sender:    message.Sender,
		Text:      message.Text,
		Diagram:   message.Diagram,
		CreatedAt: message.CreatedAt,
	}
}

func SettingsToDTO(settings domain.Settings) (*Settings, error) {
	objectId, _ := primitive.ObjectIDFromHex(settings.Id)
	userObjectId, _ := primitive.ObjectIDFromHex(settings.UserId)

	return &Settings{
		Id:        objectId,
		UserId:    userObjectId,
		Language:  settings.Language,
		Theme:     settings.Theme,
		UpdatedAt: settings.UpdatedAt,
	}, nil
}

func SettingsFromDTO(settings Settings) domain.Settings {
	return domain.Settings{
		Id:        settings.Id.Hex(),
		UserId:    settings.UserId.Hex(),
		Language:  settings.Language,
		Theme:     settings.Theme,
		UpdatedAt: settings.UpdatedAt,
	}
}
