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

// DepositRepo represents deposit transaction repository
type DepositRepo struct {
	*postgres.Postgres
}

// NewDepositRepo creates new deposit repository
func NewDepositRepo(pg *postgres.Postgres) *DepositRepo {
	return &DepositRepo{pg}
}

// Create creates new deposit transaction
func (r *DepositRepo) Create(ctx context.Context, deposit models.DepositTransactionModel) (entity.DepositTransaction, error) {
	// Set timestamps
	now := time.Now()
	deposit.CreatedAt = now
	deposit.UpdatedAt = now

	sql, args, err := r.Builder.
		Insert("deposit_transactions").
		Columns("user_id", "eth_address", "tx_hash", "block_number", "amount", "amount_eth", "contract_address", "status", "created_at", "updated_at").
		Values(deposit.UserID, deposit.EthAddress, deposit.TxHash, deposit.BlockNumber, deposit.Amount, deposit.AmountETH, deposit.ContractAddress, deposit.Status, deposit.CreatedAt, deposit.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return entity.DepositTransaction{}, fmt.Errorf("DepositRepo - Create - r.Builder: %w", err)
	}

	var id int64
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(&id)
	if err != nil {
		return entity.DepositTransaction{}, fmt.Errorf("DepositRepo - Create - r.Pool.QueryRow: %w", err)
	}

	return entity.DepositTransaction{
		ID:              id,
		UserID:          deposit.UserID,
		EthAddress:      deposit.EthAddress,
		TxHash:          deposit.TxHash,
		BlockNumber:     deposit.BlockNumber,
		Amount:          deposit.Amount,
		AmountETH:       deposit.AmountETH,
		ContractAddress: deposit.ContractAddress,
		Status:          entity.DepositStatus(deposit.Status),
		CreatedAt:       deposit.CreatedAt,
		UpdatedAt:       deposit.UpdatedAt,
	}, nil
}

// GetByID gets deposit by ID
func (r *DepositRepo) GetByID(ctx context.Context, id int64) (entity.DepositTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "tx_hash", "block_number", "amount", "amount_eth", "contract_address", "status", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("deposit_transactions").
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return entity.DepositTransaction{}, fmt.Errorf("DepositRepo - GetByID - r.Builder: %w", err)
	}

	var deposit entity.DepositTransaction
	var status string
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&deposit.ID,
		&deposit.UserID,
		&deposit.EthAddress,
		&deposit.TxHash,
		&deposit.BlockNumber,
		&deposit.Amount,
		&deposit.AmountETH,
		&deposit.ContractAddress,
		&status,
		&deposit.OBPTransactionID,
		&deposit.ErrorMessage,
		&deposit.ProcessedAt,
		&deposit.CreatedAt,
		&deposit.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.DepositTransaction{}, fmt.Errorf("deposit not found with id %d", id)
		}
		return entity.DepositTransaction{}, fmt.Errorf("DepositRepo - GetByID - r.Pool.QueryRow: %w", err)
	}

	deposit.Status = entity.DepositStatus(status)
	return deposit, nil
}

// GetByTxHash gets deposit by transaction hash
func (r *DepositRepo) GetByTxHash(ctx context.Context, txHash string) (entity.DepositTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "tx_hash", "block_number", "amount", "amount_eth", "contract_address", "status", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("deposit_transactions").
		Where("tx_hash = ?", txHash).
		ToSql()
	if err != nil {
		return entity.DepositTransaction{}, fmt.Errorf("DepositRepo - GetByTxHash - r.Builder: %w", err)
	}

	var deposit entity.DepositTransaction
	var status string
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&deposit.ID,
		&deposit.UserID,
		&deposit.EthAddress,
		&deposit.TxHash,
		&deposit.BlockNumber,
		&deposit.Amount,
		&deposit.AmountETH,
		&deposit.ContractAddress,
		&status,
		&deposit.OBPTransactionID,
		&deposit.ErrorMessage,
		&deposit.ProcessedAt,
		&deposit.CreatedAt,
		&deposit.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.DepositTransaction{}, fmt.Errorf("deposit not found with tx_hash %s", txHash)
		}
		return entity.DepositTransaction{}, fmt.Errorf("DepositRepo - GetByTxHash - r.Pool.QueryRow: %w", err)
	}

	deposit.Status = entity.DepositStatus(status)
	return deposit, nil
}

