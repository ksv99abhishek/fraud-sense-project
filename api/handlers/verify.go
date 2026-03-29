// fraud-sense/api/handlers/verify.go
// HTTP handler for POST /verify.
//
// Flow:
//   1. Bind + validate JSON body → TransactionRequest
//   2. Build ML feature vector (30 floats: V1-V28 + Amount + Time)
//   3. POST to Python inference service → MLResponse
//   4. Determine human-readable status
//   5. Launch goroutine → MySQL log (non-blocking)
//   6. Return TransactionResponse to caller

package handlers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"

	dbPkg "github.com/abhinav/fraud-sense/api/db"
	"github.com/abhinav/fraud-sense/api/models"
)

// mlServiceURL is resolved once at startup from the environment.
var mlServiceURL = func() string {
	u := os.Getenv("ML_SERVICE_URL")
	if u == "" {
		u = "http://127.0.0.1:5001"
	}
	return u
}()

// httpClient is shared (thread-safe) with a sensible timeout.
var httpClient = &http.Client{Timeout: 10 * time.Second}

// Verify is the Gin handler for POST /verify.
func Verify(c *gin.Context) {
	var req models.TransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request body",
			"details": err.Error(),
		})
		return
	}

	// ── Build the 30-feature vector sent to the ML service ─────────────────
	// Features layout expected by inference_service.py:
	//   [0..27]  V1-V28 PCA components  (caller may omit → zeroed)
	//   [28]     Amount
	//   [29]     Time  (unix seconds, normalised during training; we use current time)
	features := buildFeatureVector(req)

	// ── Call Python inference service ───────────────────────────────────────
	mlResp, err := callMLService(features)
	if err != nil {
		log.Printf("[verify] ML service error for %s: %v", req.TransactionID, err)
		c.JSON(http.StatusBadGateway, gin.H{
			"error":   "ML inference service unavailable",
			"details": err.Error(),
		})
		return
	}

	// ── Status determination ────────────────────────────────────────────────
	status := "Legitimate"
	
	// Real Model Threshold
	if mlResp.FraudProbability >= 0.5 {
		status = "Fraud"
	}

	// ── Async DB logging (goroutine – non-blocking) ─────────────────────────
	go func(r models.TransactionRequest, score float64, st string) {
		dbPkg.LogTransaction(r, score, st)
	}(req, mlResp.FraudProbability, status)

	// ── Respond immediately ─────────────────────────────────────────────────
	message := fmt.Sprintf("Transaction %s classified as %s with %.2f%% confidence.",
		req.TransactionID, status, mlResp.FraudProbability*100)

	c.JSON(http.StatusOK, models.TransactionResponse{
		TransactionID:   req.TransactionID,
		Status:          status,
		ConfidenceScore: mlResp.FraudProbability,
		Message:         message,
	})
}

// buildFeatureVector constructs the 30-element slice for the ML service.
func buildFeatureVector(req models.TransactionRequest) []float64 {
	vec := make([]float64, 30)
	// Copy V1-V28 if provided by the caller
	for i := 0; i < 28 && i < len(req.Features); i++ {
		vec[i] = req.Features[i]
	}
	vec[28] = req.Amount
	vec[29] = float64(time.Now().Unix() % 172800) // keep within training Time range
	return vec
}

// callMLService POSTs the feature vector to the Python service and returns the parsed response.
func callMLService(features []float64) (*models.MLResponse, error) {
	body, err := json.Marshal(models.MLRequest{Features: features})
	if err != nil {
		return nil, fmt.Errorf("marshal MLRequest: %w", err)
	}

	url := mlServiceURL + "/predict"
	resp, err := httpClient.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("POST %s: %w", url, err)
	}
	defer resp.Body.Close()

	rawBody, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ML service returned HTTP %d: %s", resp.StatusCode, rawBody)
	}

	var mlResp models.MLResponse
	if err := json.Unmarshal(rawBody, &mlResp); err != nil {
		return nil, fmt.Errorf("unmarshal MLResponse: %w", err)
	}
	return &mlResp, nil
}
