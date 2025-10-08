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
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/utils"
)

// DepositWorker processes deposit events from the blockchain
type DepositWorker struct {
	kafkaRepo   repo.KafkaRepo
	depositRepo repo.DepositRepo
	obpClient   client.OBPClient
	logger      logger.Interface
	cfg         *config.Config
	isRunning   bool
}

// NewDepositWorker creates a new deposit worker
func NewDepositWorker(
	kafkaRepo repo.KafkaRepo,
	depositRepo repo.DepositRepo,
	obpClient client.OBPClient,
	logger logger.Interface,
	cfg *config.Config,
) *DepositWorker {
	return &DepositWorker{
		kafkaRepo:   kafkaRepo,
		depositRepo: depositRepo,
		obpClient:   obpClient,
		logger:      logger,
		cfg:         cfg,
	}
}

// Start begins processing deposit events
func (w *DepositWorker) Start(ctx context.Context) error {
	w.isRunning = true
	w.logger.Info("Starting Deposit Worker")

	// Add consumer for deposit events
	err := w.kafkaRepo.AddConsumer(
		w.cfg.Kafka.Topics.DepositEvents,
		"deposit-worker-group",
		w.processDepositEvent,
	)
	if err != nil {
		return fmt.Errorf("failed to add deposit consumer: %w", err)
	}

	// Start the consumer
	return w.kafkaRepo.StartConsumer(ctx, w.cfg.Kafka.Topics.DepositEvents)
}

// Stop gracefully shuts down the worker
func (w *DepositWorker) Stop() {
	w.isRunning = false
	w.logger.Info("Stopping Deposit Worker")
}

// IsRunning returns the worker status
func (w *DepositWorker) IsRunning() bool {
	return w.isRunning
}

// processDepositEvent handles a single deposit event
func (w *DepositWorker) processDepositEvent(ctx context.Context, key, value []byte) error {
	w.logger.Info(fmt.Sprintf("Processing deposit event: key=%s", string(key)))

	// Parse the event
	var event entity.BridgeEvent
	if err := json.Unmarshal(value, &event); err != nil {
		w.logger.Error(fmt.Sprintf("Failed to parse deposit event: %v", err))
		return fmt.Errorf("failed to parse deposit event: %w", err)
	}

	// Validate event type
	if event.EventType != entity.DepositDetectedEvent {
		w.logger.Warn(fmt.Sprintf("Unexpected event type: %s", event.EventType))
		return nil
	}

	// Extract deposit data
	depositData, ok := event.Data.(map[string]interface{})
	if !ok {
		w.logger.Error("Invalid deposit event data structure")
		return fmt.Errorf("invalid deposit event data structure")
	}

	// Process the deposit
	return w.processDeposit(ctx, &event, depositData)
}

// processDeposit handles the actual deposit processing logic
func (w *DepositWorker) processDeposit(ctx context.Context, event *entity.BridgeEvent, data map[string]interface{}) error {
	// Extract deposit details
	userID := w.getStringFromData(data, "user_id")
	txHash := w.getStringFromData(data, "tx_hash")
	walletAddress := w.getStringFromData(data, "wallet_address")
	amountWei := w.getStringFromData(data, "amount_wei")
	blockNumber := w.getInt64FromData(data, "block_number")

	w.logger.Info(fmt.Sprintf("Processing deposit: userID=%s, txHash=%s, amount=%s", userID, txHash, amountWei))

	// Validate required fields
	if userID == "" || txHash == "" || walletAddress == "" || amountWei == "" {
		w.logger.Error("Missing required deposit fields")
		return fmt.Errorf("missing required deposit fields")
	}

	// Convert Wei to ETH
	amountEth, err := utils.WeiToEth(amountWei)
	if err != nil {
		w.logger.Error(fmt.Sprintf("Failed to convert Wei to ETH: %v", err))
		return fmt.Errorf("failed to convert Wei to ETH: %w", err)
	}

	// Check if deposit already processed
	existingDeposit, err := w.depositRepo.GetByTxHash(ctx, txHash)
	if err != nil {
		// Log but continue - if deposit doesn't exist, we'll create it
		w.logger.Info(fmt.Sprintf("Deposit not found (will create new): txHash=%s", txHash))
	}

	if existingDeposit.ID != 0 {
		w.logger.Warn(fmt.Sprintf("Deposit already processed: txHash=%s", txHash))
		return nil
	}

	// Create deposit record
	deposit := &entity.DepositTransaction{
		UserID:      userID,
		EthAddress:  walletAddress,
		TxHash:      txHash,
		Amount:      amountWei,
		AmountETH:   amountEth,
		BlockNumber: blockNumber,
		Status:      entity.DepositStatusPending,
		CreatedAt:   time.Now(),
	}

	// Save deposit to database (need to create model first)
	// For now, we'll skip database saving and focus on OBP integration
	w.logger.Info(fmt.Sprintf("Would save deposit to database: %+v", deposit))

	// Convert ETH amount to big.Float for OBP
	ethAmount := new(big.Float)
	ethAmount.SetString(amountEth)

	// Credit user account in OBP
	result, err := w.obpClient.CreditAccount(ctx, userID, amountEth, "ETH", "Bridge deposit from blockchain")
	if err != nil {
		w.logger.Error(fmt.Sprintf("Failed to credit OBP account: %v", err))

		// Update deposit status to failed
		deposit.Status = entity.DepositStatusFailed
		errorMsg := err.Error()
		deposit.ErrorMessage = &errorMsg
		w.logger.Info(fmt.Sprintf("Would update deposit status to failed: %+v", deposit))

		return fmt.Errorf("failed to credit OBP account: %w", err)
	}

	// Update deposit status to completed
	deposit.Status = entity.DepositStatusProcessed
	processedAt := time.Now()
	deposit.ProcessedAt = &processedAt
	deposit.OBPTransactionID = &result.TransactionID

	w.logger.Info(fmt.Sprintf("Would update deposit status to completed: %+v", deposit))

	w.logger.Info(fmt.Sprintf("Deposit processed successfully: userID=%s, txHash=%s, amount=%s ETH",
		userID, txHash, amountEth))

	return nil
}

// Helper methods for data extraction
func (w *DepositWorker) getStringFromData(data map[string]interface{}, key string) string {
	if val, ok := data[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func (w *DepositWorker) getInt64FromData(data map[string]interface{}, key string) int64 {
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
