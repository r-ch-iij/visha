package models

import "time"

// TicketTemplate is a reusable Markdown template for creating tickets
// (like GitHub issue templates). The Version field increments on each edit.
type TicketTemplate struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Name      string    `json:"name"`
	Title     string    `json:"title"` // prefill for ticket title (may be empty)
	Body      string    `json:"body"`  // Markdown body
	Tags      string    `json:"-"`     // comma separated, prefill
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// TemplateVersion is an immutable snapshot of a template (past versions).
type TemplateVersion struct {
	ID         uint      `gorm:"primaryKey" json:"id"`
	TemplateID uint      `json:"templateId"`
	Version    int       `json:"version"`
	Name       string    `json:"name"`
	Title      string    `json:"title"`
	Body       string    `json:"body"`
	Tags       string    `json:"-"`
	CreatedAt  time.Time `json:"createdAt"`
}
