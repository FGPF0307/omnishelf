import { useEffect, useRef, useState } from 'react'
import { Link, NavLink, Outlet, useNavigate, useSearchParams } from 'react-router-dom'
import { ClipboardList, HelpCircle, Home, LayoutGrid, LogOut, Search, Shield, ShoppingBag, User } from 'lucide-react'
import { storefrontApi } from '../../api/storefront'
import { useAuth } from '../../features/auth/useAuth'
import { useCart } from '../../features/storefront/CartContext'
import FloatingCartBar from '../../features/storefront/FloatingCartBar'
import Badge from '../Badge'
import Button, { buttonClass } from '../Button'
import LogoMark from '../LogoMark'
import ThemeToggle from '../ThemeToggle'
import PlatformTourModal from './PlatformTourModal'

export default function StoreLayout() {
  const { user, logout } = useAuth()
  const { totalItems } = useCart()
  const navigate = useNavigate()
  const [searchParams] = useSearchParams()
  const [query, setQuery] = useState(searchParams.get('q') || '')
  const [store, setStore] = useState(null)
  const [tourOpen, setTourOpen] = useState(false)
  const searchInputRef = useRef(null)

  useEffect(() => {
    setQuery(searchParams.get('q') || '')
  }, [searchParams])

  useEffect(() => {
    storefrontApi.getStore().then(setStore).catch(() => null)
  }, [])

  useEffect(() => {
    function onKeyDown(e) {
      const tag = document.activeElement?.tagName
      const isTyping = tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || document.activeElement?.isContentEditable
      if (e.key === '/' && !isTyping && !e.ctrlKey && !e.metaKey && !e.altKey) {
        e.preventDefault()
        searchInputRef.current?.focus()
      } else if (e.key === 'Escape' && document.activeElement === searchInputRef.current) {
        searchInputRef.current?.blur()
      }
    }
    window.addEventListener('keydown', onKeyDown)
    return () => window.removeEventListener('keydown', onKeyDown)
  }, [])

  function handleSearch(e) {
    e.preventDefault()
    const trimmed = query.trim()
    navigate(trimmed ? `/?q=${encodeURIComponent(trimmed)}#katalog` : '/#katalog')
  }

  return (
    <div className="flex min-h-screen flex-col bg-page">
      <div className="bg-forest px-4 py-2 text-center text-xs text-forest-ink">
        <div className="mx-auto flex max-w-6xl flex-wrap items-center justify-center gap-x-6 gap-y-1">
          <span>Pesan online, ambil langsung di toko tanpa antre</span>
          {store?.open_hours && <span className="opacity-85">Buka: {store.open_hours}</span>}
          {store?.order_expiry_hours && (
            <span className="opacity-85">Reservasi stok berlaku {store.order_expiry_hours} jam</span>
          )}
        </div>
      </div>

      <header className="sticky top-0 z-20 border-b border-border bg-surface/95 backdrop-blur-sm">
        <div className="mx-auto flex h-16 max-w-6xl items-center gap-3 px-4">
          <Link to="/" className="flex shrink-0 items-center gap-2.5 rounded-card">
            <LogoMark />
            <span className="whitespace-nowrap font-serif text-xl font-semibold tracking-tight text-ink">
              {store?.name || 'Omnishelf'}
            </span>
          </Link>

          <form onSubmit={handleSearch} className="relative mx-auto hidden w-full max-w-xs lg:block">
            <Search className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-ink-muted" aria-hidden="true" />
            <input
              ref={searchInputRef}
              type="search"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              aria-label="Cari barang (tekan /)"
              placeholder="Cari produk atau SKU..."
              className="h-9 w-full rounded-full border border-border bg-surface-muted pr-9 pl-10 text-sm text-ink placeholder:text-ink-muted focus:border-accent"
            />
            {!query && (
              <kbd className="pointer-events-none absolute top-1/2 right-3 -translate-y-1/2 rounded border border-border bg-surface px-1.5 py-0.5 font-mono text-[10px] text-ink-muted">
                /
              </kbd>
            )}
          </form>

          <nav className="ml-auto flex shrink-0 items-center gap-1" aria-label="Menu toko">
            <NavLink to="/" end className={({ isActive }) => buttonClass({ variant: isActive ? 'secondary' : 'ghost', size: 'sm', className: 'whitespace-nowrap' })}>
              <Home className="size-4" aria-hidden="true" />
              <span className="hidden md:inline">Beranda</span>
            </NavLink>
            <Link to="/#katalog" className={buttonClass({ variant: 'ghost', size: 'sm', className: 'whitespace-nowrap' })}>
              <LayoutGrid className="size-4" aria-hidden="true" />
              <span className="hidden md:inline">Produk</span>
            </Link>
            <Button variant="ghost" size="sm" onClick={() => setTourOpen(true)} aria-label="Cara kerja platform" className="whitespace-nowrap">
              <HelpCircle className="size-4" aria-hidden="true" />
              <span className="hidden xl:inline">Cara Kerja</span>
            </Button>
            {user && (
              <NavLink to="/pesanan-saya" className={({ isActive }) => buttonClass({ variant: isActive ? 'secondary' : 'ghost', size: 'sm', className: 'whitespace-nowrap' })}>
                <ClipboardList className="size-4" aria-hidden="true" />
                <span className="hidden sm:inline">Pesanan</span>
              </NavLink>
            )}
            <NavLink to="/keranjang" className={({ isActive }) => buttonClass({ variant: isActive ? 'secondary' : 'ghost', size: 'sm', className: 'whitespace-nowrap' })} aria-label="Keranjang">
              <ShoppingBag className="size-4" aria-hidden="true" />
              <span className="hidden sm:inline">Keranjang</span>
              <Badge tone={totalItems > 0 ? 'accent' : 'neutral'} className="tabular-nums">
                {totalItems}
              </Badge>
            </NavLink>
            {user ? (
              <>
                {user.role === 'admin' && (
                  <Link to="/admin" className={buttonClass({ variant: 'secondary', size: 'sm', className: 'whitespace-nowrap' })}>
                    Panel Admin
                  </Link>
                )}
                <Button variant="ghost" size="sm" onClick={logout} aria-label="Keluar" className="whitespace-nowrap">
                  <LogOut className="size-4" aria-hidden="true" />
                  <span className="hidden sm:inline">Keluar</span>
                </Button>
              </>
            ) : (
              <Link to="/login" className={buttonClass({ variant: 'ghost', size: 'sm', className: 'whitespace-nowrap' })}>
                <User className="size-4" aria-hidden="true" />
                <span className="hidden sm:inline">Masuk</span>
              </Link>
            )}
            <ThemeToggle />
          </nav>
        </div>

        <form onSubmit={handleSearch} className="border-t border-border px-4 py-2.5 lg:hidden">
          <div className="relative">
            <Search className="pointer-events-none absolute top-1/2 left-3.5 size-4 -translate-y-1/2 text-ink-muted" aria-hidden="true" />
            <input
              type="search"
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              aria-label="Cari barang di ponsel"
              placeholder="Cari produk atau SKU..."
              className="h-9 w-full rounded-full border border-border bg-surface-muted pr-4 pl-10 text-sm text-ink placeholder:text-ink-muted focus:border-accent"
            />
          </div>
        </form>
      </header>

      <main className="mx-auto w-full max-w-6xl flex-1 px-4 py-6 sm:py-8">
        <Outlet context={{ store }} />
      </main>

      <footer className="mt-14 bg-forest text-forest-ink">
        <div className="mx-auto grid max-w-6xl gap-8 px-4 py-12 sm:grid-cols-2 lg:grid-cols-4">
          <div className="flex flex-col gap-3">
            <div className="flex items-center gap-2">
              <LogoMark />
              <span className="font-serif text-lg font-semibold">{store?.name || 'Omnishelf'}</span>
            </div>
            <p className="text-sm leading-relaxed opacity-80">
              Stok gudang, kasir toko, dan katalog online terhubung dalam satu rak yang selalu sinkron.
            </p>
          </div>

          <div className="flex flex-col gap-2 text-sm">
            <h3 className="font-semibold">Belanja</h3>
            <Link to="/#katalog" className="opacity-80 hover:opacity-100">
              Semua Produk
            </Link>
            <Link to="/keranjang" className="opacity-80 hover:opacity-100">
              Keranjang Belanja
            </Link>
            <Link to="/pesanan-saya" className="opacity-80 hover:opacity-100">
              Lacak Pesanan
            </Link>
          </div>

          <div className="flex flex-col gap-2 text-sm">
            <h3 className="font-semibold">Lokasi &amp; Jam Buka</h3>
            <p className="opacity-80">{store?.address || 'Alamat toko dapat diatur melalui Pengaturan Admin'}</p>
            {store?.open_hours && <p className="opacity-80">{store.open_hours}</p>}
            {store?.phone && <p className="opacity-80">Telp: {store.phone}</p>}
          </div>

          <div className="flex flex-col gap-2 text-sm">
            <h3 className="font-semibold">Portal &amp; Info Platform</h3>
            <button type="button" onClick={() => setTourOpen(true)} className="w-fit text-left opacity-80 hover:opacity-100">
              Cara Kerja Omnishelf
            </button>
            <Link to="/admin/login" className="inline-flex w-fit items-center gap-1.5 opacity-80 hover:opacity-100">
              <Shield className="size-3.5" aria-hidden="true" />
              Portal Staff / Admin
            </Link>
            <p className="pt-1 text-xs opacity-70">
              {store?.bank_name ? `${store.bank_name} • ${store.bank_account_number}` : 'Transfer bank & QRIS terverifikasi'}
            </p>
          </div>
        </div>
        <div className="border-t border-white/15 px-4 py-4 text-center text-xs opacity-75">
          © {new Date().getFullYear()} {store?.name || 'Omnishelf'}. One shelf, every channel.
        </div>
      </footer>

      <PlatformTourModal open={tourOpen} onClose={() => setTourOpen(false)} />
      <FloatingCartBar />
    </div>
  )
}
