package persistent

import (
	"context"
	"fmt"
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/internal/entity"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo/persistent/models"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/postgres"
	"github.com/jackc/pgx/v5"
)

// WithdrawRepo represents withdrawal transaction repository
type WithdrawRepo struct {
	*postgres.Postgres
}

// NewWithdrawRepo creates new withdrawal repository
func NewWithdrawRepo(pg *postgres.Postgres) *WithdrawRepo {
	return &WithdrawRepo{pg}
}

// Create creates new withdrawal transaction
func (r *WithdrawRepo) Create(ctx context.Context, withdraw models.WithdrawTransactionModel) (entity.WithdrawTransaction, error) {
	// Set timestamps
	now := time.Now()
	withdraw.CreatedAt = now
	withdraw.UpdatedAt = now

	sql, args, err := r.Builder.
		Insert("withdraw_transactions").
		Columns("user_id", "eth_address", "request_id", "amount", "amount_eth", "status", "created_at", "updated_at").
		Values(withdraw.UserID, withdraw.EthAddress, withdraw.RequestID, withdraw.Amount, withdraw.AmountETH, withdraw.Status, withdraw.CreatedAt, withdraw.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return entity.WithdrawTransaction{}, fmt.Errorf("WithdrawRepo - Create - r.Builder: %w", err)
	}

	var id int64
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(&id)
	if err != nil {
		return entity.WithdrawTransaction{}, fmt.Errorf("WithdrawRepo - Create - r.Pool.QueryRow: %w", err)
	}

	return entity.WithdrawTransaction{
		ID:         id,
		UserID:     withdraw.UserID,
		EthAddress: withdraw.EthAddress,
		RequestID:  withdraw.RequestID,
		Amount:     withdraw.Amount,
		AmountETH:  withdraw.AmountETH,
		Status:     entity.WithdrawStatus(withdraw.Status),
		CreatedAt:  withdraw.CreatedAt,
		UpdatedAt:  withdraw.UpdatedAt,
	}, nil
}

// GetByID gets withdrawal by ID
func (r *WithdrawRepo) GetByID(ctx context.Context, id int64) (entity.WithdrawTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "request_id", "amount", "amount_eth", "status", "tx_hash", "block_number", "gas_price", "gas_used", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("withdraw_transactions").
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return entity.WithdrawTransaction{}, fmt.Errorf("WithdrawRepo - GetByID - r.Builder: %w", err)
	}

	var withdraw entity.WithdrawTransaction
	var status string
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&withdraw.ID,
		&withdraw.UserID,
		&withdraw.EthAddress,
		&withdraw.RequestID,
		&withdraw.Amount,
		&withdraw.AmountETH,
		&status,
		&withdraw.TxHash,
		&withdraw.BlockNumber,
		&withdraw.GasPrice,
		&withdraw.GasUsed,
		&withdraw.OBPTransactionID,
		&withdraw.ErrorMessage,
		&withdraw.ProcessedAt,
		&withdraw.CreatedAt,
		&withdraw.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.WithdrawTransaction{}, fmt.Errorf("withdrawal not found with id %d", id)
		}
		return entity.WithdrawTransaction{}, fmt.Errorf("WithdrawRepo - GetByID - r.Pool.QueryRow: %w", err)
	}

	withdraw.Status = entity.WithdrawStatus(status)
	return withdraw, nil
}

// GetByRequestID gets withdrawal by request ID
func (r *WithdrawRepo) GetByRequestID(ctx context.Context, requestID string) (entity.WithdrawTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "request_id", "amount", "amount_eth", "status", "tx_hash", "block_number", "gas_price", "gas_used", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("withdraw_transactions").
		Where("request_id = ?", requestID).
		ToSql()
	if err != nil {
		return entity.WithdrawTransaction{}, fmt.Errorf("WithdrawRepo - GetByRequestID - r.Builder: %w", err)
	}

	var withdraw entity.WithdrawTransaction
	var status string
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&withdraw.ID,
		&withdraw.UserID,
		&withdraw.EthAddress,
		&withdraw.RequestID,
		&withdraw.Amount,
		&withdraw.AmountETH,
		&status,
		&withdraw.TxHash,
		&withdraw.BlockNumber,
		&withdraw.GasPrice,
		&withdraw.GasUsed,
		&withdraw.OBPTransactionID,
		&withdraw.ErrorMessage,
		&withdraw.ProcessedAt,
		&withdraw.CreatedAt,
		&withdraw.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.WithdrawTransaction{}, fmt.Errorf("withdrawal not found with request_id %s", requestID)
		}
		return entity.WithdrawTransaction{}, fmt.Errorf("WithdrawRepo - GetByRequestID - r.Pool.QueryRow: %w", err)
	}

	withdraw.Status = entity.WithdrawStatus(status)
	return withdraw, nil
}

// GetByTxHash gets withdrawal by transaction hash
func (r *WithdrawRepo) GetByTxHash(ctx context.Context, txHash string) (entity.WithdrawTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "request_id", "amount", "amount_eth", "status", "tx_hash", "block_number", "gas_price", "gas_used", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("withdraw_transactions").
		Where("tx_hash = ?", txHash).
		ToSql()
	if err != nil {
		return entity.WithdrawTransaction{}, fmt.Errorf("WithdrawRepo - GetByTxHash - r.Builder: %w", err)
	}

	var withdraw entity.WithdrawTransaction
	var status string
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&withdraw.ID,
		&withdraw.UserID,
		&withdraw.EthAddress,
		&withdraw.RequestID,
		&withdraw.Amount,
		&withdraw.AmountETH,
		&status,
		&withdraw.TxHash,
		&withdraw.BlockNumber,
		&withdraw.GasPrice,
		&withdraw.GasUsed,
		&withdraw.OBPTransactionID,
		&withdraw.ErrorMessage,
		&withdraw.ProcessedAt,
		&withdraw.CreatedAt,
		&withdraw.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.WithdrawTransaction{}, fmt.Errorf("withdrawal not found with tx_hash %s", txHash)
		}
		return entity.WithdrawTransaction{}, fmt.Errorf("WithdrawRepo - GetByTxHash - r.Pool.QueryRow: %w", err)
	}

	withdraw.Status = entity.WithdrawStatus(status)
	return withdraw, nil
}

