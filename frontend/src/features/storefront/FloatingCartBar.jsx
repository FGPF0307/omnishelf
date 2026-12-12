import { Link, useLocation } from 'react-router-dom'
import { ArrowRight, ShoppingBag } from 'lucide-react'
import { formatRupiah } from '../../lib/format'
import { useCart } from './CartContext'

export default function FloatingCartBar() {
  const { totalItems, totalAmount } = useCart()
  const { pathname } = useLocation()

  if (totalItems <= 0 || pathname === '/keranjang') return null

  return (
    <div className="fixed right-4 bottom-4 left-4 z-30 sm:left-auto sm:right-6 sm:bottom-6">
      <Link
        to="/keranjang"
        className="flex items-center justify-between gap-4 rounded-2xl border border-white/15 bg-forest px-4 py-3 text-forest-ink shadow-float transition-transform hover:-translate-y-0.5 sm:min-w-72"
      >
        <div className="flex items-center gap-3">
          <span className="relative flex size-10 shrink-0 items-center justify-center rounded-xl bg-white/15">
            <ShoppingBag className="size-5" aria-hidden="true" />
            <span className="absolute -top-1.5 -right-1.5 flex min-w-5 items-center justify-center rounded-full bg-accent px-1.5 py-0.5 text-[11px] font-bold text-on-accent tabular-nums">
              {totalItems}
            </span>
          </span>
          <div className="leading-tight">
            <p className="text-xs opacity-80 tabular-nums">{totalItems} barang di keranjang</p>
            <p className="text-base font-semibold tabular-nums">{formatRupiah(totalAmount)}</p>
          </div>
        </div>

        <span className="inline-flex shrink-0 items-center gap-1.5 rounded-full bg-surface px-3.5 py-2 text-xs font-semibold text-ink">
          Checkout
          <ArrowRight className="size-3.5" aria-hidden="true" />
        </span>
      </Link>
    </div>
  )
}
