import { Link } from 'react-router-dom'
import { ArrowRight, Clock, MapPin, QrCode, ShieldCheck, Sparkles, Store } from 'lucide-react'
import { buttonClass } from '../../components/Button'

const promises = [
  { icon: Sparkles, title: 'Stok Terintegrasi', desc: 'Langsung tersambung dengan kasir & gudang.' },
  { icon: QrCode, title: 'Transfer & QRIS', desc: 'Unggah bukti bayar mudah dari halaman pesanan.' },
  { icon: ShieldCheck, title: 'Kode QR Pengambilan', desc: 'Transaksi aman dengan verifikasi sekali pakai.' },
  { icon: Clock, title: 'Reservasi Otomatis', desc: 'Stok dikunci aman selama menunggu pembayaran.' },
]

export default function StorePromiseSection({ store }) {
  return (
    <>
      <section className="grid gap-5 md:grid-cols-2">
        <div className="flex flex-col justify-between gap-5 rounded-2xl border border-border bg-surface p-7 sm:p-9">
          <div className="flex flex-col gap-3">
            <h3 className="font-serif text-2xl font-medium text-ink sm:text-3xl">Pesan Online, Ambil Tanpa Antre</h3>
            <p className="text-sm leading-relaxed text-ink-muted">
              Saat checkout, stok langsung dikunci untukmu. Unggah bukti transfer atau QRIS, lalu tunjukkan QR atau kode
              pengambilan di kasir untuk membawa pulang belanjaanmu.
            </p>
            <div className="mt-2 flex flex-wrap gap-4 text-xs text-ink-muted">
              <span className="inline-flex items-center gap-1.5">
                <Store className="size-4 text-accent" aria-hidden="true" />
                {store?.name || 'Omnishelf'}
              </span>
              {store?.open_hours && (
                <span className="inline-flex items-center gap-1.5">
                  <Clock className="size-4 text-accent" aria-hidden="true" />
                  {store.open_hours}
                </span>
              )}
              {store?.address && (
                <span className="inline-flex items-center gap-1.5">
                  <MapPin className="size-4 text-accent" aria-hidden="true" />
                  {store.address}
                </span>
              )}
            </div>
          </div>
          <div>
            <Link to="/keranjang" className={buttonClass({ variant: 'primary', size: 'md', className: 'rounded-full' })}>
              Buka Keranjang
              <ArrowRight className="size-4" aria-hidden="true" />
            </Link>
          </div>
        </div>

        <div className="overflow-hidden rounded-2xl border border-border bg-hero">
          <img
            src="/images/store-pickup.jpg"
            alt="Layanan ambil di toko Omnishelf"
            className="size-full max-h-[340px] object-cover"
          />
        </div>
      </section>

      <section className="grid gap-4 rounded-2xl border border-border bg-surface p-6 sm:grid-cols-2 lg:grid-cols-4">
        {promises.map(({ icon: Icon, title, desc }) => (
          <div key={title} className="flex items-start gap-3">
            <Icon className="mt-0.5 size-5 shrink-0 text-accent" aria-hidden="true" />
            <div>
              <p className="text-sm font-semibold text-ink">{title}</p>
              <p className="text-xs text-ink-muted">{desc}</p>
            </div>
          </div>
        ))}
      </section>
    </>
  )
}
