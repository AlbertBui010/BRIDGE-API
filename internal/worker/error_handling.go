package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/internal/repo"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
)

// RetryConfig defines retry behavior for workers
type RetryConfig struct {
	MaxRetries      int           `yaml:"max_retries" json:"max_retries"`
	InitialDelay    time.Duration `yaml:"initial_delay" json:"initial_delay"`
	MaxDelay        time.Duration `yaml:"max_delay" json:"max_delay"`
	BackoffMultiple float64       `yaml:"backoff_multiple" json:"backoff_multiple"`
}

// DefaultRetryConfig returns default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:      3,
		InitialDelay:    1 * time.Second,
		MaxDelay:        30 * time.Second,
		BackoffMultiple: 2.0,
	}
}

// FailedMessage represents a message that failed processing
type FailedMessage struct {
	ID            string                 `json:"id"`
	Topic         string                 `json:"topic"`
	Key           []byte                 `json:"key"`
	Value         []byte                 `json:"value"`
	OriginalError string                 `json:"original_error"`
	RetryCount    int                    `json:"retry_count"`
	FirstFailedAt time.Time              `json:"first_failed_at"`
	LastRetriedAt *time.Time             `json:"last_retried_at,omitempty"`
	Metadata      map[string]interface{} `json:"metadata,omitempty"`
}

// ErrorHandler manages error handling, retries, and dead letter queues
type ErrorHandler struct {
	kafkaRepo       repo.KafkaRepo
	logger          logger.Interface
	retryConfig     RetryConfig
	deadLetterTopic string
}

// NewErrorHandler creates a new error handler
func NewErrorHandler(
	kafkaRepo repo.KafkaRepo,
	logger logger.Interface,
	retryConfig RetryConfig,
	deadLetterTopic string,
) *ErrorHandler {
	return &ErrorHandler{
		kafkaRepo:       kafkaRepo,
		logger:          logger,
		retryConfig:     retryConfig,
		deadLetterTopic: deadLetterTopic,
	}
}

// HandleError processes a failed message with retry logic
func (h *ErrorHandler) HandleError(ctx context.Context, topic string, key, value []byte, originalErr error) error {
	h.logger.Warn(fmt.Sprintf("Handling error for topic %s: %v", topic, originalErr))

	// Parse existing failed message or create new one
	failedMsg, err := h.parseFailedMessage(value)
	if err != nil {
		// Create new failed message
		failedMsg = &FailedMessage{
			ID:            generateFailedMessageID(),
			Topic:         topic,
			Key:           key,
			Value:         value,
			OriginalError: originalErr.Error(),
			RetryCount:    0,
			FirstFailedAt: time.Now(),
			Metadata:      make(map[string]interface{}),
		}
	}

	failedMsg.RetryCount++
	now := time.Now()
	failedMsg.LastRetriedAt = &now

	// Check if we should retry or send to DLQ
	if failedMsg.RetryCount <= h.retryConfig.MaxRetries {
		return h.scheduleRetry(ctx, failedMsg)
	} else {
		return h.sendToDeadLetterQueue(ctx, failedMsg)
	}
}

// scheduleRetry schedules a message for retry with exponential backoff
func (h *ErrorHandler) scheduleRetry(ctx context.Context, failedMsg *FailedMessage) error {
	// Calculate delay using exponential backoff
	delay := h.calculateRetryDelay(failedMsg.RetryCount)

	h.logger.Info(fmt.Sprintf("Scheduling retry %d/%d for message %s after %v",
		failedMsg.RetryCount, h.retryConfig.MaxRetries, failedMsg.ID, delay))

	// Add retry metadata
	failedMsg.Metadata["retry_scheduled_at"] = time.Now()
	failedMsg.Metadata["retry_delay"] = delay.String()

	// Serialize failed message
	retryPayload, err := json.Marshal(failedMsg)
	if err != nil {
		return fmt.Errorf("failed to marshal retry message: %w", err)
	}

	// Schedule retry by sending to a retry topic (with delay handling)
	retryTopic := fmt.Sprintf("%s.retry", failedMsg.Topic)

	// For simplicity, we'll use a goroutine with sleep for retry scheduling
	// In production, you might use a dedicated retry service or Kafka's delay features
	go func() {
		time.Sleep(delay)

		if err := h.kafkaRepo.SendMessage(ctx, retryTopic, failedMsg.Key, retryPayload); err != nil {
			h.logger.Error(fmt.Sprintf("Failed to send retry message: %v", err))
		} else {
			h.logger.Info(fmt.Sprintf("Sent retry message %s to topic %s", failedMsg.ID, retryTopic))
		}
	}()

	return nil
}

// sendToDeadLetterQueue sends a message to the dead letter queue
func (h *ErrorHandler) sendToDeadLetterQueue(ctx context.Context, failedMsg *FailedMessage) error {
	h.logger.Error(fmt.Sprintf("Sending message %s to dead letter queue after %d failed attempts",
		failedMsg.ID, failedMsg.RetryCount))

	// Add DLQ metadata
	failedMsg.Metadata["sent_to_dlq_at"] = time.Now()
	failedMsg.Metadata["final_status"] = "dead_letter"

	// Serialize failed message
	dlqPayload, err := json.Marshal(failedMsg)
	if err != nil {
		return fmt.Errorf("failed to marshal DLQ message: %w", err)
	}

	// Send to dead letter queue
	if err := h.kafkaRepo.SendMessage(ctx, h.deadLetterTopic, failedMsg.Key, dlqPayload); err != nil {
		h.logger.Error(fmt.Sprintf("Failed to send message to DLQ: %v", err))
		return fmt.Errorf("failed to send message to DLQ: %w", err)
	}

	h.logger.Info(fmt.Sprintf("Successfully sent message %s to dead letter queue", failedMsg.ID))
	return nil
}

