import { useCallback, useEffect, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { ArrowLeft, Boxes, CheckCircle2, Lock, Minus, Package, Plus, RefreshCw, ShoppingBag } from 'lucide-react'
import { storefrontApi } from '../../api/storefront'
import Badge from '../../components/Badge'
import Button, { buttonClass } from '../../components/Button'
import Card from '../../components/Card'
import { usePolling } from '../../hooks/usePolling'
import { formatRupiah } from '../../lib/format'
import { useCart } from './CartContext'

export default function ProductDetailPage() {
  const { id } = useParams()
  const navigate = useNavigate()
  const { addItem } = useCart()

  const [product, setProduct] = useState(null)
  const [qty, setQty] = useState(1)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [addedNotice, setAddedNotice] = useState('')

  const loadProduct = useCallback(
    async (silent = false) => {
      if (!silent) {
        setLoading(true)
        setError('')
      }
      try {
        const data = await storefrontApi.getProduct(id)
        setProduct(data)
        setQty((prev) => {
          if (data.available_stock <= 0) return 0
          return Math.min(Math.max(1, prev), data.available_stock)
        })
      } catch (err) {
        if (!silent) setError(err.message || 'Barang tidak ditemukan.')
      } finally {
        if (!silent) setLoading(false)
      }
    },
    [id],
  )

  useEffect(() => {
    loadProduct(false)
  }, [loadProduct])

  usePolling(() => loadProduct(true), 8000)

  if (loading) {
    return (
      <div className="grid gap-8 md:grid-cols-2">
        <div className="aspect-square animate-pulse rounded-2xl bg-surface-muted" />
        <div className="flex flex-col gap-4">
          <div className="h-8 w-2/3 animate-pulse rounded bg-surface-muted" />
          <div className="h-6 w-1/3 animate-pulse rounded bg-surface-muted" />
          <div className="h-24 w-full animate-pulse rounded bg-surface-muted" />
        </div>
      </div>
    )
  }

  if (error || !product) {
    return (
      <Card className="flex flex-col items-center gap-3 py-14 text-center">
        <Package className="size-10 text-ink-muted" aria-hidden="true" />
        <p className="font-medium text-ink">{error || 'Barang tidak ditemukan.'}</p>
        <Link to="/" className="text-sm font-medium text-accent hover:underline">
          Kembali ke katalog
        </Link>
      </Card>
    )
  }

  const soldOut = product.available_stock <= 0

  function handleAdd(goCart = false) {
    if (soldOut || qty <= 0) return
    addItem(product, qty)
    if (goCart) {
      navigate('/keranjang')
      return
    }
    setAddedNotice(`${qty} "${product.name}" berhasil ditambahkan ke keranjang.`)
  }

  return (
    <div className="flex flex-col gap-6">
      <nav aria-label="Breadcrumb" className="flex flex-wrap items-center gap-2 text-xs text-ink-muted">
        <Link to="/" className="hover:text-ink">
          Beranda
        </Link>
        <span aria-hidden="true">/</span>
        <Link to="/#katalog" className="hover:text-ink">
          {product.category_name || 'Katalog'}
        </Link>
        <span aria-hidden="true">/</span>
        <span className="truncate font-medium text-ink">{product.name}</span>
      </nav>

      <div className="grid gap-8 md:grid-cols-2">
        <div className="aspect-square overflow-hidden rounded-2xl border border-border bg-surface-muted">
          {product.image_url ? (
            <img src={product.image_url} alt={product.name} className="size-full object-cover" />
          ) : (
            <div className="flex size-full flex-col items-center justify-center gap-2 text-ink-muted">
              <Package className="size-14 opacity-60" aria-hidden="true" />
              <span className="font-mono text-xs">{product.sku}</span>
            </div>
          )}
        </div>

        <div className="flex flex-col gap-4">
          <div className="flex flex-wrap items-center gap-2">
            <Badge tone="neutral">{product.category_name || 'Pilihan Toko'}</Badge>
            <span className="font-mono text-xs text-ink-muted">SKU: {product.sku}</span>
          </div>

          <h1 className="font-serif text-3xl font-medium text-ink sm:text-4xl">{product.name}</h1>

          <p className="text-2xl font-semibold text-ink tabular-nums">{formatRupiah(product.price)}</p>

          {/* Transparansi stok real-time gudang + reservasi online */}
          <Card className="flex flex-col gap-2.5 bg-surface-muted p-4">
            <div className="flex items-center justify-between text-xs text-ink-muted">
              <span className="inline-flex items-center gap-1.5 font-medium text-ink">
                <RefreshCw className="size-3.5 text-accent" aria-hidden="true" />
                Ketersediaan Stok Nyata
              </span>
              {soldOut ? (
                <Badge tone="danger">Stok habis</Badge>
              ) : (
                <Badge tone={product.available_stock <= product.min_stock ? 'warning' : 'success'}>
                  Siap beli: {product.available_stock}
                </Badge>
              )}
            </div>
            <div className="grid grid-cols-3 gap-2 text-center">
              <div className="rounded-input border border-border bg-surface p-2">
                <p className="flex items-center justify-center gap-1 text-[11px] text-ink-muted">
                  <Boxes className="size-3" aria-hidden="true" />
                  Di Gudang
                </p>
                <p className="mt-0.5 text-sm font-semibold text-ink tabular-nums">{product.stock}</p>
              </div>
              <div className="rounded-input border border-border bg-surface p-2">
                <p className="flex items-center justify-center gap-1 text-[11px] text-ink-muted">
                  <Lock className="size-3 text-info" aria-hidden="true" />
                  Direservasi
                </p>
                <p className="mt-0.5 text-sm font-semibold text-info tabular-nums">{product.reserved}</p>
              </div>
              <div className="rounded-input border border-border bg-surface p-2">
                <p className="flex items-center justify-center gap-1 text-[11px] text-ink-muted">
                  <CheckCircle2 className="size-3 text-success" aria-hidden="true" />
                  Siap Beli
                </p>
                <p className="mt-0.5 text-sm font-semibold text-success tabular-nums">{product.available_stock}</p>
              </div>
            </div>
          </Card>

          <p className="leading-relaxed text-ink-muted">
            {product.description || 'Barang tersedia untuk pembelian online dan pengambilan langsung di toko.'}
          </p>

          {!soldOut && (
            <div className="mt-2 flex flex-wrap items-center gap-3">
              <div className="inline-flex items-center rounded-full border border-border bg-surface">
                <button
                  type="button"
                  onClick={() => setQty((q) => Math.max(1, q - 1))}
                  className="flex size-11 items-center justify-center text-ink hover:text-accent"
                  aria-label="Kurangi jumlah"
                >
                  <Minus className="size-4" aria-hidden="true" />
                </button>
                <span className="w-10 text-center text-sm font-semibold tabular-nums">{qty}</span>
                <button
                  type="button"
                  onClick={() => setQty((q) => Math.min(product.available_stock, q + 1))}
                  className="flex size-11 items-center justify-center text-ink hover:text-accent"
                  aria-label="Tambah jumlah"
                >
                  <Plus className="size-4" aria-hidden="true" />
                </button>
              </div>

              <Button size="lg" className="rounded-full" onClick={() => handleAdd(false)}>
                <ShoppingBag className="size-4" aria-hidden="true" />
                Tambah ke Keranjang
              </Button>
              <Button size="lg" variant="secondary" className="rounded-full" onClick={() => handleAdd(true)}>
                Checkout Sekarang
              </Button>
            </div>
          )}

          {addedNotice && (
            <div role="status" className="mt-1 flex flex-col gap-3 rounded-card border border-success bg-success-soft p-4">
              <p className="flex items-center gap-2 text-sm font-medium text-success">
                <CheckCircle2 className="size-4 shrink-0" aria-hidden="true" />
                {addedNotice}
              </p>
              <div className="flex flex-wrap gap-2">
                <Link to="/#katalog" className={buttonClass({ variant: 'secondary', size: 'sm', className: 'rounded-full' })}>
                  <ArrowLeft className="size-3.5" aria-hidden="true" />
                  Kembali ke Halaman Produk
                </Link>
                <Link to="/keranjang" className={buttonClass({ size: 'sm', className: 'rounded-full' })}>
                  <ShoppingBag className="size-3.5" aria-hidden="true" />
                  Lihat Keranjang
                </Link>
              </div>
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
