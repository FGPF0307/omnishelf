-- Riwayat pergerakan stok (append-only, tidak boleh diubah/dihapus).

CREATE TABLE stock_movements (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    product_id     BIGINT      NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    user_id        BIGINT      REFERENCES users(id) ON DELETE SET NULL,
    type           TEXT        NOT NULL CHECK (type IN ('in', 'adjust', 'sale', 'order_confirm')),
    delta          INTEGER     NOT NULL,
    stock_before   INTEGER     NOT NULL CHECK (stock_before >= 0),
    stock_after    INTEGER     NOT NULL CHECK (stock_after >= 0),
    note           TEXT        NOT NULL DEFAULT '',
    reference_type TEXT        NOT NULL DEFAULT '',
    reference_id   BIGINT,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX stock_movements_product_idx ON stock_movements (product_id, created_at DESC, id DESC);
CREATE INDEX stock_movements_created_idx ON stock_movements (created_at DESC, id DESC);
