package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type Recipe struct {
	ID           primitive.ObjectID `json:"id" bson:"_id,omitempty"`
	UserID       string             `json:"user_id" bson:"user_id"`
	Title        string             `json:"title" bson:"title" binding:"required"`
	Ingredients  []string           `json:"ingredients" bson:"ingredients" binding:"required"`
	Instructions string             `json:"instructions" bson:"instructions"`
	CreatedAt    time.Time          `json:"created_at" bson:"created_at"`
	UpdatedAt    time.Time          `json:"updated_at" bson:"updated_at"`
}
