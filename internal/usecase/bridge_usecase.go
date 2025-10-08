package usecase

import (
	"context"
	"fmt"

	"github.com/OpenBankingVN/BRIDGE-API/config"
	"github.com/OpenBankingVN/BRIDGE-API/internal/controller/http/v1/response"
	"github.com/OpenBankingVN/BRIDGE-API/internal/entity"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo/persistent/models"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/client"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/ethereum"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/utils"
)

type BridgeUseCaseImpl struct {
	walletLinkRepo repo.WalletLinkRepo
	depositRepo    repo.DepositRepo
	withdrawRepo   repo.WithdrawRepo
	bridgeRepo     repo.BridgeRepo
	userRepo       repo.UserRepo
	obpClient      client.OBPClient
	bridgeClient   *ethereum.BridgeClient
	eventPublisher *BridgeEventUseCase
	cfg            *config.Config
	logger         logger.Interface
}

func NewBridgeUseCase(
	walletLinkRepo repo.WalletLinkRepo,
	depositRepo repo.DepositRepo,
	withdrawRepo repo.WithdrawRepo,
	bridgeRepo repo.BridgeRepo,
	userRepo repo.UserRepo,
	obpClient client.OBPClient,
	bridgeClient *ethereum.BridgeClient,
	eventPublisher *BridgeEventUseCase,
	cfg *config.Config,
	logger logger.Interface,
) BridgeUseCase {
	return &BridgeUseCaseImpl{
		walletLinkRepo: walletLinkRepo,
		depositRepo:    depositRepo,
		withdrawRepo:   withdrawRepo,
		bridgeRepo:     bridgeRepo,
		userRepo:       userRepo,
		obpClient:      obpClient,
		bridgeClient:   bridgeClient,
		eventPublisher: eventPublisher,
		cfg:            cfg,
		logger:         logger,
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
	result, err := b.walletLinkRepo.Create(ctx, walletLink)
	if err != nil {
		return entity.WalletLink{}, err
	}

	// Publish wallet linked event
	if publishErr := b.eventPublisher.PublishWalletLinked(ctx, result.UserID, result.EthAddress); publishErr != nil {
		b.logger.Error(fmt.Sprintf("Failed to publish wallet linked event: %v", publishErr))
		// Don't return error here - the wallet link was successful
	}

	return result, nil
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

	// Convert Wei amount to ETH for display
	amountETH, err := utils.WeiToEth(amount)
	if err != nil {
		return fmt.Errorf("failed to convert wei to eth: %w", err)
	}

	// Get contract address from config
	contractAddress := b.cfg.Bridge.ContractAddress
	if contractAddress == "" {
		contractAddress = "0x0000000000000000000000000000000000000000" // Default if not configured
	}

	// Create deposit record
	depositModel := models.DepositTransactionModel{
		UserID:          walletLink.UserID,
		EthAddress:      ethAddress,
		TxHash:          txHash,
		BlockNumber:     blockNumber,
		Amount:          amount,
		AmountETH:       amountETH,
		ContractAddress: contractAddress,
		Status:          string(entity.DepositStatusPending),
	}

	// Create deposit transaction record
	deposit, err := b.depositRepo.Create(ctx, depositModel)
	if err != nil {
		return fmt.Errorf("failed to create deposit record: %w", err)
	}

	// Credit amount to OBP account
	obpResult, err := b.obpClient.CreditAccount(ctx, walletLink.UserID, amountETH, "ETH", fmt.Sprintf("Bridge deposit from tx: %s", txHash))
	if err != nil {
		// Update deposit status to failed
		b.depositRepo.UpdateStatus(ctx, deposit.ID, entity.DepositStatusFailed)
		return fmt.Errorf("failed to credit OBP account: %w", err)
	}

	// Update deposit status to processed and add OBP transaction ID
	err = b.depositRepo.UpdateProcessing(ctx, deposit.ID, obpResult.TransactionID, nil)
	if err != nil {
		return fmt.Errorf("failed to update deposit status: %w", err)
	}

	return nil
}

// ProcessWithdrawal processes a new withdrawal request
func (b *BridgeUseCaseImpl) ProcessWithdrawal(ctx context.Context, userID string, amount string) error {
	// Check if user has linked wallet
	walletLink, err := b.walletLinkRepo.GetByUserID(ctx, userID)
	if err != nil {
		return fmt.Errorf("user wallet not found: %w", err)
	}

	// Validate ETH amount and convert to Wei
	weiAmount, err := utils.EthToWei(amount)
	if err != nil {
		return fmt.Errorf("invalid ETH amount: %w", err)
	}

	// Generate unique request ID
	requestID := utils.GenerateWithdrawalRequestID()

	// Create withdrawal record first
	withdrawModel := models.WithdrawTransactionModel{
		UserID:     userID,
		EthAddress: walletLink.EthAddress,
		RequestID:  requestID,
		Amount:     weiAmount,
		AmountETH:  amount,
		Status:     string(entity.WithdrawStatusPending),
	}

	withdrawal, err := b.withdrawRepo.Create(ctx, withdrawModel)
	if err != nil {
		return fmt.Errorf("failed to create withdrawal record: %w", err)
	}

	// Debit amount from OBP account
	obpResult, err := b.obpClient.DebitAccount(ctx, userID, amount, "ETH", fmt.Sprintf("Bridge withdrawal request: %s", requestID))
	if err != nil {
		// Update withdrawal status to failed
		b.withdrawRepo.UpdateStatus(ctx, withdrawal.ID, entity.WithdrawStatusFailed)
		return fmt.Errorf("failed to debit OBP account: %w", err)
	}

	// Update withdrawal with OBP transaction ID
	err = b.withdrawRepo.UpdateProcessing(ctx, withdrawal.ID, obpResult.TransactionID, nil)
	if err != nil {
		return fmt.Errorf("failed to update withdrawal status: %w", err)
	}

	// Publish withdraw requested event for worker processing
	if publishErr := b.eventPublisher.PublishWithdrawRequested(ctx, userID, requestID, walletLink.EthAddress, amount); publishErr != nil {
		b.logger.Error(fmt.Sprintf("Failed to publish withdraw requested event: %v", publishErr))
		// Don't fail the entire operation - workers can retry later
	}

	b.logger.Info(fmt.Sprintf("Withdrawal request created and published: userID=%s, requestID=%s, amount=%s ETH", userID, requestID, amount))

	return nil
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
