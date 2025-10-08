package models

import (
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/internal/entity"
)

// WalletLinkModel represents the database model for wallet links
type WalletLinkModel struct {
	ID         int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	UserID     string    `json:"user_id" gorm:"column:user_id;index;not null"`
	EthAddress string    `json:"eth_address" gorm:"column:eth_address;uniqueIndex;not null"`
	IsActive   bool      `json:"is_active" gorm:"column:is_active;not null;default:true"`
	CreatedAt  time.Time `json:"created_at" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt  time.Time `json:"updated_at" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
}

func (WalletLinkModel) TableName() string {
	return "wallet_links"
}

func ToWalletLinkEntity(model WalletLinkModel) entity.WalletLink {
	return entity.WalletLink{
		ID:         model.ID,
		UserID:     model.UserID,
		EthAddress: model.EthAddress,
		IsActive:   model.IsActive,
		CreatedAt:  model.CreatedAt,
		UpdatedAt:  model.UpdatedAt,
	}
}

func FromWalletLinkEntity(entity entity.WalletLink) WalletLinkModel {
	return WalletLinkModel{
		ID:         entity.ID,
		UserID:     entity.UserID,
		EthAddress: entity.EthAddress,
		IsActive:   entity.IsActive,
		CreatedAt:  entity.CreatedAt,
		UpdatedAt:  entity.UpdatedAt,
	}
}

// DepositTransactionModel represents the database model for deposits
type DepositTransactionModel struct {
	ID               int64      `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	UserID           string     `json:"user_id" gorm:"column:user_id;index;not null"`
	EthAddress       string     `json:"eth_address" gorm:"column:eth_address;index;not null"`
	TxHash           string     `json:"tx_hash" gorm:"column:tx_hash;uniqueIndex;not null"`
	BlockNumber      int64      `json:"block_number" gorm:"column:block_number;index;not null"`
	Amount           string     `json:"amount" gorm:"column:amount;not null"`
	AmountETH        string     `json:"amount_eth" gorm:"column:amount_eth;not null"`
	ContractAddress  string     `json:"contract_address" gorm:"column:contract_address;index;not null"`
	Status           string     `json:"status" gorm:"column:status;index;not null;default:'pending'"`
	OBPTransactionID *string    `json:"obp_transaction_id" gorm:"column:obp_transaction_id;index"`
	ErrorMessage     *string    `json:"error_message" gorm:"column:error_message"`
	ProcessedAt      *time.Time `json:"processed_at" gorm:"column:processed_at"`
	CreatedAt        time.Time  `json:"created_at" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
}

func (DepositTransactionModel) TableName() string {
	return "deposit_transactions"
}

func ToDepositEntity(model DepositTransactionModel) entity.DepositTransaction {
	return entity.DepositTransaction{
		ID:               model.ID,
		UserID:           model.UserID,
		EthAddress:       model.EthAddress,
		TxHash:           model.TxHash,
		BlockNumber:      model.BlockNumber,
		Amount:           model.Amount,
		AmountETH:        model.AmountETH,
		ContractAddress:  model.ContractAddress,
		Status:           entity.DepositStatus(model.Status),
		OBPTransactionID: model.OBPTransactionID,
		ErrorMessage:     model.ErrorMessage,
		ProcessedAt:      model.ProcessedAt,
		CreatedAt:        model.CreatedAt,
		UpdatedAt:        model.UpdatedAt,
	}
}

func FromDepositEntity(entity entity.DepositTransaction) DepositTransactionModel {
	return DepositTransactionModel{
		ID:               entity.ID,
		UserID:           entity.UserID,
		EthAddress:       entity.EthAddress,
		TxHash:           entity.TxHash,
		BlockNumber:      entity.BlockNumber,
		Amount:           entity.Amount,
		AmountETH:        entity.AmountETH,
		ContractAddress:  entity.ContractAddress,
		Status:           string(entity.Status),
		OBPTransactionID: entity.OBPTransactionID,
		ErrorMessage:     entity.ErrorMessage,
		ProcessedAt:      entity.ProcessedAt,
		CreatedAt:        entity.CreatedAt,
		UpdatedAt:        entity.UpdatedAt,
	}
}

