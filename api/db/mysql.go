// fraud-sense/api/db/mysql.go
// MySQL connection pool and transaction logging helper.
//
// LogTransaction is intentionally designed to be called from a goroutine
// so the HTTP handler returns immediately without blocking on I/O.

package db

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/abhinav/fraud-sense/api/models"
)

var DB *sql.DB

// InitDB opens the connection pool using the MYSQL_DSN environment variable.
//
// Expected DSN format:
//
//	user:password@tcp(host:port)/fraud_sense_db?parseTime=true&charset=utf8mb4
func InitDB() error {
	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		// Sensible local default so developers don't need to set the env var.
		dsn = "root:root@tcp(127.0.0.1:3306)/fraud_sense_db?parseTime=true&charset=utf8mb4"
		log.Printf("[db] MYSQL_DSN not set, using default: %s", dsn)
	}

	var err error
	DB, err = sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("sql.Open failed: %w", err)
	}

	// Connection pool tuning
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(10)
	DB.SetConnMaxLifetime(5 * time.Minute)

	// Verify connectivity with retry (useful when MySQL is starting up inside Docker)
	const maxRetries = 10
	for i := 1; i <= maxRetries; i++ {
		if pingErr := DB.Ping(); pingErr == nil {
			log.Println("[db] ✅  MySQL connection established")
			return nil
		} else {
			log.Printf("[db] MySQL not ready (%d/%d): %v – retrying in 3s …", i, maxRetries, pingErr)
			time.Sleep(3 * time.Second)
		}
	}

	return fmt.Errorf("could not connect to MySQL after %d attempts", maxRetries)
}

// LogTransaction inserts a transaction evaluation record.
// This function is designed to run inside a goroutine; it logs errors
// instead of panicking so the calling goroutine exits cleanly.
func LogTransaction(req models.TransactionRequest, score float64, status string) {
	if DB == nil {
		log.Println("[db] WARNING: DB is nil, skipping log")
		return
	}

	const query = `
		INSERT INTO transactions
			(transaction_id, amount, merchant, card_last4, confidence_score, status)
		VALUES
			(?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			confidence_score = VALUES(confidence_score),
			status           = VALUES(status),
			updated_at       = CURRENT_TIMESTAMP
	`

	_, err := DB.Exec(
		query,
		req.TransactionID,
		req.Amount,
		req.Merchant,
		req.CardLast4,
		score,
		status,
	)
	if err != nil {
		log.Printf("[db] ERROR logging transaction %s: %v", req.TransactionID, err)
		return
	}
	log.Printf("[db] Logged transaction %s → %s (score=%.4f)",
		req.TransactionID, status, score)
}
