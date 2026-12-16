-- +goose Up
CREATE TABLE businesses (
    id UUID PRIMARY KEY DEFAULT uuidv7(),
    name TEXT NOT NULL,
    comment TEXT NOT NULL DEFAULT '',
    city TEXT NOT NULL,
    street TEXT NOT NULL,
    building_number TEXT NOT NULL,
    apartment_number TEXT NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- +goose Down

DROP TABLE businesses;
