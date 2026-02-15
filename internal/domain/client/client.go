package client

import (
	"errors"
	"time"

	"caramelo_core_api/internal/domain/metadata"
	"caramelo_core_api/internal/domain/shared"
)

// Client represents a business entity (e.g., a store, a partner).
type Client struct {
	metadata.Metadata `bson:",inline"`

	Name        string          `json:"name"`
	Document    shared.Document `json:"document"` // CPF or CNPJ
	Email       shared.Email    `json:"email"`
	Phone       shared.Phone    `json:"phone"`
	Address     shared.Address  `json:"address"`
	IsActive    bool            `json:"is_active"`
	Description string          `json:"description,omitempty"`
}

// NewClient creates a new Client instance.
func NewClient(id, name string, document shared.Document, email shared.Email) (*Client, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if err := document.Validate(); err != nil {
		return nil, err
	}
	if err := email.Validate(); err != nil {
		return nil, err
	}

	return &Client{
		Metadata: metadata.Metadata{
			ID:        id,
			CreatedAt: time.Now(),
			IsDeleted: false,
		},
		Name:     name,
		Document: document,
		Email:    email,
		IsActive: true,
	}, nil
}

// Update updates client information.
func (c *Client) Update(name string, phone shared.Phone, address shared.Address, description string) {
	if name != "" {
		c.Name = name
	}
	c.Phone = phone
	c.Address = address
	c.Description = description
	
	now := time.Now()
	c.UpdatedAt = &now
}

// Deactivate deactivates the client.
func (c *Client) Deactivate() {
	c.IsActive = false
	now := time.Now()
	c.UpdatedAt = &now
}

// Activate activates the client.
func (c *Client) Activate() {
	c.IsActive = true
	now := time.Now()
	c.UpdatedAt = &now
}
