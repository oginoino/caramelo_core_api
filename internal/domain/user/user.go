package user

import (
	"errors"
	"time"

	"caramelo_core_api/internal/domain/metadata"
	"caramelo_core_api/internal/domain/shared"

	"golang.org/x/crypto/bcrypt"
)

// UserRole defines the role of a user in the system.
type UserRole string

const (
	UserRoleAdmin UserRole = "ADMIN"
	UserRoleUser  UserRole = "USER"
)

// User represents a user capable of logging into the platform.
// It serves as the central identity entity.
type User struct {
	metadata.Metadata `bson:",inline"`

	Name         string       `json:"name"`
	Email        shared.Email `json:"email"`
	PasswordHash string       `json:"-"` // Hash of the password, not exported in JSON responses
	Role         UserRole     `json:"role"`
	IsActive     bool         `json:"is_active"`
	LastLoginAt  *time.Time   `json:"last_login_at,omitempty"`

	// Security fields for account lockout
	FailedLoginAttempts int        `json:"failed_login_attempts"`
	LockoutUntil        *time.Time `json:"lockout_until,omitempty"`
}

// NewUser creates a new User instance.
func NewUser(id, name string, email shared.Email, password string, role UserRole) (*User, error) {
	if name == "" {
		return nil, errors.New("name is required")
	}
	if err := email.Validate(); err != nil {
		return nil, err
	}
	if len(password) < 8 {
		return nil, errors.New("password must be at least 8 characters long")
	}

	user := &User{
		Metadata: metadata.Metadata{
			ID:        id,
			CreatedAt: time.Now(),
			IsDeleted: false,
		},
		Name:     name,
		Email:    email,
		Role:     role,
		IsActive: true,
	}

	if err := user.SetPassword(password); err != nil {
		return nil, err
	}

	return user, nil
}

// Validate performs basic validation on the user entity.
func (u *User) Validate() error {
	if u.ID == "" {
		return errors.New("user ID is required")
	}
	if u.Name == "" {
		return errors.New("name is required")
	}
	if err := u.Email.Validate(); err != nil {
		return err
	}
	if u.PasswordHash == "" {
		return errors.New("password hash is required")
	}
	return nil
}

// SetPassword hashes the password and sets it to the user.
func (u *User) SetPassword(password string) error {
	if len(password) < 8 {
		return errors.New("password must be at least 8 characters long")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	u.UpdatedAt = nowPointer()
	return nil
}

// CheckPassword compares the provided password with the stored hash.
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// SetRole updates the user's role.
func (u *User) SetRole(role UserRole) {
	u.Role = role
	u.UpdatedAt = nowPointer()
}

// Deactivate deactivates the user account.
func (u *User) Deactivate() {
	u.IsActive = false
	u.UpdatedAt = nowPointer()
}

// Activate activates the user account.
func (u *User) Activate() {
	u.IsActive = true
	u.UpdatedAt = nowPointer()
}

// Helper function to get pointer to current time
func nowPointer() *time.Time {
	t := time.Now()
	return &t
}
