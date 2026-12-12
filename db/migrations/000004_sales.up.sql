-- Tabel transaksi kasir langsung di toko (POS).

CREATE TABLE sales (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    invoice_number TEXT        NOT NULL,
    cashier_id     BIGINT      NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
    payment_method TEXT        NOT NULL CHECK (payment_method IN ('cash', 'qris', 'transfer')),
    total_amount   BIGINT      NOT NULL CHECK (total_amount >= 0),
    paid_amount    BIGINT      NOT NULL CHECK (paid_amount >= 0),
    change_amount  BIGINT      NOT NULL CHECK (change_amount >= 0),
    note           TEXT        NOT NULL DEFAULT '',
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX sales_invoice_number_key ON sales (invoice_number);
CREATE INDEX sales_created_idx ON sales (created_at DESC, id DESC);

CREATE TABLE sale_items (
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    sale_id      BIGINT NOT NULL REFERENCES sales(id) ON DELETE CASCADE,
    product_id   BIGINT NOT NULL REFERENCES products(id) ON DELETE RESTRICT,
    product_name TEXT   NOT NULL,
    sku          TEXT   NOT NULL,
    unit_price   BIGINT NOT NULL CHECK (unit_price >= 0),
    qty          INTEGER NOT NULL CHECK (qty > 0),
    subtotal     BIGINT NOT NULL CHECK (subtotal >= 0)
);

CREATE INDEX sale_items_sale_idx ON sale_items (sale_id);
CREATE INDEX sale_items_product_idx ON sale_items (product_id);
