package repository

import (
	"cash-control/internal/models"
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func CreateTransfer(pool *pgxpool.Pool, params models.CreateTransferParams) (*models.Transfer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var query string = `
			INSERT INTO transfers (amount, description, vault_orig_id, vault_dest_id,
    		sender_user_id) 
			VALUES ($1, $2, $3, $4, $5)
			RETURNING id, amount, description, status, created_at,
          		approved_at, rejected_at, cancelled_at,
          		vault_orig_id, vault_dest_id, sender_user_id, receiver_user_id`
	var transfer models.Transfer
	err := pool.QueryRow(ctx, query, params.Amount, params.Description, params.VaultOrigID, params.VaultDestID,
		params.SenderUserID).Scan(
		&transfer.ID,
		&transfer.Amount,
		&transfer.Description,
		&transfer.Status,
		&transfer.CreatedAt,
		&transfer.ApprovedAt,
		&transfer.RejectedAt,
		&transfer.CancelledAt,
		&transfer.VaultOrigID,
		&transfer.VaultDestID,
		&transfer.SenderUserID,
		&transfer.ReceiverUserID,
	)

	if err != nil {
		return nil, err
	}

	return &transfer, nil
}

func CancelTransfer(
	pool *pgxpool.Pool,
	params models.CancelTransferParams,
) (*models.Transfer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
        UPDATE transfers
        SET status = 'CANCELLED',
            cancelled_at = CURRENT_TIMESTAMP
        WHERE id = $1 AND sender_user_id = $2
          AND status = 'PENDING'
        RETURNING id, amount, description, status, created_at,
            approved_at, rejected_at, cancelled_at,
            vault_orig_id, vault_dest_id,
            sender_user_id, receiver_user_id
    `

	var transfer models.Transfer

	err := pool.QueryRow(
		ctx,
		query,
		params.TransferID,
		params.UserID,
	).Scan(
		&transfer.ID,
		&transfer.Amount,
		&transfer.Description,
		&transfer.Status,
		&transfer.CreatedAt,
		&transfer.ApprovedAt,
		&transfer.RejectedAt,
		&transfer.CancelledAt,
		&transfer.VaultOrigID,
		&transfer.VaultDestID,
		&transfer.SenderUserID,
		&transfer.ReceiverUserID,
	)

	if err != nil {
		return nil, err
	}

	return &transfer, nil
}

//Get transfer of a vault by the status (approved = tr with mv)

func RejectTransfer(
	pool *pgxpool.Pool,
	params models.ResolveTransferParams,
) (*models.Transfer, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Lock transfer
	var transfer models.Transfer

	transferQuery := `
        SELECT id, amount, description, status, created_at,
            approved_at, rejected_at, cancelled_at,
            vault_orig_id, vault_dest_id,
            sender_user_id, receiver_user_id
        FROM transfers
        WHERE id = $1
        FOR UPDATE
    `

	err = tx.QueryRow(
		ctx,
		transferQuery,
		params.TransferID,
	).Scan(
		&transfer.ID,
		&transfer.Amount,
		&transfer.Description,
		&transfer.Status,
		&transfer.CreatedAt,
		&transfer.ApprovedAt,
		&transfer.RejectedAt,
		&transfer.CancelledAt,
		&transfer.VaultOrigID,
		&transfer.VaultDestID,
		&transfer.SenderUserID,
		&transfer.ReceiverUserID,
	)

	if err != nil {
		return nil, err
	}

	// 2. Validate transfer status
	if transfer.Status != models.TransferPending {
		return nil, fmt.Errorf("transfer is not pending")
	}

	// 3. Verify receiver access to destination vault
	var hasAccess bool

	accessQuery := `
        SELECT EXISTS(
            SELECT 1
            FROM vaultaccess
            WHERE user_id = $1
              AND vault_id = $2
        )
    `

	err = tx.QueryRow(
		ctx,
		accessQuery,
		params.ReceiverUserID,
		transfer.VaultDestID,
	).Scan(&hasAccess)

	if err != nil {
		return nil, err
	}

	if !hasAccess {
		return nil, fmt.Errorf(
			"user does not have access to destination vault",
		)
	}

	// 4. Reject transfer
	rejectQuery := `
        UPDATE transfers
        SET status = 'REJECTED',
            rejected_at = CURRENT_TIMESTAMP,
            receiver_user_id = $2
        WHERE id = $1
        RETURNING id, amount, description, status, created_at,
            approved_at, rejected_at, cancelled_at,
            vault_orig_id, vault_dest_id,
            sender_user_id, receiver_user_id
    `

	err = tx.QueryRow(
		ctx,
		rejectQuery,
		transfer.ID,
		params.ReceiverUserID,
	).Scan(
		&transfer.ID,
		&transfer.Amount,
		&transfer.Description,
		&transfer.Status,
		&transfer.CreatedAt,
		&transfer.ApprovedAt,
		&transfer.RejectedAt,
		&transfer.CancelledAt,
		&transfer.VaultOrigID,
		&transfer.VaultDestID,
		&transfer.SenderUserID,
		&transfer.ReceiverUserID,
	)

	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &transfer, nil
}

func ApproveTransfer(
	pool *pgxpool.Pool,
	params models.ResolveTransferParams,
) (*models.Transfer, error) {
	if params.AmountCategoryID == nil {
		return nil, fmt.Errorf("amount category ID is required")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	tx, err := pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// 1. Lock transfer
	var transfer models.Transfer

	transferQuery := `
        SELECT id, amount, description, status, created_at,
            approved_at, rejected_at, cancelled_at,
            vault_orig_id, vault_dest_id,
            sender_user_id, receiver_user_id
        FROM transfers
        WHERE id = $1
        FOR UPDATE
    `

	err = tx.QueryRow(ctx, transferQuery, params.TransferID).Scan(
		&transfer.ID,
		&transfer.Amount,
		&transfer.Description,
		&transfer.Status,
		&transfer.CreatedAt,
		&transfer.ApprovedAt,
		&transfer.RejectedAt,
		&transfer.CancelledAt,
		&transfer.VaultOrigID,
		&transfer.VaultDestID,
		&transfer.SenderUserID,
		&transfer.ReceiverUserID,
	)

	if err != nil {
		return nil, err
	}

	if transfer.Status != models.TransferPending {
		return nil, fmt.Errorf("transfer is not pending")
	}

	if transfer.Amount <= 0 {
		return nil, fmt.Errorf("transfer amount must be positive")
	}

	if transfer.VaultOrigID == transfer.VaultDestID {
		return nil, fmt.Errorf("origin and destination vaults cannot be the same")
	}

	// 2. Verify receiver access to destination vault
	var hasAccess bool

	accessQuery := `
		SELECT EXISTS(
			SELECT 1
			FROM vaultaccess
			WHERE user_id = $1
			AND vault_id = $2
		)
	`

	err = tx.QueryRow(
		ctx,
		accessQuery,
		params.ReceiverUserID,
		transfer.VaultDestID,
	).Scan(&hasAccess)

	if err != nil {
		return nil, err
	}

	if !hasAccess {
		return nil, fmt.Errorf("user does not have access to destination vault")
	}

	// 3. Lock both vaults in ascending ID order
	var originBalance int64
	var originStoreID, destinationStoreID int64

	vaultQuery := `
        SELECT id, store_id, balance
        FROM vaults
        WHERE id = $1 OR id = $2
        ORDER BY id
        FOR UPDATE
    `

	rows, err := tx.Query(
		ctx,
		vaultQuery,
		transfer.VaultOrigID,
		transfer.VaultDestID,
	)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var vaultID, storeID, balance int64

		if err := rows.Scan(&vaultID, &storeID, &balance); err != nil {
			rows.Close()
			return nil, err
		}

		switch vaultID {
		case transfer.VaultOrigID:
			originBalance = balance
			originStoreID = storeID
		case transfer.VaultDestID:
			destinationStoreID = storeID
		}
	}

	err = rows.Err()
	rows.Close()

	if err != nil {
		return nil, err
	}

	if originStoreID == 0 || destinationStoreID == 0 {
		return nil, fmt.Errorf("origin or destination vault not found")
	}

	if transfer.Amount > originBalance {
		return nil, fmt.Errorf(
			"insufficient balance: requested %d, available %d",
			transfer.Amount,
			originBalance,
		)
	}

	// 4. Create outgoing movement
	outgoingQuery := `
        INSERT INTO movements (
            detail,
            amount,
            amount_category_id,
            vault_id,
            user_id,
            transfer_id
        )
        VALUES ($1, $2, $3, $4, $5, $6)
    `

	outgoingDetail := fmt.Sprintf(
		"Transfer to vault %d",
		transfer.VaultDestID,
	)

	_, err = tx.Exec(
		ctx,
		outgoingQuery,
		outgoingDetail,
		-transfer.Amount,
		*params.AmountCategoryID,
		transfer.VaultOrigID,
		transfer.SenderUserID,
		transfer.ID,
	)
	if err != nil {
		return nil, err
	}

	// 5. Create incoming movement
	incomingDetail := fmt.Sprintf(
		"Transfer from vault %d",
		transfer.VaultOrigID,
	)

	_, err = tx.Exec(
		ctx,
		outgoingQuery,
		incomingDetail,
		transfer.Amount,
		*params.AmountCategoryID,
		transfer.VaultDestID,
		params.ReceiverUserID,
		transfer.ID,
	)
	if err != nil {
		return nil, err
	}

	// 6. Update vault balances
	updateVaultQuery := `
        UPDATE vaults
        SET balance = balance + $1
        WHERE id = $2
    `

	_, err = tx.Exec(
		ctx,
		updateVaultQuery,
		-transfer.Amount,
		transfer.VaultOrigID,
	)
	if err != nil {
		return nil, err
	}

	_, err = tx.Exec(
		ctx,
		updateVaultQuery,
		transfer.Amount,
		transfer.VaultDestID,
	)
	if err != nil {
		return nil, err
	}

	// 7. Update store balances
	updateStoreQuery := `
        UPDATE stores
        SET balance = balance + $1
        WHERE id = $2
    `

	if originStoreID != destinationStoreID {
		_, err = tx.Exec(
			ctx,
			updateStoreQuery,
			-transfer.Amount,
			originStoreID,
		)
		if err != nil {
			return nil, err
		}

		_, err = tx.Exec(
			ctx,
			updateStoreQuery,
			transfer.Amount,
			destinationStoreID,
		)
		if err != nil {
			return nil, err
		}
	}

	// 8. Approve transfer
	approveQuery := `
        UPDATE transfers
        SET status = 'APPROVED',
            approved_at = CURRENT_TIMESTAMP,
            receiver_user_id = $2
        WHERE id = $1
        RETURNING id, amount, description, status, created_at,
            approved_at, rejected_at, cancelled_at,
            vault_orig_id, vault_dest_id,
            sender_user_id, receiver_user_id
    `

	err = tx.QueryRow(
		ctx,
		approveQuery,
		transfer.ID,
		params.ReceiverUserID,
	).Scan(
		&transfer.ID,
		&transfer.Amount,
		&transfer.Description,
		&transfer.Status,
		&transfer.CreatedAt,
		&transfer.ApprovedAt,
		&transfer.RejectedAt,
		&transfer.CancelledAt,
		&transfer.VaultOrigID,
		&transfer.VaultDestID,
		&transfer.SenderUserID,
		&transfer.ReceiverUserID,
	)

	if err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &transfer, nil
}

func GetTransfersByVault(
	pool *pgxpool.Pool,
	vaultID int64,
	status *models.TransferStatus,
) ([]models.Transfer, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	query := `
        SELECT
            id,
            amount,
            description,
            status,
            created_at,
            approved_at,
            rejected_at,
            cancelled_at,
            vault_orig_id,
            vault_dest_id,
            sender_user_id,
            receiver_user_id
        FROM transfers
        WHERE (
            vault_orig_id = $1
            OR vault_dest_id = $1
        )
        AND ($2::TEXT IS NULL OR status = $2)
        ORDER BY created_at DESC
    `

	var statusValue *string

	if status != nil {
		value := string(*status)
		statusValue = &value
	}

	rows, err := pool.Query(ctx, query, vaultID, statusValue)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	transfers := make([]models.Transfer, 0)

	for rows.Next() {
		var transfer models.Transfer

		err := rows.Scan(
			&transfer.ID,
			&transfer.Amount,
			&transfer.Description,
			&transfer.Status,
			&transfer.CreatedAt,
			&transfer.ApprovedAt,
			&transfer.RejectedAt,
			&transfer.CancelledAt,
			&transfer.VaultOrigID,
			&transfer.VaultDestID,
			&transfer.SenderUserID,
			&transfer.ReceiverUserID,
		)

		if err != nil {
			return nil, err
		}

		transfers = append(transfers, transfer)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return transfers, nil
}
