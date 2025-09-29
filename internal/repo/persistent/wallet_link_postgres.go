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

// WalletLinkRepo represents wallet link repository
type WalletLinkRepo struct {
	*postgres.Postgres
}

// NewWalletLinkRepo creates new wallet link repository
func NewWalletLinkRepo(pg *postgres.Postgres) *WalletLinkRepo {
	return &WalletLinkRepo{pg}
}

// Create creates new wallet link
func (r *WalletLinkRepo) Create(ctx context.Context, walletLink models.WalletLinkModel) (entity.WalletLink, error) {
	// Set timestamps
	now := time.Now()
	walletLink.CreatedAt = now
	walletLink.UpdatedAt = now

	sql, args, err := r.Builder.
		Insert("wallet_links").
		Columns("user_id", "eth_address", "is_active", "created_at", "updated_at").
		Values(walletLink.UserID, walletLink.EthAddress, walletLink.IsActive, walletLink.CreatedAt, walletLink.UpdatedAt).
		Suffix("RETURNING id").
		ToSql()
	if err != nil {
		return entity.WalletLink{}, fmt.Errorf("WalletLinkRepo - Create - r.Builder: %w", err)
	}

	var id int64
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(&id)
	if err != nil {
		return entity.WalletLink{}, fmt.Errorf("WalletLinkRepo - Create - r.Pool.QueryRow: %w", err)
	}

	return entity.WalletLink{
		ID:         id,
		UserID:     walletLink.UserID,
		EthAddress: walletLink.EthAddress,
		IsActive:   walletLink.IsActive,
		CreatedAt:  walletLink.CreatedAt,
		UpdatedAt:  walletLink.UpdatedAt,
	}, nil
}

// GetByUserID gets wallet link by user ID
func (r *WalletLinkRepo) GetByUserID(ctx context.Context, userID string) (entity.WalletLink, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "is_active", "created_at", "updated_at").
		From("wallet_links").
		Where("user_id = ? AND is_active = true", userID).
		ToSql()
	if err != nil {
		return entity.WalletLink{}, fmt.Errorf("WalletLinkRepo - GetByUserID - r.Builder: %w", err)
	}

	var walletLink entity.WalletLink
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&walletLink.ID,
		&walletLink.UserID,
		&walletLink.EthAddress,
		&walletLink.IsActive,
		&walletLink.CreatedAt,
		&walletLink.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.WalletLink{}, fmt.Errorf("wallet link not found for user %s", userID)
		}
		return entity.WalletLink{}, fmt.Errorf("WalletLinkRepo - GetByUserID - r.Pool.QueryRow: %w", err)
	}

	return walletLink, nil
}

// GetByEthAddress gets wallet link by ethereum address
func (r *WalletLinkRepo) GetByEthAddress(ctx context.Context, ethAddress string) (entity.WalletLink, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "is_active", "created_at", "updated_at").
		From("wallet_links").
		Where("eth_address = ? AND is_active = true", ethAddress).
		ToSql()
	if err != nil {
		return entity.WalletLink{}, fmt.Errorf("WalletLinkRepo - GetByEthAddress - r.Builder: %w", err)
	}

	var walletLink entity.WalletLink
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&walletLink.ID,
		&walletLink.UserID,
		&walletLink.EthAddress,
		&walletLink.IsActive,
		&walletLink.CreatedAt,
		&walletLink.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.WalletLink{}, fmt.Errorf("wallet link not found for address %s", ethAddress)
		}
		return entity.WalletLink{}, fmt.Errorf("WalletLinkRepo - GetByEthAddress - r.Pool.QueryRow: %w", err)
	}

	return walletLink, nil
}

// GetByID gets wallet link by ID
func (r *WalletLinkRepo) GetByID(ctx context.Context, id int64) (entity.WalletLink, error) {
	sql, args, err := r.Builder.
		Select("id", "user_id", "eth_address", "is_active", "created_at", "updated_at").
		From("wallet_links").
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return entity.WalletLink{}, fmt.Errorf("WalletLinkRepo - GetByID - r.Builder: %w", err)
	}

	var walletLink entity.WalletLink
	err = r.Pool.QueryRow(ctx, sql, args...).Scan(
		&walletLink.ID,
		&walletLink.UserID,
		&walletLink.EthAddress,
		&walletLink.IsActive,
		&walletLink.CreatedAt,
		&walletLink.UpdatedAt,
	)
	if err != nil {
		if err == pgx.ErrNoRows {
			return entity.WalletLink{}, fmt.Errorf("wallet link not found with id %d", id)
		}
		return entity.WalletLink{}, fmt.Errorf("WalletLinkRepo - GetByID - r.Pool.QueryRow: %w", err)
	}

	return walletLink, nil
}

// Update updates wallet link
func (r *WalletLinkRepo) Update(ctx context.Context, walletLink models.WalletLinkModel) error {
	// Update timestamp
	walletLink.UpdatedAt = time.Now()

	builder := r.Builder.Update("wallet_links").
		Set("updated_at", walletLink.UpdatedAt)

	if walletLink.EthAddress != "" {
		builder = builder.Set("eth_address", walletLink.EthAddress)
	}

	builder = builder.Set("is_active", walletLink.IsActive)

	sql, args, err := builder.
		Where("id = ?", walletLink.ID).
		ToSql()
	if err != nil {
		return fmt.Errorf("WalletLinkRepo - Update - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("WalletLinkRepo - Update - r.Pool.Exec: %w", err)
	}

	return nil
}

// Delete deletes wallet link
func (r *WalletLinkRepo) Delete(ctx context.Context, id int64) error {
	sql, args, err := r.Builder.
		Delete("wallet_links").
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return fmt.Errorf("WalletLinkRepo - Delete - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("WalletLinkRepo - Delete - r.Pool.Exec: %w", err)
	}

	return nil
}

// Deactivate deactivates wallet link (soft delete)
func (r *WalletLinkRepo) Deactivate(ctx context.Context, id int64) error {
	sql, args, err := r.Builder.
		Update("wallet_links").
		Set("is_active", false).
		Set("updated_at", time.Now()).
		Where("id = ?", id).
		ToSql()
	if err != nil {
		return fmt.Errorf("WalletLinkRepo - Deactivate - r.Builder: %w", err)
	}

	_, err = r.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("WalletLinkRepo - Deactivate - r.Pool.Exec: %w", err)
	}

	return nil
}

// List lists all wallet links
func (r *WalletLinkRepo) List(ctx context.Context) ([]entity.WalletLink, error) {
	sql, _, err := r.Builder.
		Select("id", "user_id", "eth_address", "is_active", "created_at", "updated_at").
		From("wallet_links").
		OrderBy("created_at DESC").
		ToSql()
	if err != nil {
		return nil, fmt.Errorf("WalletLinkRepo - List - r.Builder: %w", err)
	}

	rows, err := r.Pool.Query(ctx, sql)
	if err != nil {
		return nil, fmt.Errorf("WalletLinkRepo - List - r.Pool.Query: %w", err)
	}
	defer rows.Close()

	walletLinks := make([]entity.WalletLink, 0)

	for rows.Next() {
		var walletLink entity.WalletLink
		err = rows.Scan(
			&walletLink.ID,
			&walletLink.UserID,
			&walletLink.EthAddress,
			&walletLink.IsActive,
			&walletLink.CreatedAt,
			&walletLink.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("WalletLinkRepo - List - rows.Scan: %w", err)
		}

		walletLinks = append(walletLinks, walletLink)
	}

	return walletLinks, nil
}