// WithdrawTransactionModel represents the database model for withdrawals
type WithdrawTransactionModel struct {
	ID               int64      `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	UserID           string     `json:"user_id" gorm:"column:user_id;index;not null"`
	EthAddress       string     `json:"eth_address" gorm:"column:eth_address;index;not null"`
	RequestID        string     `json:"request_id" gorm:"column:request_id;uniqueIndex;not null"`
	Amount           string     `json:"amount" gorm:"column:amount;not null"`
	AmountETH        string     `json:"amount_eth" gorm:"column:amount_eth;not null"`
	Status           string     `json:"status" gorm:"column:status;index;not null;default:'pending'"`
	TxHash           *string    `json:"tx_hash" gorm:"column:tx_hash;uniqueIndex"`
	BlockNumber      *int64     `json:"block_number" gorm:"column:block_number;index"`
	GasPrice         *string    `json:"gas_price" gorm:"column:gas_price"`
	GasUsed          *int64     `json:"gas_used" gorm:"column:gas_used"`
	OBPTransactionID *string    `json:"obp_transaction_id" gorm:"column:obp_transaction_id;index"`
	ErrorMessage     *string    `json:"error_message" gorm:"column:error_message"`
	ProcessedAt      *time.Time `json:"processed_at" gorm:"column:processed_at"`
	CreatedAt        time.Time  `json:"created_at" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt        time.Time  `json:"updated_at" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
}

func (WithdrawTransactionModel) TableName() string {
	return "withdraw_transactions"
}

func ToWithdrawEntity(model WithdrawTransactionModel) entity.WithdrawTransaction {
	return entity.WithdrawTransaction{
		ID:               model.ID,
		UserID:           model.UserID,
		EthAddress:       model.EthAddress,
		RequestID:        model.RequestID,
		Amount:           model.Amount,
		AmountETH:        model.AmountETH,
		Status:           entity.WithdrawStatus(model.Status),
		TxHash:           model.TxHash,
		BlockNumber:      model.BlockNumber,
		GasPrice:         model.GasPrice,
		GasUsed:          model.GasUsed,
		OBPTransactionID: model.OBPTransactionID,
		ErrorMessage:     model.ErrorMessage,
		ProcessedAt:      model.ProcessedAt,
		CreatedAt:        model.CreatedAt,
		UpdatedAt:        model.UpdatedAt,
	}
}

func FromWithdrawEntity(entity entity.WithdrawTransaction) WithdrawTransactionModel {
	return WithdrawTransactionModel{
		ID:               entity.ID,
		UserID:           entity.UserID,
		EthAddress:       entity.EthAddress,
		RequestID:        entity.RequestID,
		Amount:           entity.Amount,
		AmountETH:        entity.AmountETH,
		Status:           string(entity.Status),
		TxHash:           entity.TxHash,
		BlockNumber:      entity.BlockNumber,
		GasPrice:         entity.GasPrice,
		GasUsed:          entity.GasUsed,
		OBPTransactionID: entity.OBPTransactionID,
		ErrorMessage:     entity.ErrorMessage,
		ProcessedAt:      entity.ProcessedAt,
		CreatedAt:        entity.CreatedAt,
		UpdatedAt:        entity.UpdatedAt,
	}
}

// BridgeTransactionModel represents the database model for reconciliation
type BridgeTransactionModel struct {
	ID              int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	TransactionType string    `json:"transaction_type" gorm:"column:transaction_type;index;not null"`
	ReferenceID     int64     `json:"reference_id" gorm:"column:reference_id;index;not null"`
	EthBalance      string    `json:"eth_balance" gorm:"column:eth_balance;not null"`
	OBPBalance      string    `json:"obp_balance" gorm:"column:obp_balance;not null"`
	IsReconciled    bool      `json:"is_reconciled" gorm:"column:is_reconciled;index;not null;default:false"`
	ReconcileError  *string   `json:"reconcile_error" gorm:"column:reconcile_error"`
	CreatedAt       time.Time `json:"created_at" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
}

func (BridgeTransactionModel) TableName() string {
	return "bridge_transactions"
}

func ToBridgeEntity(model BridgeTransactionModel) entity.BridgeTransaction {
	return entity.BridgeTransaction{
		ID:              model.ID,
		TransactionType: model.TransactionType,
		ReferenceID:     model.ReferenceID,
		EthBalance:      model.EthBalance,
		OBPBalance:      model.OBPBalance,
		IsReconciled:    model.IsReconciled,
		ReconcileError:  model.ReconcileError,
		CreatedAt:       model.CreatedAt,
	}
}

