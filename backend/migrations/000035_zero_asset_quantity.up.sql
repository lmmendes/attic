ALTER TABLE assets
    DROP CONSTRAINT assets_quantity_check,
    ADD CONSTRAINT assets_quantity_check CHECK (quantity >= 0);