// GetByUserID gets withdrawals by user ID
func (r *WithdrawRepo) GetByUserID(ctx context.Context, userID string) ([]entity.WithdrawTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "request_id", "amount", "amount_eth", "status", "tx_hash", "block_number", "gas_price", "gas_used", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("withdraw_transactions").
		Where("user_id = ?", userID).
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("WithdrawRepo - GetByUserID - r.Builder: %w", err)
	}

	return r.scanWithdrawals(ctx, sql, args...)
}

// GetByStatus gets withdrawals by status
func (r *WithdrawRepo) GetByStatus(ctx context.Context, status entity.WithdrawStatus) ([]entity.WithdrawTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "request_id", "amount", "amount_eth", "status", "tx_hash", "block_number", "gas_price", "gas_used", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("withdraw_transactions").
		Where("status = ?", string(status)).
		OrderBy("created_at ASC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("WithdrawRepo - GetByStatus - r.Builder: %w", err)
	}

	return r.scanWithdrawals(ctx, sql, args...)
}

// UpdateStatus updates withdrawal status
func (r *WithdrawRepo) UpdateStatus(ctx context.Context, id int64, status entity.WithdrawStatus) error {
	sql, args, err := r.Builder.
		Update("withdraw_transactions").
		Set("status", string(status)).
		Set("updated_at", time.Now()).
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return fmt.Errorf("WithdrawRepo - UpdateStatus - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("WithdrawRepo - UpdateStatus - r.Pool.Exec: %w", err)
	}

	return nil
}

// UpdateTxHash updates withdrawal transaction hash and blockchain info
func (r *WithdrawRepo) UpdateTxHash(ctx context.Context, id int64, txHash string, blockNumber int64, gasPrice string, gasUsed int64) error {
	sql, args, err := r.Builder.
		Update("withdraw_transactions").
		Set("tx_hash", txHash).
		Set("block_number", blockNumber).
		Set("gas_price", gasPrice).
		Set("gas_used", gasUsed).
		Set("updated_at", time.Now()).
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return fmt.Errorf("WithdrawRepo - UpdateTxHash - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("WithdrawRepo - UpdateTxHash - r.Pool.Exec: %w", err)
	}

	return nil
}

// UpdateProcessing updates withdrawal processing information
func (r *WithdrawRepo) UpdateProcessing(ctx context.Context, id int64, obpTransactionID string, errorMessage *string) error {
	builder := r.Builder.
		Update("withdraw_transactions").
		Set("updated_at", time.Now()).
		Set("processed_at", time.Now())

	if obpTransactionID != "" {
		builder = builder.Set("obp_transaction_id", obpTransactionID)
	}

	if errorMessage != nil {
		builder = builder.Set("error_message", *errorMessage)
	}

	sql, args, err := builder.Where("id = ?", id).ToSql()
	if err != nil {
		return fmt.Errorf("WithdrawRepo - UpdateProcessing - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("WithdrawRepo - UpdateProcessing - r.Pool.Exec: %w", err)
	}

	return nil
}

// List lists withdrawals with pagination
func (r *WithdrawRepo) List(ctx context.Context, offset int, limit int) ([]entity.WithdrawTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "request_id", "amount", "amount_eth", "status", "tx_hash", "block_number", "gas_price", "gas_used", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("withdraw_transactions").
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("WithdrawRepo - List - r.Builder: %w", err)
	}

	return r.scanWithdrawals(ctx, sql, args...)
}

// GetPendingWithdrawals gets all pending withdrawals
func (r *WithdrawRepo) GetPendingWithdrawals(ctx context.Context) ([]entity.WithdrawTransaction, error) {
	return r.GetByStatus(ctx, entity.WithdrawStatusPending)
}

// scanWithdrawals helper method to scan multiple withdrawals
func (r *WithdrawRepo) scanWithdrawals(ctx context.Context, sql string, args ...interface{}) ([]entity.WithdrawTransaction, error) {
	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("WithdrawRepo - scanWithdrawals - r.Pool.Query: %w", err)
	}
	defer rows.Close()

	withdrawals := make([]entity.WithdrawTransaction, 0)

	for rows.Next() {
		var withdraw entity.WithdrawTransaction
		var status string
		err = rows.Scan(
			&withdraw.ID,
			&withdraw.UserID,
			&withdraw.EthAddress,
			&withdraw.RequestID,
			&withdraw.Amount,
			&withdraw.AmountETH,
			&status,
			&withdraw.TxHash,
			&withdraw.BlockNumber,
			&withdraw.GasPrice,
			&withdraw.GasUsed,
			&withdraw.OBPTransactionID,
			&withdraw.ErrorMessage,
			&withdraw.ProcessedAt,
			&withdraw.CreatedAt,
			&withdraw.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("WithdrawRepo - scanWithdrawals - rows.Scan: %w", err)
		}

		withdraw.Status = entity.WithdrawStatus(status)
		withdrawals = append(withdrawals, withdraw)
	}

	return withdrawals, nil
}
