package metadata

import "time"

// Snapshot represents a point-in-time record of the entity's state.
// It is used to track changes over time in the Logs field.
type Snapshot struct {
	Timestamp time.Time   `json:"timestamp" bson:"timestamp"`
	Action    string      `json:"action" bson:"action"`     // e.g., "create", "update", "delete"
	ActorID   string      `json:"actor_id" bson:"actor_id"` // ID of the user who performed the action
	Data      interface{} `json:"data" bson:"data"`         // The state of the entity at this time
}

// Metadata serves as a base structure for domain entities, providing standard fields
// for identification, audit trails (creation, updates, deletion), and soft delete support.
//
// This struct is intended to be embedded in other domain entities.
type Metadata struct {
	// ID is the unique identifier of the document.
	ID string `json:"id" bson:"_id"`

	// CreatedAt is the timestamp when the record was created.
	CreatedAt time.Time `json:"created_at" bson:"created_at"`

	// UpdatedAt is the timestamp when the record was last updated.
	// It is nil if the record has never been updated.
	UpdatedAt *time.Time `json:"updated_at,omitempty" bson:"updated_at,omitempty"`

	// DeletedAt is the timestamp when the record was deleted.
	// It is nil if the record has not been deleted.
	DeletedAt *time.Time `json:"deleted_at,omitempty" bson:"deleted_at,omitempty"`

	// CreatedBy is the ID of the user who created the record.
	CreatedBy string `json:"created_by" bson:"created_by"`

	// UpdatedBy is the ID of the user who last updated the record.
	// It is nil if the record has never been updated.
	UpdatedBy *string `json:"updated_by,omitempty" bson:"updated_by,omitempty"`

	// DeletedBy is the ID of the user who deleted the record.
	// It is nil if the record has not been deleted.
	DeletedBy *string `json:"deleted_by,omitempty" bson:"deleted_by,omitempty"`

	// IsDeleted indicates whether the record has been soft-deleted.
	IsDeleted bool `json:"is_deleted" bson:"is_deleted"`

	// Logs is a list of snapshots recording the history of updates to the record.
	Logs []Snapshot `json:"logs,omitempty" bson:"logs,omitempty"`
}
