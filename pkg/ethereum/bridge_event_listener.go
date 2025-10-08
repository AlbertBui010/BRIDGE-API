package ethereum

import (
	"context"
	"fmt"
	"math/big"
	"strings"
	"time"

	"github.com/OpenBankingVN/BRIDGE-API/contracts"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

// BridgeEventListener listens to Bridge contract events
type BridgeEventListener struct {
	client          *ethclient.Client
	bridgeContract  *contracts.Bridge
	contractAddress common.Address
	contractABI     abi.ABI
	logger          logger.Interface

	// Event handlers
	onDeposited func(ctx context.Context, event *DepositEvent) error
	onWithdrawn func(ctx context.Context, event *WithdrawEvent) error
}

// DepositEvent represents a Deposited event from Bridge contract
type DepositEvent struct {
	User        common.Address `json:"user"`
	Amount      *big.Int       `json:"amount"`
	OBPUserID   string         `json:"obp_user_id"`
	TxHash      common.Hash    `json:"tx_hash"`
	BlockNumber uint64         `json:"block_number"`
	LogIndex    uint           `json:"log_index"`
}

// WithdrawEvent represents a Withdrawn event from Bridge contract
type WithdrawEvent struct {
	User        common.Address `json:"user"`
	Amount      *big.Int       `json:"amount"`
	OBPUserID   string         `json:"obp_user_id"`
	TxHash      common.Hash    `json:"tx_hash"`
	BlockNumber uint64         `json:"block_number"`
	LogIndex    uint           `json:"log_index"`
}

// NewBridgeEventListener creates a new bridge event listener
func NewBridgeEventListener(client *ethclient.Client, contractAddress common.Address, logger logger.Interface) (*BridgeEventListener, error) {
	// Create Bridge contract instance
	bridgeContract, err := contracts.NewBridge(contractAddress, client)
	if err != nil {
		return nil, fmt.Errorf("failed to create bridge contract instance: %w", err)
	}

	// Parse Bridge ABI
	contractABI, err := abi.JSON(strings.NewReader(contracts.BridgeMetaData.ABI))
	if err != nil {
		return nil, fmt.Errorf("failed to parse bridge ABI: %w", err)
	}

	return &BridgeEventListener{
		client:          client,
		bridgeContract:  bridgeContract,
		contractAddress: contractAddress,
		contractABI:     contractABI,
		logger:          logger,
	}, nil
}

// SetDepositHandler sets the deposit event handler
func (b *BridgeEventListener) SetDepositHandler(handler func(ctx context.Context, event *DepositEvent) error) {
	b.onDeposited = handler
}

// SetWithdrawHandler sets the withdraw event handler
func (b *BridgeEventListener) SetWithdrawHandler(handler func(ctx context.Context, event *WithdrawEvent) error) {
	b.onWithdrawn = handler
}

// ListenForEvents starts listening for bridge contract events using polling
func (b *BridgeEventListener) ListenForEvents(ctx context.Context, fromBlock *big.Int, pollInterval time.Duration) error {
	b.logger.Info("Starting Bridge event listener from block %s", fromBlock.String())

	// Get current block number
	currentBlock, err := b.client.BlockNumber(ctx)
	if err != nil {
		return fmt.Errorf("failed to get current block number: %w", err)
	}

	// Start from specified block or current block
	var startBlock *big.Int
	if fromBlock != nil && fromBlock.Uint64() < currentBlock {
		startBlock = fromBlock
	} else {
		startBlock = big.NewInt(int64(currentBlock))
	}

	ticker := time.NewTicker(pollInterval)
	defer ticker.Stop()

	lastProcessedBlock := startBlock

	for {
		select {
		case <-ctx.Done():
			b.logger.Info("Bridge event listener stopped")
			return ctx.Err()

		case <-ticker.C:
			// Get current block number
			currentBlock, err := b.client.BlockNumber(ctx)
			if err != nil {
				b.logger.Error("Failed to get current block number: %v", err)
				continue
			}

			toBlock := big.NewInt(int64(currentBlock))

			// Skip if no new blocks
			if toBlock.Cmp(lastProcessedBlock) <= 0 {
				continue
			}

			// Process events from last processed block to current block
			err = b.processEvents(ctx, lastProcessedBlock, toBlock)
			if err != nil {
				b.logger.Error("Failed to process events: %v", err)
				continue
			}

			lastProcessedBlock = toBlock
		}
	}
}

// processEvents processes events in the given block range
func (b *BridgeEventListener) processEvents(ctx context.Context, fromBlock, toBlock *big.Int) error {
	b.logger.Debug("Processing Bridge events from block %s to %s", fromBlock.String(), toBlock.String())

	// Create filter query for all Bridge events
	query := ethereum.FilterQuery{
		FromBlock: fromBlock,
		ToBlock:   toBlock,
		Addresses: []common.Address{b.contractAddress},
	}

	// Get logs
	logs, err := b.client.FilterLogs(ctx, query)
	if err != nil {
		return fmt.Errorf("failed to filter logs: %w", err)
	}

	// Process each log
	for _, vLog := range logs {
		err := b.processLog(ctx, vLog)
		if err != nil {
			b.logger.Error("Failed to process log: %v", err)
			continue
		}
	}

	if len(logs) > 0 {
		b.logger.Info("Processed %d Bridge events from block %s to %s", len(logs), fromBlock.String(), toBlock.String())
	}

	return nil
}

// processLog processes a single log entry
func (b *BridgeEventListener) processLog(ctx context.Context, vLog types.Log) error {
	// Parse the event based on topic
	switch vLog.Topics[0] {
	case b.contractABI.Events["Deposited"].ID:
		return b.processDepositedEvent(ctx, vLog)
	case b.contractABI.Events["Withdrawn"].ID:
		return b.processWithdrawnEvent(ctx, vLog)
	default:
		// Unknown event, skip
		b.logger.Debug("Unknown event topic: %s", vLog.Topics[0].Hex())
		return nil
	}
}

// processDepositedEvent processes a Deposited event
func (b *BridgeEventListener) processDepositedEvent(ctx context.Context, vLog types.Log) error {
	// Parse the event data
	event := struct {
		User      common.Address
		Amount    *big.Int
		OBPUserID string
	}{}

	err := b.contractABI.UnpackIntoInterface(&event, "Deposited", vLog.Data)
	if err != nil {
		return fmt.Errorf("failed to unpack Deposited event: %w", err)
	}

	// Create deposit event
	depositEvent := &DepositEvent{
		User:        event.User,
		Amount:      event.Amount,
		OBPUserID:   event.OBPUserID,
		TxHash:      vLog.TxHash,
		BlockNumber: vLog.BlockNumber,
		LogIndex:    vLog.Index,
	}

	// Call handler if set
	if b.onDeposited != nil {
		return b.onDeposited(ctx, depositEvent)
	}

	b.logger.Info("Deposited event: user=%s, amount=%s, obp_user=%s, tx=%s",
		event.User.Hex(), event.Amount.String(), event.OBPUserID, vLog.TxHash.Hex())

	return nil
}

// processWithdrawnEvent processes a Withdrawn event
func (b *BridgeEventListener) processWithdrawnEvent(ctx context.Context, vLog types.Log) error {
	// Parse the event data
	event := struct {
		User      common.Address
		Amount    *big.Int
		OBPUserID string
	}{}

	err := b.contractABI.UnpackIntoInterface(&event, "Withdrawn", vLog.Data)
	if err != nil {
		return fmt.Errorf("failed to unpack Withdrawn event: %w", err)
	}

	// Create withdraw event
	withdrawEvent := &WithdrawEvent{
		User:        event.User,
		Amount:      event.Amount,
		OBPUserID:   event.OBPUserID,
		TxHash:      vLog.TxHash,
		BlockNumber: vLog.BlockNumber,
		LogIndex:    vLog.Index,
	}

	// Call handler if set
	if b.onWithdrawn != nil {
		return b.onWithdrawn(ctx, withdrawEvent)
	}

	b.logger.Info("Withdrawn event: user=%s, amount=%s, obp_user=%s, tx=%s",
		event.User.Hex(), event.Amount.String(), event.OBPUserID, vLog.TxHash.Hex())

	return nil
}

// GetLatestBlockNumber returns the latest block number
func (b *BridgeEventListener) GetLatestBlockNumber(ctx context.Context) (*big.Int, error) {
	blockNumber, err := b.client.BlockNumber(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get block number: %w", err)
	}
	return big.NewInt(int64(blockNumber)), nil
}
