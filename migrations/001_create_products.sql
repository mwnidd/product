CREATE TABLE IF NOT EXISTS products (
    id UUID PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT NULL,
    sale_price DOUBLE PRECISION NULL,
    price DOUBLE PRECISION NOT NULL CHECK (price > 0),
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);
