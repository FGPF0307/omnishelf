import { Minus, Plus, Receipt, Trash2 } from 'lucide-react'
import Button from '../../components/Button'
import Card from '../../components/Card'
import Input from '../../components/Input'
import { formatRupiah } from '../../lib/format'

const METHODS = [
  { id: 'cash', label: 'Tunai' },
  { id: 'qris', label: 'QRIS' },
  { id: 'transfer', label: 'Transfer' },
]

export default function PosCartPanel({
  cart,
  totalAmount,
  paymentMethod,
  paidAmount,
  changeAmount,
  note,
  submitting,
  onClear,
  onUpdateQty,
  onMethodChange,
  onPaidChange,
  onNoteChange,
  onSubmit,
}) {
  return (
    <Card className="flex flex-col gap-4">
      <div className="flex items-center justify-between">
        <h2 className="flex items-center gap-2 text-base font-semibold text-ink">
          <Receipt className="size-4 text-accent" aria-hidden="true" />
          Struk Transaksi
        </h2>
        {cart.length > 0 && (
          <Button size="sm" variant="ghost" onClick={onClear}>
            Kosongkan
          </Button>
        )}
      </div>

      {cart.length === 0 ? (
        <p className="py-10 text-center text-sm text-ink-muted">Klik barang di sebelah kiri untuk menambahkan ke struk.</p>
      ) : (
        <div className="flex flex-col gap-2.5">
          {cart.map(({ product, qty }) => (
            <div key={product.id} className="flex items-center justify-between gap-2 border-b border-border pb-2 text-sm">
              <div className="min-w-0 flex-1">
                <p className="truncate font-medium text-ink">{product.name}</p>
                <p className="text-xs text-ink-muted tabular-nums">{formatRupiah(product.price)}</p>
              </div>
              <div className="inline-flex items-center rounded-input border border-border bg-surface-muted">
                <button type="button" onClick={() => onUpdateQty(product.id, qty - 1)} className="px-2 py-1 text-ink" aria-label="Kurangi">
                  <Minus className="size-3" />
                </button>
                <span className="px-2 text-xs font-semibold tabular-nums">{qty}</span>
                <button type="button" onClick={() => onUpdateQty(product.id, qty + 1)} className="px-2 py-1 text-ink" aria-label="Tambah">
                  <Plus className="size-3" />
                </button>
              </div>
              <span className="w-24 text-right font-medium tabular-nums">{formatRupiah(product.price * qty)}</span>
              <button type="button" onClick={() => onUpdateQty(product.id, 0)} className="p-1 text-danger" aria-label="Hapus item">
                <Trash2 className="size-4" />
              </button>
            </div>
          ))}
        </div>
      )}

      <form onSubmit={onSubmit} className="mt-auto flex flex-col gap-3 border-t border-border pt-4">
        <div className="flex items-center justify-between text-base font-semibold">
          <span>Total</span>
          <span className="tabular-nums">{formatRupiah(totalAmount)}</span>
        </div>

        <div className="grid grid-cols-3 gap-2">
          {METHODS.map((m) => (
            <button
              key={m.id}
              type="button"
              onClick={() => onMethodChange(m.id)}
              className={`rounded-input border py-2 text-xs font-medium transition-colors ${
                paymentMethod === m.id
                  ? 'border-accent bg-accent-soft text-accent'
                  : 'border-border bg-surface text-ink-muted hover:text-ink'
              }`}
            >
              {m.label}
            </button>
          ))}
        </div>

        {paymentMethod === 'cash' && (
          <div className="flex flex-col gap-2">
            <Input
              label="Uang diterima (Rp)"
              type="number"
              min={totalAmount}
              value={paidAmount}
              onChange={(e) => onPaidChange(e.target.value)}
              placeholder={String(totalAmount)}
              required
            />
            {totalAmount > 0 && (
              <div className="flex flex-wrap gap-1.5">
                {[
                  { label: 'Uang pas', val: totalAmount },
                  { label: 'Rp 50rb', val: 50000 },
                  { label: 'Rp 100rb', val: 100000 },
                  { label: 'Rp 200rb', val: 200000 },
                ]
                  .filter((x) => x.val >= totalAmount)
                  .map((preset) => (
                    <button
                      key={preset.label}
                      type="button"
                      onClick={() => onPaidChange(String(preset.val))}
                      className="rounded-full border border-border bg-surface-muted px-2.5 py-1 text-xs font-medium text-ink hover:border-accent"
                    >
                      {preset.label}
                    </button>
                  ))}
              </div>
            )}
            <p className="text-right text-xs text-ink-muted tabular-nums">
              Kembalian: <strong className="text-ink">{formatRupiah(changeAmount)}</strong>
            </p>
          </div>
        )}

        <Input label="Catatan (opsional)" value={note} onChange={(e) => onNoteChange(e.target.value)} placeholder="Catatan singkat..." />

        <Button type="submit" size="lg" loading={submitting} disabled={cart.length === 0}>
          Bayar &amp; Selesaikan
        </Button>
      </form>
    </Card>
  )
}
