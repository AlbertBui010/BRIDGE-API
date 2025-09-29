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

// BridgeRepo represents bridge reconciliation repository
type BridgeRepo struct {
	*postgres.Postgres
}

// NewBridgeRepo creates new bridge repository
func NewBridgeRepo(pg *postgres.Postgres) *BridgeRepo {
	return &BridgeRepo{pg}
}

// Create creates new bridge transaction record
func (r *BridgeRepo) Create(ctx context.Context, bridge models.BridgeTransactionModel) (entity.BridgeTransaction, error) {
	// Set timestamp
	bridge.CreatedAt = time.Now()

	sql, args, err := r.Builder.
		Insert("bridge_transactions").
		Columns("transaction_type", "reference_id", "eth_balance", "obp_balance", "is_reconciled", "created_at").
		Values(bridge.TransactionType, bridge.ReferenceID, bridge.EthBalance, bridge.OBPBalance, bridge.IsReconciled, bridge.CreatedAt).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return entity.BridgeTransaction{}, fmt.Errorf("BridgeRepo - Create - r.Builder: %w", err)
	}

	var id int64
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(&id)
	if err != nil {
		return entity.BridgeTransaction{}, fmt.Errorf("BridgeRepo - Create - r.Pool.QueryRow: %w", err)
	}

	return entity.BridgeTransaction{
		ID:              id,
		TransactionType: bridge.TransactionType,
		ReferenceID:     bridge.ReferenceID,
		EthBalance:      bridge.EthBalance,
		OBPBalance:      bridge.OBPBalance,
		IsReconciled:    bridge.IsReconciled,
		CreatedAt:       bridge.CreatedAt,
	}, nil
}

// GetByID gets bridge transaction by ID
func (r *BridgeRepo) GetByID(ctx context.Context, id int64) (entity.BridgeTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "transaction_type", "reference_id", "eth_balance", "obp_balance", "is_reconciled", "reconcile_error", "created_at").
		From("bridge_transactions").
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return entity.BridgeTransaction{}, fmt.Errorf("BridgeRepo - GetByID - r.Builder: %w", err)
	}

	var bridge entity.BridgeTransaction
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&bridge.ID,
		&bridge.TransactionType,
		&bridge.ReferenceID,
		&bridge.EthBalance,
		&bridge.OBPBalance,
		&bridge.IsReconciled,
		&bridge.ReconcileError,
		&bridge.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.BridgeTransaction{}, fmt.Errorf("bridge transaction not found with id %d", id)
		}
		return entity.BridgeTransaction{}, fmt.Errorf("BridgeRepo - GetByID - r.Pool.QueryRow: %w", err)
	}

	return bridge, nil
}

// GetByReferenceID gets bridge transaction by transaction type and reference ID
func (r *BridgeRepo) GetByReferenceID(ctx context.Context, transactionType string, referenceID int64) (entity.BridgeTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "transaction_type", "reference_id", "eth_balance", "obp_balance", "is_reconciled", "reconcile_error", "created_at").
		From("bridge_transactions").
		Where("transaction_type = ? AND reference_id = ?", transactionType, referenceID).
		ToSql()
	if err != nil {
		return entity.BridgeTransaction{}, fmt.Errorf("BridgeRepo - GetByReferenceID - r.Builder: %w", err)
	}

	var bridge entity.BridgeTransaction
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&bridge.ID,
		&bridge.TransactionType,
		&bridge.ReferenceID,
		&bridge.EthBalance,
		&bridge.OBPBalance,
		&bridge.IsReconciled,
		&bridge.ReconcileError,
		&bridge.CreatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.BridgeTransaction{}, fmt.Errorf("bridge transaction not found for type %s and reference %d", transactionType, referenceID)
		}
		return entity.BridgeTransaction{}, fmt.Errorf("BridgeRepo - GetByReferenceID - r.Pool.QueryRow: %w", err)
	}

	return bridge, nil
}

