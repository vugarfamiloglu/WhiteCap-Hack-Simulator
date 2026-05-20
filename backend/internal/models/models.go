package models

import "time"

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username"`
	PasswordHash string    `json:"-"`
	Points       int       `json:"points"`
	CreatedAt    time.Time `json:"created_at"`
}

// LabProgress is the per-user state for a single lab.
type LabProgress struct {
	UserID         string     `json:"user_id"`
	LabID          string     `json:"lab_id"`
	Status         string     `json:"status"` // locked | in_progress | solved
	Attempts       int        `json:"attempts"`
	HintsUsed      int        `json:"hints_used"`
	PointsAwarded  int        `json:"points_awarded"`
	StartedAt      time.Time  `json:"started_at"`
	SolvedAt       *time.Time `json:"solved_at,omitempty"`
	LastSubmission string     `json:"last_submission,omitempty"`
}

// Submission is a single attempt at solving a lab (kept for the user's history).
type Submission struct {
	ID        string    `json:"id"`
	UserID    string    `json:"user_id"`
	LabID     string    `json:"lab_id"`
	Payload   string    `json:"payload"`
	Success   bool      `json:"success"`
	Feedback  string    `json:"feedback"`
	CreatedAt time.Time `json:"created_at"`
}

// Achievement is unlocked when the user crosses a milestone.
type Achievement struct {
	ID          string    `json:"id"`
	UserID      string    `json:"user_id"`
	Code        string    `json:"code"`   // e.g. "first_blood", "owasp_sweep"
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Icon        string    `json:"icon"`
	UnlockedAt  time.Time `json:"unlocked_at"`
}
