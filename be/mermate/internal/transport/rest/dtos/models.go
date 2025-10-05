package dtos

type UserRegisterRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type UserLoginRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required"`
}

type UserResponse struct {
	Id        string `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
}

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    string `json:"expires_at"`
}

type TokenRefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type ChatCreateRequest struct {
	Title string `json:"title" validate:"required"`
}

type ChatResponse struct {
	Id        string `json:"id"`
	UserId    string `json:"user_id"`
	Title     string `json:"title"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

type ChatListResponse struct {
	Chats []ChatResponse `json:"chats"`
}

type MessageSendRequest struct {
	Text string `json:"text" validate:"required"`
}

type MessageResponse struct {
	Id        string  `json:"id"`
	ChatId    string  `json:"chat_id"`
	Sender    string  `json:"sender"`
	Text      string  `json:"text"`
	Diagram   *string `json:"diagram,omitempty"`
	CreatedAt string  `json:"created_at"`
}

type MessageListResponse struct {
	Messages []MessageResponse `json:"messages"`
}

type SettingsUpdateRequest struct {
	Language string `json:"language" validate:"required"`
	Theme    string `json:"theme" validate:"required"`
}

type SettingsResponse struct {
	UserId    string `json:"user_id"`
	Language  string `json:"language"`
	Theme     string `json:"theme"`
	UpdatedAt string `json:"updated_at"`
}
