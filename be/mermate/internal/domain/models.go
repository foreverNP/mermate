package domain

import (
	"time"
)

const (
	RussianLanguage = "ru"
	EnglishLanguage = "en"

	LightTheme = "light"

	UserSender = "user"
	BotSender  = "bot"
)

type User struct {
	Id           string
	Email        string
	PasswordHash string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type Chat struct {
	Id        string
	UserId    string
	Title     string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Message struct {
	Id        string
	ChatId    string
	Sender    string
	Text      string
	Diagram   *string
	CreatedAt time.Time
}

type Settings struct {
	Id        string
	UserId    string
	Language  string
	Theme     string
	UpdatedAt time.Time
}

type Token struct {
	AccessToken  string
	RefreshToken string
	ExpiresAt    time.Time
}
