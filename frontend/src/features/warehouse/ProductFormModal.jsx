import { useEffect, useState } from 'react'
import { Package } from 'lucide-react'
import { warehouseApi } from '../../api/warehouse'
import Button from '../../components/Button'
import Input from '../../components/Input'
import Modal from '../../components/Modal'
import { cx } from '../../lib/cx'

const STUDIO_PRESETS = [
  { label: 'Pakaian & Tote', url: '/images/prod-apparel.jpg' },
  { label: 'Kopi & Mug', url: '/images/prod-coffee.jpg' },
  { label: 'Lilin & Botol', url: '/images/prod-home.jpg' },
]

function toFormState(product) {
  if (!product) {
    return {
      sku: '',
      name: '',
      categoryId: '',
      price: '',
      stock: '0',
      minStock: '0',
      imageUrl: '',
      description: '',
      isActive: true,
    }
  }
  return {
    sku: product.sku,
    name: product.name,
    categoryId: product.category_id ? String(product.category_id) : '',
    price: String(product.price),
    stock: String(product.stock),
    minStock: String(product.min_stock),
    imageUrl: product.image_url || '',
    description: product.description || '',
    isActive: product.is_active,
  }
}

export default function ProductFormModal({ open, product, categories, onClose, onSaved }) {
  const isEdit = Boolean(product)
  const [form, setForm] = useState(() => toFormState(product))
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (open) {
      setForm(toFormState(product))
      setError('')
    }
  }, [open, product])

  function updateField(key, value) {
    setForm((prev) => ({ ...prev, [key]: value }))
  }

  async function handleSubmit(e) {
    e.preventDefault()
    setError('')

    const sku = form.sku.trim().toUpperCase()
    const name = form.name.trim()
    const price = Number(form.price)
    const minStock = Number(form.minStock || 0)
    const stock = Number(form.stock || 0)

    if (!sku) return setError('SKU wajib diisi.')
    if (!name) return setError('Nama barang wajib diisi.')
    if (!Number.isInteger(price) || price < 0) return setError('Harga harus berupa bilangan bulat non-negatif.')
    if (!Number.isInteger(minStock) || minStock < 0) return setError('Stok minimum harus berupa bilangan bulat non-negatif.')
    if (!isEdit && (!Number.isInteger(stock) || stock < 0)) {
      return setError('Stok awal harus berupa bilangan bulat non-negatif.')
    }

    const basePayload = {
      category_id: form.categoryId ? Number(form.categoryId) : null,
      sku,
      name,
      description: form.description.trim(),
      price,
      min_stock: minStock,
      image_url: form.imageUrl.trim(),
      is_active: form.isActive,
    }

    setSaving(true)
    try {
      const saved = isEdit
        ? await warehouseApi.updateProduct(product.id, basePayload)
        : await warehouseApi.createProduct({ ...basePayload, stock })
      onSaved(saved, isEdit)
    } catch (err) {
      setError(err.message || 'Gagal menyimpan data barang.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal open={open} onClose={onClose} title={isEdit ? `Ubah Barang: ${product.name}` : 'Tambah Barang Baru'} size="lg">
      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        {error && (
          <p role="alert" className="rounded-input border border-danger bg-danger-soft px-3 py-2 text-sm text-danger">
            {error}
          </p>
        )}

        <div className="grid gap-4 sm:grid-cols-2">
          <Input
            label="SKU"
            placeholder="Misal: KAOS-M-01"
            hint="Huruf kapital otomatis, tanpa spasi."
            value={form.sku}
            onChange={(e) => updateField('sku', e.target.value.toUpperCase())}
            required
          />
          <div className="flex flex-col gap-1.5">
            <label htmlFor="product-category" className="text-sm font-medium text-ink">
              Kategori
            </label>
            <select
              id="product-category"
              value={form.categoryId}
              onChange={(e) => updateField('categoryId', e.target.value)}
              className="h-11 w-full rounded-input border border-border bg-surface-muted px-3 text-base text-ink focus:border-accent"
            >
              <option value="">Tanpa kategori</option>
              {categories.map((cat) => (
                <option key={cat.id} value={cat.id}>
                  {cat.name}
                </option>
              ))}
            </select>
          </div>
        </div>

        <Input
          label="Nama barang"
          placeholder="Misal: Kaos Polos Hitam M"
          value={form.name}
          onChange={(e) => updateField('name', e.target.value)}
          required
        />

        <div className={cx('grid gap-4', isEdit ? 'sm:grid-cols-2' : 'sm:grid-cols-3')}>
          <Input
            label="Harga jual (Rp)"
            type="number"
            min="0"
            step="1"
            value={form.price}
            onChange={(e) => updateField('price', e.target.value)}
            required
          />
          {!isEdit && (
            <Input
              label="Stok awal"
              type="number"
              min="0"
              step="1"
              value={form.stock}
              onChange={(e) => updateField('stock', e.target.value)}
              required
            />
          )}
          <Input
            label="Batas stok minimum"
            type="number"
            min="0"
            step="1"
            hint="Penanda stok menipis."
            value={form.minStock}
            onChange={(e) => updateField('minStock', e.target.value)}
            required
          />
        </div>

        {isEdit && (
          <p className="rounded-input bg-surface-muted px-3 py-2 text-xs text-ink-muted">
            Stok saat ini: <strong className="tabular-nums text-ink">{product.stock}</strong> (dipesan:{' '}
            <strong className="tabular-nums text-ink">{product.reserved}</strong>, tersedia:{' '}
            <strong className="tabular-nums text-ink">{product.available_stock}</strong>). Penambahan dan koreksi stok
            dilakukan lewat tombol Masuk / Koreksi di tabel Gudang.
          </p>
        )}

        <div className="flex flex-col gap-2">
          <div className="flex items-start gap-3">
            <div className="flex size-16 shrink-0 items-center justify-center overflow-hidden rounded-input border border-border bg-surface-muted">
              {form.imageUrl ? (
                <img src={form.imageUrl} alt="Preview produk" className="size-full object-cover" />
              ) : (
                <Package className="size-5 text-ink-muted" aria-hidden="true" />
              )}
            </div>
            <Input
              label="URL gambar produk (opsional)"
              placeholder="https://... atau pilih preset studio"
              value={form.imageUrl}
              onChange={(e) => updateField('imageUrl', e.target.value)}
              className="flex-1"
            />
          </div>
          <div className="flex flex-wrap items-center gap-1.5">
            <span className="text-xs text-ink-muted">Preset foto studio:</span>
            {STUDIO_PRESETS.map((preset) => (
              <button
                key={preset.url}
                type="button"
                onClick={() => updateField('imageUrl', preset.url)}
                className={cx(
                  'rounded-full border px-2.5 py-0.5 text-xs transition-colors',
                  form.imageUrl === preset.url
                    ? 'border-accent bg-accent-soft text-accent'
                    : 'border-border bg-surface-muted text-ink-muted hover:text-ink',
                )}
              >
                {preset.label}
              </button>
            ))}
          </div>
        </div>

        <div className="flex flex-col gap-1.5">
          <label htmlFor="product-desc" className="text-sm font-medium text-ink">
            Deskripsi (opsional)
          </label>
          <textarea
            id="product-desc"
            rows={3}
            value={form.description}
            onChange={(e) => updateField('description', e.target.value)}
            placeholder="Catatan bahan, ukuran, atau detail singkat untuk pembeli..."
            className="w-full rounded-input border border-border bg-surface-muted p-3 text-sm text-ink placeholder:text-ink-muted focus:border-accent"
          />
        </div>

        <label className="flex cursor-pointer items-center gap-2.5 text-sm text-ink">
          <input
            type="checkbox"
            checked={form.isActive}
            onChange={(e) => updateField('isActive', e.target.checked)}
            className="size-4 accent-accent"
          />
          Tampilkan di katalog toko (barang aktif)
        </label>

        <div className="flex items-center justify-end gap-2 border-t border-border pt-4">
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Batal
          </Button>
          <Button type="submit" loading={saving}>
            {isEdit ? 'Simpan perubahan' : 'Simpan barang'}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
