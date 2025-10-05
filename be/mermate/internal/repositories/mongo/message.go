package mongo

import (
	"context"
	"fmt"

	"mermate/internal/domain"
	"mermate/internal/repositories/mongo/dtos"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MessageMongoRepository struct {
	collection *mongo.Collection
}

func NewMessageMongoRepository(db *mongo.Database) *MessageMongoRepository {
	return &MessageMongoRepository{
		collection: db.Collection(MessagesCollection),
	}
}

func (r *MessageMongoRepository) CreateMessage(ctx context.Context, message domain.Message) (domain.Message, error) {
	op := "[MessageMongoRepository:CreateMessage]"

	messageDTO, err := dtos.MessageToDTO(message)
	if err != nil {
		return domain.Message{}, fmt.Errorf("%s error mapping Message to MessageDTO: %w", op, err)
	}

	res, err := r.collection.InsertOne(ctx, messageDTO)
	if err != nil {
		return domain.Message{}, fmt.Errorf("%s error inserting message: %w", op, err)
	}

	objectId, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return domain.Message{}, fmt.Errorf("%s error converting inserted ID to ObjectID", op)
	}
	message.Id = objectId.Hex()

	return message, nil
}

func (r *MessageMongoRepository) GetMessagesByChatId(ctx context.Context, chatId string) ([]domain.Message, error) {
	op := "[MessageMongoRepository:GetMessagesByChatId]"

	objectId, err := primitive.ObjectIDFromHex(chatId)
	if err != nil {
		return nil, fmt.Errorf("%s error converting ChatID: %w", op, err)
	}
	filter := bson.M{"chatId": objectId}
	opts := options.Find().SetSort(bson.D{{"createdAt", 1}})
	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, fmt.Errorf("%s error finding messages: %w", op, err)
	}
	defer cursor.Close(ctx)

	var messages []domain.Message
	for cursor.Next(ctx) {
		var messageDTO dtos.Message
		if err := cursor.Decode(&messageDTO); err != nil {
			return nil, fmt.Errorf("%s error decoding message: %w", op, err)
		}
		messages = append(messages, dtos.MessageFromDTO(messageDTO))
	}
	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("%s cursor error: %w", op, err)
	}

	return messages, nil
}
