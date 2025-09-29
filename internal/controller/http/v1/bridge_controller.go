package v1

import (
	"net/http"
	"strconv"

	"github.com/OpenBankingVN/BRIDGE-API/internal/controller/http/v1/request"
	"github.com/OpenBankingVN/BRIDGE-API/internal/controller/http/v1/response"
	"github.com/OpenBankingVN/BRIDGE-API/internal/repo/persistent/models"
	"github.com/OpenBankingVN/BRIDGE-API/internal/usecase"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type bridgeRoutes struct {
	bridgeUseCase usecase.BridgeUseCase
	validator     *validator.Validate
}

func newBridgeRoutes(handler *gin.RouterGroup, bridgeUseCase usecase.BridgeUseCase, validator *validator.Validate) {
	r := &bridgeRoutes{
		bridgeUseCase: bridgeUseCase,
		validator:     validator,
	}

	h := handler.Group("/bridge")
	{
		h.POST("/link-wallet", r.linkWallet)
		h.POST("/unlink-wallet", r.unlinkWallet)
		h.GET("/wallet/:user_id", r.getWallet)
		h.GET("/deposits/:user_id", r.getUserDeposits)
		h.GET("/withdrawals/:user_id", r.getUserWithdrawals)
		h.GET("/deposits", r.getAllDeposits)
		h.GET("/withdrawals", r.getAllWithdrawals)
		h.GET("/stats", r.getBridgeStats)
		h.GET("/reconcile", r.reconcileBalances)
	}
}

// linkWallet godoc
// @Summary Link user wallet with Ethereum address
// @Description Link a user account with an Ethereum wallet address for Bridge functionality
// @Tags Bridge
// @Accept json
// @Produce json
// @Param request body request.LinkWalletRequest true "Link wallet request"
// @Success 200 {object} response.WalletLinkResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/link-wallet [post]
func (r *bridgeRoutes) linkWallet(c *gin.Context) {
	var req request.LinkWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "Invalid request format: " + err.Error(),
		})
		return
	}

	if err := r.validator.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "Validation failed: " + err.Error(),
		})
		return
	}

	// Create wallet link model
	walletLinkModel := models.WalletLinkModel{
		UserID:     req.UserID,
		EthAddress: req.EthAddress,
		IsActive:   true,
	}

	walletLink, err := r.bridgeUseCase.LinkWallet(c.Request.Context(), walletLinkModel)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{
			Error: "Failed to link wallet: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.ToWalletLinkResponse(walletLink))
}

// unlinkWallet godoc
// @Summary Unlink user wallet
// @Description Deactivate the link between user account and Ethereum wallet
// @Tags Bridge
// @Accept json
// @Produce json
// @Param request body request.UnlinkWalletRequest true "Unlink wallet request"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/unlink-wallet [post]
func (r *bridgeRoutes) unlinkWallet(c *gin.Context) {
	var req request.UnlinkWalletRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "Invalid request format: " + err.Error(),
		})
		return
	}

	if err := r.validator.Struct(req); err != nil {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "Validation failed: " + err.Error(),
		})
		return
	}

	err := r.bridgeUseCase.UnlinkWallet(c.Request.Context(), req.UserID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{
			Error: "Failed to unlink wallet: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.Success{
		Message: "Wallet unlinked successfully",
	})
}

// getWallet godoc
// @Summary Get user wallet information
// @Description Get the linked Ethereum wallet address for a specific user
// @Tags Bridge
// @Produce json
// @Param user_id path string true "User ID (UUID format)"
// @Success 200 {object} response.WalletLinkResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 404 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/wallet/{user_id} [get]
func (r *bridgeRoutes) getWallet(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "User ID is required",
		})
		return
	}

	walletLink, err := r.bridgeUseCase.GetUserWallet(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, response.ErrorResponse{
			Error: "Wallet not found: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.ToWalletLinkResponse(walletLink))
}

// getUserDeposits godoc
// @Summary Get user deposits
// @Description Get all deposit transactions for a specific user
// @Tags Bridge
// @Produce json
// @Param user_id path string true "User ID (UUID format)"
// @Success 200 {array} response.DepositResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/deposits/{user_id} [get]
func (r *bridgeRoutes) getUserDeposits(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "User ID is required",
		})
		return
	}

	deposits, err := r.bridgeUseCase.GetUserDeposits(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{
			Error: "Failed to get user deposits: " + err.Error(),
		})
		return
	}

	depositResponses := make([]response.DepositResponse, 0, len(deposits))
	for _, deposit := range deposits {
		depositResponses = append(depositResponses, response.ToDepositResponse(deposit))
	}

	c.JSON(http.StatusOK, depositResponses)
}

