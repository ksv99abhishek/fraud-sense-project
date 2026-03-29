// fraud-sense/api/models/transaction.go
// Data-transfer objects shared between the HTTP handler and the DB layer.

package models

// TransactionRequest is the JSON body accepted by POST /verify.
type TransactionRequest struct {
	TransactionID string    `json:"transaction_id" binding:"required"`
	Amount        float64   `json:"amount"         binding:"required,gt=0"`
	Merchant      string    `json:"merchant"`
	CardLast4     string    `json:"card_last4"`
	// V1-V28 PCA features (optional; if absent the service sends zeroes
	// and the model relies on Amount/Time features only).
	Features []float64 `json:"features"`
}

// MLRequest is the payload sent to the Python inference service.
type MLRequest struct {
	Features []float64 `json:"features"`
}

// MLResponse is what the Python service returns.
type MLResponse struct {
	FraudProbability float64 `json:"fraud_probability"`
	IsFraud          bool    `json:"is_fraud"`
}

// TransactionResponse is the JSON body returned to the caller.
type TransactionResponse struct {
	TransactionID   string  `json:"transaction_id"`
	Status          string  `json:"status"`
	ConfidenceScore float64 `json:"confidence_score"`
	Message         string  `json:"message"`
}

// MLBatchRequest sends multiple rows at once to Python.
type MLBatchRequest struct {
	Batch [][]float64 `json:"batch"`
}

// MLBatchResponse receives multiple probabilities.
type MLBatchResponse struct {
	FraudProbabilities []float64 `json:"fraud_probabilities"`
	IsFraud            []bool    `json:"is_fraud"`
}

// BatchResponse is returned to the user interface.
type BatchResponse struct {
	TotalProcessed int                   `json:"total_processed"`
	FraudCount     int                   `json:"fraud_count"`
	LegitCount     int                   `json:"legit_count"`
	Results        []TransactionResponse `json:"results"`
}