// GetUnreconciled gets all unreconciled bridge transactions
func (r *BridgeRepo) GetUnreconciled(ctx context.Context) ([]entity.BridgeTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "transaction_type", "reference_id", "eth_balance", "obp_balance", "is_reconciled", "reconcile_error", "created_at").
		From("bridge_transactions").
		Where("is_reconciled = false").
		OrderBy("created_at ASC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("BridgeRepo - GetUnreconciled - r.Builder: %w", err)
	}

	return r.scanBridgeTransactions(ctx, sql, args...)
}

// UpdateReconciliation updates bridge transaction reconciliation status
func (r *BridgeRepo) UpdateReconciliation(ctx context.Context, id int64, isReconciled bool, reconcileError *string) error {
	builder := r.Builder.
		Update("bridge_transactions").
		Set("is_reconciled", isReconciled)

	if reconcileError != nil {
		builder = builder.Set("reconcile_error", *reconcileError)
	}

	sql, args, err := builder.Where("id = ?", id).ToSql()
	if err != nil {
		return fmt.Errorf("BridgeRepo - UpdateReconciliation - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("BridgeRepo - UpdateReconciliation - r.Pool.Exec: %w", err)
	}

	return nil
}

// List lists bridge transactions with pagination
func (r *BridgeRepo) List(ctx context.Context, offset int, limit int) ([]entity.BridgeTransaction, error) {
	sql, args, err := r.Builder.
		Select("id", "transaction_type", "reference_id", "eth_balance", "obp_balance", "is_reconciled", "reconcile_error", "created_at").
		From("bridge_transactions").
		OrderBy("created_at DESC").
		Limit(uint64(limit)).
		Offset(uint64(offset)).
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("BridgeRepo - List - r.Builder: %w", err)
	}

	return r.scanBridgeTransactions(ctx, sql, args...)
}

// GetBalanceSummary gets current balance summary from the latest reconciliation records
func (r *BridgeRepo) GetBalanceSummary(ctx context.Context) (map[string]string, error) {
	// Get latest ETH balance from deposits
	ethBalanceSQL := `
		SELECT COALESCE(eth_balance, '0') as eth_balance 
		FROM bridge_transactions 
		WHERE transaction_type = 'deposit' 
		ORDER BY created_at DESC 
		LIMIT 1
	`

	// Get latest OBP balance from any transaction type
	obpBalanceSQL := `
		SELECT COALESCE(obp_balance, '0') as obp_balance 
		FROM bridge_transactions 
		ORDER BY created_at DESC 
		LIMIT 1
	`

	var ethBalance, obpBalance string

	// Get ETH balance
	err := r.Pool.QueryRow(ctx, ethBalanceSQL).Scan(&ethBalance)
	if err != nil {
		if err == pgx.ErrNoRows {
			ethBalance = "0"
		} else {
			return nil, fmt.Errorf("BridgeRepo - GetBalanceSummary - ETH balance: %w", err)
		}
	}

	// Get OBP balance
	err = r.Pool.QueryRow(ctx, obpBalanceSQL).Scan(&obpBalance)
	if err != nil {
		if err == pgx.ErrNoRows {
			obpBalance = "0"
		} else {
			return nil, fmt.Errorf("BridgeRepo - GetBalanceSummary - OBP balance: %w", err)
		}
	}

	return map[string]string{
		"eth_balance": ethBalance,
		"obp_balance": obpBalance,
	}, nil
}

// scanBridgeTransactions helper method to scan multiple bridge transactions
func (r *BridgeRepo) scanBridgeTransactions(ctx context.Context, sql string, args ...interface{}) ([]entity.BridgeTransaction, error) {
	rows, err := r.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("BridgeRepo - scanBridgeTransactions - r.Pool.Query: %w", err)
	}
	defer rows.Close()

	bridges := make([]entity.BridgeTransaction, 0)

	for rows.Next() {
		var bridge entity.BridgeTransaction
		err = rows.Scan(
			&bridge.ID,
			&bridge.TransactionType,
			&bridge.ReferenceID,
			&bridge.EthBalance,
			&bridge.OBPBalance,
			&bridge.IsReconciled,
			&bridge.ReconcileError,
			&bridge.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("BridgeRepo - scanBridgeTransactions - rows.Scan: %w", err)
		}

		bridges = append(bridges, bridge)
	}

	return bridges, nil
}
