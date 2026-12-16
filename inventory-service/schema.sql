CREATE TABLE IF NOT EXISTS inventory (
    product_id BIGINT PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    quantity INT NOT NULL CHECK (quantity >= 0),
    reserved INT NOT NULL DEFAULT 0 CHECK (reserved >= 0 AND reserved <= quantity),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO inventory (product_id, name, quantity, reserved)
VALUES
    (100, 'Mechanical Keyboard', 50, 0),
    (101, 'Wireless Mouse', 25, 0)
ON CONFLICT (product_id) DO NOTHING;