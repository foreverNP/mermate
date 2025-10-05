package user

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mermate/internal/domain"

	"golang.org/x/crypto/bcrypt"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user domain.User) (domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	GetUserById(ctx context.Context, id string) (*domain.User, error)
}

type SettingsRepository interface {
	CreateSettings(ctx context.Context, settings domain.Settings) error
	GetSettingsByUserId(ctx context.Context, userId string) (*domain.Settings, error)
	UpdateSettings(ctx context.Context, settings domain.Settings) error
}

type UserService struct {
	userRepo     UserRepository
	settingsRepo SettingsRepository
	bcryptCost   int
}

func NewUserService(userRepo UserRepository, settingsRepo SettingsRepository, config Config) *UserService {
	return &UserService{
		userRepo:     userRepo,
		settingsRepo: settingsRepo,
		bcryptCost:   config.BcryptCost,
	}
}

func (s *UserService) Register(ctx context.Context, username, email, password string) (domain.User, error) {
	op := "[UserService:Register]"
	exUser, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil && !errors.Is(err, domain.ErrUserNotFound) {
		return domain.User{}, fmt.Errorf("%s error checking user existence: %w", op, err)
	}
	if exUser != nil {
		return domain.User{}, fmt.Errorf("%s user with email %s already exists: %w", op, email, domain.ErrUserAlreadyExists)
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), s.bcryptCost)
	if err != nil {
		return domain.User{}, fmt.Errorf("%s error hashing password: %w", op, err)
	}

	user := domain.User{
		Email:        email,
		PasswordHash: string(passwordHash),
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	user, err = s.userRepo.CreateUser(ctx, user)
	if err != nil {
		return domain.User{}, fmt.Errorf("%s error creating user: %w", op, err)
	}

	// Default settings for new user
	settings := domain.Settings{
		UserId:   user.Id,
		Language: domain.RussianLanguage,
		Theme:    domain.LightTheme,
	}

	err = s.settingsRepo.CreateSettings(ctx, settings)
	if err != nil {
		return domain.User{}, fmt.Errorf("%s error creating settings: %w", op, err)
	}

	return user, nil
}

func (s *UserService) GetById(ctx context.Context, userId string) (*domain.User, error) {
	op := "[UserService:GetById]"
	user, err := s.userRepo.GetUserById(ctx, userId)
	if err != nil {
		return nil, fmt.Errorf("%s error retrieving user: %w", op, err)
	}
	if user == nil {
		return nil, fmt.Errorf("%s user not found: %w", op, domain.ErrUserNotFound)
	}
	return user, nil
}

func (s *UserService) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	op := "[UserService:GetByEmail]"
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("%s error retrieving user by email: %w", op, err)
	}
	if user == nil {
		return nil, fmt.Errorf("%s user not found: %w", op, domain.ErrUserNotFound)
	}
	return user, nil
}

func (s *UserService) GetSettings(ctx context.Context, userId string) (*domain.Settings, error) {
	op := "[UserService:GetSettings]"
	settings, err := s.settingsRepo.GetSettingsByUserId(ctx, userId)
	if err != nil {
		if err == domain.ErrSettingsNotFound {
			return nil, fmt.Errorf("%s settings not found for userId=%s: %w", op, userId, err)
		}
		return nil, fmt.Errorf("%s error retrieving settings for userId=%s: %w", op, userId, err)
	}
	return settings, nil
}

func (s *UserService) UpdateSettings(ctx context.Context, userId string, newSettings domain.Settings) error {
	op := "[UserService:UpdateSettings]"
	settings, err := s.settingsRepo.GetSettingsByUserId(ctx, userId)
	if err != nil {
		if err == domain.ErrSettingsNotFound {
			return fmt.Errorf("%s settings not found for userId=%s: %w", op, userId, err)
		}
		return fmt.Errorf("%s error retrieving settings for userId=%s: %w", op, userId, err)
	}

	settings.Language = newSettings.Language
	settings.Theme = newSettings.Theme
	settings.UpdatedAt = time.Now()

	err = s.settingsRepo.UpdateSettings(ctx, *settings)
	if err != nil {
		return fmt.Errorf("%s error updating settings for userId=%s: %w", op, userId, err)
	}

	return nil
}