func FromBridgeEntity(entity entity.BridgeTransaction) BridgeTransactionModel {
	return BridgeTransactionModel{
		ID:              entity.ID,
		TransactionType: entity.TransactionType,
		ReferenceID:     entity.ReferenceID,
		EthBalance:      entity.EthBalance,
		OBPBalance:      entity.OBPBalance,
		IsReconciled:    entity.IsReconciled,
		ReconcileError:  entity.ReconcileError,
		CreatedAt:       entity.CreatedAt,
	}
}

// ReconciliationReportModel represents the database model for reconciliation reports
type ReconciliationReportModel struct {
	ID                int64     `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	Timestamp         time.Time `json:"timestamp" gorm:"column:timestamp;not null;default:CURRENT_TIMESTAMP"`
	TotalETHBalance   string    `json:"total_eth_balance" gorm:"column:total_eth_balance;not null"`
	TotalOBPBalance   string    `json:"total_obp_balance" gorm:"column:total_obp_balance;not null"`
	Discrepancy       string    `json:"discrepancy" gorm:"column:discrepancy;not null"`
	IsReconciled      bool      `json:"is_reconciled" gorm:"column:is_reconciled;not null;default:false"`
	UserDiscrepancies string    `json:"user_discrepancies" gorm:"column:user_discrepancies;type:jsonb"`
	Errors            string    `json:"errors" gorm:"column:errors;type:jsonb"`
	CreatedAt         time.Time `json:"created_at" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
}

func (ReconciliationReportModel) TableName() string {
	return "reconciliation_reports"
}

// FailedMessageModel represents the database model for failed messages
type FailedMessageModel struct {
	ID            string     `json:"id" gorm:"column:id;primaryKey"`
	Topic         string     `json:"topic" gorm:"column:topic;not null"`
	Key           []byte     `json:"key" gorm:"column:key"`
	Value         []byte     `json:"value" gorm:"column:value;not null"`
	OriginalError string     `json:"original_error" gorm:"column:original_error;not null"`
	RetryCount    int        `json:"retry_count" gorm:"column:retry_count;not null;default:0"`
	FirstFailedAt time.Time  `json:"first_failed_at" gorm:"column:first_failed_at;not null;default:CURRENT_TIMESTAMP"`
	LastRetriedAt *time.Time `json:"last_retried_at" gorm:"column:last_retried_at"`
	Metadata      string     `json:"metadata" gorm:"column:metadata;type:jsonb"`
	Status        string     `json:"status" gorm:"column:status;not null;default:failed"`
	CreatedAt     time.Time  `json:"created_at" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt     time.Time  `json:"updated_at" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
}

func (FailedMessageModel) TableName() string {
	return "failed_messages"
}

// BridgeEventModel represents the database model for bridge events audit trail
type BridgeEventModel struct {
	ID           int64      `json:"id" gorm:"column:id;primaryKey;autoIncrement"`
	EventID      string     `json:"event_id" gorm:"column:event_id;uniqueIndex;not null"`
	EventType    string     `json:"event_type" gorm:"column:event_type;not null"`
	UserID       *string    `json:"user_id" gorm:"column:user_id"`
	Data         string     `json:"data" gorm:"column:data;type:jsonb;not null"`
	Topic        string     `json:"topic" gorm:"column:topic;not null"`
	PartitionKey *string    `json:"partition_key" gorm:"column:partition_key"`
	PublishedAt  time.Time  `json:"published_at" gorm:"column:published_at;not null;default:CURRENT_TIMESTAMP"`
	ProcessedAt  *time.Time `json:"processed_at" gorm:"column:processed_at"`
	Status       string     `json:"status" gorm:"column:status;not null;default:published"`
	ErrorMessage *string    `json:"error_message" gorm:"column:error_message"`
	RetryCount   int        `json:"retry_count" gorm:"column:retry_count;not null;default:0"`
	CreatedAt    time.Time  `json:"created_at" gorm:"column:created_at;not null;default:CURRENT_TIMESTAMP"`
	UpdatedAt    time.Time  `json:"updated_at" gorm:"column:updated_at;not null;default:CURRENT_TIMESTAMP"`
}

func (BridgeEventModel) TableName() string {
	return "bridge_events"
}
