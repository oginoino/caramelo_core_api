package repository

import (
	"context"
	"errors"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"caramelo_core_api/internal/domain/user"
)

// UserRepository implements the user.Repository interface.
type UserRepository struct {
	*MongoRepository[user.User]
	collection *mongo.Collection
}

// NewUserRepository creates a new UserRepository.
func NewUserRepository(db *mongo.Database) *UserRepository {
	collection := db.Collection("users")
	
	// Create unique index on email in background
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		
		model := mongo.IndexModel{
			Keys:    bson.D{{Key: "email", Value: 1}},
			Options: options.Index().SetUnique(true),
		}
		collection.Indexes().CreateOne(ctx, model)
	}()

	return &UserRepository{
		MongoRepository: NewMongoRepository[user.User](db, "users"),
		collection:      collection,
	}
}

// FindByEmail finds a user by their email address.
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*user.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	var u user.User
	filter := bson.M{"email": email}

	err := r.collection.FindOne(ctx, filter).Decode(&u)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, nil // Return nil if not found, let service handle error
		}
		return nil, err
	}
	return &u, nil
}
