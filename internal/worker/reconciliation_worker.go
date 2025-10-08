package worker

import (
	"context"
	"fmt"
	"math/big"
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/config"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/client"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/ethereum"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/utils"
)

// ReconciliationWorker reconciles blockchain vs OBP balances
type ReconciliationWorker struct {
	bridgeRepo   repo.BridgeRepo
	depositRepo  repo.DepositRepo
	withdrawRepo repo.WithdrawRepo
	walletRepo   repo.WalletLinkRepo
	obpClient    client.OBPClient
	bridgeClient *ethereum.BridgeClient
	logger       logger.Interface
	cfg          *config.Config
	isRunning    bool
	ticker       *time.Ticker
}

// ReconciliationReport represents a reconciliation report
type ReconciliationReport struct {
	Timestamp         time.Time         `json:"timestamp"`
	TotalETHBalance   string            `json:"total_eth_balance"`
	TotalOBPBalance   string            `json:"total_obp_balance"`
	Discrepancy       string            `json:"discrepancy"`
	IsReconciled      bool              `json:"is_reconciled"`
	UserDiscrepancies []UserDiscrepancy `json:"user_discrepancies,omitempty"`
	Errors            []string          `json:"errors,omitempty"`
}

// UserDiscrepancy represents balance discrepancy for a specific user
type UserDiscrepancy struct {
	UserID      string `json:"user_id"`
	EthAddress  string `json:"eth_address"`
	ETHBalance  string `json:"eth_balance"`
	OBPBalance  string `json:"obp_balance"`
	Discrepancy string `json:"discrepancy"`
}

// NewReconciliationWorker creates a new reconciliation worker
func NewReconciliationWorker(
	bridgeRepo repo.BridgeRepo,
	depositRepo repo.DepositRepo,
	withdrawRepo repo.WithdrawRepo,
	walletRepo repo.WalletLinkRepo,
	obpClient client.OBPClient,
	bridgeClient *ethereum.BridgeClient,
	logger logger.Interface,
	cfg *config.Config,
) *ReconciliationWorker {
	return &ReconciliationWorker{
		bridgeRepo:   bridgeRepo,
		depositRepo:  depositRepo,
		withdrawRepo: withdrawRepo,
		walletRepo:   walletRepo,
		obpClient:    obpClient,
		bridgeClient: bridgeClient,
		logger:       logger,
		cfg:          cfg,
	}
}

// Start begins the reconciliation process (runs periodically)
func (w *ReconciliationWorker) Start(ctx context.Context) error {
	w.isRunning = true
	w.logger.Info("Starting Reconciliation Worker")

	// Set up periodic reconciliation (every 30 minutes)
	w.ticker = time.NewTicker(30 * time.Minute)

	go func() {
		defer w.ticker.Stop()

		// Run initial reconciliation
		if err := w.performReconciliation(ctx); err != nil {
			w.logger.Error(fmt.Sprintf("Initial reconciliation failed: %v", err))
		}

		// Run periodic reconciliation
		for {
			select {
			case <-ctx.Done():
				w.logger.Info("Reconciliation worker context cancelled")
				return
			case <-w.ticker.C:
				if !w.isRunning {
					return
				}
				if err := w.performReconciliation(ctx); err != nil {
					w.logger.Error(fmt.Sprintf("Periodic reconciliation failed: %v", err))
				}
			}
		}
	}()

	return nil
}

// Stop gracefully shuts down the worker
func (w *ReconciliationWorker) Stop() {
	w.isRunning = false
	if w.ticker != nil {
		w.ticker.Stop()
	}
	w.logger.Info("Stopping Reconciliation Worker")
}

// IsRunning returns the worker status
func (w *ReconciliationWorker) IsRunning() bool {
	return w.isRunning
}

// performReconciliation performs a complete reconciliation check
func (w *ReconciliationWorker) performReconciliation(ctx context.Context) error {
	startTime := time.Now()
	w.logger.Info("Starting balance reconciliation")

	report := &ReconciliationReport{
		Timestamp:         startTime,
		UserDiscrepancies: make([]UserDiscrepancy, 0),
		Errors:            make([]string, 0),
	}

	// Get total contract balance
	totalETHBalance, err := w.getTotalContractBalance(ctx)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to get total ETH balance: %v", err)
		w.logger.Error(errMsg)
		report.Errors = append(report.Errors, errMsg)
		return fmt.Errorf("failed to get total ETH balance: %w", err)
	}

	// Get total OBP balance
	totalOBPBalance, err := w.getTotalOBPBalance(ctx)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to get total OBP balance: %v", err)
		w.logger.Error(errMsg)
		report.Errors = append(report.Errors, errMsg)
		return fmt.Errorf("failed to get total OBP balance: %w", err)
	}

	report.TotalETHBalance = totalETHBalance
	report.TotalOBPBalance = totalOBPBalance

	// Calculate discrepancy
	discrepancy, isReconciled := w.calculateDiscrepancy(totalETHBalance, totalOBPBalance)
	report.Discrepancy = discrepancy
	report.IsReconciled = isReconciled

	w.logger.Info(fmt.Sprintf("Reconciliation Summary: ETH=%s, OBP=%s, Discrepancy=%s, Reconciled=%t",
		totalETHBalance, totalOBPBalance, discrepancy, isReconciled))

	// Perform user-level reconciliation
	userDiscrepancies, err := w.performUserReconciliation(ctx)
	if err != nil {
		errMsg := fmt.Sprintf("Failed to perform user reconciliation: %v", err)
		w.logger.Error(errMsg)
		report.Errors = append(report.Errors, errMsg)
	} else {
		report.UserDiscrepancies = userDiscrepancies
	}

	// Save reconciliation result
	if err := w.saveReconciliationResult(ctx, report); err != nil {
		w.logger.Error(fmt.Sprintf("Failed to save reconciliation result: %v", err))
	}

	duration := time.Since(startTime)
	w.logger.Info(fmt.Sprintf("Reconciliation completed in %v", duration))

	// Generate alerts for significant discrepancies
	if !isReconciled {
		w.generateDiscrepancyAlert(ctx, report)
	}

	return nil
}

