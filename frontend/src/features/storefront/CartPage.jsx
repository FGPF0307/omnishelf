import { useState } from 'react'
import { Link, useNavigate, useOutletContext } from 'react-router-dom'
import { ArrowRight, Minus, Package, Plus, RotateCcw, ShoppingBag, Trash2 } from 'lucide-react'
import { storefrontApi } from '../../api/storefront'
import Button, { buttonClass } from '../../components/Button'
import Card from '../../components/Card'
import { formatRupiah } from '../../lib/format'
import { useAuth } from '../auth/useAuth'
import { useCart } from './CartContext'

export default function CartPage() {
  const { user } = useAuth()
  const { store } = useOutletContext() || {}
  const { items, totalItems, totalAmount, addItem, updateQty, removeItem, clearCart } = useCart()
  const navigate = useNavigate()

  const [note, setNote] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [removedItem, setRemovedItem] = useState(null)

  function handleRemove(entry) {
    setRemovedItem(entry)
    removeItem(entry.product.id)
  }

  function handleUndoRemove() {
    if (!removedItem) return
    addItem(removedItem.product, removedItem.qty)
    setRemovedItem(null)
  }

  async function handleCheckout(e) {
    e.preventDefault()
    if (items.length === 0) return

    if (!user) {
      navigate('/login', { state: { from: '/keranjang' } })
      return
    }

    setError('')
    setSubmitting(true)
    try {
      const created = await storefrontApi.createOrder({
        note: note.trim(),
        items: items.map((it) => ({ product_id: it.product.id, qty: it.qty })),
      })
      clearCart()
      navigate('/pesanan-saya', { state: { createdOrderNumber: created.order_number } })
    } catch (err) {
      setError(err.message || 'Gagal membuat pesanan.')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex flex-col gap-6">
      {removedItem && (
        <div role="status" className="flex flex-wrap items-center justify-between gap-3 rounded-card border border-border bg-surface p-3.5 text-sm shadow-sm">
          <span className="text-ink">
            <strong>{removedItem.product.name}</strong> ({removedItem.qty}) dihapus dari keranjang.
          </span>
          <div className="flex items-center gap-2">
            <Button size="sm" variant="secondary" onClick={handleUndoRemove}>
              <RotateCcw className="size-3.5" aria-hidden="true" />
              Batalkan (Undo)
            </Button>
            <Button size="sm" variant="ghost" onClick={() => setRemovedItem(null)}>
              Tutup
            </Button>
          </div>
        </div>
      )}

      {items.length === 0 ? (
        <Card className="flex flex-col items-center gap-3 py-16 text-center">
          <ShoppingBag className="size-10 text-ink-muted" aria-hidden="true" />
          <h1 className="font-serif text-2xl font-medium text-ink">Keranjang belanjamu masih kosong</h1>
          <p className="max-w-md text-sm text-ink-muted">
            Pilih barang dari katalog untuk mengunci stok dan mengambilnya langsung di toko.
          </p>
          <Link to="/#katalog" className={buttonClass({ className: 'mt-2 rounded-full' })}>
            Jelajahi Katalog
          </Link>
        </Card>
      ) : (
        <>
          <div className="flex flex-wrap items-end justify-between gap-3">
            <div>
              <h1 className="font-serif text-3xl font-medium text-ink">Keranjang Belanja</h1>
              <p className="mt-1 text-sm text-ink-muted">
                Stok akan langsung direservasi selama {store?.order_expiry_hours || 6} jam setelah pesanan dibuat.
              </p>
            </div>
            <div className="flex items-center gap-2 text-xs text-ink-muted">
              <span className="rounded-full bg-accent-soft px-2.5 py-1 font-semibold text-accent">1. Keranjang</span>
              <span aria-hidden="true">→</span>
              <span>2. Bayar &amp; Unggah Bukti</span>
              <span aria-hidden="true">→</span>
              <span>3. Ambil di Toko</span>
            </div>
          </div>

          {error && (
            <div role="alert" className="rounded-card border border-danger bg-danger-soft px-4 py-3 text-sm text-danger">
              {error}
            </div>
          )}

          <div className="grid gap-6 lg:grid-cols-[1.4fr_1fr]">
            <div className="flex flex-col gap-3">
              {items.map(({ product, qty }) => (
                <Card key={product.id} className="flex flex-wrap items-center justify-between gap-4">
                  <div className="flex min-w-0 items-center gap-4">
                    <div className="flex size-16 shrink-0 items-center justify-center overflow-hidden rounded-input border border-border bg-surface-muted">
                      {product.image_url ? (
                        <img src={product.image_url} alt={product.name} className="size-full object-cover" />
                      ) : (
                        <Package className="size-5 text-ink-muted" aria-hidden="true" />
                      )}
                    </div>
                    <div className="min-w-0">
                      <Link to={`/produk/${product.id}`} className="truncate font-medium text-ink hover:text-accent">
                        {product.name}
                      </Link>
                      <p className="text-sm text-ink-muted tabular-nums">{formatRupiah(product.price)} / item</p>
                    </div>
                  </div>

                  <div className="flex items-center gap-4">
                    <div className="inline-flex items-center rounded-full border border-border bg-surface-muted">
                      <button
                        type="button"
                        onClick={() => updateQty(product.id, qty - 1)}
                        className="flex size-8 items-center justify-center text-ink hover:text-accent"
                        aria-label={`Kurangi ${product.name}`}
                      >
                        <Minus className="size-3.5" aria-hidden="true" />
                      </button>
                      <span className="w-8 text-center text-sm font-medium tabular-nums">{qty}</span>
                      <button
                        type="button"
                        disabled={qty >= product.available_stock}
                        onClick={() => updateQty(product.id, qty + 1)}
                        className="flex size-8 items-center justify-center text-ink hover:text-accent disabled:opacity-40"
                        aria-label={`Tambah ${product.name}`}
                      >
                        <Plus className="size-3.5" aria-hidden="true" />
                      </button>
                    </div>

                    <span className="min-w-24 text-right font-semibold text-ink tabular-nums">
                      {formatRupiah(product.price * qty)}
                    </span>

                    <Button
                      size="sm"
                      variant="ghost"
                      onClick={() => handleRemove({ product, qty })}
                      className="text-danger hover:bg-danger-soft"
                      aria-label={`Hapus ${product.name}`}
                    >
                      <Trash2 className="size-4" aria-hidden="true" />
                    </Button>
                  </div>
                </Card>
              ))}
            </div>

            <Card className="flex h-fit flex-col gap-4">
              <h2 className="text-lg font-semibold text-ink">Ringkasan Pesanan</h2>
              <form onSubmit={handleCheckout} className="flex flex-col gap-4">
                <div className="flex flex-col gap-1.5">
                  <label htmlFor="order-note" className="text-sm font-medium text-ink">
                    Catatan untuk toko (opsional)
                  </label>
                  <textarea
                    id="order-note"
                    rows={2}
                    maxLength={300}
                    value={note}
                    onChange={(e) => setNote(e.target.value)}
                    placeholder="Misal: Ambil jam 5 sore..."
                    className="w-full rounded-input border border-border bg-surface-muted p-3 text-sm text-ink placeholder:text-ink-muted focus:border-accent"
                  />
                  <span className="text-right text-[11px] text-ink-muted tabular-nums">{note.length}/300</span>
                </div>

                <div className="flex items-center justify-between border-t border-border pt-4">
                  <span className="text-sm text-ink-muted tabular-nums">Total ({totalItems} barang)</span>
                  <span className="text-xl font-semibold text-ink tabular-nums">{formatRupiah(totalAmount)}</span>
                </div>

                {store?.bank_name && (
                  <div className="rounded-input bg-surface-muted p-3 text-xs text-ink-muted">
                    Transfer ke <strong className="text-ink">{store.bank_name}</strong>{' '}
                    <strong className="text-ink">{store.bank_account_number}</strong> a.n.{' '}
                    <strong className="text-ink">{store.bank_account_name}</strong> setelah membuat pesanan.
                  </div>
                )}

                <Button type="submit" size="lg" loading={submitting} className="w-full rounded-full">
                  {user ? 'Buat Pesanan' : 'Masuk untuk Buat Pesanan'}
                  <ArrowRight className="size-4" aria-hidden="true" />
                </Button>
              </form>
            </Card>
          </div>
        </>
      )}
    </div>
  )
}
