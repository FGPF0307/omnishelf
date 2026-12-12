import { Link } from 'react-router-dom'
import { CheckCircle2, PackageCheck, ShieldCheck } from 'lucide-react'
import Card from '../../components/Card'
import LogoMark from '../../components/LogoMark'
import ThemeToggle from '../../components/ThemeToggle'

export default function AuthShell({ title, subtitle, wide = false, children, footer }) {
  return (
    <div className="flex min-h-screen flex-col bg-page lg:grid lg:grid-cols-[1.05fr_1fr]">
      {/* Panel editorial kiri untuk layar desktop */}
      <aside className="relative hidden flex-col justify-between overflow-hidden bg-forest p-10 text-forest-ink lg:flex">
        <img
          src="/images/hero-omnishelf.jpg"
          alt="Kurasi produk Omnishelf"
          className="pointer-events-none absolute inset-0 size-full object-cover opacity-25 mix-blend-luminosity"
        />
        <div className="relative z-10 flex items-center justify-between">
          <Link to="/" className="flex items-center gap-2.5">
            <LogoMark />
            <span className="font-serif text-2xl font-semibold tracking-tight">Omnishelf</span>
          </Link>
        </div>

        <div className="relative z-10 flex max-w-md flex-col gap-5">
          <h2 className="font-serif text-4xl leading-[1.1] font-medium">
            Satu rak terpadu untuk etalase belanja dan gudang toko.
          </h2>
          <p className="text-sm leading-relaxed opacity-85">
            Kelola stok masuk, transaksi kasir tanpa selisih, hingga pemesanan online ambil di toko dalam satu alur
            yang tenang dan akurat.
          </p>
          <ul className="flex flex-col gap-2.5 pt-2 text-xs opacity-90">
            <li className="flex items-center gap-2">
              <CheckCircle2 className="size-4 shrink-0" aria-hidden="true" />
              Stok etalase dan gudang tersinkron otomatis
            </li>
            <li className="flex items-center gap-2">
              <PackageCheck className="size-4 shrink-0" aria-hidden="true" />
              Reservasi pesanan aman dengan kode pengambilan unik
            </li>
            <li className="flex items-center gap-2">
              <ShieldCheck className="size-4 shrink-0" aria-hidden="true" />
              Riwayat pergerakan barang tercatat rapi
            </li>
          </ul>
        </div>

        <p className="relative z-10 text-xs opacity-70">Omnishelf. One shelf, every channel.</p>
      </aside>

      {/* Kolom form utama */}
      <div className="flex flex-1 flex-col">
        <header className="flex items-center justify-between px-5 py-4 lg:justify-end">
          <Link to="/" className="flex items-center gap-2 rounded-card lg:hidden">
            <LogoMark />
            <span className="font-serif text-xl font-semibold text-ink">Omnishelf</span>
          </Link>
          <ThemeToggle />
        </header>

        <main className="flex flex-1 items-start justify-center px-4 pb-12 pt-4 sm:items-center sm:px-8">
          <div className={wide ? 'w-full max-w-xl' : 'w-full max-w-md'}>
            <Card className="flex flex-col gap-6 p-6 sm:p-8" floating>
              <div className="flex flex-col gap-1.5">
                <h1 className="font-serif text-3xl font-medium text-ink">{title}</h1>
                {subtitle && <p className="text-sm text-ink-muted">{subtitle}</p>}
              </div>
              {children}
            </Card>
            {footer && <div className="mt-4 text-center text-sm text-ink-muted">{footer}</div>}
          </div>
        </main>
      </div>
    </div>
  )
}