// calculateRetryDelay calculates the delay for a retry attempt using exponential backoff
func (h *ErrorHandler) calculateRetryDelay(retryCount int) time.Duration {
	delay := h.retryConfig.InitialDelay

	// Apply exponential backoff
	for i := 1; i < retryCount; i++ {
		delay = time.Duration(float64(delay) * h.retryConfig.BackoffMultiple)
		if delay > h.retryConfig.MaxDelay {
			delay = h.retryConfig.MaxDelay
			break
		}
	}

	return delay
}

// parseFailedMessage attempts to parse a message as a FailedMessage
func (h *ErrorHandler) parseFailedMessage(value []byte) (*FailedMessage, error) {
	var failedMsg FailedMessage
	if err := json.Unmarshal(value, &failedMsg); err != nil {
		return nil, err
	}

	// Validate that this is actually a failed message
	if failedMsg.ID == "" || failedMsg.FirstFailedAt.IsZero() {
		return nil, fmt.Errorf("not a valid failed message")
	}

	return &failedMsg, nil
}

// generateFailedMessageID generates a unique ID for a failed message
func generateFailedMessageID() string {
	return fmt.Sprintf("failed_%d", time.Now().UnixNano())
}

// CircuitBreaker implements circuit breaker pattern for worker resilience
type CircuitBreaker struct {
	maxFailures  int
	resetTimeout time.Duration
	failures     int
	lastFailure  time.Time
	state        CircuitState
	logger       logger.Interface
}

// CircuitState represents the state of a circuit breaker
type CircuitState int

const (
	CircuitClosed CircuitState = iota
	CircuitOpen
	CircuitHalfOpen
)

// NewCircuitBreaker creates a new circuit breaker
func NewCircuitBreaker(maxFailures int, resetTimeout time.Duration, logger logger.Interface) *CircuitBreaker {
	return &CircuitBreaker{
		maxFailures:  maxFailures,
		resetTimeout: resetTimeout,
		state:        CircuitClosed,
		logger:       logger,
	}
}

// Execute executes a function with circuit breaker protection
func (cb *CircuitBreaker) Execute(fn func() error) error {
	switch cb.state {
	case CircuitOpen:
		// Check if we should transition to half-open
		if time.Since(cb.lastFailure) > cb.resetTimeout {
			cb.state = CircuitHalfOpen
			cb.logger.Info("Circuit breaker transitioning to half-open state")
		} else {
			return fmt.Errorf("circuit breaker is open")
		}
	case CircuitHalfOpen:
		// Allow one request through
	case CircuitClosed:
		// Normal operation
	}

	// Execute the function
	err := fn()

	if err != nil {
		cb.recordFailure()
		return err
	} else {
		cb.recordSuccess()
		return nil
	}
}

// recordFailure records a failure and potentially opens the circuit
func (cb *CircuitBreaker) recordFailure() {
	cb.failures++
	cb.lastFailure = time.Now()

	if cb.failures >= cb.maxFailures {
		cb.state = CircuitOpen
		cb.logger.Warn(fmt.Sprintf("Circuit breaker opened after %d failures", cb.failures))
	}
}

// recordSuccess records a success and potentially closes the circuit
func (cb *CircuitBreaker) recordSuccess() {
	cb.failures = 0

	if cb.state == CircuitHalfOpen {
		cb.state = CircuitClosed
		cb.logger.Info("Circuit breaker closed after successful operation")
	}
}

// GetState returns the current circuit breaker state
func (cb *CircuitBreaker) GetState() CircuitState {
	return cb.state
}

// ResilientWorkerWrapper wraps workers with error handling and circuit breaker
type ResilientWorkerWrapper struct {
	errorHandler   *ErrorHandler
	circuitBreaker *CircuitBreaker
	logger         logger.Interface
}

// NewResilientWorkerWrapper creates a new resilient worker wrapper
func NewResilientWorkerWrapper(
	errorHandler *ErrorHandler,
	circuitBreaker *CircuitBreaker,
	logger logger.Interface,
) *ResilientWorkerWrapper {
	return &ResilientWorkerWrapper{
		errorHandler:   errorHandler,
		circuitBreaker: circuitBreaker,
		logger:         logger,
	}
}

// WrapMessageHandler wraps a message handler with resilience features
func (w *ResilientWorkerWrapper) WrapMessageHandler(
	originalHandler func(ctx context.Context, key, value []byte) error,
	topic string,
) func(ctx context.Context, key, value []byte) error {
	return func(ctx context.Context, key, value []byte) error {
		return w.circuitBreaker.Execute(func() error {
			err := originalHandler(ctx, key, value)
			if err != nil {
				// Handle error with retry logic
				if handleErr := w.errorHandler.HandleError(ctx, topic, key, value, err); handleErr != nil {
					w.logger.Error(fmt.Sprintf("Error handler failed: %v", handleErr))
				}
				return err
			}
			return nil
		})
	}
}
