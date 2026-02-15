package repository

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"caramelo_core_api/internal/domain/client"
)

type ClientRepository struct {
	*MongoRepository[client.Client]
	collection *mongo.Collection
}

func NewClientRepository(db *mongo.Database) *ClientRepository {
	collection := db.Collection("clients")
	
	// Create unique index on document value
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		
		model := mongo.IndexModel{
			Keys:    bson.D{{Key: "document.value", Value: 1}},
			Options: options.Index().SetUnique(true),
		}
		collection.Indexes().CreateOne(ctx, model)
	}()

	return &ClientRepository{
		MongoRepository: NewMongoRepository[client.Client](db, "clients"),
		collection:      collection,
	}
}

// FindByID retrieves a client by ID, respecting soft delete.
func (r *ClientRepository) FindByID(ctx context.Context, id string) (*client.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	var entity client.Client
	// Filter by ID AND is_deleted: false
	filter := bson.M{"_id": id, "is_deleted": false}

	err := r.collection.FindOne(ctx, filter).Decode(&entity)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil
		}
		return nil, err
	}
	return &entity, nil
}

// FindAll retrieves clients with pagination.
func (r *ClientRepository) FindAll(ctx context.Context, page, limit int) ([]*client.Client, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	skip := (page - 1) * limit

	filter := bson.M{"is_deleted": false}
	opts := options.Find().SetSkip(int64(skip)).SetLimit(int64(limit))

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, 0, err
	}
	defer cursor.Close(ctx)

	var clients []*client.Client
	if err = cursor.All(ctx, &clients); err != nil {
		return nil, 0, err
	}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	return clients, total, nil
}
