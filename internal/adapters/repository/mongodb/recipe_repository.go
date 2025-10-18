package repository

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"

	"recipe-vault-api/internal/core/domain"
)

type RecipeRepository struct {
	collection *mongo.Collection
}

func NewRecipeRepository(db *mongo.Database) *RecipeRepository {
	return &RecipeRepository{
		collection: db.Collection("recipes"),
	}
}

// Create dodaje nowy przepis
func (r *RecipeRepository) Create(recipe *domain.Recipe) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	recipe.CreatedAt = time.Now()
	recipe.UpdatedAt = time.Now()

	result, err := r.collection.InsertOne(ctx, recipe)
	if err != nil {
		return err
	}

	recipe.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// GetAll zwraca wszystkie przepisy użytkownika
func (r *RecipeRepository) GetAll(userID string) ([]domain.Recipe, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	filter := bson.M{"user_id": userID}
	cursor, err := r.collection.Find(ctx, filter)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var recipes []domain.Recipe
	if err = cursor.All(ctx, &recipes); err != nil {
		return nil, err
	}

	return recipes, nil
}

// GetByID zwraca pojedynczy przepis
func (r *RecipeRepository) GetByID(id, userID string) (*domain.Recipe, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	filter := bson.M{
		"_id":     objID,
		"user_id": userID,
	}

	var recipe domain.Recipe
	err = r.collection.FindOne(ctx, filter).Decode(&recipe)
	if err != nil {
		return nil, err
	}

	return &recipe, nil
}

// Update aktualizuje przepis
func (r *RecipeRepository) Update(id, userID string, recipe *domain.Recipe) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	filter := bson.M{
		"_id":     objID,
		"user_id": userID,
	}

	update := bson.M{
		"$set": bson.M{
			"title":        recipe.Title,
			"ingredients":  recipe.Ingredients,
			"instructions": recipe.Instructions,
			"updated_at":   time.Now(),
		},
	}

	_, err = r.collection.UpdateOne(ctx, filter, update)
	return err
}

// Delete usuwa przepis
func (r *RecipeRepository) Delete(id, userID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return err
	}

	filter := bson.M{
		"_id":     objID,
		"user_id": userID,
	}

	_, err = r.collection.DeleteOne(ctx, filter)
	return err
}
