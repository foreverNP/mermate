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

type UserMongoRepository struct {
	collection *mongo.Collection
}

func NewUserMongoRepository(db *mongo.Database) *UserMongoRepository {
	return &UserMongoRepository{
		collection: db.Collection(UsersCollection),
	}
}

func (r *UserMongoRepository) CreateUser(ctx context.Context, user domain.User) (domain.User, error) {
	op := "[UserMongoRepository:CreateUser]"

	userDTO, err := dtos.UserToDTO(user)
	if err != nil {
		return domain.User{}, fmt.Errorf("%s error mapping User to UserDTO: %w", op, err)
	}

	res, err := r.collection.InsertOne(ctx, userDTO)
	if err != nil {
		return domain.User{}, fmt.Errorf("%s error inserting user: %w", op, err)
	}

	objectId, ok := res.InsertedID.(primitive.ObjectID)
	if !ok {
		return domain.User{}, fmt.Errorf("%s error converting inserted ID to ObjectID", op)
	}
	user.Id = objectId.Hex()

	return user, nil
}

func (r *UserMongoRepository) GetUserByEmail(ctx context.Context, email string) (*domain.User, error) {
	op := "[UserMongoRepository:GetUserByEmail]"

	filter := bson.M{"email": email}
	var userDTO dtos.User
	err := r.collection.FindOne(ctx, filter).Decode(&userDTO)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("%s user not found: %w", op, domain.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s error finding user: %w", op, err)
	}

	user := dtos.UserFromDTO(userDTO)
	return &user, nil
}

func (r *UserMongoRepository) GetUserById(ctx context.Context, id string) (*domain.User, error) {
	op := "[UserMongoRepository:GetUserById]"

	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("%s error converting ID: %w", op, err)
	}
	filter := bson.M{"_id": objectId}
	var userDTO dtos.User
	err = r.collection.FindOne(ctx, filter).Decode(&userDTO)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, fmt.Errorf("%s user not found: %w", op, domain.ErrUserNotFound)
		}
		return nil, fmt.Errorf("%s error finding user: %w", op, err)
	}

	user := dtos.UserFromDTO(userDTO)
	return &user, nil
}
