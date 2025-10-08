package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/internal/entity"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
)

// BridgeEventUseCase handles bridge event publishing and processing
type BridgeEventUseCase struct {
	kafkaRepo repo.KafkaRepo
	logger    logger.Interface
}

// NewBridgeEventUseCase creates a new bridge event use case
func NewBridgeEventUseCase(kafkaRepo repo.KafkaRepo, logger logger.Interface) *BridgeEventUseCase {
	return &BridgeEventUseCase{
		kafkaRepo: kafkaRepo,
		logger:    logger,
	}
}

// PublishWalletLinked publishes a wallet linked event
func (b *BridgeEventUseCase) PublishWalletLinked(ctx context.Context, userID, ethAddress string) error {
	event := entity.BridgeEvent{
		EventType: entity.WalletLinkedEvent,
		UserID:    userID,
		Data: map[string]interface{}{
			"eth_address": ethAddress,
		},
		Timestamp: time.Now(),
	}

	return b.publishEvent(ctx, "bridge-events", event)
}

// PublishDepositDetected publishes a deposit detected event
func (b *BridgeEventUseCase) PublishDepositDetected(ctx context.Context, userID, txHash, ethAddress, amount string, blockNumber int64) error {
	event := entity.BridgeEvent{
		EventType: entity.DepositDetectedEvent,
		UserID:    userID,
		Data: map[string]interface{}{
			"tx_hash":      txHash,
			"eth_address":  ethAddress,
			"amount":       amount,
			"block_number": blockNumber,
		},
		Timestamp: time.Now(),
	}

	return b.publishEvent(ctx, "deposit-events", event)
}

// PublishDepositProcessed publishes a deposit processed event
func (b *BridgeEventUseCase) PublishDepositProcessed(ctx context.Context, userID, txHash, obpTransactionID string) error {
	event := entity.BridgeEvent{
		EventType: entity.DepositProcessedEvent,
		UserID:    userID,
		Data: map[string]interface{}{
			"tx_hash":            txHash,
			"obp_transaction_id": obpTransactionID,
		},
		Timestamp: time.Now(),
	}

	return b.publishEvent(ctx, "deposit-events", event)
}

// PublishWithdrawRequested publishes a withdraw requested event
func (b *BridgeEventUseCase) PublishWithdrawRequested(ctx context.Context, userID, requestID, ethAddress, amount string) error {
	event := entity.BridgeEvent{
		EventType: entity.WithdrawRequestedEvent,
		UserID:    userID,
		Data: map[string]interface{}{
			"request_id":  requestID,
			"eth_address": ethAddress,
			"amount":      amount,
		},
		Timestamp: time.Now(),
	}

	return b.publishEvent(ctx, "withdraw-events", event)
}

// PublishWithdrawProcessed publishes a withdraw processed event
func (b *BridgeEventUseCase) PublishWithdrawProcessed(ctx context.Context, userID, requestID, txHash string, blockNumber int64) error {
	event := entity.BridgeEvent{
		EventType: entity.WithdrawProcessedEvent,
		UserID:    userID,
		Data: map[string]interface{}{
			"request_id":   requestID,
			"tx_hash":      txHash,
			"block_number": blockNumber,
		},
		Timestamp: time.Now(),
	}

	return b.publishEvent(ctx, "withdraw-events", event)
}

// PublishReconciliation publishes a reconciliation completed event
func (b *BridgeEventUseCase) PublishReconciliation(ctx context.Context, ethBalance, obpBalance string, isReconciled bool) error {
	event := entity.BridgeEvent{
		EventType: entity.ReconciliationEvent,
		UserID:    "system", // System event
		Data: map[string]interface{}{
			"eth_balance":   ethBalance,
			"obp_balance":   obpBalance,
			"is_reconciled": isReconciled,
		},
		Timestamp: time.Now(),
	}

	return b.publishEvent(ctx, "bridge-events", event)
}

// publishEvent publishes an event to the specified topic
func (b *BridgeEventUseCase) publishEvent(ctx context.Context, topic string, event entity.BridgeEvent) error {
	// Create key for partitioning (using user_id for better distribution)
	key := []byte(event.UserID)

	// Send message to Kafka
	err := b.kafkaRepo.SendMessage(ctx, topic, key, event)
	if err != nil {
		b.logger.Error("Failed to publish bridge event: %v", err)
		return fmt.Errorf("failed to publish bridge event: %w", err)
	}

	// Log successful event publishing
	eventData, _ := json.Marshal(event)
	b.logger.Info("Bridge event published successfully: topic=%s, event_type=%s, user_id=%s, data=%s",
		topic, event.EventType, event.UserID, string(eventData))

	return nil
}
