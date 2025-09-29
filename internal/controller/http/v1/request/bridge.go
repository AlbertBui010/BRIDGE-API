package request

// LinkWalletRequest represents request to link user with ethereum wallet
type LinkWalletRequest struct {
	UserID     string `json:"user_id" binding:"required" example:"f8c990e0-1898-4a7e-93ae-8cea0536077b"`
	EthAddress string `json:"eth_address" binding:"required" example:"0x742d35Cc6634C0532925a3b8D29DB2DB399c3933"`
}

// UnlinkWalletRequest represents request to unlink user wallet
type UnlinkWalletRequest struct {
	UserID string `json:"user_id" binding:"required" example:"f8c990e0-1898-4a7e-93ae-8cea0536077b"`
}

// GetWalletRequest represents request to get wallet by user ID
type GetWalletRequest struct {
	UserID string `json:"user_id" binding:"required" example:"f8c990e0-1898-4a7e-93ae-8cea0536077b"`
}
