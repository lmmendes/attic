BEGIN;

ALTER TABLE assets
    DROP CONSTRAINT assets_quantity_check;

-- Preserve out-of-stock asset records using the legacy default quantity.
UPDATE assets SET quantity = 1 WHERE quantity = 0;

ALTER TABLE assets
    ADD CONSTRAINT assets_quantity_check CHECK (quantity > 0);

COMMIT;
