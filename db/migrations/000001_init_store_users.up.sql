-- Migrasi 000001 (naik): tabel pertama, store_settings dan users.
-- Migrasi = file SQL berurutan yang mengubah struktur database selangkah demi selangkah.
-- Pasangannya (.down.sql) membatalkan perubahan ini, supaya bisa naik-turun dengan aman.

-- ===== store_settings: pengaturan toko, HANYA SATU BARIS =====
CREATE TABLE store_settings (
    -- id dikunci selalu 1 lewat CHECK di bawah. Jadi tabel ini mustahil punya 2 baris,
    -- sesuai keputusan "satu instalasi = satu toko".
    id                   SMALLINT PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    name                 TEXT        NOT NULL,
    address              TEXT        NOT NULL DEFAULT '',
    phone                TEXT        NOT NULL DEFAULT '',
    open_hours           TEXT        NOT NULL DEFAULT '',
    -- Data rekening untuk halaman bayar pelanggan.
    bank_name            TEXT        NOT NULL DEFAULT '',
    bank_account_number  TEXT        NOT NULL DEFAULT '',
    bank_account_name    TEXT        NOT NULL DEFAULT '',
    -- Hanya menyimpan LOKASI file gambar QRIS, bukan gambarnya.
    qris_image_path      TEXT        NOT NULL DEFAULT '',
    -- Batas bayar pesanan online, dalam jam (bawaan 6). Harus lebih dari 0.
    order_expiry_hours   INTEGER     NOT NULL DEFAULT 6 CHECK (order_expiry_hours > 0),
    -- Penanda wizard setup sudah selesai; setelah true, /setup terkunci.
    setup_completed      BOOLEAN     NOT NULL DEFAULT FALSE,
    -- TIMESTAMPTZ = waktu lengkap dengan zona waktu (aturan proyek untuk semua waktu).
    created_at           TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ===== users: admin dan pelanggan dalam SATU tabel, dibedakan kolom role =====
CREATE TABLE users (
    -- IDENTITY = nomor urut otomatis (1, 2, 3, ...). BIGINT agar tidak pernah kehabisan nomor.
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    -- Hanya dua nilai yang diizinkan. Peran "cashier" baru ditambah di tahap 2.
    role           TEXT        NOT NULL CHECK (role IN ('admin', 'customer')),
    name           TEXT        NOT NULL,
    email          TEXT        NOT NULL,
    phone          TEXT        NOT NULL DEFAULT '',
    -- Yang disimpan HASH bcrypt, bukan password asli. Password asli tidak pernah masuk database.
    password_hash  TEXT        NOT NULL,
    -- Akun dinonaktifkan (bukan dihapus) agar riwayat transaksinya tetap utuh.
    is_active      BOOLEAN     NOT NULL DEFAULT TRUE,
    last_login_at  TIMESTAMPTZ,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Email harus unik TANPA peduli huruf besar/kecil: "Budi@x.com" dan "budi@x.com"
-- dianggap orang yang sama. Index pada lower(email) menjaga itu di level database,
-- sehingga tetap aman walau ada dua request daftar yang datang bersamaan.
CREATE UNIQUE INDEX users_email_lower_key ON users (lower(email));
