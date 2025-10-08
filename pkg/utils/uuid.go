package utils

import (
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// GenerateUUID generates a new UUID v4
func GenerateUUID() string {
	return uuid.New().String()
}

// GenerateRequestID generates a unique request ID with prefix
func GenerateRequestID(prefix string) string {
	id := uuid.New().String()
	if prefix == "" {
		return id
	}
	return fmt.Sprintf("%s_%s", prefix, id)
}

// GenerateDepositRequestID generates a unique deposit request ID
func GenerateDepositRequestID() string {
	return GenerateRequestID("dep")
}

// GenerateWithdrawalRequestID generates a unique withdrawal request ID
func GenerateWithdrawalRequestID() string {
	return GenerateRequestID("with")
}

// GenerateTransactionID generates a transaction ID with timestamp
func GenerateTransactionID(prefix string) string {
	timestamp := time.Now().Unix()
	id := uuid.New().String()
	shortID := strings.ReplaceAll(id, "-", "")[:8] // Take first 8 chars
	return fmt.Sprintf("%s_%d_%s", prefix, timestamp, shortID)
}

// ValidateUUID validates if a string is a valid UUID
func ValidateUUID(id string) bool {
	_, err := uuid.Parse(id)
	return err == nil
}

// GenerateCorrelationID generates a correlation ID for request tracing
func GenerateCorrelationID() string {
	return GenerateRequestID("corr")
}
