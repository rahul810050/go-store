-- +goose Up
CREATE INDEX idx_products_name_trgm
ON products
USING GIN (name gin_trgm_ops);

-- +goose Down
DROP INDEX IF EXISTS idx_products_name_trgm;