package mongo

import (
	"context"
	"fmt"
	"time"

	"mermate/internal/domain"
	"mermate/internal/repositories/mongo/dtos"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type SettingsMongoRepository struct {
	collection *mongo.Collection
}

func NewSettingsMongoRepository(db *mongo.Database) *SettingsMongoRepository {
	return &SettingsMongoRepository{
		collection: db.Collection(SettingsCollection),
	}
}

func (r *SettingsMongoRepository) CreateSettings(ctx context.Context, settings domain.Settings) error {
	op := "[SettingsMongoRepository:CreateSettings]"

	settingsDTO, err := dtos.SettingsToDTO(settings)
	if err != nil {
		return fmt.Errorf("%s error mapping Settings to SettingsDTO: %w", op, err)
	}

	_, err = r.collection.InsertOne(ctx, settingsDTO)
	if err != nil {
		return fmt.Errorf("%s error inserting settings: %w", op, err)
	}

	return nil
}

func (r *SettingsMongoRepository) GetSettingsByUserId(ctx context.Context, userId string) (*domain.Settings, error) {
	op := "[SettingsMongoRepository:GetSettingsByUserID]"

	objectId, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return nil, fmt.Errorf("invalid UserID format: %w", err)
	}
	filter := bson.M{"userId": objectId}
	var settingsDTO dtos.Settings
	err = r.collection.FindOne(ctx, filter).Decode(&settingsDTO)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("%s settings not found for userId=%s: %w", op, userId, domain.ErrSettingsNotFound)
		}
		return nil, fmt.Errorf("%s error finding settings: %w", op, err)
	}

	settings := dtos.SettingsFromDTO(settingsDTO)
	return &settings, nil
}

func (r *SettingsMongoRepository) UpdateSettings(ctx context.Context, settings domain.Settings) error {
	op := "[SettingsMongoRepository:UpdateSettings]"

	objectId, err := primitive.ObjectIDFromHex(settings.UserId)
	if err != nil {
		return fmt.Errorf("%s error converting UserID: %w", op, err)
	}
	filter := bson.M{"userId": objectId}
	update := bson.M{
		"$set": bson.M{
			"language":  settings.Language,
			"theme":     settings.Theme,
			"updatedAt": time.Now(),
		},
	}
	result, err := r.collection.UpdateOne(ctx, filter, update)
	if err != nil {
		return fmt.Errorf("%s error updating settings: %w", op, err)
	}
	if result.MatchedCount == 0 {
		return domain.ErrSettingsNotFound
	}

	return nil
}
