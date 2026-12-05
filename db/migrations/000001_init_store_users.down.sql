-- Migrasi 000001 (turun): membatalkan semua yang dibuat oleh file .up.sql.
-- Urutan dibalik dari pembuatannya. Index ikut terhapus otomatis bersama tabelnya.
DROP TABLE IF EXISTS users;
DROP TABLE IF EXISTS store_settings;
