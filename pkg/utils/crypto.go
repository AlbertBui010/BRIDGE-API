package utils

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/shopspring/decimal"
)

const (
	// WeiPerEth represents the number of Wei in 1 Ether
	WeiPerEth = 1000000000000000000 // 1e18
)

// WeiToEth converts Wei (as string) to ETH (as string)
// Wei is the smallest denomination of Ether (1 ETH = 1e18 Wei)
func WeiToEth(wei string) (string, error) {
	if wei == "" || wei == "0" {
		return "0", nil
	}

	// Parse Wei as big integer
	weiBig, ok := new(big.Int).SetString(wei, 10)
	if !ok {
		return "", fmt.Errorf("invalid wei amount: %s", wei)
	}

	// Convert to decimal for precise calculation
	weiDecimal := decimal.NewFromBigInt(weiBig, 0)
	ethPerWei := decimal.NewFromInt(WeiPerEth)

	// Divide Wei by 1e18 to get ETH
	ethAmount := weiDecimal.Div(ethPerWei)

	return ethAmount.String(), nil
}

// EthToWei converts ETH (as string) to Wei (as string)
// Returns Wei as string to handle large numbers
func EthToWei(eth string) (string, error) {
	if eth == "" || eth == "0" {
		return "0", nil
	}

	// Parse ETH amount as decimal
	ethDecimal, err := decimal.NewFromString(eth)
	if err != nil {
		return "", fmt.Errorf("invalid eth amount: %s, error: %w", eth, err)
	}

	// Multiply by 1e18 to get Wei
	weiPerEth := decimal.NewFromInt(WeiPerEth)
	weiDecimal := ethDecimal.Mul(weiPerEth)

	// Convert to big int to ensure it's a whole number
	weiBigInt := weiDecimal.BigInt()

	return weiBigInt.String(), nil
}

// FormatEthAmount formats ETH amount for display (limits decimal places)
func FormatEthAmount(ethAmount string, decimalPlaces int) (string, error) {
	if ethAmount == "" || ethAmount == "0" {
		return "0", nil
	}

	ethDecimal, err := decimal.NewFromString(ethAmount)
	if err != nil {
		return "", fmt.Errorf("invalid eth amount: %s, error: %w", ethAmount, err)
	}

	return ethDecimal.StringFixed(int32(decimalPlaces)), nil
}

// ValidateEthereumAddress validates if a string is a valid Ethereum address
func ValidateEthereumAddress(address string) bool {
	// Basic validation: starts with 0x and has 40 hex characters
	if len(address) != 42 {
		return false
	}

	if !strings.HasPrefix(address, "0x") {
		return false
	}

	// Check if remaining characters are valid hex
	hex := address[2:]
	for _, char := range hex {
		if !isHexChar(char) {
			return false
		}
	}

	return true
}

// isHexChar checks if a character is a valid hexadecimal character
func isHexChar(char rune) bool {
	return (char >= '0' && char <= '9') ||
		(char >= 'a' && char <= 'f') ||
		(char >= 'A' && char <= 'F')
}

// ParseWeiAmount parses and validates a Wei amount string
func ParseWeiAmount(amount string) (*big.Int, error) {
	if amount == "" {
		return big.NewInt(0), nil
	}

	weiBig, ok := new(big.Int).SetString(amount, 10)
	if !ok {
		return nil, fmt.Errorf("invalid wei amount: %s", amount)
	}

	// Check if amount is negative
	if weiBig.Sign() < 0 {
		return nil, fmt.Errorf("wei amount cannot be negative: %s", amount)
	}

	return weiBig, nil
}

// CompareWeiAmounts compares two Wei amounts
// Returns: -1 if a < b, 0 if a == b, 1 if a > b
func CompareWeiAmounts(a, b string) (int, error) {
	aBig, err := ParseWeiAmount(a)
	if err != nil {
		return 0, fmt.Errorf("invalid amount a: %w", err)
	}

	bBig, err := ParseWeiAmount(b)
	if err != nil {
		return 0, fmt.Errorf("invalid amount b: %w", err)
	}

	return aBig.Cmp(bBig), nil
}

// AddWeiAmounts adds two Wei amounts
func AddWeiAmounts(a, b string) (string, error) {
	aBig, err := ParseWeiAmount(a)
	if err != nil {
		return "", fmt.Errorf("invalid amount a: %w", err)
	}

	bBig, err := ParseWeiAmount(b)
	if err != nil {
		return "", fmt.Errorf("invalid amount b: %w", err)
	}

	result := new(big.Int).Add(aBig, bBig)
	return result.String(), nil
}

// SubtractWeiAmounts subtracts b from a (a - b)
func SubtractWeiAmounts(a, b string) (string, error) {
	aBig, err := ParseWeiAmount(a)
	if err != nil {
		return "", fmt.Errorf("invalid amount a: %w", err)
	}

	bBig, err := ParseWeiAmount(b)
	if err != nil {
		return "", fmt.Errorf("invalid amount b: %w", err)
	}

	result := new(big.Int).Sub(aBig, bBig)

	// Check if result is negative
	if result.Sign() < 0 {
		return "", fmt.Errorf("result would be negative: %s - %s", a, b)
	}

	return result.String(), nil
}
