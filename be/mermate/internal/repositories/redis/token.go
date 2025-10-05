package redis

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mermate/internal/domain"

	redisdb "github.com/redis/go-redis/v9"
)

type TokenRepo struct {
	rdb *redisdb.Client
}

func NewTokenRepo(cfg Config) (*TokenRepo, error) {
	rdb := redisdb.NewClient(&redisdb.Options{
		Addr:     cfg.Addr,
		Password: cfg.Password,
	})

	_, err := rdb.Ping(context.Background()).Result()
	if err != nil {
		return nil, fmt.Errorf("[NewTokenRepo] error connecting to redis: %w", err)
	}

	return &TokenRepo{
		rdb: rdb,
	}, nil
}

func (r *TokenRepo) Close() {
	r.rdb.Close()
}

func (r *TokenRepo) Set(ctx context.Context, token string, ttl time.Duration) error {
	err := r.rdb.SetNX(ctx, token, "", ttl).Err()
	if err != nil {
		return fmt.Errorf("[TokenRepo:Set] error setting token: %w", err)
	}

	return nil
}

func (r *TokenRepo) Check(ctx context.Context, token string) error {
	_, err := r.rdb.Get(ctx, token).Result()
	if err != nil {
		if errors.Is(err, redisdb.Nil) {
			return nil
		}
		return fmt.Errorf("[TokenRepo:Check] error checking token: %w", err)
	}
	return domain.ErrRevokedToken
}
