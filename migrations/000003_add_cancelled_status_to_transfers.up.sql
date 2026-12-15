ALTER TABLE transfers ADD COLUMN cancelled_at TIMESTAMP;

ALTER TABLE transfers DROP CONSTRAINT transfers_status_check;
ALTER TABLE transfers ADD CONSTRAINT transfers_status_check
    CHECK (status IN ('PENDING', 'APPROVED', 'REJECTED', 'CANCELLED'));

ALTER TABLE transfers DROP CONSTRAINT valid_transfer_status;
ALTER TABLE transfers ADD CONSTRAINT valid_transfer_status CHECK (
    (status = 'APPROVED'  AND approved_at  IS NOT NULL AND rejected_at IS NULL AND cancelled_at IS NULL)
 OR (status = 'REJECTED'  AND rejected_at  IS NOT NULL AND approved_at IS NULL AND cancelled_at IS NULL)
 OR (status = 'CANCELLED' AND cancelled_at IS NOT NULL AND approved_at IS NULL AND rejected_at IS NULL)
 OR (status = 'PENDING'   AND approved_at IS NULL AND rejected_at IS NULL AND cancelled_at IS NULL)
);