package usecase

import (
	"context"
	"fmt"

	"github.com/OpenBankingVN/BRIDGE-API/internal/controller/http/v1/response"
	"github.com/OpenBankingVN/BRIDGE-API/internal/entity"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo/persistent/models"
)

type BridgeUseCaseImpl struct {
	walletLinkRepo repo.WalletLinkRepo
	depositRepo    repo.DepositRepo
	withdrawRepo   repo.WithdrawRepo
	bridgeRepo     repo.BridgeRepo
	userRepo       repo.UserRepo
}

func NewBridgeUseCase(
	walletLinkRepo repo.WalletLinkRepo,
	depositRepo repo.DepositRepo,
	withdrawRepo repo.WithdrawRepo,
	bridgeRepo repo.BridgeRepo,
	userRepo repo.UserRepo,
) BridgeUseCase {
	return &BridgeUseCaseImpl{
		walletLinkRepo: walletLinkRepo,
		depositRepo:    depositRepo,
		withdrawRepo:   withdrawRepo,
		bridgeRepo:     bridgeRepo,
		userRepo:       userRepo,
	}
}

// LinkWallet links user with ethereum wallet address
func (b *BridgeUseCaseImpl) LinkWallet(ctx context.Context, walletLink models.WalletLinkModel) (entity.WalletLink, error) {
	// Check if user exists
	_, err := b.userRepo.GetByID(ctx, walletLink.UserID)
	if err != nil {
		return entity.WalletLink{}, fmt.Errorf("user not found: %w", err)
	}

	// Check if user already has an active wallet linked
	existingWallet, err := b.walletLinkRepo.GetByUserID(ctx, walletLink.UserID)
	if err == nil && existingWallet.IsActive {
		return entity.WalletLink{}, fmt.Errorf("user already has an active wallet linked")
	}

	// Check if ethereum address is already linked to another user
	existingByAddress, err := b.walletLinkRepo.GetByEthAddress(ctx, walletLink.EthAddress)
	if err == nil && existingByAddress.IsActive {
		return entity.WalletLink{}, fmt.Errorf("ethereum address already linked to another user")
	}

	// Create new wallet link
	return b.walletLinkRepo.Create(ctx, walletLink)
}

// UnlinkWallet deactivates user wallet link
func (b *BridgeUseCaseImpl) UnlinkWallet(ctx context.Context, userID string) error {
	// Get current wallet link
	walletLink, err := b.walletLinkRepo.GetByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("wallet link not found: %w", err)
	}

	// Deactivate the wallet link
	return b.walletLinkRepo.Deactivate(ctx, walletLink.ID)
}

// GetUserWallet gets user's linked wallet
func (b *BridgeUseCaseImpl) GetUserWallet(ctx context.Context, userID string) (entity.WalletLink, error) {
	return b.walletLinkRepo.GetByUserID(ctx, userID)
}

// GetUserDeposits gets user's deposit history
func (b *BridgeUseCaseImpl) GetUserDeposits(ctx context.Context, userID string) ([]entity.DepositTransaction, error) {
	return b.depositRepo.GetByUserID(ctx, userID)
}

// GetUserWithdrawals gets user's withdrawal history
func (b *BridgeUseCaseImpl) GetUserWithdrawals(ctx context.Context, userID string) ([]entity.WithdrawTransaction, error) {
	return b.withdrawRepo.GetByUserID(ctx, userID)
}

// GetAllDeposits gets all deposits with pagination
func (b *BridgeUseCaseImpl) GetAllDeposits(ctx context.Context, offset, limit int) ([]entity.DepositTransaction, error) {
	return b.depositRepo.List(ctx, offset, limit)
}

// GetAllWithdrawals gets all withdrawals with pagination
func (b *BridgeUseCaseImpl) GetAllWithdrawals(ctx context.Context, offset, limit int) ([]entity.WithdrawTransaction, error) {
	return b.withdrawRepo.List(ctx, offset, limit)
}

