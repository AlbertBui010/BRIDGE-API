package entity

import (
	"time"
)

// WalletLink represents the mapping between OBP user and Ethereum address
type WalletLink struct {
	ID         int64     `json:"id"`
	UserID     string    `json:"user_id"`
	EthAddress string    `json:"eth_address"`
	IsActive   bool      `json:"is_active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// DepositTransaction represents a deposit from Ethereum to Bank
type DepositTransaction struct {
	ID               int64         `json:"id"`
	UserID           string        `json:"user_id"`
	EthAddress       string        `json:"eth_address"`
	TxHash           string        `json:"tx_hash"`
	BlockNumber      int64         `json:"block_number"`
	Amount           string        `json:"amount"`     // Wei amount as string to handle big numbers
	AmountETH        string        `json:"amount_eth"` // Human readable ETH amount
	ContractAddress  string        `json:"contract_address"`
	Status           DepositStatus `json:"status"`
	OBPTransactionID *string       `json:"obp_transaction_id,omitempty"`
	ErrorMessage     *string       `json:"error_message,omitempty"`
	ProcessedAt      *time.Time    `json:"processed_at,omitempty"`
	CreatedAt        time.Time     `json:"created_at"`
	UpdatedAt        time.Time     `json:"updated_at"`
}

// WithdrawTransaction represents a withdrawal from Bank to Ethereum
type WithdrawTransaction struct {
	ID               int64          `json:"id"`
	UserID           string         `json:"user_id"`
	EthAddress       string         `json:"eth_address"`
	RequestID        string         `json:"request_id"` // UUID from OBP withdraw request
	Amount           string         `json:"amount"`     // Wei amount as string
	AmountETH        string         `json:"amount_eth"` // Human readable ETH amount
	Status           WithdrawStatus `json:"status"`
	TxHash           *string        `json:"tx_hash,omitempty"`
	BlockNumber      *int64         `json:"block_number,omitempty"`
	GasPrice         *string        `json:"gas_price,omitempty"`
	GasUsed          *int64         `json:"gas_used,omitempty"`
	OBPTransactionID *string        `json:"obp_transaction_id,omitempty"`
	ErrorMessage     *string        `json:"error_message,omitempty"`
	ProcessedAt      *time.Time     `json:"processed_at,omitempty"`
	CreatedAt        time.Time      `json:"created_at"`
	UpdatedAt        time.Time      `json:"updated_at"`
}

// BridgeTransaction represents reconciliation record between ETH and OBP
type BridgeTransaction struct {
	ID              int64     `json:"id"`
	TransactionType string    `json:"transaction_type"` // "deposit" or "withdraw"
	ReferenceID     int64     `json:"reference_id"`     // ID from deposits or withdrawals table
	EthBalance      string    `json:"eth_balance"`      // Current ETH balance in Wei
	OBPBalance      string    `json:"obp_balance"`      // Current OBP balance
	IsReconciled    bool      `json:"is_reconciled"`
	ReconcileError  *string   `json:"reconcile_error,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// Status enums
type DepositStatus string

const (
	DepositStatusPending   DepositStatus = "pending"
	DepositStatusProcessed DepositStatus = "processed"
	DepositStatusFailed    DepositStatus = "failed"
	DepositStatusConfirmed DepositStatus = "confirmed"
)

type WithdrawStatus string

const (
	WithdrawStatusPending   WithdrawStatus = "pending"
	WithdrawStatusProcessed WithdrawStatus = "processed"
	WithdrawStatusFailed    WithdrawStatus = "failed"
	WithdrawStatusConfirmed WithdrawStatus = "confirmed"
	WithdrawStatusSent      WithdrawStatus = "sent"
)

// Bridge Events for event-driven architecture
type BridgeEvent struct {
	ID        int64     `json:"id"`
	EventType string    `json:"event_type"`
	UserID    string    `json:"user_id"`
	Data      any       `json:"data"`
	Timestamp time.Time `json:"timestamp"`
}

// Bridge event types
const (
	WalletLinkedEvent      = "wallet.linked"
	DepositDetectedEvent   = "deposit.detected"
	DepositProcessedEvent  = "deposit.processed"
	WithdrawRequestedEvent = "withdraw.requested"
	WithdrawProcessedEvent = "withdraw.processed"
	ReconciliationEvent    = "reconciliation.completed"
)
