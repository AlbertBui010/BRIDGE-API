package worker

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/config"
	"github.com/OpenBankingVN/BRIDGE-API/internal/entity"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/client"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/ethereum"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/utils"
	"github.com/ethereum/go-ethereum/common"
)

// WithdrawWorker processes withdraw requests from OBP
type WithdrawWorker struct {
	kafkaRepo    repo.KafkaRepo
	withdrawRepo repo.WithdrawRepo
	walletRepo   repo.WalletLinkRepo
	obpClient    client.OBPClient
	bridgeClient *ethereum.BridgeClient
	logger       logger.Interface
	cfg          *config.Config
	isRunning    bool
}

// NewWithdrawWorker creates a new withdraw worker
func NewWithdrawWorker(
	kafkaRepo repo.KafkaRepo,
	withdrawRepo repo.WithdrawRepo,
	walletRepo repo.WalletLinkRepo,
	obpClient client.OBPClient,
	bridgeClient *ethereum.BridgeClient,
	logger logger.Interface,
	cfg *config.Config,
) *WithdrawWorker {
	return &WithdrawWorker{
		kafkaRepo:    kafkaRepo,
		withdrawRepo: withdrawRepo,
		walletRepo:   walletRepo,
		obpClient:    obpClient,
		bridgeClient: bridgeClient,
		logger:       logger,
		cfg:          cfg,
	}
}

// Start begins processing withdraw requests
func (w *WithdrawWorker) Start(ctx context.Context) error {
	w.isRunning = true
	w.logger.Info("Starting Withdraw Worker")

	// Add consumer for withdraw events
	err := w.kafkaRepo.AddConsumer(
		w.cfg.Kafka.Topics.WithdrawEvents,
		"withdraw-worker-group",
		w.processWithdrawEvent,
	)
	if err != nil {
		return fmt.Errorf("failed to add withdraw consumer: %w", err)
	}

	// Start the consumer
	return w.kafkaRepo.StartConsumer(ctx, w.cfg.Kafka.Topics.WithdrawEvents)
}

// Stop gracefully shuts down the worker
func (w *WithdrawWorker) Stop() {
	w.isRunning = false
	w.logger.Info("Stopping Withdraw Worker")
}

// IsRunning returns the worker status
func (w *WithdrawWorker) IsRunning() bool {
	return w.isRunning
}

// processWithdrawEvent handles a single withdraw request
func (w *WithdrawWorker) processWithdrawEvent(ctx context.Context, key, value []byte) error {
	w.logger.Info(fmt.Sprintf("Processing withdraw event: key=%s", string(key)))

	// Parse the event
	var event entity.BridgeEvent
	if err := json.Unmarshal(value, &event); err != nil {
		w.logger.Error(fmt.Sprintf("Failed to parse withdraw event: %v", err))
		return fmt.Errorf("failed to parse withdraw event: %w", err)
	}

	// Validate event type
	if event.EventType != entity.WithdrawRequestedEvent {
		w.logger.Warn(fmt.Sprintf("Unexpected event type: %s", event.EventType))
		return nil
	}

	// Extract withdraw data
	withdrawData, ok := event.Data.(map[string]interface{})
	if !ok {
		w.logger.Error("Invalid withdraw event data structure")
		return fmt.Errorf("invalid withdraw event data structure")
	}

	// Process the withdrawal
	return w.processWithdraw(ctx, &event, withdrawData)
}

