package client

import "context"

// Repository defines the interface for client persistence.
type Repository interface {
	Create(ctx context.Context, client *Client) error
	FindByID(ctx context.Context, id string) (*Client, error)
	FindAll(ctx context.Context, page, limit int) ([]*Client, int64, error)
	Update(ctx context.Context, id string, client *Client) error
	Delete(ctx context.Context, id string) error
}
