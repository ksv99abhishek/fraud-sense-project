// fraud-sense/api/main.go
// Entry point for the Fraud-Sense Go/Gin API server.
//
// Environment variables:
//   PORT            – HTTP listen port            (default: 8080)
//   MYSQL_DSN       – MySQL DSN string            (default: root:root@tcp(127.0.0.1:3306)/fraud_sense_db?...)
//   ML_SERVICE_URL  – Python inference service     (default: http://127.0.0.1:5001)
//   GIN_MODE        – "release" in production     (default: debug)

package main

import (
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"

	dbPkg "github.com/abhinav/fraud-sense/api/db"
	"github.com/abhinav/fraud-sense/api/handlers"
)

func main() {
	// ── Database ──────────────────────────────────────────────────────────────
	if err := dbPkg.InitDB(); err != nil {
		// Non-fatal: log the error and continue.
		// The API can still serve traffic and will log a warning per request
		// if the DB is unavailable (goroutine handles the error gracefully).
		log.Printf("[main] WARNING: DB init failed: %v – continuing without persistence", err)
	}

	// ── Router ────────────────────────────────────────────────────────────────
	r := gin.Default()

	// CORS – allow all origins for this demo (tighten in production)
	r.Use(corsMiddleware())

	// Health probe (used by Docker + load-balancers)
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"service": "fraud-sense-api",
		})
	})

	// ── Serve Frontend Dashboard ──────────────────────────────────────────────
	frontendDir := "./frontend"
	if _, err := os.Stat("../frontend"); err == nil {
		frontendDir = "../frontend"
	}
	r.Static("/dashboard/", frontendDir)
	
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/dashboard/")
	})

	// Core endpoints
	r.POST("/verify", handlers.Verify)
	r.POST("/verify/batch", handlers.BatchVerify)

	// ── Start ─────────────────────────────────────────────────────────────────
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := "0.0.0.0:" + port
	log.Printf("[main] 🚀  Fraud-Sense API listening on %s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("[main] server error: %v", err)
	}
}

// corsMiddleware adds permissive CORS headers.
func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Origin, Content-Type, Authorization")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
