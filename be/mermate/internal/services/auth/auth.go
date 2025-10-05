package auth

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mermate/internal/domain"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type tokenClaims struct {
	UserId string `json:"user_id"`
	Type   string `json:"type"`
	jwt.RegisteredClaims
}

func newClaims(userId, tokenType string, ttl time.Duration) tokenClaims {
	return tokenClaims{
		userId,
		tokenType,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
}

type TokenRepository interface {
	Set(ctx context.Context, token string, ttl time.Duration) error
	Check(ctx context.Context, token string) error
}

type UserRepository interface {
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
}

type AuthService struct {
	userRepo   UserRepository
	tokenRepo  TokenRepository
	secret     []byte
	accessTTL  time.Duration
	refreshTTL time.Duration
	// logger   logger.LoggerInterface
}

func NewAuthService(userRepo UserRepository, tokenRepo TokenRepository, config Config) *AuthService {
	return &AuthService{
		userRepo:   userRepo,
		tokenRepo:  tokenRepo,
		secret:     config.Secret,
		accessTTL:  config.AccessTokenTTL,
		refreshTTL: config.RefreshTokenTTL,
	}
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.Token, error) {
	op := "[AuthService:Login]"

	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, fmt.Errorf("%s error retrieving user: %w", op, err)
	}
	if user == nil {
		return nil, fmt.Errorf("%s user not found: %w", op, domain.ErrUserNotFound)
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return nil, fmt.Errorf("%s invalid password: %w", op, domain.ErrInvalidCredentials)
	}

	accessToken, refreshToken, err := s.generateTokens(user.Id)
	if err != nil {
		return nil, fmt.Errorf("%s error generating tokens: %w", op, err)
	}

	return &domain.Token{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresAt:    time.Now().Add(s.accessTTL),
	}, nil
}

func (s *AuthService) generateTokens(userID string) (string, string, error) {
	accessToken, err := s.generateToken(userID, "access", s.accessTTL)
	if err != nil {
		return "", "", err
	}

	refreshToken, err := s.generateToken(userID, "refresh", s.refreshTTL)
	if err != nil {
		return "", "", err
	}

	return accessToken, refreshToken, nil
}

func (s *AuthService) generateToken(userID, tokenType string, ttl time.Duration) (string, error) {
	claims := newClaims(userID, tokenType, ttl)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString(s.secret)
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

func (s *AuthService) ValidateToken(ctx context.Context, tokenString string, tokenType string) (string, error) {
	op := "[AuthService:ValidateToken]"

	token, err := jwt.ParseWithClaims(tokenString, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return s.secret, nil
	})
	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return "", domain.ErrExpiredToken
		}
		return "", domain.ErrInvalidToken
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok || !token.Valid {
		return "", domain.ErrInvalidToken
	}

	if claims.Type != tokenType {
		return "", fmt.Errorf("%s %w: expected %s, got %s", op, domain.ErrInvalidToken, tokenType, claims.Type)
	}

	if err := s.tokenRepo.Check(ctx, tokenString); err != nil {
		return "", fmt.Errorf("%s token revoked or invalid: %w", op, err)
	}

	return claims.UserId, nil
}

func (s *AuthService) RefreshToken(ctx context.Context, refreshToken string) (*domain.Token, error) {
	op := "[AuthService:RefreshToken]"

	userID, err := s.ValidateToken(ctx, refreshToken, "refresh")
	if err != nil {
		return nil, fmt.Errorf("%s error validating refresh token: %w", op, err)
	}

	accessToken, newRefreshToken, err := s.generateTokens(userID)
	if err != nil {
		return nil, fmt.Errorf("%s error generating new tokens: %w", op, err)
	}

	// TODO: revoke old refresh token

	return &domain.Token{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresAt:    time.Now().Add(s.accessTTL),
	}, nil
}

func (s *AuthService) RevokeToken(ctx context.Context, tokenString string) error {
	op := "[AuthService:RevokeToken]"

	token, err := jwt.ParseWithClaims(tokenString, &tokenClaims{}, func(token *jwt.Token) (interface{}, error) {
		return s.secret, nil
	})
	if err != nil {
		return fmt.Errorf("%s error parsing token: %w", op, err)
	}

	claims, ok := token.Claims.(*tokenClaims)
	if !ok || !token.Valid {
		return domain.ErrInvalidToken
	}

	ttl := time.Until(claims.ExpiresAt.Time)
	if ttl <= 0 {
		return domain.ErrExpiredToken
	}

	err = s.tokenRepo.Set(ctx, tokenString, ttl)
	if err != nil {
		return fmt.Errorf("%s error revoking token: %w", op, err)
	}

	return nil
}
