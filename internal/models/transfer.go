package models

import "time"

type TransferStatus string

const (
	TransferPending   TransferStatus = "PENDING"
	TransferApproved  TransferStatus = "APPROVED"
	TransferRejected  TransferStatus = "REJECTED"
	TransferCancelled TransferStatus = "CANCELLED"
)

type Transfer struct {
	ID             int64          `json:"id" db:"id"`
	Amount         int64          `json:"amount" db:"amount"`
	Description    *string        `json:"description,omitempty" db:"description"`
	Status         TransferStatus `json:"status" db:"status"`
	CreatedAt      time.Time      `json:"created_at" db:"created_at"`
	ApprovedAt     *time.Time     `json:"approved_at,omitempty" db:"approved_at"`
	RejectedAt     *time.Time     `json:"rejected_at,omitempty" db:"rejected_at"`
	CancelledAt    *time.Time     `json:"cancelled_at,omitempty" db:"cancelled_at"`
	VaultOrigID    int64          `json:"vault_orig_id" db:"vault_orig_id"`
	VaultDestID    int64          `json:"vault_dest_id" db:"vault_dest_id"`
	SenderUserID   int64          `json:"sender_user_id" db:"sender_user_id"`
	ReceiverUserID *int64         `json:"receiver_user_id,omitempty" db:"receiver_user_id"`
}

type CreateTransferParams struct {
	Amount       int64
	Description  *string
	VaultOrigID  int64
	VaultDestID  int64
	SenderUserID int64
}

type CancelTransferParams struct {
	TransferID int64
	UserID     int64
}

type ResolveTransferParams struct {
	TransferID       int64
	ReceiverUserID   int64
	AmountCategoryID *int32
}

type CreateTransferInput struct {
	Amount      int64   `json:"amount" binding:"required"`
	Description *string `json:"description"`
	VaultOrigID int64   `json:"vault_orig_id" binding:"required"`
	VaultDestID int64   `json:"vault_dest_id" binding:"required"`
}

type ResolveTransferInput struct {
	AmountCategoryID *int32 `json:"amount_category_id"`
}
