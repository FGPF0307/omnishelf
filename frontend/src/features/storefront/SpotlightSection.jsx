import { Link } from 'react-router-dom'
import { ShoppingBag } from 'lucide-react'
import Badge from '../../components/Badge'
import Button from '../../components/Button'
import { formatRupiah } from '../../lib/format'

export default function SpotlightSection({ product, onAdd }) {
  if (!product) return null

  return (
    <section className="overflow-hidden rounded-2xl border border-border bg-accent-soft">
      <div className="grid items-center md:grid-cols-[1fr_1.1fr]">
        <div className="aspect-square max-h-[360px] w-full overflow-hidden bg-surface-muted md:max-h-none">
          <img
            src={product.image_url || '/images/prod-coffee.jpg'}
            alt={product.name}
            className="size-full object-cover"
          />
        </div>
        <div className="flex flex-col items-start gap-4 p-7 sm:p-10">
          <Badge tone="accent">Sorotan Rak Hari Ini</Badge>
          <h2 className="font-serif text-3xl font-medium text-ink">{product.name}</h2>
          <p className="text-sm leading-relaxed text-ink-muted">
            {product.description ||
              'Produk unggulan dengan stok tersedia langsung dari gudang. Pesan sekarang untuk mengamankan barang.'}
          </p>
          <div className="flex flex-wrap items-center gap-4 pt-1">
            <span className="text-2xl font-semibold text-ink tabular-nums">{formatRupiah(product.price)}</span>
            <Button
              size="lg"
              disabled={product.available_stock <= 0}
              onClick={() => onAdd(product, 1)}
              className="rounded-full"
            >
              <ShoppingBag className="size-4" aria-hidden="true" />
              Tambah ke Keranjang
            </Button>
            <Link to={`/produk/${product.id}`} className="text-sm font-medium text-accent hover:underline">
              Lihat detail →
            </Link>
          </div>
        </div>
      </div>
    </section>
  )
}
