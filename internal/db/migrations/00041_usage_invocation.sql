-- +goose Up
ALTER TABLE usage_reservations ADD COLUMN invocation_id TEXT;

-- +goose Down
ALTER TABLE usage_reservations DROP COLUMN invocation_id;
