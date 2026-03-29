// fraud-sense/api/handlers/batch.go
package handlers

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/abhinav/fraud-sense/api/db"
	"github.com/abhinav/fraud-sense/api/models"
	"github.com/gin-gonic/gin"
)

// BatchVerify handles POST /verify/batch accepting a multipart/form-data CSV upload.
func BatchVerify(c *gin.Context) {
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}

	src, err := file.Open()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to open file stream"})
		return
	}
	defer src.Close()

	reader := csv.NewReader(src)
	records, err := reader.ReadAll()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid CSV format"})
		return
	}

	if len(records) < 2 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "CSV is too short or missing data"})
		return
	}

	// Remove headers
	rows := records[1:]
	total := len(rows)

	// Build the ML request payload
	batchReq := models.MLBatchRequest{
		Batch: make([][]float64, 0, total),
	}

	// To preserve identifiers for the UI
	txnIDs := make([]string, 0, total)
	amounts := make([]float64, 0, total)

	// Kaggle CSV Format: Time (0), V1..V28 (1..28), Amount (29), Class (30)
	// We need [V1..V28, Amount, Time] -> indices 1..28, 29, 0
	for i, row := range rows {
		if len(row) < 30 {
			continue // Skip malformed rows
		}

		featureVec := make([]float64, 30)

		// V1 - V28
		for j := 1; j <= 28; j++ {
			val, _ := strconv.ParseFloat(row[j], 64)
			featureVec[j-1] = val
		}

		// Amount (index 29 in CSV)
		amount, _ := strconv.ParseFloat(row[29], 64)
		featureVec[28] = amount

		// Time (index 0 in CSV)
		timeVal, _ := strconv.ParseFloat(row[0], 64)
		featureVec[29] = timeVal

		batchReq.Batch = append(batchReq.Batch, featureVec)
		
		// Generate an ID for the UI
		txnID := fmt.Sprintf("BATCH-TXN-%05d", i+1)
		txnIDs = append(txnIDs, txnID)
		amounts = append(amounts, amount)
	}

	// ── Send to Python Microservice ──────────────────────────────────────────
	bodyBytes, _ := json.Marshal(batchReq)
	url := mlServiceURL + "/predict/batch"
	
	resp, err := httpClient.Post(url, "application/json", bytes.NewReader(bodyBytes))
	if err != nil || resp.StatusCode != http.StatusOK {
		log.Printf("[batch] ML service failure: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": "Bulk inference engine failed"})
		return
	}
	defer resp.Body.Close()

	rawBody, _ := io.ReadAll(resp.Body)
	var mlResp models.MLBatchResponse
	json.Unmarshal(rawBody, &mlResp)

	// ── Aggregate Results ───────────────────────────────────────────────────
	fraudCount := 0
	legitCount := 0
	results := make([]models.TransactionResponse, 0, len(mlResp.FraudProbabilities))

	for i, proba := range mlResp.FraudProbabilities {
		status := "Legitimate"
		if proba >= 0.3 {
			status = "Fraud"
			fraudCount++
		} else {
			legitCount++
		}

		msg := fmt.Sprintf("Classified %s with %.2f%% confidence", status, proba*100)
		
		tx := models.TransactionResponse{
			TransactionID:   txnIDs[i],
			Status:          status,
			ConfidenceScore: proba,
			Message:         msg,
		}
		results = append(results, tx)

		// Async logging to database (use WaitGroup in prod, goroutines for demo)
		go func(id string, amt float64, p float64, s string) {
			req := models.TransactionRequest{
				TransactionID: id,
				Amount:        amt,
				Merchant:      "Bulk CSV Import",
			}
			db.LogTransaction(req, p, s)
		}(txnIDs[i], amounts[i], proba, status)
	}

	c.JSON(http.StatusOK, models.BatchResponse{
		TotalProcessed: len(results),
		FraudCount:     fraudCount,
		LegitCount:     legitCount,
		Results:        results,
	})
}