// getUserWithdrawals godoc
// @Summary Get user withdrawals
// @Description Get all withdrawal transactions for a specific user
// @Tags Bridge
// @Produce json
// @Param user_id path string true "User ID (UUID format)"
// @Success 200 {array} response.WithdrawResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/withdrawals/{user_id} [get]
func (r *bridgeRoutes) getUserWithdrawals(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		c.JSON(http.StatusBadRequest, response.ErrorResponse{
			Error: "User ID is required",
		})
		return
	}

	withdrawals, err := r.bridgeUseCase.GetUserWithdrawals(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{
			Error: "Failed to get user withdrawals: " + err.Error(),
		})
		return
	}

	withdrawalResponses := make([]response.WithdrawResponse, 0, len(withdrawals))
	for _, withdrawal := range withdrawals {
		withdrawalResponses = append(withdrawalResponses, response.ToWithdrawResponse(withdrawal))
	}

	c.JSON(http.StatusOK, withdrawalResponses)
}

// getAllDeposits godoc
// @Summary Get all deposits
// @Description Get all deposit transactions with pagination
// @Tags Bridge
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 10, max: 100)"
// @Success 200 {array} response.DepositResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/deposits [get]
func (r *bridgeRoutes) getAllDeposits(c *gin.Context) {
	page := 1
	limit := 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	offset := (page - 1) * limit

	deposits, err := r.bridgeUseCase.GetAllDeposits(c.Request.Context(), offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{
			Error: "Failed to get deposits: " + err.Error(),
		})
		return
	}

	depositResponses := make([]response.DepositResponse, 0, len(deposits))
	for _, deposit := range deposits {
		depositResponses = append(depositResponses, response.ToDepositResponse(deposit))
	}

	c.JSON(http.StatusOK, depositResponses)
}

// getAllWithdrawals godoc
// @Summary Get all withdrawals
// @Description Get all withdrawal transactions with pagination
// @Tags Bridge
// @Produce json
// @Param page query int false "Page number (default: 1)"
// @Param limit query int false "Items per page (default: 10, max: 100)"
// @Success 200 {array} response.WithdrawResponse
// @Failure 400 {object} response.ErrorResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/withdrawals [get]
func (r *bridgeRoutes) getAllWithdrawals(c *gin.Context) {
	page := 1
	limit := 10

	if pageStr := c.Query("page"); pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr := c.Query("limit"); limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	offset := (page - 1) * limit

	withdrawals, err := r.bridgeUseCase.GetAllWithdrawals(c.Request.Context(), offset, limit)
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{
			Error: "Failed to get withdrawals: " + err.Error(),
		})
		return
	}

	withdrawalResponses := make([]response.WithdrawResponse, 0, len(withdrawals))
	for _, withdrawal := range withdrawals {
		withdrawalResponses = append(withdrawalResponses, response.ToWithdrawResponse(withdrawal))
	}

	c.JSON(http.StatusOK, withdrawalResponses)
}

// getBridgeStats godoc
// @Summary Get bridge statistics
// @Description Get overall bridge system statistics including balances and transaction counts
// @Tags Bridge
// @Produce json
// @Success 200 {object} response.BridgeStatsResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/stats [get]
func (r *bridgeRoutes) getBridgeStats(c *gin.Context) {
	stats, err := r.bridgeUseCase.GetBridgeStats(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{
			Error: "Failed to get bridge stats: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// reconcileBalances godoc
// @Summary Manual reconciliation trigger
// @Description Manually trigger balance reconciliation between ETH and OBP
// @Tags Bridge
// @Produce json
// @Success 200 {object} response.SuccessResponse
// @Failure 500 {object} response.ErrorResponse
// @Router /v1/bridge/reconcile [get]
func (r *bridgeRoutes) reconcileBalances(c *gin.Context) {
	err := r.bridgeUseCase.TriggerReconciliation(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, response.ErrorResponse{
			Error: "Failed to trigger reconciliation: " + err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response.Success{
		Message: "Reconciliation triggered successfully",
	})
}