// getTotalContractBalance gets the total token balance in the bridge contract
func (w *ReconciliationWorker) getTotalContractBalance(ctx context.Context) (string, error) {
	// Get the token balance of the bridge contract itself
	balance, err := w.bridgeClient.GetTokenBalance(ctx, w.cfg.Bridge.ContractAddress)
	if err != nil {
		return "", fmt.Errorf("failed to get contract token balance: %w", err)
	}

	// Convert Wei to ETH
	ethBalance, err := utils.WeiToEth(balance.String())
	if err != nil {
		return "", fmt.Errorf("failed to convert Wei to ETH: %w", err)
	}

	return ethBalance, nil
}

// getTotalOBPBalance gets the total balance across all OBP accounts
func (w *ReconciliationWorker) getTotalOBPBalance(ctx context.Context) (string, error) {
	// Get all active wallet links
	// Note: This would typically be implemented with a repository method
	// For now, we'll use a placeholder approach

	w.logger.Info("Getting total OBP balance (placeholder implementation)")

	// TODO: Implement proper user enumeration from WalletLinkRepo
	// This would require a method like walletRepo.GetAllActiveUsers()

	// For demonstration, return a mock total
	return "0", nil
}

// calculateDiscrepancy calculates the difference between ETH and OBP balances
func (w *ReconciliationWorker) calculateDiscrepancy(ethBalance, obpBalance string) (string, bool) {
	ethFloat, ok := new(big.Float).SetString(ethBalance)
	if !ok {
		return "invalid_eth_balance", false
	}

	obpFloat, ok := new(big.Float).SetString(obpBalance)
	if !ok {
		return "invalid_obp_balance", false
	}

	// Calculate difference: ETH - OBP
	diff := new(big.Float).Sub(ethFloat, obpFloat)

	// Check if discrepancy is within acceptable threshold (0.001 ETH)
	threshold := big.NewFloat(0.001)
	absDiff := new(big.Float).Abs(diff)

	isReconciled := absDiff.Cmp(threshold) <= 0

	return diff.String(), isReconciled
}

// performUserReconciliation checks balance consistency for each user
func (w *ReconciliationWorker) performUserReconciliation(ctx context.Context) ([]UserDiscrepancy, error) {
	w.logger.Info("Performing user-level reconciliation")

	discrepancies := make([]UserDiscrepancy, 0)

	// TODO: Implement user-by-user reconciliation
	// This would involve:
	// 1. Get all active wallet links
	// 2. For each user, get their OBP balance
	// 3. Calculate their expected balance based on deposits/withdrawals
	// 4. Compare and identify discrepancies

	w.logger.Info("User reconciliation completed (placeholder)")
	return discrepancies, nil
}

// saveReconciliationResult saves the reconciliation report
func (w *ReconciliationWorker) saveReconciliationResult(ctx context.Context, report *ReconciliationReport) error {
	w.logger.Info("Saving reconciliation result")

	// TODO: Save to database
	// This could be saved to a reconciliation_reports table

	w.logger.Info(fmt.Sprintf("Would save reconciliation report: %+v", report))
	return nil
}

// generateDiscrepancyAlert generates alerts for balance discrepancies
func (w *ReconciliationWorker) generateDiscrepancyAlert(ctx context.Context, report *ReconciliationReport) {
	w.logger.Warn(fmt.Sprintf("BALANCE DISCREPANCY DETECTED: ETH=%s, OBP=%s, Diff=%s",
		report.TotalETHBalance, report.TotalOBPBalance, report.Discrepancy))

	// TODO: Implement alerting mechanism
	// This could involve:
	// 1. Sending notifications to administrators
	// 2. Creating tickets in monitoring systems
	// 3. Triggering automatic reconciliation actions

	w.logger.Warn("Balance discrepancy alert generated")
}

// RunOnDemandReconciliation performs an immediate reconciliation (for manual triggers)
func (w *ReconciliationWorker) RunOnDemandReconciliation(ctx context.Context) (*ReconciliationReport, error) {
	w.logger.Info("Running on-demand reconciliation")

	report := &ReconciliationReport{
		Timestamp: time.Now(),
		Errors:    make([]string, 0),
	}

	if err := w.performReconciliation(ctx); err != nil {
		return report, fmt.Errorf("on-demand reconciliation failed: %w", err)
	}

	return report, nil
}
