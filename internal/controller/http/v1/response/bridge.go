package response

import (
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/internal/entity"
)

// WalletLinkResponse represents wallet link response
type WalletLinkResponse struct {
	ID         int64     `json:"id" example:"1"`
	UserID     string    `json:"user_id" example:"f8c990e0-1898-4a7e-93ae-8cea0536077b"`
	EthAddress string    `json:"eth_address" example:"0x742d35Cc6634C0532925a3b8D29DB2DB399c3933"`
	IsActive   bool      `json:"is_active" example:"true"`
	CreatedAt  time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt  time.Time `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// DepositResponse represents deposit transaction response
type DepositResponse struct {
	ID               int64      `json:"id" example:"1"`
	UserID           string     `json:"user_id" example:"f8c990e0-1898-4a7e-93ae-8cea0536077b"`
	EthAddress       string     `json:"eth_address" example:"0x742d35Cc6634C0532925a3b8D29DB2DB399c3933"`
	TxHash           string     `json:"tx_hash" example:"0x1234567890abcdef"`
	BlockNumber      int64      `json:"block_number" example:"12345678"`
	Amount           string     `json:"amount" example:"1000000000000000000"`
	AmountETH        string     `json:"amount_eth" example:"1.0"`
	ContractAddress  string     `json:"contract_address" example:"0xabcdef1234567890"`
	Status           string     `json:"status" example:"confirmed"`
	OBPTransactionID *string    `json:"obp_transaction_id,omitempty" example:"tx_123456"`
	ErrorMessage     *string    `json:"error_message,omitempty"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty" example:"2023-01-01T00:00:00Z"`
	CreatedAt        time.Time  `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt        time.Time  `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// WithdrawResponse represents withdrawal transaction response
type WithdrawResponse struct {
	ID               int64      `json:"id" example:"1"`
	UserID           string     `json:"user_id" example:"f8c990e0-1898-4a7e-93ae-8cea0536077b"`
	EthAddress       string     `json:"eth_address" example:"0x742d35Cc6634C0532925a3b8D29DB2DB399c3933"`
	RequestID        string     `json:"request_id" example:"req_123456"`
	Amount           string     `json:"amount" example:"1000000000000000000"`
	AmountETH        string     `json:"amount_eth" example:"1.0"`
	Status           string     `json:"status" example:"confirmed"`
	TxHash           *string    `json:"tx_hash,omitempty" example:"0x1234567890abcdef"`
	BlockNumber      *int64     `json:"block_number,omitempty" example:"12345678"`
	GasPrice         *string    `json:"gas_price,omitempty" example:"20000000000"`
	GasUsed          *int64     `json:"gas_used,omitempty" example:"21000"`
	OBPTransactionID *string    `json:"obp_transaction_id,omitempty" example:"tx_123456"`
	ErrorMessage     *string    `json:"error_message,omitempty"`
	ProcessedAt      *time.Time `json:"processed_at,omitempty" example:"2023-01-01T00:00:00Z"`
	CreatedAt        time.Time  `json:"created_at" example:"2023-01-01T00:00:00Z"`
	UpdatedAt        time.Time  `json:"updated_at" example:"2023-01-01T00:00:00Z"`
}

// BridgeTransactionResponse represents bridge reconciliation response
type BridgeTransactionResponse struct {
	ID              int64     `json:"id" example:"1"`
	TransactionType string    `json:"transaction_type" example:"deposit"`
	ReferenceID     int64     `json:"reference_id" example:"1"`
	EthBalance      string    `json:"eth_balance" example:"5000000000000000000"`
	OBPBalance      string    `json:"obp_balance" example:"5000"`
	IsReconciled    bool      `json:"is_reconciled" example:"true"`
	ReconcileError  *string   `json:"reconcile_error,omitempty"`
	CreatedAt       time.Time `json:"created_at" example:"2023-01-01T00:00:00Z"`
}

// BridgeStatsResponse represents bridge statistics
type BridgeStatsResponse struct {
	TotalDeposits    int64      `json:"total_deposits" example:"10"`
	TotalWithdrawals int64      `json:"total_withdrawals" example:"5"`
	PendingDeposits  int64      `json:"pending_deposits" example:"2"`
	PendingWithdraws int64      `json:"pending_withdrawals" example:"1"`
	EthBalance       string     `json:"eth_balance" example:"5000000000000000000"`
	OBPBalance       string     `json:"obp_balance" example:"5000"`
	LastReconciled   *time.Time `json:"last_reconciled,omitempty" example:"2023-01-01T00:00:00Z"`
}

// ToWalletLinkResponse converts entity to response
func ToWalletLinkResponse(walletLink entity.WalletLink) WalletLinkResponse {
	return WalletLinkResponse{
		ID:         walletLink.ID,
		UserID:     walletLink.UserID,
		EthAddress: walletLink.EthAddress,
		IsActive:   walletLink.IsActive,
		CreatedAt:  walletLink.CreatedAt,
		UpdatedAt:  walletLink.UpdatedAt,
	}
}

// ToDepositResponse converts entity to response
func ToDepositResponse(deposit entity.DepositTransaction) DepositResponse {
	return DepositResponse{
		ID:               deposit.ID,
		UserID:           deposit.UserID,
		EthAddress:       deposit.EthAddress,
		TxHash:           deposit.TxHash,
		BlockNumber:      deposit.BlockNumber,
		Amount:           deposit.Amount,
		AmountETH:        deposit.AmountETH,
		ContractAddress:  deposit.ContractAddress,
		Status:           string(deposit.Status),
		OBPTransactionID: deposit.OBPTransactionID,
		ErrorMessage:     deposit.ErrorMessage,
		ProcessedAt:      deposit.ProcessedAt,
		CreatedAt:        deposit.CreatedAt,
		UpdatedAt:        deposit.UpdatedAt,
	}
}

// ToWithdrawResponse converts entity to response
func ToWithdrawResponse(withdraw entity.WithdrawTransaction) WithdrawResponse {
	return WithdrawResponse{
		ID:               withdraw.ID,
		UserID:           withdraw.UserID,
		EthAddress:       withdraw.EthAddress,
		RequestID:        withdraw.RequestID,
		Amount:           withdraw.Amount,
		AmountETH:        withdraw.AmountETH,
		Status:           string(withdraw.Status),
		TxHash:           withdraw.TxHash,
		BlockNumber:      withdraw.BlockNumber,
		GasPrice:         withdraw.GasPrice,
		GasUsed:          withdraw.GasUsed,
		OBPTransactionID: withdraw.OBPTransactionID,
		ErrorMessage:     withdraw.ErrorMessage,
		ProcessedAt:      withdraw.ProcessedAt,
		CreatedAt:        withdraw.CreatedAt,
		UpdatedAt:        withdraw.UpdatedAt,
	}
}

// ToBridgeTransactionResponse converts entity to response
func ToBridgeTransactionResponse(bridge entity.BridgeTransaction) BridgeTransactionResponse {
	return BridgeTransactionResponse{
		ID:              bridge.ID,
		TransactionType: bridge.TransactionType,
		ReferenceID:     bridge.ReferenceID,
		EthBalance:      bridge.EthBalance,
		OBPBalance:      bridge.OBPBalance,
		IsReconciled:    bridge.IsReconciled,
		ReconcileError:  bridge.ReconcileError,
		CreatedAt:       bridge.CreatedAt,
	}
}
