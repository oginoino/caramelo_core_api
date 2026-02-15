package mongo

import (
	"context"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"

	"caramelo_core_api/internal/app"
)

// MongoDatabase implements the Database interface for MongoDB.
type MongoDatabase struct {
	client *mongo.Client
	config app.DatabaseConfig
	db     *mongo.Database
}

// NewMongoDatabase creates a new MongoDB connection instance.
func NewMongoDatabase(cfg app.DatabaseConfig) *MongoDatabase {
	return &MongoDatabase{
		config: cfg,
	}
}

// Connect establishes a connection to the MongoDB server.
func (m *MongoDatabase) Connect(ctx context.Context) error {
	clientOptions := options.Client().ApplyURI(m.config.URI)
	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return fmt.Errorf("failed to connect to mongodb: %w", err)
	}

	m.client = client
	m.db = client.Database(m.config.Name)

	if err := m.Ping(ctx); err != nil {
		return err
	}

	return nil
}

// Disconnect closes the connection to the MongoDB server.
func (m *MongoDatabase) Disconnect(ctx context.Context) error {
	if m.client == nil {
		return nil
	}
	if err := m.client.Disconnect(ctx); err != nil {
		return fmt.Errorf("failed to disconnect from mongodb: %w", err)
	}
	return nil
}

// Ping verifies the connection to the database.
func (m *MongoDatabase) Ping(ctx context.Context) error {
	if m.client == nil {
		return fmt.Errorf("client is not connected")
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := m.client.Ping(ctx, readpref.Primary()); err != nil {
		return fmt.Errorf("failed to ping mongodb: %w", err)
	}
	return nil
}

// GetDatabase returns the underlying mongo.Database instance.
func (m *MongoDatabase) GetDatabase() *mongo.Database {
	return m.db
}

// GetDatabaseName returns the name of the database.
func (m *MongoDatabase) GetDatabaseName() string {
	return m.config.Name
}
