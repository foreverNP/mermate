package mongo

import (
	"context"
	"fmt"

	"mermate/internal/domain"
	"mermate/internal/repositories/mongo/dtos"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type ChatMongoRepository struct {
	collection *mongo.Collection
}

func NewChatMongoRepository(db *mongo.Database) *ChatMongoRepository {
	return &ChatMongoRepository{
		collection: db.Collection(ChatsCollection),
	}
}

func (r *ChatMongoRepository) CreateChat(ctx context.Context, chat domain.Chat) (domain.Chat, error) {
	op := "[ChatMongoRepository:CreateChat]"

	chatDTO, err := dtos.ChatToDTO(chat)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("%s error mapping chat to chatDTO: %w", op, err)
	}

	res, err := r.collection.InsertOne(ctx, chatDTO)
	if err != nil {
		return domain.Chat{}, fmt.Errorf("%s error inserting chat: %w", op, err)
	}

	objectId, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return domain.Chat{}, fmt.Errorf("%s error converting inserted ID to ObjectID", op)
	}

	chat.Id = objectId.Hex()
	return chat, nil
}

func (r *ChatMongoRepository) GetChatsByUserId(ctx context.Context, userId string) ([]domain.Chat, error) {
	op := "[ChatMongoRepository:GetChatsByUserId]"

	objectId, err := primitive.ObjectIDFromHex(userId)
	if err != nil {
		return nil, fmt.Errorf("%s error converting UserID: %w", op, err)
	}
	filter := bson.M{"userId": objectId}
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, fmt.Errorf("%s error finding chats: %w", op, err)
	}
	defer cursor.Close(ctx)

	var chats []domain.Chat
	for cursor.Next(ctx) {
		var chatDTO dtos.Chat
		if err := cursor.Decode(&chatDTO); err != nil {
			return nil, fmt.Errorf("%s error decoding chat: %w", op, err)
		}
		chats = append(chats, dtos.ChatFromDTO(chatDTO))
	}
	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("%s cursor error: %w", op, err)
	}

	return chats, nil
}

func (r *ChatMongoRepository) GetChatById(ctx context.Context, chatId string) (*domain.Chat, error) {
	op := "[ChatMongoRepository:GetChatById]"

	objectId, err := primitive.ObjectIDFromHex(chatId)
	if err != nil {
		return nil, fmt.Errorf("%s error converting ChatID: %w", op, err)
	}
	filter := bson.M{"_id": objectId}
	var chatDTO dtos.Chat
	err = r.collection.FindOne(ctx, filter).Decode(&chatDTO)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("%s chat not found: %w", op, domain.ErrChatNotFound)
		}
		return nil, fmt.Errorf("%s error finding chat: %w", op, err)
	}

	chat := dtos.ChatFromDTO(chatDTO)
	return &chat, nil
}

func (r *ChatMongoRepository) DeleteChat(ctx context.Context, chatId string) error {
	op := "[ChatMongoRepository:DeleteChat]"

	objectId, err := primitive.ObjectIDFromHex(chatId)
	if err != nil {
		return fmt.Errorf("%s error converting ChatID: %w", op, err)
	}
	filter := bson.M{"_id": objectId}
	result, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return fmt.Errorf("%s error deleting chat: %w", op, err)
	}
	if result.DeletedCount == 0 {
		return domain.ErrChatNotFound
	}

	return nil
}
