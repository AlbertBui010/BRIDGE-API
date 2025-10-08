package ethereum

import (
	"context"
	"fmt"
	"math/big"
	"strings"

	"github.com/OpenBankingVN/BRIDGE-API/config"
	"github.com/OpenBankingVN/BRIDGE-API/contracts"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// BridgeClient handles interactions with the Bridge contract
type BridgeClient struct {
	client         *ethclient.Client
	bridgeContract *contracts.Bridge
	tokenContract  *contracts.BankVNToken
	auth           *bind.TransactOpts
	bridgeAddress  common.Address
	tokenAddress   common.Address
	cfg            *config.Config
	logger         logger.Interface
}

// NewBridgeClient creates a new bridge client
func NewBridgeClient(cfg *config.Config, logger logger.Interface) (*BridgeClient, error) {
	// Connect to Ethereum client
	client, err := ethclient.Dial(cfg.Bridge.SepoliaRPC)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum client: %w", err)
	}

	// Parse bridge contract address
	if cfg.Bridge.ContractAddress == "" {
		return nil, fmt.Errorf("bridge contract address not configured")
	}
	bridgeAddress := common.HexToAddress(cfg.Bridge.ContractAddress)

	// Create bridge contract instance
	bridgeContract, err := contracts.NewBridge(bridgeAddress, client)
	if err != nil {
		return nil, fmt.Errorf("failed to instantiate bridge contract: %w", err)
	}

	// Get token address from bridge contract
	tokenAddr, err := bridgeContract.BankToken(&bind.CallOpts{})
	if err != nil {
		return nil, fmt.Errorf("failed to get token address from bridge: %w", err)
	}

	// Create token contract instance
	tokenContract, err := contracts.NewBankVNToken(tokenAddr, client)
	if err != nil {
		return nil, fmt.Errorf("failed to instantiate token contract: %w", err)
	}

	// Parse private key
	if cfg.Bridge.BridgePrivateKey == "" {
		return nil, fmt.Errorf("bridge private key not configured")
	}

	privateKeyStr := cfg.Bridge.BridgePrivateKey
	// Remove 0x prefix if present
	if strings.HasPrefix(privateKeyStr, "0x") {
		privateKeyStr = privateKeyStr[2:]
	}

	privateKey, err := crypto.HexToECDSA(privateKeyStr)
	if err != nil {
		return nil, fmt.Errorf("failed to load private key: %w", err)
	}

	// Get chain ID
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get chain ID: %w", err)
	}

	// Create authenticated transactor
	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		return nil, fmt.Errorf("failed to create transactor: %w", err)
	}

	// Set gas price and limit
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		logger.Warn("Failed to get gas price, using default: %v", err)
		gasPrice = big.NewInt(20000000000) // 20 gwei
	}

	auth.GasPrice = gasPrice
	auth.GasLimit = cfg.Bridge.GasLimit
	if auth.GasLimit == 0 {
		auth.GasLimit = 300000 // Default gas limit
	}

	return &BridgeClient{
		client:         client,
		bridgeContract: bridgeContract,
		tokenContract:  tokenContract,
		auth:           auth,
		bridgeAddress:  bridgeAddress,
		tokenAddress:   tokenAddr,
		cfg:            cfg,
		logger:         logger,
	}, nil
}

// Deposit calls the bridge deposit function
func (c *BridgeClient) Deposit(ctx context.Context, amount *big.Int, obpUserId string) (string, error) {
	c.logger.Info("Depositing %s tokens for OBP user %s", amount.String(), obpUserId)

	// Check if amount is positive
	if amount.Sign() <= 0 {
		return "", fmt.Errorf("amount must be positive")
	}

	// Execute deposit transaction
	tx, err := c.bridgeContract.Deposit(c.auth, amount, obpUserId)
	if err != nil {
		return "", fmt.Errorf("failed to deposit: %w", err)
	}

	c.logger.Info("Deposit transaction sent: %s", tx.Hash().Hex())
	return tx.Hash().Hex(), nil
}

// Withdraw calls the bridge withdraw function
func (c *BridgeClient) Withdraw(ctx context.Context, to common.Address, amount *big.Int, obpUserId string) (string, error) {
	c.logger.Info("Withdrawing %s tokens to %s for OBP user %s", amount.String(), to.Hex(), obpUserId)

	// Check if amount is positive
	if amount.Sign() <= 0 {
		return "", fmt.Errorf("amount must be positive")
	}

	// Execute withdrawal transaction
	tx, err := c.bridgeContract.Withdraw(c.auth, to, amount, obpUserId)
	if err != nil {
		return "", fmt.Errorf("failed to withdraw: %w", err)
	}

	c.logger.Info("Withdrawal transaction sent: %s", tx.Hash().Hex())
	return tx.Hash().Hex(), nil
}

// GetTokenAddress returns the token contract address
func (c *BridgeClient) GetTokenAddress(ctx context.Context) (string, error) {
	return c.tokenAddress.Hex(), nil
}

// GetTokenBalance gets token balance for an address
func (c *BridgeClient) GetTokenBalance(ctx context.Context, address string) (*big.Int, error) {
	addr := common.HexToAddress(address)

	balance, err := c.tokenContract.BalanceOf(&bind.CallOpts{Context: ctx}, addr)
	if err != nil {
		return nil, fmt.Errorf("failed to get token balance: %w", err)
	}

	return balance, nil
}

// GetTokenInfo gets basic token information
func (c *BridgeClient) GetTokenInfo(ctx context.Context) (name, symbol string, decimals uint8, err error) {
	// Get name
	name, err = c.tokenContract.Name(&bind.CallOpts{Context: ctx})
	if err != nil {
		return "", "", 0, fmt.Errorf("failed to get token name: %w", err)
	}

	// Get symbol
	symbol, err = c.tokenContract.Symbol(&bind.CallOpts{Context: ctx})
	if err != nil {
		return "", "", 0, fmt.Errorf("failed to get token symbol: %w", err)
	}

	// Get decimals
	decimals, err = c.tokenContract.Decimals(&bind.CallOpts{Context: ctx})
	if err != nil {
		return "", "", 0, fmt.Errorf("failed to get token decimals: %w", err)
	}

	return name, symbol, decimals, nil
}

// GetBridgeOwner gets the owner of the bridge contract
func (c *BridgeClient) GetBridgeOwner(ctx context.Context) (string, error) {
	owner, err := c.bridgeContract.Owner(&bind.CallOpts{Context: ctx})
	if err != nil {
		return "", fmt.Errorf("failed to get bridge owner: %w", err)
	}

	return owner.Hex(), nil
}

// WaitForTransaction waits for a transaction to be mined
func (c *BridgeClient) WaitForTransaction(ctx context.Context, txHash string) error {
	hash := common.HexToHash(txHash)

	// Poll for transaction receipt
	receipt, err := c.client.TransactionReceipt(ctx, hash)
	if err != nil {
		return fmt.Errorf("failed to get transaction receipt: %w", err)
	}

	if receipt.Status != 1 {
		return fmt.Errorf("transaction failed with status: %d", receipt.Status)
	}

	c.logger.Info("Transaction %s mined successfully in block %d", txHash, receipt.BlockNumber.Uint64())
	return nil
}

// Close closes the Ethereum client connection
func (c *BridgeClient) Close() {
	if c.client != nil {
		c.client.Close()
	}
}
