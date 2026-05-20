package api

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/whitecap/backend/internal/labs"
	"github.com/whitecap/backend/internal/models"
)

type dashStats struct {
	Points          int     `json:"points"`
	Rank            int     `json:"rank"`
	TotalUsers      int     `json:"total_users"`
	SolvedCount     int     `json:"solved_count"`
	InProgressCount int     `json:"in_progress_count"`
	TotalLabs       int     `json:"total_labs"`
	PercentSolved   float64 `json:"percent_solved"`
	AttemptsTotal   int     `json:"attempts_total"`
}

type recentActivity struct {
	LabID    string    `json:"lab_id"`
	LabTitle string    `json:"lab_title"`
	Success  bool      `json:"success"`
	When     time.Time `json:"when"`
}

type dashboardResp struct {
	Stats     dashStats        `json:"stats"`
	Recent    []recentActivity `json:"recent"`
	NextLabs  []labs.Lab       `json:"next_labs"`
}

func (s *Server) handleDashboard(c *gin.Context) {
	uid := currentUserID(c)
	var st dashStats

	_ = s.db.QueryRow(`SELECT points FROM users WHERE id = ?`, uid).Scan(&st.Points)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&st.TotalUsers)
	_ = s.db.QueryRow(`SELECT COUNT(*)+1 FROM users WHERE points > (SELECT points FROM users WHERE id = ?)`, uid).Scan(&st.Rank)

	_ = s.db.QueryRow(`SELECT COUNT(*) FROM lab_progress WHERE user_id = ? AND status = 'solved'`, uid).Scan(&st.SolvedCount)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM lab_progress WHERE user_id = ? AND status = 'in_progress'`, uid).Scan(&st.InProgressCount)
	_ = s.db.QueryRow(`SELECT COUNT(*) FROM submissions WHERE user_id = ?`, uid).Scan(&st.AttemptsTotal)

	st.TotalLabs = len(labs.Catalog)
	if st.TotalLabs > 0 {
		st.PercentSolved = float64(st.SolvedCount) / float64(st.TotalLabs) * 100
		st.PercentSolved = float64(int(st.PercentSolved*10)) / 10
	}

	// Recent activity — last 8 submissions.
	type submissionRow struct {
		LabID   string
		Success int
		When    time.Time
	}
	rows, _ := s.db.Query(`
		SELECT lab_id, success, created_at FROM submissions
		WHERE user_id = ? ORDER BY created_at DESC LIMIT 8`, uid)
	// Initialise as an empty (non-nil) slice — Go marshals nil slices to `null`,
	// which breaks `data.recent.length` on the frontend.
	recents := []recentActivity{}
	if rows != nil {
		var raws []submissionRow
		for rows.Next() {
			var r submissionRow
			if err := rows.Scan(&r.LabID, &r.Success, &r.When); err == nil {
				raws = append(raws, r)
			}
		}
		rows.Close()
		for _, r := range raws {
			title := r.LabID
			if l := labs.CatalogByID(r.LabID); l != nil {
				title = l.Title
			}
			recents = append(recents, recentActivity{
				LabID:    r.LabID,
				LabTitle: title,
				Success:  r.Success == 1,
				When:     r.When,
			})
		}
	}

	// Suggested "next labs" — three unsolved labs by ascending difficulty/points.
	solved := map[string]bool{}
	progRows, _ := s.db.Query(`SELECT lab_id FROM lab_progress WHERE user_id = ? AND status = 'solved'`, uid)
	if progRows != nil {
		for progRows.Next() {
			var id string
			_ = progRows.Scan(&id)
			solved[id] = true
		}
		progRows.Close()
	}
	difficultyRank := map[string]int{"beginner": 0, "intermediate": 1, "advanced": 2}
	next := []labs.Lab{}
	for _, target := range []string{"beginner", "intermediate", "advanced"} {
		for _, lab := range labs.Catalog {
			if solved[lab.ID] {
				continue
			}
			if lab.Difficulty != target {
				continue
			}
			next = append(next, slimLab(lab))
			if len(next) >= 3 {
				break
			}
		}
		if len(next) >= 3 {
			break
		}
	}
	_ = difficultyRank

	c.JSON(http.StatusOK, dashboardResp{Stats: st, Recent: recents, NextLabs: next})
}

func slimLab(l labs.Lab) labs.Lab {
	l.Briefing = ""
	l.Scenario = ""
	l.Hints = nil
	l.Writeup = ""
	l.InputLabel = ""
	l.InputHint = ""
	return l
}

// --- leaderboard ---

type leaderRow struct {
	Username    string `json:"username"`
	Points      int    `json:"points"`
	SolvedCount int    `json:"solved_count"`
	Rank        int    `json:"rank"`
}

func (s *Server) handleLeaderboard(c *gin.Context) {
	limit := 50
	if v := c.Query("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 && n <= 200 {
			limit = n
		}
	}
	rows, err := s.db.Query(`
		SELECT u.username, u.points,
		       (SELECT COUNT(*) FROM lab_progress p
		        WHERE p.user_id = u.id AND p.status = 'solved') AS solved
		FROM users u
		ORDER BY u.points DESC, u.created_at ASC
		LIMIT ?`, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	out := make([]leaderRow, 0)
	rank := 0
	for rows.Next() {
		rank++
		var r leaderRow
		if err := rows.Scan(&r.Username, &r.Points, &r.SolvedCount); err == nil {
			r.Rank = rank
			out = append(out, r)
		}
	}
	c.JSON(http.StatusOK, out)
}

// --- theory ---

func (s *Server) handleListTheory(c *gin.Context) {
	type slim struct {
		Slug    string   `json:"slug"`
		Title   string   `json:"title"`
		Summary string   `json:"summary"`
		Tags    []string `json:"tags"`
	}
	out := make([]slim, 0, len(labs.Theory))
	for _, a := range labs.Theory {
		out = append(out, slim{Slug: a.Slug, Title: a.Title, Summary: a.Summary, Tags: a.Tags})
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleGetTheory(c *gin.Context) {
	a := labs.TheoryBySlug(c.Param("slug"))
	if a == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "article not found"})
		return
	}
	c.JSON(http.StatusOK, a)
}

// --- achievements ---

func (s *Server) handleListAchievements(c *gin.Context) {
	uid := currentUserID(c)
	rows, err := s.db.Query(`
		SELECT id, user_id, code, title, description, icon, unlocked_at
		FROM achievements WHERE user_id = ? ORDER BY unlocked_at DESC`, uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()
	out := make([]models.Achievement, 0)
	for rows.Next() {
		var a models.Achievement
		if err := rows.Scan(&a.ID, &a.UserID, &a.Code, &a.Title, &a.Description,
			&a.Icon, &a.UnlockedAt); err == nil {
			out = append(out, a)
		}
	}
	c.JSON(http.StatusOK, out)
}
