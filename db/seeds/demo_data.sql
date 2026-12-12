-- Data contoh kategori dan barang untuk mengisi katalog toko dengan cepat.

INSERT INTO categories (name, slug) VALUES
    ('Pakaian & Tekstil', 'pakaian-tekstil'),
    ('Minuman & Kopi', 'minuman-kopi'),
    ('Rumah Tangga', 'rumah-tangga'),
    ('Aksesoris Harian', 'aksesoris-harian')
ON CONFLICT (lower(name)) DO NOTHING;

INSERT INTO products (category_id, sku, name, description, price, stock, min_stock, image_url, is_active)
SELECT c.id, v.sku, v.name, v.description, v.price, v.stock, v.min_stock, v.image_url, TRUE
FROM (
    VALUES
        ('Pakaian & Tekstil', 'KAOS-SAGE-M', 'Kaos Katun Combed Sage M', 'Kaos harian bahan katun combed 30s yang lembut, jatuh rapi, dan nyaman dipakai sepanjang hari.', 79000, 24, 5, '/images/prod-apparel.jpg'),
        ('Pakaian & Tekstil', 'TOTE-LINEN-01', 'Tote Bag Linen Natural', 'Tas jinjing kanvas linen tebal untuk membawa kebutuhan kerja maupun belanja harian.', 115000, 15, 4, '/images/prod-apparel.jpg'),
        ('Minuman & Kopi', 'KOPI-GAYO-250', 'Biji Kopi Arabika Gayo 250g', 'Sangrai medium dengan karakter cokelat manis, karamel, dan buah tropis.', 85000, 18, 5, '/images/prod-coffee.jpg'),
        ('Rumah Tangga', 'MUG-KERAMIK-01', 'Mug Keramik Glasir Gading', 'Mug stoneware buatan tangan berkapasitas 300 ml dengan glasir matte hangat.', 68000, 12, 3, '/images/prod-coffee.jpg'),
        ('Rumah Tangga', 'LILIN-CEDAR-01', 'Lilin Aromaterapi Cedarwood', 'Lilin kedelai alami dengan aroma kayu cedar dan vanila lembut untuk ruang kerja atau kamar.', 95000, 10, 3, '/images/prod-home.jpg'),
        ('Aksesoris Harian', 'BOTOL-AMBER-500', 'Botol Kaca Amber 500 ml', 'Botol isi ulang berbahan kaca amber tebal yang menjaga kualitas cairan di dalamnya.', 54000, 20, 5, '/images/prod-home.jpg')
) AS v(cat_name, sku, name, description, price, stock, min_stock, image_url)
JOIN categories c ON lower(c.name) = lower(v.cat_name)
ON CONFLICT (lower(sku)) DO UPDATE
SET image_url = EXCLUDED.image_url
WHERE products.image_url = '';
