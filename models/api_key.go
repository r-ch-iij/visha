package models

import "time"

// APIKey is a named API key for external access.
// Only the SHA-256 hash of the key is stored; the raw key is shown once at creation.
type APIKey struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	UserID     uint       `json:"userId"`
	Name       string     `json:"name"`
	KeyHash    string     `gorm:"uniqueIndex" json:"-"`
	Enabled    bool       `json:"enabled"`
	CreatedAt  time.Time  `json:"createdAt"`
	LastUsedAt *time.Time `json:"lastUsedAt"` // last time the key was used
}
