package client

import (
	"context"
	"fmt"
)

// OBPClient defines the interface for Open Bank Project operations
type OBPClient interface {
	// Account operations
	CreditAccount(ctx context.Context, userID, amount, currency, description string) (*TransactionResult, error)
	DebitAccount(ctx context.Context, userID, amount, currency, description string) (*TransactionResult, error)
	GetAccountBalance(ctx context.Context, userID string) (*AccountBalance, error)

	// Transaction operations
	GetTransactionStatus(ctx context.Context, transactionID string) (*TransactionStatus, error)
	CreateTransaction(ctx context.Context, req *TransactionRequest) (*TransactionResult, error)

	// User operations
	ValidateUser(ctx context.Context, userID string) (*UserValidation, error)
}

// TransactionResult represents the result of an OBP transaction
type TransactionResult struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"`
	Amount        string `json:"amount"`
	Currency      string `json:"currency"`
	Description   string `json:"description"`
	Timestamp     string `json:"timestamp"`
	Fee           string `json:"fee,omitempty"`
	Reference     string `json:"reference,omitempty"`
}

// AccountBalance represents account balance information
type AccountBalance struct {
	AccountID string `json:"account_id"`
	Balance   string `json:"balance"`
	Currency  string `json:"currency"`
	Available string `json:"available"`
	Pending   string `json:"pending"`
}

// TransactionStatus represents transaction status information
type TransactionStatus struct {
	TransactionID string `json:"transaction_id"`
	Status        string `json:"status"` // pending, completed, failed, cancelled
	Amount        string `json:"amount"`
	Currency      string `json:"currency"`
	CreatedAt     string `json:"created_at"`
	CompletedAt   string `json:"completed_at,omitempty"`
	ErrorMessage  string `json:"error_message,omitempty"`
}

// TransactionRequest represents a transaction request to OBP
type TransactionRequest struct {
	FromAccountID string `json:"from_account_id"`
	ToAccountID   string `json:"to_account_id"`
	Amount        string `json:"amount"`
	Currency      string `json:"currency"`
	Description   string `json:"description"`
	Reference     string `json:"reference,omitempty"`
}

// UserValidation represents user validation result
type UserValidation struct {
	UserID    string `json:"user_id"`
	IsValid   bool   `json:"is_valid"`
	AccountID string `json:"account_id,omitempty"`
	Status    string `json:"status,omitempty"`
}

// MockOBPClient implements OBPClient for testing/development
type MockOBPClient struct {
	enabled bool
}

// NewMockOBPClient creates a new mock OBP client
func NewMockOBPClient() OBPClient {
	return &MockOBPClient{
		enabled: true,
	}
}

// CreditAccount mocks crediting an account
func (m *MockOBPClient) CreditAccount(ctx context.Context, userID, amount, currency, description string) (*TransactionResult, error) {
	if !m.enabled {
		return nil, fmt.Errorf("OBP client is disabled")
	}

	// Mock implementation
	return &TransactionResult{
		TransactionID: fmt.Sprintf("mock_credit_%s", userID),
		Status:        "completed",
		Amount:        amount,
		Currency:      currency,
		Description:   description,
		Timestamp:     "2025-10-08T10:00:00Z",
	}, nil
}

// DebitAccount mocks debiting an account
func (m *MockOBPClient) DebitAccount(ctx context.Context, userID, amount, currency, description string) (*TransactionResult, error) {
	if !m.enabled {
		return nil, fmt.Errorf("OBP client is disabled")
	}

	// Mock implementation
	return &TransactionResult{
		TransactionID: fmt.Sprintf("mock_debit_%s", userID),
		Status:        "completed",
		Amount:        amount,
		Currency:      currency,
		Description:   description,
		Timestamp:     "2025-10-08T10:00:00Z",
	}, nil
}

// GetAccountBalance mocks getting account balance
func (m *MockOBPClient) GetAccountBalance(ctx context.Context, userID string) (*AccountBalance, error) {
	if !m.enabled {
		return nil, fmt.Errorf("OBP client is disabled")
	}

	// Mock implementation - return some balance
	return &AccountBalance{
		AccountID: fmt.Sprintf("acc_%s", userID),
		Balance:   "1000000", // 1M in smallest unit
		Currency:  "USD",
		Available: "1000000",
		Pending:   "0",
	}, nil
}

// GetTransactionStatus mocks getting transaction status
func (m *MockOBPClient) GetTransactionStatus(ctx context.Context, transactionID string) (*TransactionStatus, error) {
	if !m.enabled {
		return nil, fmt.Errorf("OBP client is disabled")
	}

	return &TransactionStatus{
		TransactionID: transactionID,
		Status:        "completed",
		Amount:        "1000",
		Currency:      "USD",
		CreatedAt:     "2025-10-08T10:00:00Z",
		CompletedAt:   "2025-10-08T10:01:00Z",
	}, nil
}

// CreateTransaction mocks creating a transaction
func (m *MockOBPClient) CreateTransaction(ctx context.Context, req *TransactionRequest) (*TransactionResult, error) {
	if !m.enabled {
		return nil, fmt.Errorf("OBP client is disabled")
	}

	return &TransactionResult{
		TransactionID: fmt.Sprintf("mock_tx_%s", req.FromAccountID),
		Status:        "completed",
		Amount:        req.Amount,
		Currency:      req.Currency,
		Description:   req.Description,
		Reference:     req.Reference,
		Timestamp:     "2025-10-08T10:00:00Z",
	}, nil
}

// ValidateUser mocks user validation
func (m *MockOBPClient) ValidateUser(ctx context.Context, userID string) (*UserValidation, error) {
	if !m.enabled {
		return nil, fmt.Errorf("OBP client is disabled")
	}

	return &UserValidation{
		UserID:    userID,
		IsValid:   true,
		AccountID: fmt.Sprintf("acc_%s", userID),
		Status:    "active",
	}, nil
}
