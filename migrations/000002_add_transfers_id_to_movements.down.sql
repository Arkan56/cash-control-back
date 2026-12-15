DROP INDEX IF EXISTS uq_movements_transfer_vault;

ALTER TABLE movements
    DROP COLUMN IF EXISTS transfer_id;