// processWithdraw handles the actual withdrawal processing logic
func (w *WithdrawWorker) processWithdraw(ctx context.Context, event *entity.BridgeEvent, data map[string]interface{}) error {
	// Extract withdrawal details
	userID := w.getStringFromData(data, "user_id")
	requestID := w.getStringFromData(data, "request_id")
	amountETH := w.getStringFromData(data, "amount_eth")

	w.logger.Info(fmt.Sprintf("Processing withdraw: userID=%s, requestID=%s, amount=%s ETH", userID, requestID, amountETH))

	// Validate required fields
	if userID == "" || requestID == "" || amountETH == "" {
		w.logger.Error("Missing required withdraw fields")
		return fmt.Errorf("missing required withdraw fields")
	}

	// Check if withdrawal already processed
	existingWithdraw, err := w.withdrawRepo.GetByRequestID(ctx, requestID)
	if err != nil {
		w.logger.Info(fmt.Sprintf("Withdraw not found (will create new): requestID=%s", requestID))
	}

	if existingWithdraw.ID != 0 {
		w.logger.Warn(fmt.Sprintf("Withdraw already processed: requestID=%s", requestID))
		return nil
	}

	// Get user's wallet address
	walletLink, err := w.walletRepo.GetByUserID(ctx, userID)
	if err != nil {
		w.logger.Error(fmt.Sprintf("Failed to get wallet for user %s: %v", userID, err))
		return fmt.Errorf("failed to get wallet for user %s: %w", userID, err)
	}

	if !walletLink.IsActive {
		w.logger.Error(fmt.Sprintf("User wallet not active: userID=%s", userID))
		return fmt.Errorf("user wallet not active: userID=%s", userID)
	}

	// Convert ETH to Wei
	amountWei, err := utils.EthToWei(amountETH)
	if err != nil {
		w.logger.Error(fmt.Sprintf("Failed to convert ETH to Wei: %v", err))
		return fmt.Errorf("failed to convert ETH to Wei: %w", err)
	}

	// Create withdrawal record
	withdrawal := &entity.WithdrawTransaction{
		UserID:     userID,
		RequestID:  requestID,
		Amount:     amountWei,
		AmountETH:  amountETH,
		EthAddress: walletLink.EthAddress,
		Status:     entity.WithdrawStatusPending,
		CreatedAt:  time.Now(),
	}

	// Log the withdrawal (database integration to be added later)
	w.logger.Info(fmt.Sprintf("Would save withdrawal to database: %+v", withdrawal))

	// Validate user account balance in OBP
	balance, err := w.obpClient.GetAccountBalance(ctx, userID)
	if err != nil {
		w.logger.Error(fmt.Sprintf("Failed to get OBP balance for user %s: %v", userID, err))
		return fmt.Errorf("failed to get OBP balance for user %s: %w", userID, err)
	}

	// Parse balance
	balanceFloat, ok := new(big.Float).SetString(balance.Balance)
	if !ok {
		w.logger.Error(fmt.Sprintf("Invalid balance format: %s", balance.Balance))
		return fmt.Errorf("invalid balance format: %s", balance.Balance)
	}

	requestedFloat, ok := new(big.Float).SetString(amountETH)
	if !ok {
		w.logger.Error(fmt.Sprintf("Invalid amount format: %s", amountETH))
		return fmt.Errorf("invalid amount format: %s", amountETH)
	}

	if balanceFloat.Cmp(requestedFloat) < 0 {
		w.logger.Error(fmt.Sprintf("Insufficient balance: requested=%s, available=%s", amountETH, balance.Balance))

		// Update withdrawal status to failed
		withdrawal.Status = entity.WithdrawStatusFailed
		errorMsg := "Insufficient balance"
		withdrawal.ErrorMessage = &errorMsg
		w.logger.Info(fmt.Sprintf("Would update withdrawal status to failed: %+v", withdrawal))

		return fmt.Errorf("insufficient balance: requested=%s, available=%s", amountETH, balance.Balance)
	}

	// Debit user account in OBP first
	debitResult, err := w.obpClient.DebitAccount(ctx, userID, amountETH, "ETH", "Bridge withdrawal to blockchain")
	if err != nil {
		w.logger.Error(fmt.Sprintf("Failed to debit OBP account: %v", err))

		// Update withdrawal status to failed
		withdrawal.Status = entity.WithdrawStatusFailed
		errorMsg := err.Error()
		withdrawal.ErrorMessage = &errorMsg
		w.logger.Info(fmt.Sprintf("Would update withdrawal status to failed: %+v", withdrawal))

		return fmt.Errorf("failed to debit OBP account: %w", err)
	}

	w.logger.Info(fmt.Sprintf("Debited OBP account: transactionID=%s", debitResult.TransactionID))

	// Execute blockchain withdrawal
	txHash, err := w.executeBlockchainWithdraw(ctx, walletLink.EthAddress, amountWei)
	if err != nil {
		w.logger.Error(fmt.Sprintf("Failed to execute blockchain withdrawal: %v", err))

		// TODO: Reverse the OBP transaction
		w.logger.Error("TODO: Implement OBP transaction reversal")

		// Update withdrawal status to failed
		withdrawal.Status = entity.WithdrawStatusFailed
		errorMsg := err.Error()
		withdrawal.ErrorMessage = &errorMsg
		w.logger.Info(fmt.Sprintf("Would update withdrawal status to failed: %+v", withdrawal))

		return fmt.Errorf("failed to execute blockchain withdrawal: %w", err)
	}

	// Update withdrawal with blockchain details
	withdrawal.Status = entity.WithdrawStatusSent
	withdrawal.TxHash = &txHash
	withdrawal.OBPTransactionID = &debitResult.TransactionID
	processedAt := time.Now()
	withdrawal.ProcessedAt = &processedAt

	w.logger.Info(fmt.Sprintf("Would update withdrawal status to sent: %+v", withdrawal))

	w.logger.Info(fmt.Sprintf("Withdrawal processed successfully: userID=%s, requestID=%s, txHash=%s",
		userID, requestID, txHash))

	return nil
}

// executeBlockchainWithdraw performs the actual blockchain transaction
func (w *WithdrawWorker) executeBlockchainWithdraw(ctx context.Context, toAddress, amountWei string) (string, error) {
	w.logger.Info(fmt.Sprintf("Executing blockchain withdraw: to=%s, amount=%s wei", toAddress, amountWei))

	// Convert amount to *big.Int
	amount := new(big.Int)
	amount.SetString(amountWei, 10)

	// Convert address string to common.Address
	addr := common.HexToAddress(toAddress)

	// Execute withdraw on the bridge contract (requires OBP user ID for tracking)
	txHash, err := w.bridgeClient.Withdraw(ctx, addr, amount, "bridge-system")
	if err != nil {
		return "", fmt.Errorf("bridge contract withdraw failed: %w", err)
	}

	w.logger.Info(fmt.Sprintf("Blockchain withdraw sent: txHash=%s", txHash))
	return txHash, nil
}

// Helper methods for data extraction
func (w *WithdrawWorker) getStringFromData(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func (w *WithdrawWorker) getInt64FromData(data map[string]interface{}, key string) int64 {
	if val, ok := data[key]; ok {
		switch v := val.(type) {
		case int64:
			return v
		case float64:
			return int64(v)
		case int:
			return int64(v)
		}
	}
	return 0
}
