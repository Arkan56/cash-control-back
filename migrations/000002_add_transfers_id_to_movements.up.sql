ALTER TABLE movements
    ADD COLUMN transfer_id BIGINT REFERENCES transfers(id);

CREATE UNIQUE INDEX uq_movements_transfer_vault
    ON movements(transfer_id, vault_id)
    WHERE transfer_id IS NOT NULL;