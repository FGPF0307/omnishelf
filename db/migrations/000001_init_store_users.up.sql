CREATE TABLE store_settings (
    id                   SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    name                 TEXT        NOT NULL,
    address              TEXT        NOT NULL DEFAULT '',
    phone                TEXT        NOT NULL DEFAULT '',
    open_hours           TEXT        NOT NULL DEFAULT '',
    bank_name            TEXT        NOT NULL DEFAULT '',
    bank_account_number  TEXT        NOT NULL DEFAULT '',
    bank_account_name    TEXT        NOT NULL DEFAULT '',
    qris_image_path      TEXT        NOT NULL DEFAULT '',
    order_expiry_hours   INTEGER     NOT NULL DEFAULT 6 CHECK (order_expiry_hours > 0),
    setup_completed      BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE users (
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role           TEXT        NOT NULL CHECK (role IN ('admin', 'customer')),
    name           TEXT        NOT NULL,
    email          TEXT        NOT NULL,
    phone          TEXT        NOT NULL DEFAULT '',
    password_hash  TEXT        NOT NULL,
    is_active      BOOLEAN     NOT NULL DEFAULT TRUE,
    last_login_at  TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));