// GetBridgeStats gets bridge system statistics
func (b *BridgeUseCaseImpl) GetBridgeStats(ctx context.Context) (*response.BridgeStatsResponse, error) {
	// Get balance summary
	balances, err := b.bridgeRepo.GetBalanceSummary(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance summary: %w", err)
	}

	// Get deposit counts by status
	pendingDeposits, err := b.depositRepo.GetPendingDeposits(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending deposits: %w", err)
	}

	// Get withdrawal counts by status
	pendingWithdrawals, err := b.withdrawRepo.GetPendingWithdrawals(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending withdrawals: %w", err)
	}

	// Get total counts (simplified - you might want to add specific count methods)
	allDeposits, err := b.depositRepo.List(ctx, 0, 10000) // Large number to get all
	if err != nil {
		return nil, fmt.Errorf("failed to get all deposits: %w", err)
	}

	allWithdrawals, err := b.withdrawRepo.List(ctx, 0, 10000) // Large number to get all
	if err != nil {
		return nil, fmt.Errorf("failed to get all withdrawals: %w", err)
	}

	stats := &response.BridgeStatsResponse{
		TotalDeposits:    int64(len(allDeposits)),
		TotalWithdrawals: int64(len(allWithdrawals)),
		PendingDeposits:  int64(len(pendingDeposits)),
		PendingWithdraws: int64(len(pendingWithdrawals)),
		EthBalance:       balances["eth_balance"],
		OBPBalance:       balances["obp_balance"],
	}

	return stats, nil
}

// TriggerReconciliation manually triggers balance reconciliation
func (b *BridgeUseCaseImpl) TriggerReconciliation(ctx context.Context) error {
	return b.ReconcileBalances(ctx)
}

// ProcessDeposit processes a new deposit from Ethereum
func (b *BridgeUseCaseImpl) ProcessDeposit(ctx context.Context, txHash string, ethAddress string, amount string, blockNumber int64) error {
	// Check if deposit already exists
	_, err := b.depositRepo.GetByTxHash(ctx, txHash)
	if err == nil {
		return fmt.Errorf("deposit already exists for tx_hash: %s", txHash)
	}

	// Get user by ethereum address
	walletLink, err := b.walletLinkRepo.GetByEthAddress(ctx, ethAddress)
	if err != nil {
		return fmt.Errorf("user not found for ethereum address %s: %w", ethAddress, err)
	}

	// TODO: Calculate AmountETH from Wei amount
	// TODO: Get contract address from config
	// TODO: Credit amount to OBP account
	// TODO: Update deposit status

	// For now, create basic deposit record
	depositModel := models.DepositTransactionModel{
		UserID:          walletLink.UserID,
		EthAddress:      ethAddress,
		TxHash:          txHash,
		BlockNumber:     blockNumber,
		Amount:          amount,
		AmountETH:       "0",                                          // TODO: Convert from Wei
		ContractAddress: "0x0000000000000000000000000000000000000000", // TODO: From config
		Status:          string(entity.DepositStatusPending),
	}

	_, err = b.depositRepo.Create(ctx, depositModel)
	return err
}

// ProcessWithdrawal processes a new withdrawal request
func (b *BridgeUseCaseImpl) ProcessWithdrawal(ctx context.Context, userID string, amount string) error {
	// Check if user has linked wallet
	walletLink, err := b.walletLinkRepo.GetByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user wallet not found: %w", err)
	}

	// TODO: Generate unique request ID
	// TODO: Debit amount from OBP account
	// TODO: Send ETH transaction to user's wallet
	// TODO: Update withdrawal status

	// For now, create basic withdrawal record
	withdrawModel := models.WithdrawTransactionModel{
		UserID:     userID,
		EthAddress: walletLink.EthAddress,
		RequestID:  fmt.Sprintf("req_%s", userID), // TODO: Generate proper UUID
		Amount:     amount,
		AmountETH:  "0", // TODO: Convert from Wei
		Status:     string(entity.WithdrawStatusPending),
	}

	_, err = b.withdrawRepo.Create(ctx, withdrawModel)
	return err
}

// ReconcileBalances reconciles ETH and OBP balances
func (b *BridgeUseCaseImpl) ReconcileBalances(ctx context.Context) error {
	// TODO: Implement actual reconciliation logic
	// 1. Get current ETH balance from smart contract
	// 2. Get current OBP balance from API
	// 3. Compare with database records
	// 4. Create reconciliation record
	// 5. Alert if balances don't match

	// For now, just log that reconciliation was triggered
	fmt.Println("Reconciliation triggered - implementation pending")
	return nil
}
