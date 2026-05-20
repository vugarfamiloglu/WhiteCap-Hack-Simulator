package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/whitecap/backend/internal/labs"
)

// listed lab is the slim form returned by GET /api/labs — includes per-user status.
type listedLab struct {
	labs.Lab
	Status        string `json:"status"`         // not_started | in_progress | solved
	HintsUsed     int    `json:"hints_used"`
	PointsAwarded int    `json:"points_awarded"`
}

func (s *Server) handleListLabs(c *gin.Context) {
	uid := currentUserID(c)
	progressByLab := s.loadProgressMap(uid)

	out := make([]listedLab, 0, len(labs.Catalog))
	for i := range labs.Catalog {
		l := labs.Catalog[i]
		ll := listedLab{Lab: l, Status: "not_started"}
		// Strip per-lab content the catalog page doesn't need (smaller payload).
		ll.Briefing = ""
		ll.Scenario = ""
		ll.Hints = nil
		ll.Writeup = ""
		ll.InputLabel = ""
		ll.InputHint = ""

		if p, ok := progressByLab[l.ID]; ok {
			ll.Status = p.status
			ll.HintsUsed = p.hintsUsed
			ll.PointsAwarded = p.pointsAwarded
		}
		out = append(out, ll)
	}
	c.JSON(http.StatusOK, out)
}

type labDetail struct {
	labs.Lab
	Status         string   `json:"status"`
	HintsUsed      int      `json:"hints_used"`
	HintsRevealed  []string `json:"hints_revealed"`
	PointsAwarded  int      `json:"points_awarded"`
	WriteupVisible bool     `json:"writeup_visible"`
}

func (s *Server) handleGetLab(c *gin.Context) {
	uid := currentUserID(c)
	id := c.Param("id")
	lab := labs.CatalogByID(id)
	if lab == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "lab not found"})
		return
	}

	progress := s.loadOneProgress(uid, id)
	revealed := []string{}
	for i := 0; i < progress.hintsUsed && i < len(lab.Hints); i++ {
		revealed = append(revealed, lab.Hints[i])
	}

	out := labDetail{
		Lab:            *lab,
		Status:         progress.status,
		HintsUsed:      progress.hintsUsed,
		HintsRevealed:  revealed,
		PointsAwarded:  progress.pointsAwarded,
		WriteupVisible: progress.status == "solved",
	}
	if !out.WriteupVisible {
		out.Writeup = ""
	}
	c.JSON(http.StatusOK, out)
}

type submitReq struct {
	Payload string `json:"payload" binding:"required"`
}

