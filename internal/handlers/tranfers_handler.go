package handlers

import (
	"cash-control/internal/models"
	"cash-control/internal/repository"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func getAuthenticatedUserID(c *gin.Context) (int64, bool) {
	userIDFl := c.GetFloat64("user_id")

	userID := int64(userIDFl)

	fmt.Print(userID)

	if userID <= 0 {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "unauthorized",
		})
		return 0, false
	}

	return userID, true
}

func parseTransferID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)

	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid transfer ID",
		})
		return 0, false
	}

	return id, true
}

func respondTransferError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		c.JSON(http.StatusNotFound, gin.H{
			"error": "transfer not found",
		})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
	}
}

func isValidTransferStatus(status models.TransferStatus) bool {
	switch status {
	case models.TransferPending,
		models.TransferApproved,
		models.TransferRejected,
		models.TransferCancelled:
		return true
	default:
		return false
	}
}

func CreateTransferHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := getAuthenticatedUserID(c)
		if !ok {
			return
		}

		var input models.CreateTransferInput

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		// Validate amount
		if input.Amount <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "transfer amount must be greater than zero",
			})
			return
		}

		// Validate vault IDs
		if input.VaultOrigID <= 0 || input.VaultDestID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid vault ID",
			})
			return
		}

		// Prevent transfers to the same vault
		if input.VaultOrigID == input.VaultDestID {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "origin and destination vaults cannot be the same",
			})
			return
		}

		params := models.CreateTransferParams{
			Amount:       input.Amount,
			Description:  input.Description,
			VaultOrigID:  input.VaultOrigID,
			VaultDestID:  input.VaultDestID,
			SenderUserID: userID,
		}

		transfer, err := repository.CreateTransfer(pool, params)
		if err != nil {
			respondTransferError(c, err)
			return
		}

		c.JSON(http.StatusCreated, transfer)
	}
}

func CancelTransferHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := getAuthenticatedUserID(c)
		if !ok {
			return
		}

		transferID, ok := parseTransferID(c)
		if !ok {
			return
		}

		params := models.CancelTransferParams{
			TransferID: transferID,
			UserID:     userID,
		}

		transfer, err := repository.CancelTransfer(pool, params)
		if err != nil {
			respondTransferError(c, err)
			return
		}

		c.JSON(http.StatusOK, transfer)
	}
}

func RejectTransferHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := getAuthenticatedUserID(c)
		if !ok {
			return
		}

		transferID, ok := parseTransferID(c)
		if !ok {
			return
		}

		params := models.ResolveTransferParams{
			TransferID:     transferID,
			ReceiverUserID: userID,
		}

		transfer, err := repository.RejectTransfer(pool, params)
		if err != nil {
			respondTransferError(c, err)
			return
		}

		c.JSON(http.StatusOK, transfer)
	}
}

func ApproveTransferHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, ok := getAuthenticatedUserID(c)
		if !ok {
			return
		}

		transferID, ok := parseTransferID(c)
		if !ok {
			return
		}

		var input models.ResolveTransferInput

		if err := c.ShouldBindJSON(&input); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		if input.AmountCategoryID == nil || *input.AmountCategoryID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "valid amount category ID is required",
			})
			return
		}

		params := models.ResolveTransferParams{
			TransferID:       transferID,
			ReceiverUserID:   userID,
			AmountCategoryID: input.AmountCategoryID,
		}

		transfer, err := repository.ApproveTransfer(pool, params)
		if err != nil {
			respondTransferError(c, err)
			return
		}

		c.JSON(http.StatusOK, transfer)
	}
}

func GetTransfersByVaultIdHandler(pool *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		vaultID, err := strconv.ParseInt(c.Param("vaultId"), 10, 64)

		if err != nil || vaultID <= 0 {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "invalid vault ID",
			})
			return
		}

		var status *models.TransferStatus

		statusQuery := strings.ToUpper(strings.TrimSpace(c.Query("status")))

		if statusQuery != "" {
			parsedStatus := models.TransferStatus(statusQuery)

			if !isValidTransferStatus(parsedStatus) {
				c.JSON(http.StatusBadRequest, gin.H{
					"error": "invalid transfer status",
				})
				return
			}

			status = &parsedStatus
		}

		transfers, err := repository.GetTransfersByVault(
			pool,
			vaultID,
			status,
		)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "internal server error",
			})
			return
		}

		c.JSON(http.StatusOK, transfers)
	}
}
