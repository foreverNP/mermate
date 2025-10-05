package domain

import "errors"

var (
	// General errors
	ErrInvalidToken      = errors.New("invalid token")
	ErrExpiredToken      = errors.New("expired token")
	ErrUserNotFound      = errors.New("user not found")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserCreation      = errors.New("failed to create user")
	ErrUserRetrieval     = errors.New("failed to retrieve user")

	// Errors related to settings
	ErrSettingsNotFound  = errors.New("settings not found")
	ErrSettingsCreation  = errors.New("failed to create settings")
	ErrSettingsRetrieval = errors.New("failed to retrieve settings")
	ErrSettingsUpdate    = errors.New("failed to update settings")

	// Errors related to chats
	ErrChatNotFound  = errors.New("chat not found")
	ErrChatCreation  = errors.New("failed to create chat")
	ErrChatRetrieval = errors.New("failed to retrieve chat")
	ErrChatDeletion  = errors.New("failed to delete chat")

	// Errors related to messages
	ErrMessageNotFound  = errors.New("message not found")
	ErrMessageCreation  = errors.New("failed to create message")
	ErrMessageRetrieval = errors.New("failed to retrieve messages")
	ErrMessageDeletion  = errors.New("failed to delete message")

	// Errors related to diagrams
	ErrDiagramGeneration = errors.New("failed to generate diagram")

	// Errors related to authentication
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrTokenNotFound      = errors.New("token not found")
	ErrRevokedToken       = errors.New("revoked token")
)
