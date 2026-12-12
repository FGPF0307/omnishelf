import { Coffee, Home, LayoutGrid, Shirt, Sparkles, Tag } from 'lucide-react'
import Button from '../../components/Button'
import { cx } from '../../lib/cx'

function pickCategoryIcon(name) {
  const lower = name.toLowerCase()
  if (lower.includes('pakaian') || lower.includes('baju') || lower.includes('kaos') || lower.includes('kemeja') || lower.includes('jaket') || lower.includes('sweater') || lower.includes('fashion')) {
    return Shirt
  }
  if (lower.includes('kopi') || lower.includes('minum') || lower.includes('makan')) return Coffee
  if (lower.includes('rumah') || lower.includes('home') || lower.includes('dekor')) return Home
  if (lower.includes('aksesoris') || lower.includes('perawatan') || lower.includes('skincare')) return Sparkles
  return Tag
}

export default function CategoryBar({ categories, activeCat, activeQuery, onSelect, onReset }) {
  return (
    <section className="flex flex-col gap-5">
      <div className="flex items-center justify-between gap-4">
        <h2 className="font-serif text-2xl font-medium text-ink">Jelajahi Kategori</h2>
        {(activeCat || activeQuery) && (
          <Button variant="ghost" size="sm" onClick={onReset}>
            Reset filter
          </Button>
        )}
      </div>

      <div className="grid grid-cols-2 gap-3 sm:flex sm:gap-3 sm:overflow-x-auto sm:pb-2">
        <button
          type="button"
          onClick={() => onSelect('')}
          className={cx(
            'flex shrink-0 items-center gap-3 rounded-2xl border px-4 py-3 text-left text-sm font-medium transition-all',
            !activeCat ? 'border-accent bg-accent-soft text-accent' : 'border-border bg-surface text-ink hover:bg-surface-muted',
          )}
        >
          <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-surface-muted">
            <LayoutGrid className="size-4" aria-hidden="true" />
          </span>
          <span>Semua Produk</span>
        </button>

        {categories.map((cat) => {
          const selected = activeCat === String(cat.id)
          const Icon = pickCategoryIcon(cat.name)
          return (
            <button
              key={cat.id}
              type="button"
              onClick={() => onSelect(cat.id)}
              className={cx(
                'flex shrink-0 items-center gap-3 rounded-2xl border px-4 py-3 text-left text-sm font-medium transition-all',
                selected ? 'border-accent bg-accent-soft text-accent' : 'border-border bg-surface text-ink hover:bg-surface-muted',
              )}
            >
              <span className="flex size-9 shrink-0 items-center justify-center rounded-full bg-surface-muted">
                <Icon className="size-4" aria-hidden="true" />
              </span>
              <div>
                <p className="leading-tight">{cat.name}</p>
                <p className="text-[11px] opacity-70 tabular-nums">{cat.product_count} produk</p>
              </div>
            </button>
          )
        })}
      </div>
    </section>
  )
}
