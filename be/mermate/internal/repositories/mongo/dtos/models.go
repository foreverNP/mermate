package dtos

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type User struct {
	Id           primitive.ObjectID `bson:"_id,omitempty"`
	Email        string             `bson:"email"`
	PasswordHash string             `bson:"passwordHash"`
	CreatedAt    time.Time          `bson:"createdAt"`
	UpdatedAt    time.Time          `bson:"updatedAt"`
}

type Chat struct {
	Id        primitive.ObjectID `bson:"_id,omitempty"`
	UserId    primitive.ObjectID `bson:"userId"`
	Title     string             `bson:"title"`
	CreatedAt time.Time          `bson:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt"`
}

type Message struct {
	Id        primitive.ObjectID `bson:"_id,omitempty"`
	ChatId    primitive.ObjectID `bson:"chatId"`
	Sender    string             `bson:"sender"`
	Text      string             `bson:"text"`
	Diagram   *string            `bson:"diagram,omitempty"`
	CreatedAt time.Time          `bson:"createdAt"`
}

type Settings struct {
	Id        primitive.ObjectID `bson:"_id,omitempty"`
	UserId    primitive.ObjectID `bson:"userId"`
	Language  string             `bson:"language"`
	Theme     string             `bson:"theme"`
	UpdatedAt time.Time          `bson:"updatedAt"`
}
