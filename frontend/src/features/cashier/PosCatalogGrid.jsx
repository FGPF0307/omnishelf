import { Package, Search } from 'lucide-react'
import Card from '../../components/Card'
import { formatRupiah } from '../../lib/format'

export default function PosCatalogGrid({ query, onQueryChange, products, cart, onAdd }) {
  return (
    <Card className="flex flex-col gap-4">
      <div className="relative">
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-ink-muted" aria-hidden="true" />
        <input
          type="search"
          value={query}
          onChange={(e) => onQueryChange(e.target.value)}
          placeholder="Cari nama barang atau SKU..."
          aria-label="Cari barang di kasir"
          className="h-10 w-full rounded-input border border-border bg-surface-muted pr-3 pl-9 text-sm text-ink placeholder:text-ink-muted focus:border-accent"
        />
      </div>

      <div className="grid max-h-[28rem] gap-2.5 overflow-y-auto sm:grid-cols-2">
        {products.map((p) => {
          const disabled = p.available_stock <= 0
          const inCart = cart.find((it) => it.product.id === p.id)?.qty || 0
          return (
            <button
              key={p.id}
              type="button"
              disabled={disabled}
              onClick={() => onAdd(p)}
              className="flex items-center justify-between gap-3 rounded-card border border-border bg-surface p-3 text-left transition-all hover:border-accent hover:bg-surface-muted active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-50"
            >
              <div className="flex min-w-0 items-center gap-2.5">
                <div className="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-input border border-border bg-surface-muted">
                  {p.image_url ? (
                    <img src={p.image_url} alt={p.name} className="size-full object-cover" />
                  ) : (
                    <Package className="size-4 text-ink-muted" aria-hidden="true" />
                  )}
                </div>
                <div className="min-w-0">
                  <p className="truncate text-sm font-medium text-ink">{p.name}</p>
                  <p className="font-mono text-xs text-ink-muted">{p.sku}</p>
                </div>
              </div>
              <div className="shrink-0 text-right">
                <p className="text-sm font-semibold text-ink tabular-nums">{formatRupiah(p.price)}</p>
                <p className="text-xs text-ink-muted tabular-nums">
                  {inCart > 0 ? <strong className="text-accent">{inCart} di struk • </strong> : null}
                  Stok: {p.available_stock}
                </p>
              </div>
            </button>
          )
        })}
      </div>
    </Card>
  )
}
