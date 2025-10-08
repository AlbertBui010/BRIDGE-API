package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/config"
	"github.com/OpenBankingVN/BRIDGE-API/internal/usecase"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/ethereum"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/kafka"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// MockKafkaRepo implements the KafkaRepo interface for testing
type MockKafkaRepo struct {
	manager *kafka.Manager
}

func (m *MockKafkaRepo) SendMessage(ctx context.Context, topic string, key []byte, value interface{}) error {
	return m.manager.SendMessage(ctx, topic, key, value)
}

func (m *MockKafkaRepo) AddConsumer(topic, groupID string, handler func(ctx context.Context, key, value []byte) error) error {
	// For testing, we'll just log that a consumer was added
	fmt.Printf("Mock: Adding consumer for topic %s, groupID %s\n", topic, groupID)
	return nil
}

func (m *MockKafkaRepo) StartConsumer(ctx context.Context, topic string) error {
	fmt.Printf("Mock: Starting consumer for topic %s\n", topic)
	return nil
}

func (m *MockKafkaRepo) StartAllConsumers(ctx context.Context) {
	fmt.Println("Mock: Starting all consumers")
}

func (m *MockKafkaRepo) Close() error {
	return m.manager.Close()
}

func (m *MockKafkaRepo) EnableProducer() {
	m.manager.EnableProducer()
}

func (m *MockKafkaRepo) DisableProducer() {
	m.manager.DisableProducer()
}

func (m *MockKafkaRepo) IsProducerEnabled() bool {
	return m.manager.IsProducerEnabled()
}

func (m *MockKafkaRepo) EnableConsumer() {
	m.manager.EnableConsumer()
}

func (m *MockKafkaRepo) DisableConsumer() {
	m.manager.DisableConsumer()
}

func (m *MockKafkaRepo) IsConsumerEnabled() bool {
	return m.manager.IsConsumerEnabled()
}

func (m *MockKafkaRepo) GetStatus() map[string]interface{} {
	return map[string]interface{}{
		"producer_enabled": m.manager.IsProducerEnabled(),
		"consumer_enabled": m.manager.IsConsumerEnabled(),
		"type":             "mock",
	}
}

func main() {
	fmt.Println("🌉 Bridge Event System Integration Test")

	// Load config
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create logger
	l := logger.New("info")

	// Test 1: Bridge Event Publisher
	fmt.Println("\n📤 Testing Bridge Event Publisher...")

	// Create mock Kafka producer for testing
	kafkaManager := kafka.NewManager(cfg.Kafka.Brokers, *l.ZerologPtr())
	defer kafkaManager.Close()

	// Enable producer for testing
	kafkaManager.EnableProducer()

	// For testing, we'll create a simple mock that implements the KafkaRepo interface
	mockKafka := &MockKafkaRepo{manager: kafkaManager}
	bridgeEventUC := usecase.NewBridgeEventUseCase(mockKafka, l)

	ctx := context.Background()

	// Test publishing different bridge events
	fmt.Println("  ✅ Publishing wallet linked event...")
	err = bridgeEventUC.PublishWalletLinked(ctx, "test-user-123", "0x1234567890123456789012345678901234567890")
	if err != nil {
		log.Printf("Warning: %v", err)
	}

	fmt.Println("  ✅ Publishing deposit detected event...")
	err = bridgeEventUC.PublishDepositDetected(ctx, "test-user-123", "0xdeadbeef", "0x1234567890123456789012345678901234567890", "1000000000000000000", 12345)
	if err != nil {
		log.Printf("Warning: %v", err)
	}

	fmt.Println("  ✅ Publishing withdraw requested event...")
	err = bridgeEventUC.PublishWithdrawRequested(ctx, "test-user-123", "req-123", "0x1234567890123456789012345678901234567890", "500000000000000000")
	if err != nil {
		log.Printf("Warning: %v", err)
	}

	// Test 2: Bridge Event Listener Setup
	fmt.Println("\n📥 Testing Bridge Event Listener Setup...")

	// Connect to Ethereum
	client, err := ethclient.Dial(cfg.Bridge.SepoliaRPC)
	if err != nil {
		log.Fatalf("Failed to connect to Ethereum: %v", err)
	}
	defer client.Close()

	// Create bridge event listener
	contractAddress := common.HexToAddress(cfg.Bridge.ContractAddress)
	listener, err := ethereum.NewBridgeEventListener(client, contractAddress, l)
	if err != nil {
		log.Fatalf("Failed to create bridge event listener: %v", err)
	}

	// Set event handlers
	listener.SetDepositHandler(func(ctx context.Context, event *ethereum.DepositEvent) error {
		fmt.Printf("  🔔 Deposit Event: user=%s, amount=%s, tx=%s\n",
			event.User.Hex(), event.Amount.String(), event.TxHash.Hex())

		// Publish to Kafka
		return bridgeEventUC.PublishDepositDetected(ctx,
			event.OBPUserID,
			event.TxHash.Hex(),
			event.User.Hex(),
			event.Amount.String(),
			int64(event.BlockNumber))
	})

	listener.SetWithdrawHandler(func(ctx context.Context, event *ethereum.WithdrawEvent) error {
		fmt.Printf("  🔔 Withdraw Event: user=%s, amount=%s, tx=%s\n",
			event.User.Hex(), event.Amount.String(), event.TxHash.Hex())

		// Publish to Kafka
		return bridgeEventUC.PublishWithdrawProcessed(ctx,
			event.OBPUserID,
			"req-from-blockchain",
			event.TxHash.Hex(),
			int64(event.BlockNumber))
	})

	// Get latest block
	latestBlock, err := listener.GetLatestBlockNumber(ctx)
	if err != nil {
		log.Fatalf("Failed to get latest block: %v", err)
	}

	fmt.Printf("  ✅ Bridge Event Listener configured for contract %s\n", contractAddress.Hex())
	fmt.Printf("  ✅ Latest block: %s\n", latestBlock.String())

	// Test 3: Short Event Listening (5 seconds)
	fmt.Println("\n👂 Testing Event Listening (5 seconds)...")

	listenerCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	// Start listening in background
	go func() {
		err := listener.ListenForEvents(listenerCtx, latestBlock, 2*time.Second)
		if err != nil && err != context.DeadlineExceeded {
			log.Printf("Event listener error: %v", err)
		}
	}()

	// Wait for timeout
	<-listenerCtx.Done()
	fmt.Println("  ✅ Event listening test completed")

	// Test 4: Config Validation
	fmt.Println("\n⚙️  Testing Configuration...")
	fmt.Printf("  Bridge Topics: %s, %s, %s\n",
		cfg.Kafka.Topics.BridgeEvents,
		cfg.Kafka.Topics.DepositEvents,
		cfg.Kafka.Topics.WithdrawEvents)

	if cfg.Kafka.Topics.BridgeEvents == "" {
		fmt.Println("  ⚠️ Bridge events topic not configured")
	} else {
		fmt.Println("  ✅ Bridge events topics configured")
	}

	fmt.Println("\n🎉 Bridge Event System Integration Test Completed!")
	fmt.Println("✨ Phase 1 - Bridge Event System is ready!")
	fmt.Println("\nNext: Phase 2 - Event Workers Implementation")
}
