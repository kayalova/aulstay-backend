-- +goose Up
ALTER TABLE homes ALTER COLUMN price_per_night TYPE decimal(10,2);

-- +goose Down
ALTER TABLE homes ALTER COLUMN price_per_night TYPE decimal(6,2);