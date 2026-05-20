package api

import (
	"database/sql"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/whitecap/backend/internal/models"
)

type registerReq struct {
	Email    string `json:"email" binding:"required,email"`
	Username string `json:"username" binding:"required,min=2,max=32"`
	Password string `json:"password" binding:"required,min=6"`
}

type loginReq struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required"`
}

type authResp struct {
	Token     string      `json:"token"`
	ExpiresAt time.Time   `json:"expires_at"`
	User      models.User `json:"user"`
}

func (s *Server) handleRegister(c *gin.Context) {
	var req registerReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))
	username := strings.TrimSpace(req.Username)

	if !s.cfg.AllowRegistration {
		var count int
		_ = s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&count)
		if count > 0 {
			c.JSON(http.StatusForbidden, gin.H{"error": "registration is closed"})
			return
		}
	}

	hash, err := s.auth.HashPassword(req.Password)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user := models.User{
		ID:           uuid.NewString(),
		Email:        email,
		Username:     username,
		PasswordHash: hash,
		Points:       0,
		CreatedAt:    time.Now().UTC(),
	}
	_, err = s.db.Exec(`
		INSERT INTO users (id, email, username, password_hash, points, created_at)
		VALUES (?, ?, ?, ?, 0, ?)`,
		user.ID, user.Email, user.Username, user.PasswordHash, user.CreatedAt)
	if err != nil {
		if strings.Contains(err.Error(), "UNIQUE") {
			c.JSON(http.StatusConflict, gin.H{"error": "email or username already taken"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	token, exp, err := s.auth.IssueToken(user.ID, user.Email, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, authResp{Token: token, ExpiresAt: exp, User: user})
}

func (s *Server) handleLogin(c *gin.Context) {
	var req loginReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	email := strings.ToLower(strings.TrimSpace(req.Email))

	var user models.User
	err := s.db.QueryRow(`
		SELECT id, email, username, password_hash, points, created_at
		FROM users WHERE email = ?`, email).Scan(
		&user.ID, &user.Email, &user.Username, &user.PasswordHash, &user.Points, &user.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) || !s.auth.CheckPassword(user.PasswordHash, req.Password) {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "invalid credentials"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	token, exp, err := s.auth.IssueToken(user.ID, user.Email, user.Username)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, authResp{Token: token, ExpiresAt: exp, User: user})
}

func (s *Server) handleMe(c *gin.Context) {
	var user models.User
	err := s.db.QueryRow(`
		SELECT id, email, username, points, created_at FROM users WHERE id = ?`,
		currentUserID(c),
	).Scan(&user.ID, &user.Email, &user.Username, &user.Points, &user.CreatedAt)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
		return
	}
	c.JSON(http.StatusOK, user)
}
