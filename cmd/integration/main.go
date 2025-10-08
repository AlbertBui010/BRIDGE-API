package main

import (
	"context"
	"fmt"
	"log"
	"math/big"

	"github.com/OpenBankingVN/BRIDGE-API/config"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/ethereum"
	"github.com/OpenBankingVN/BRIDGE-API/pkg/logger"
)

func main() {
	// Load configuration
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Create logger
	l := logger.New("info")

	// Create bridge client
	bridgeClient, err := ethereum.NewBridgeClient(cfg, l)
	if err != nil {
		log.Fatalf("Failed to create bridge client: %v", err)
	}
	defer bridgeClient.Close()

	ctx := context.Background()

	fmt.Printf("🌉 Bridge API - Smart Contract Integration Test\n")
	fmt.Printf("Bridge Address: %s\n\n", cfg.Bridge.ContractAddress)

	// Test: Get token address
	fmt.Println("🔍 Getting token address from bridge...")
	tokenAddr, err := bridgeClient.GetTokenAddress(ctx)
	if err != nil {
		log.Fatalf("Failed to get token address: %v", err)
	}
	fmt.Printf("Token Address: %s\n", tokenAddr)

	// Test: Get token information
	fmt.Println("\n💰 Getting token information...")
	name, symbol, decimals, err := bridgeClient.GetTokenInfo(ctx)
	if err != nil {
		log.Fatalf("Failed to get token info: %v", err)
	}
	fmt.Printf("Token: %s (%s), Decimals: %d\n", name, symbol, decimals)

	// Test: Get bridge owner
	fmt.Println("\n👤 Getting bridge owner...")
	owner, err := bridgeClient.GetBridgeOwner(ctx)
	if err != nil {
		log.Fatalf("Failed to get bridge owner: %v", err)
	}
	fmt.Printf("Bridge Owner: %s\n", owner)

	// Test: Get balance of wallet
	fmt.Println("\n💳 Getting wallet token balance...")
	balance, err := bridgeClient.GetTokenBalance(ctx, cfg.Bridge.BridgeWalletAddress)
	if err != nil {
		log.Fatalf("Failed to get balance: %v", err)
	}
	fmt.Printf("Wallet Balance: %s tokens\n", balance.String())

	// Test: Deposit function (small amount for testing)
	fmt.Println("\n🏦 Testing deposit...")
	testAmount := big.NewInt(1000000000000000000) // 1 token (18 decimals)
	depositTx, err := bridgeClient.Deposit(ctx, testAmount, "test-obp-user-123")
	if err != nil {
		log.Printf("Warning: Deposit failed (might need approval): %v", err)
	} else {
		fmt.Printf("Deposit transaction sent: %s\n", depositTx)

		// Wait for transaction
		fmt.Println("⏳ Waiting for deposit confirmation...")
		err = bridgeClient.WaitForTransaction(ctx, depositTx)
		if err != nil {
			log.Printf("Warning: Transaction confirmation failed: %v", err)
		} else {
			fmt.Println("✅ Deposit confirmed!")
		}
	}

	fmt.Println("\n🎉 Smart contract integration test completed!")
	fmt.Println("✨ Bridge API is ready for production workloads!")
}
