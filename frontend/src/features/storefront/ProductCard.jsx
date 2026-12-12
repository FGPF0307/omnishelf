import { Link } from 'react-router-dom'
import { Lock, Minus, Package, Plus, ShoppingBag } from 'lucide-react'
import Badge from '../../components/Badge'
import Button from '../../components/Button'
import Card from '../../components/Card'
import { formatRupiah } from '../../lib/format'

function StockPill({ stock }) {
  if (stock <= 0) return <Badge tone="danger">Habis</Badge>
  if (stock <= 5) return <Badge tone="warning">Sisa {stock}</Badge>
  return <Badge tone="success">Siap beli: {stock}</Badge>
}

export default function ProductCard({ product, inCartQty, onAdd, onUpdateQty }) {
  const soldOut = product.available_stock <= 0

  return (
    <Card
      padded={false}
      floating
      className="group flex flex-col overflow-hidden transition-transform duration-200 hover:-translate-y-0.5"
    >
      <Link to={`/produk/${product.id}`} className="relative aspect-[4/5] overflow-hidden bg-surface-muted">
        {product.image_url ? (
          <img
            src={product.image_url}
            alt={product.name}
            className="size-full object-cover transition-transform duration-300 group-hover:scale-[1.03]"
          />
        ) : (
          <div className="flex size-full flex-col items-center justify-center gap-2 bg-hero text-ink-muted">
            <Package className="size-10 opacity-60" aria-hidden="true" />
            <span className="font-mono text-[11px] opacity-70">{product.sku}</span>
          </div>
        )}
        <div className="absolute top-3 left-3 flex flex-wrap gap-1.5">
          <StockPill stock={product.available_stock} />
          {product.reserved > 0 && (
            <Badge tone="info" className="tabular-nums">
              <Lock className="size-3" aria-hidden="true" />
              {product.reserved} dikunci
            </Badge>
          )}
        </div>
      </Link>

      <div className="flex flex-1 flex-col gap-2 p-4">
        <span className="text-xs text-ink-muted">{product.category_name || 'Pilihan Toko'}</span>
        <Link to={`/produk/${product.id}`} className="line-clamp-2 font-medium text-ink hover:text-accent">
          {product.name}
        </Link>

        <div className="mt-auto flex items-center justify-between gap-2 pt-2">
          <span className="text-base font-semibold text-ink tabular-nums">{formatRupiah(product.price)}</span>

          {inCartQty > 0 ? (
            <div className="inline-flex items-center rounded-full border border-border bg-surface-muted">
              <button
                type="button"
                onClick={() => onUpdateQty(product.id, inCartQty - 1)}
                className="flex size-8 items-center justify-center text-ink hover:text-accent"
                aria-label={`Kurangi jumlah ${product.name}`}
              >
                <Minus className="size-3.5" aria-hidden="true" />
              </button>
              <span className="px-2 text-xs font-semibold tabular-nums">{inCartQty}</span>
              <button
                type="button"
                disabled={inCartQty >= product.available_stock}
                onClick={() => onUpdateQty(product.id, inCartQty + 1)}
                className="flex size-8 items-center justify-center text-ink hover:text-accent disabled:opacity-40"
                aria-label={`Tambah jumlah ${product.name}`}
              >
                <Plus className="size-3.5" aria-hidden="true" />
              </button>
            </div>
          ) : (
            <Button
              size="sm"
              disabled={soldOut}
              onClick={() => onAdd(product, 1)}
              className="rounded-full"
              aria-label={`Tambah ${product.name} ke keranjang`}
            >
              <ShoppingBag className="size-3.5" aria-hidden="true" />
              {soldOut ? 'Habis' : 'Tambah'}
            </Button>
          )}
        </div>
      </div>
    </Card>
  )
}
