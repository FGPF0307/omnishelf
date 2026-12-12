-- Tabel pesanan online, item pesanan, bukti pembayaran, dan kode pengambilan.

CREATE TABLE orders (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_number  TEXT        NOT NULL,
    customer_id   BIGINT      NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    status        TEXT        NOT NULL CHECK (status IN (
        'waiting_payment',
        'waiting_confirmation',
        'ready_for_pickup',
        'completed',
        'rejected',
        'cancelled',
        'expired'
    )),
    total_amount  BIGINT      NOT NULL CHECK (total_amount >= 0),
    note          TEXT        NOT NULL DEFAULT '',
    reject_reason TEXT        NOT NULL DEFAULT '',
    expires_at    TIMESTAMPTZ NOT NULL,
    confirmed_at  TIMESTAMPTZ,
    completed_at  TIMESTAMPTZ,
    cancelled_at  TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX orders_order_number_key ON orders (order_number);
CREATE INDEX orders_customer_idx ON orders (customer_id, created_at DESC, id DESC);
CREATE INDEX orders_status_expires_idx ON orders (status, expires_at);

CREATE TABLE order_items (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id     BIGINT  NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    product_id   BIGINT  NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    product_name TEXT    NOT NULL,
    sku          TEXT    NOT NULL,
    unit_price   BIGINT  NOT NULL CHECK (unit_price >= 0),
    qty          INTEGER NOT NULL CHECK (qty > 0),
    subtotal     BIGINT  NOT NULL CHECK (subtotal >= 0)
);

CREATE INDEX order_items_order_idx ON order_items (order_id);

CREATE TABLE payment_proofs (
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id      BIGINT      NOT NULL REFERENCES orders(id) ON DELETE CASCADE,
    file_path     TEXT        NOT NULL,
    original_name TEXT        NOT NULL DEFAULT '',
    mime_type     TEXT        NOT NULL DEFAULT '',
    size_bytes    BIGINT      NOT NULL DEFAULT 0,
    sender_name   TEXT        NOT NULL DEFAULT '',
    note          TEXT        NOT NULL DEFAULT '',
    uploaded_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX payment_proofs_order_idx ON payment_proofs (order_id, uploaded_at DESC, id DESC);

CREATE TABLE pickup_codes (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    order_id    BIGINT      NOT NULL UNIQUE REFERENCES orders(id) ON DELETE CASCADE,
    code        TEXT        NOT NULL,
    redeemed_at TIMESTAMPTZ,
    redeemed_by BIGINT      REFERENCES users(id) ON DELETE SET NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX pickup_codes_code_key ON pickup_codes (upper(code));
