import { useEffect, useState } from 'react'
import { adminOpsApi } from '../../api/adminOps'
import Button from '../../components/Button'
import Input from '../../components/Input'
import Modal from '../../components/Modal'

export default function StockModal({ open, mode, product, onClose, onSaved }) {
  const isAdjust = mode === 'adjust'
  const [value, setValue] = useState('')
  const [note, setNote] = useState('')
  const [error, setError] = useState('')
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    if (open && product) {
      setValue(isAdjust ? String(product.stock) : '1')
      setNote('')
      setError('')
    }
  }, [open, mode, product, isAdjust])

  if (!product) return null

  async function handleSubmit(e) {
    e.preventDefault()
    setError('')
    const num = Number(value)
    if (!Number.isInteger(num) || (isAdjust ? num < 0 : num <= 0)) {
      return setError(isAdjust ? 'Stok baru harus bilangan bulat >= 0.' : 'Jumlah masuk minimal 1.')
    }
    if (isAdjust && !note.trim()) {
      return setError('Alasan koreksi stok wajib diisi.')
    }

    setSaving(true)
    try {
      if (isAdjust) {
        await adminOpsApi.stockAdjust({ product_id: product.id, new_stock: num, note: note.trim() })
      } else {
        await adminOpsApi.stockIn({ product_id: product.id, qty: num, note: note.trim() })
      }
      onSaved()
    } catch (err) {
      setError(err.message || 'Gagal memperbarui stok.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      open={open}
      onClose={onClose}
      title={isAdjust ? `Koreksi Stok: ${product.name}` : `Barang Masuk: ${product.name}`}
      size="sm"
    >
      <form onSubmit={handleSubmit} className="flex flex-col gap-4">
        <p className="rounded-input bg-surface-muted px-3 py-2 text-xs text-ink-muted">
          Stok fisik saat ini: <strong className="tabular-nums text-ink">{product.stock}</strong> • Dipesan:{' '}
          <strong className="tabular-nums text-ink">{product.reserved}</strong>
        </p>

        {error && (
          <p role="alert" className="rounded-input border border-danger bg-danger-soft px-3 py-2 text-sm text-danger">
            {error}
          </p>
        )}

        <Input
          label={isAdjust ? 'Stok fisik hasil hitung ulang' : 'Jumlah barang masuk'}
          type="number"
          min={isAdjust ? '0' : '1'}
          step="1"
          value={value}
          onChange={(e) => setValue(e.target.value)}
          required
        />

        <Input
          label={isAdjust ? 'Alasan koreksi (wajib)' : 'Catatan (opsional)'}
          placeholder={isAdjust ? 'Misal: Stock opname bulanan / barang rusak' : 'Misal: Restok dari supplier'}
          value={note}
          onChange={(e) => setNote(e.target.value)}
          required={isAdjust}
        />

        <div className="flex justify-end gap-2 border-t border-border pt-4">
          <Button variant="secondary" onClick={onClose} disabled={saving}>
            Batal
          </Button>
          <Button type="submit" loading={saving}>
            {isAdjust ? 'Simpan koreksi' : 'Tambah stok'}
          </Button>
        </div>
      </form>
    </Modal>
  )
}