func (s *Server) handleSubmitLab(c *gin.Context) {
	uid := currentUserID(c)
	id := c.Param("id")
	lab := labs.CatalogByID(id)
	if lab == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "lab not found"})
		return
	}
	var req submitReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	res, err := labs.Validate(id, req.Payload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Persist the submission (audit trail / "recent attempts" panel).
	_, _ = s.db.Exec(`
		INSERT INTO submissions (id, user_id, lab_id, payload, success, feedback, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)`,
		uuid.NewString(), uid, id, req.Payload, btoi(res.Success), res.Feedback, time.Now().UTC())

	// Update progress. Award points only the first time the lab is solved.
	prog := s.loadOneProgress(uid, id)
	prog.attempts++
	if res.Success && prog.status != "solved" {
		// First solve.
		awarded := lab.Points
		// Each hint subtracts 25% of the original points (rounded down), to a floor of 0.
		penalty := (lab.Points / 4) * prog.hintsUsed
		if penalty > lab.Points {
			penalty = lab.Points
		}
		awarded -= penalty
		if awarded < 0 {
			awarded = 0
		}
		now := time.Now().UTC()
		_, _ = s.db.Exec(`
			INSERT INTO lab_progress (user_id, lab_id, status, attempts, hints_used, points_awarded, started_at, solved_at, last_submission)
			VALUES (?, ?, 'solved', ?, ?, ?, ?, ?, ?)
			ON CONFLICT(user_id, lab_id) DO UPDATE SET
			   status = 'solved',
			   attempts = excluded.attempts,
			   points_awarded = excluded.points_awarded,
			   solved_at = excluded.solved_at,
			   last_submission = excluded.last_submission`,
			uid, id, prog.attempts, prog.hintsUsed, awarded, time.Now().UTC(), now, req.Payload)
		_, _ = s.db.Exec(`UPDATE users SET points = points + ? WHERE id = ?`, awarded, uid)

		go s.maybeUnlockAchievements(uid)
	} else {
		// Either an in-progress attempt or a repeat solve — just bump attempts.
		status := "in_progress"
		if prog.status == "solved" {
			status = "solved"
		}
		_, _ = s.db.Exec(`
			INSERT INTO lab_progress (user_id, lab_id, status, attempts, hints_used, points_awarded, started_at, last_submission)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?)
			ON CONFLICT(user_id, lab_id) DO UPDATE SET
			   status = excluded.status,
			   attempts = excluded.attempts,
			   last_submission = excluded.last_submission`,
			uid, id, status, prog.attempts, prog.hintsUsed, prog.pointsAwarded, time.Now().UTC(), req.Payload)
	}

	type resp struct {
		Success       bool   `json:"success"`
		Feedback      string `json:"feedback"`
		PointsAwarded int    `json:"points_awarded"`
		FirstSolve    bool   `json:"first_solve"`
	}
	out := resp{Success: res.Success, Feedback: res.Feedback}
	if res.Success && prog.status != "solved" {
		out.FirstSolve = true
		out.PointsAwarded = max0(lab.Points - (lab.Points/4)*prog.hintsUsed)
	}
	c.JSON(http.StatusOK, out)
}

func (s *Server) handleRevealHint(c *gin.Context) {
	uid := currentUserID(c)
	id := c.Param("id")
	lab := labs.CatalogByID(id)
	if lab == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "lab not found"})
		return
	}
	prog := s.loadOneProgress(uid, id)
	if prog.hintsUsed >= len(lab.Hints) {
		c.JSON(http.StatusOK, gin.H{"hint": "", "no_more": true})
		return
	}
	nextHint := lab.Hints[prog.hintsUsed]
	prog.hintsUsed++
	_, _ = s.db.Exec(`
		INSERT INTO lab_progress (user_id, lab_id, status, hints_used, started_at)
		VALUES (?, ?, 'in_progress', ?, ?)
		ON CONFLICT(user_id, lab_id) DO UPDATE SET hints_used = excluded.hints_used`,
		uid, id, prog.hintsUsed, time.Now().UTC())
	c.JSON(http.StatusOK, gin.H{"hint": nextHint, "hints_used": prog.hintsUsed})
}

// ---- helpers ----

type progRow struct {
	status        string
	attempts      int
	hintsUsed     int
	pointsAwarded int
}

func (s *Server) loadProgressMap(userID string) map[string]progRow {
	out := map[string]progRow{}
	rows, err := s.db.Query(`
		SELECT lab_id, status, attempts, hints_used, points_awarded
		FROM lab_progress WHERE user_id = ?`, userID)
	if err != nil {
		return out
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var r progRow
		if err := rows.Scan(&id, &r.status, &r.attempts, &r.hintsUsed, &r.pointsAwarded); err == nil {
			out[id] = r
		}
	}
	return out
}

func (s *Server) loadOneProgress(userID, labID string) progRow {
	var r progRow
	err := s.db.QueryRow(`
		SELECT status, attempts, hints_used, points_awarded
		FROM lab_progress WHERE user_id = ? AND lab_id = ?`, userID, labID).Scan(
		&r.status, &r.attempts, &r.hintsUsed, &r.pointsAwarded)
	if err == sql.ErrNoRows {
		return progRow{status: "not_started"}
	}
	return r
}

func btoi(b bool) int {
	if b {
		return 1
	}
	return 0
}

func max0(n int) int {
	if n < 0 {
		return 0
	}
	return n
}