// GetByUserID gets deposits by user ID
func (r *DepositRepo) GetByUserID(ctx context.Context, userID string) ([]entity.DepositTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "tx_hash", "block_number", "amount", "amount_eth", "contract_address", "status", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("deposit_transactions").
		Where("user_id = ?", userID).
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("DepositRepo - GetByUserID - r.Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("DepositRepo - GetByUserID - r.Pool.Query: %w", err)
	}
	defer rows.Close()

	deposits := make([]entity.DepositTransaction, 0)

	for rows.Next() {
		var deposit entity.DepositTransaction
		var status string
		err = rows.Scan(
			&deposit.ID,
			&deposit.UserID,
			&deposit.EthAddress,
			&deposit.TxHash,
			&deposit.BlockNumber,
			&deposit.Amount,
			&deposit.AmountETH,
			&deposit.ContractAddress,
			&status,
			&deposit.OBPTransactionID,
			&deposit.ErrorMessage,
			&deposit.ProcessedAt,
			&deposit.CreatedAt,
			&deposit.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("DepositRepo - GetByUserID - rows.Scan: %w", err)
		}

		deposit.Status = entity.DepositStatus(status)
		deposits = append(deposits, deposit)
	}

	return deposits, nil
}

// GetByStatus gets deposits by status
func (r *DepositRepo) GetByStatus(ctx context.Context, status entity.DepositStatus) ([]entity.DepositTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "tx_hash", "block_number", "amount", "amount_eth", "contract_address", "status", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("deposit_transactions").
		Where("status = ?", string(status)).
		OrderBy("created_at ASC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("DepositRepo - GetByStatus - r.Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("DepositRepo - GetByStatus - r.Pool.Query: %w", err)
	}
	defer rows.Close()

	deposits := make([]entity.DepositTransaction, 0)

	for rows.Next() {
		var deposit entity.DepositTransaction
		var statusStr string
		err = rows.Scan(
			&deposit.ID,
			&deposit.UserID,
			&deposit.EthAddress,
			&deposit.TxHash,
			&deposit.BlockNumber,
			&deposit.Amount,
			&deposit.AmountETH,
			&deposit.ContractAddress,
			&statusStr,
			&deposit.OBPTransactionID,
			&deposit.ErrorMessage,
			&deposit.ProcessedAt,
			&deposit.CreatedAt,
			&deposit.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("DepositRepo - GetByStatus - rows.Scan: %w", err)
		}

		deposit.Status = entity.DepositStatus(statusStr)
		deposits = append(deposits, deposit)
	}

	return deposits, nil
}

// UpdateStatus updates deposit status
func (r *DepositRepo) UpdateStatus(ctx context.Context, id int64, status entity.DepositStatus) error {
	sql, args, err := r.Builder.
		Update("deposit_transactions").
		Set("status", string(status)).
		Set("updated_at", time.Now()).
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return fmt.Errorf("DepositRepo - UpdateStatus - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("DepositRepo - UpdateStatus - r.Pool.Exec: %w", err)
	}

	return nil
}

// UpdateProcessing updates deposit processing information
func (r *DepositRepo) UpdateProcessing(ctx context.Context, id int64, obpTransactionID string, errorMessage *string) error {
	builder := r.Builder.
		Update("deposit_transactions").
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
		return fmt.Errorf("DepositRepo - UpdateProcessing - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("DepositRepo - UpdateProcessing - r.Pool.Exec: %w", err)
	}

	return nil
}

// List lists deposits with pagination
func (r *DepositRepo) List(ctx context.Context, offset int, limit int) ([]entity.DepositTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "tx_hash", "block_number", "amount", "amount_eth", "contract_address", "status", "obp_transaction_id", "error_message", "processed_at", "created_at", "updated_at").
		From("deposit_transactions").
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("DepositRepo - List - r.Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("DepositRepo - List - r.Pool.Query: %w", err)
	}
	defer rows.Close()

	deposits := make([]entity.DepositTransaction, 0)

	for rows.Next() {
		var deposit entity.DepositTransaction
		var status string
		err = rows.Scan(
			&deposit.ID,
			&deposit.UserID,
			&deposit.EthAddress,
			&deposit.TxHash,
			&deposit.BlockNumber,
			&deposit.Amount,
			&deposit.AmountETH,
			&deposit.ContractAddress,
			&status,
			&deposit.OBPTransactionID,
			&deposit.ErrorMessage,
			&deposit.ProcessedAt,
			&deposit.CreatedAt,
			&deposit.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("DepositRepo - List - rows.Scan: %w", err)
		}

		deposit.Status = entity.DepositStatus(status)
		deposits = append(deposits, deposit)
	}

	return deposits, nil
}

// GetPendingDeposits gets all pending deposits
func (r *DepositRepo) GetPendingDeposits(ctx context.Context) ([]entity.DepositTransaction, error) {
	return r.GetByStatus(ctx, entity.DepositStatusPending)
}
