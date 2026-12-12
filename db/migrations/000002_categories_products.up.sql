-- Tabel kategori barang dan daftar produk untuk Gudang dan Storefront.

CREATE TABLE categories (
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       TEXT        NOT NULL,
    slug       TEXT        NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX categories_name_lower_key ON categories (lower(name));
CREATE UNIQUE INDEX categories_slug_key ON categories (slug);

CREATE TABLE products (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    category_id BIGINT      REFERENCES categories(id) ON DELETE RESTRICT,
    sku         TEXT        NOT NULL,
    name        TEXT        NOT NULL,
    description TEXT        NOT NULL DEFAULT '',
    price       BIGINT      NOT NULL CHECK (price >= 0),
    stock       INTEGER     NOT NULL DEFAULT 0 CHECK (stock >= 0),
    reserved    INTEGER     NOT NULL DEFAULT 0 CHECK (reserved >= 0),
    min_stock   INTEGER     NOT NULL DEFAULT 0 CHECK (min_stock >= 0),
    image_url   TEXT        NOT NULL DEFAULT '',
    is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT products_reserved_lte_stock CHECK (reserved <= stock)
);

CREATE UNIQUE INDEX products_sku_lower_key ON products (lower(sku));
CREATE INDEX products_category_id_idx ON products (category_id);
CREATE INDEX products_active_idx ON products (is_active, id);
