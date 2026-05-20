package api

import (
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/whitecap/backend/internal/labs"
)

// achievementDef is one milestone that can be unlocked.
type achievementDef struct {
	Code        string
	Title       string
	Description string
	Icon        string
	// Check returns true iff the user qualifies right now.
	Check func(s *Server, userID string) bool
}

// catalog of every unlock the platform offers.
var achievements = []achievementDef{
	{
		Code: "first_blood", Title: "First Blood",
		Description: "Solve your first lab.",
		Icon:        "drop",
		Check: func(s *Server, uid string) bool {
			var n int
			_ = s.db.QueryRow(`SELECT COUNT(*) FROM lab_progress WHERE user_id = ? AND status = 'solved'`, uid).Scan(&n)
			return n >= 1
		},
	},
	{
		Code: "beginner_sweep", Title: "Apprentice",
		Description: "Solve every beginner-tier lab.",
		Icon:        "graduation",
		Check: func(s *Server, uid string) bool {
			return solvedAllIn(s, uid, "beginner")
		},
	},
	{
		Code: "intermediate_sweep", Title: "Journeyman",
		Description: "Solve every intermediate-tier lab.",
		Icon:        "hammer",
		Check: func(s *Server, uid string) bool {
			return solvedAllIn(s, uid, "intermediate")
		},
	},
	{
		Code: "advanced_sweep", Title: "Operator",
		Description: "Solve every advanced-tier lab.",
		Icon:        "crown",
		Check: func(s *Server, uid string) bool {
			return solvedAllIn(s, uid, "advanced")
		},
	},
	{
		Code: "hint_free_5", Title: "Self-taught",
		Description: "Solve five labs without using any hints.",
		Icon:        "brain",
		Check: func(s *Server, uid string) bool {
			var n int
			_ = s.db.QueryRow(`
				SELECT COUNT(*) FROM lab_progress
				WHERE user_id = ? AND status = 'solved' AND hints_used = 0`, uid).Scan(&n)
			return n >= 5
		},
	},
	{
		Code: "injection_master", Title: "Injection Master",
		Description: "Solve every Injection-category lab.",
		Icon:        "syringe",
		Check: func(s *Server, uid string) bool {
			return solvedAllInCategory(s, uid, "Injection")
		},
	},
	{
		Code: "xss_master", Title: "XSS Maestro",
		Description: "Solve every XSS lab.",
		Icon:        "ghost",
		Check: func(s *Server, uid string) bool {
			return solvedAllInCategory(s, uid, "XSS")
		},
	},
	{
		Code: "full_clear", Title: "Full Clear",
		Description: "Solve every lab in the catalog.",
		Icon:        "trophy",
		Check: func(s *Server, uid string) bool {
			var n int
			_ = s.db.QueryRow(`SELECT COUNT(*) FROM lab_progress WHERE user_id = ? AND status = 'solved'`, uid).Scan(&n)
			return n >= len(labs.Catalog)
		},
	},
}

// maybeUnlockAchievements runs every check and INSERTs any newly-qualified
// achievement (the unique index on (user_id, code) makes this idempotent).
func (s *Server) maybeUnlockAchievements(userID string) {
	for _, a := range achievements {
		if !a.Check(s, userID) {
			continue
		}
		_, err := s.db.Exec(`
			INSERT OR IGNORE INTO achievements (id, user_id, code, title, description, icon, unlocked_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)`,
			uuid.NewString(), userID, a.Code, a.Title, a.Description, a.Icon, time.Now().UTC())
		if err != nil {
			log.Printf("[achievements] insert %s: %v", a.Code, err)
		}
	}
}

func solvedAllIn(s *Server, userID, difficulty string) bool {
	wanted := 0
	for _, l := range labs.Catalog {
		if l.Difficulty == difficulty {
			wanted++
		}
	}
	if wanted == 0 {
		return false
	}
	var have int
	_ = s.db.QueryRow(`
		SELECT COUNT(*) FROM lab_progress p
		JOIN (`+labCatalogValues("difficulty", difficulty)+`) c ON c.id = p.lab_id
		WHERE p.user_id = ? AND p.status = 'solved'`, userID).Scan(&have)
	return have >= wanted
}

func solvedAllInCategory(s *Server, userID, category string) bool {
	wanted := 0
	for _, l := range labs.Catalog {
		if l.Category == category {
			wanted++
		}
	}
	if wanted == 0 {
		return false
	}
	var have int
	_ = s.db.QueryRow(`
		SELECT COUNT(*) FROM lab_progress p
		JOIN (`+labCatalogValues("category", category)+`) c ON c.id = p.lab_id
		WHERE p.user_id = ? AND p.status = 'solved'`, userID).Scan(&have)
	return have >= wanted
}

// labCatalogValues builds a literal VALUES list of lab IDs that match a
// metadata filter — cheaper than a join through a table that doesn't exist.
func labCatalogValues(field, value string) string {
	out := "SELECT NULL AS id WHERE 1=0"
	for _, l := range labs.Catalog {
		var match string
		switch field {
		case "difficulty":
			match = l.Difficulty
		case "category":
			match = l.Category
		}
		if match == value {
			out += " UNION ALL SELECT '" + l.ID + "'"
		}
	}
	return out
}
