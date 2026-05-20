package api

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/whitecap/backend/internal/auth"
	"github.com/whitecap/backend/internal/config"
)

type Server struct {
	cfg  *config.Config
	db   *sql.DB
	auth *auth.Service
}

func NewServer(cfg *config.Config, db *sql.DB, a *auth.Service) *Server {
	return &Server{cfg: cfg, db: db, auth: a}
}

func (s *Server) Router() *gin.Engine {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(gin.LoggerWithConfig(gin.LoggerConfig{SkipPaths: []string{"/healthz"}}))

	r.Use(cors.New(cors.Config{
		AllowOrigins:     s.cfg.AllowedOrigins,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	r.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "time": time.Now().UTC()})
	})

	// --- Public ---
	a := r.Group("/api/auth")
	a.POST("/register", s.handleRegister)
	a.POST("/login", s.handleLogin)

	// Theory pages are public so the marketing site can link to them.
	r.GET("/api/theory", s.handleListTheory)
	r.GET("/api/theory/:slug", s.handleGetTheory)
	r.GET("/api/leaderboard", s.handleLeaderboard)

	// --- Protected ---
	api := r.Group("/api")
	api.Use(AuthRequired(s.auth))

	api.GET("/me", s.handleMe)
	api.GET("/dashboard", s.handleDashboard)

	api.GET("/labs", s.handleListLabs)
	api.GET("/labs/:id", s.handleGetLab)
	api.POST("/labs/:id/submit", s.handleSubmitLab)
	api.POST("/labs/:id/hint", s.handleRevealHint)

	api.GET("/achievements", s.handleListAchievements)

	return r
}
