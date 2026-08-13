package models

import "time"

const (
	StatusNew        = "new"         // 新規受付
	StatusInProgress = "in_progress" // 対応中
	StatusWaiting    = "waiting"     // 返答待ち
	StatusResolved   = "resolved"    // 解決済み
	StatusClosed     = "closed"      // 完了
	StatusInvalid    = "invalid"     // 無効 (完了と同等)

	PriorityLow    = "low"
	PriorityNormal = "normal"
	PriorityHigh   = "high"
	PriorityUrgent = "urgent"
)

var ValidStatuses = []string{StatusNew, StatusInProgress, StatusWaiting, StatusResolved, StatusClosed, StatusInvalid}
var ValidPriorities = []string{PriorityLow, PriorityNormal, PriorityHigh, PriorityUrgent}

// IsClosedStatus reports whether the status is a closed-equivalent state.
func IsClosedStatus(s string) bool {
	return s == StatusClosed || s == StatusInvalid
}

func IsValidStatus(s string) bool {
	for _, v := range ValidStatuses {
		if v == s {
			return true
		}
	}
	return false
}

func IsValidPriority(p string) bool {
	for _, v := range ValidPriorities {
		if v == p {
			return true
		}
	}
	return false
}

// Ticket is the current state of an inquiry ticket.
type Ticket struct {
	ID           uint       `gorm:"primaryKey" json:"id"`
	Title        string     `json:"title"`
	Customer     string     `json:"customer"`
	Source       string     `json:"source"`
	Status       string     `json:"status"`
	Priority     string     `json:"priority"`
	Deadline     string     `json:"deadline"` // YYYY-MM-DD or ""
	AssigneeID   *uint      `json:"assigneeId"`
	CreatorID    uint       `json:"creatorId"`
	Description  string     `json:"description"`
	Tags         string     `json:"-"` // comma separated
	TemplateID   *uint      `json:"templateId"`  // template used at creation
	TemplateVer  int        `json:"templateVersion"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	ClosedAt     *time.Time `json:"closedAt"`
	Assignee     *User      `json:"assignee,omitempty"`
	Creator      *User      `json:"creator,omitempty"`
	Stakeholders []User     `gorm:"many2many:ticket_stakeholders;" json:"stakeholders"`
}

// TicketHistory is a snapshot of a ticket taken before each change.
type TicketHistory struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	TicketID        uint      `json:"ticketId"`
	Title           string    `json:"title"`
	Customer        string    `json:"customer"`
	Source          string    `json:"source"`
	Status          string    `json:"status"`
	Priority        string    `json:"priority"`
	Deadline        string    `json:"deadline"`
	AssigneeID      *uint     `json:"assigneeId"`
	Description     string    `json:"description"`
	Tags            string    `json:"tags"`
	StakeholderIDs  string    `json:"-"` // comma separated user IDs
	EditorID        uint      `json:"editorId"`
	CreatedAt       time.Time `json:"createdAt"`
	Editor          *User     `json:"editor,omitempty"`
}

type TicketComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	TicketID  uint      `json:"ticketId"`
	AuthorID  uint      `json:"authorId"`
	Body      string    `json:"body"`
	CreatedAt time.Time `json:"createdAt"`
	Author    *User     `json:"author,omitempty"`
}

type TicketTimer struct {
	ID         uint       `gorm:"primaryKey" json:"id"`
	TicketID   uint       `json:"ticketId"`
	AssigneeID uint       `json:"assigneeId"`
	StartAt    time.Time  `json:"startAt"`
	EndAt      *time.Time `json:"endAt"`
	Note       string     `json:"note"`
	Assignee   *User      `json:"assignee,omitempty"`
	Ticket     *Ticket    `json:"ticket,omitempty"`
}

type KnowledgeArticle struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Tags      string    `json:"-"` // comma separated
	AuthorID  uint      `json:"authorId"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	Author    *User     `json:"author,omitempty"`
}
