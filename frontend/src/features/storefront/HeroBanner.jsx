import { Link } from 'react-router-dom'
import { ArrowRight, CheckCircle2, QrCode, ShieldCheck } from 'lucide-react'
import { buttonClass } from '../../components/Button'

export default function HeroBanner({ storeName }) {
  return (
    <section className="relative overflow-hidden rounded-2xl border border-border bg-hero">
      <div className="grid items-center gap-6 lg:grid-cols-[1.05fr_1fr]">
        <div className="flex flex-col items-start gap-5 p-7 sm:p-10 lg:p-12">
          <h1 className="font-serif text-4xl leading-[1.06] font-medium tracking-tight text-ink sm:text-5xl">
            Kurasi Produk Toko, Siap Diambil Hari Ini
          </h1>
          <p className="max-w-lg text-base leading-relaxed text-ink-muted">
            Belanja langsung dari stok nyata {storeName || 'toko kami'}. Cek ketersediaan rak secara real-time, pesan
            online, dan tukar kode pengambilan di kasir tanpa antre.
          </p>

          <div className="flex flex-wrap items-center gap-3 pt-1">
            <a
              href="#katalog"
              className={buttonClass({
                size: 'lg',
                className: 'rounded-full bg-forest text-forest-ink hover:opacity-90',
              })}
            >
              Belanja Sekarang
              <ArrowRight className="size-4" aria-hidden="true" />
            </a>
            <Link
              to="/pesanan-saya"
              className={buttonClass({
                variant: 'secondary',
                size: 'lg',
                className: 'rounded-full',
              })}
            >
              Lacak Pesanan
            </Link>
          </div>

          <div className="flex flex-wrap items-center gap-x-6 gap-y-2 pt-3 text-xs text-ink-muted">
            <span className="inline-flex items-center gap-1.5">
              <CheckCircle2 className="size-4 text-accent" aria-hidden="true" />
              Stok selalu sinkron dengan kasir
            </span>
            <span className="inline-flex items-center gap-1.5">
              <QrCode className="size-4 text-accent" aria-hidden="true" />
              QRIS &amp; Transfer
            </span>
            <span className="inline-flex items-center gap-1.5">
              <ShieldCheck className="size-4 text-accent" aria-hidden="true" />
              Ambil pakai kode QR unik
            </span>
          </div>
        </div>

        <div className="relative aspect-[16/11] h-full w-full overflow-hidden lg:aspect-auto lg:min-h-[430px]">
          <img src="/images/hero-omnishelf.jpg" alt="Kurasi produk toko Omnishelf" className="size-full object-cover" />
        </div>
      </div>
    </section>
  )
}
