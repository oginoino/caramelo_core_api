package repository

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

// MongoRepository implements the Repository interface using MongoDB.
type MongoRepository[T any] struct {
	collection *mongo.Collection
	timeout    time.Duration
}

// NewMongoRepository creates a new MongoRepository instance.
func NewMongoRepository[T any](db *mongo.Database, collectionName string) *MongoRepository[T] {
	return &MongoRepository[T]{
		collection: db.Collection(collectionName),
		timeout:    10 * time.Second,
	}
}

// Create inserts a new entity into the collection.
func (r *MongoRepository[T]) Create(ctx context.Context, entity *T) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	_, err := r.collection.InsertOne(ctx, entity)
	return err
}

// FindByID retrieves an entity by its ID.
func (r *MongoRepository[T]) FindByID(ctx context.Context, id string) (*T, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	var entity T
	filter := bson.M{"_id": id}

	err := r.collection.FindOne(ctx, filter).Decode(&entity)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &entity, nil
}

// FindAll retrieves all entities from the collection.
func (r *MongoRepository[T]) FindAll(ctx context.Context) ([]*T, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var entities []*T
	if err = cursor.All(ctx, &entities); err != nil {
		return nil, err
	}
	return entities, nil
}

// Update modifies an existing entity in the collection.
func (r *MongoRepository[T]) Update(ctx context.Context, id string, entity *T) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	filter := bson.M{"_id": id}
	// Using ReplaceOne to ensure the document in DB matches the entity state provided.
	result, err := r.collection.ReplaceOne(ctx, filter, entity)
	if err != nil {
		return err
	}
	if result.MatchedCount == 0 {
		return errors.New("entity not found")
	}
	return nil
}

// Delete removes an entity from the collection.
func (r *MongoRepository[T]) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	filter := bson.M{"_id": id}
	result, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return err
	}
	if result.DeletedCount == 0 {
		return errors.New("entity not found")
	}
	return nil
}
