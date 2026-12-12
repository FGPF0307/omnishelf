import { useCallback, useEffect, useMemo, useState } from 'react'
import { useLocation, useOutletContext, useSearchParams } from 'react-router-dom'
import { Package, RefreshCw } from 'lucide-react'
import { storefrontApi } from '../../api/storefront'
import Button from '../../components/Button'
import Card from '../../components/Card'
import { usePolling } from '../../hooks/usePolling'
import { useCart } from './CartContext'
import CategoryBar from './CategoryBar'
import HeroBanner from './HeroBanner'
import ProductCard from './ProductCard'
import SpotlightSection from './SpotlightSection'
import StorePromiseSection from './StorePromiseSection'

export default function HomePage() {
  const { store } = useOutletContext() || {}
  const { items: cartItems, addItem, updateQty } = useCart()
  const { hash } = useLocation()
  const [searchParams, setSearchParams] = useSearchParams()

  const activeQuery = searchParams.get('q') || ''
  const activeCat = searchParams.get('kategori') || ''

  const [categories, setCategories] = useState([])
  const [products, setProducts] = useState([])
  const [sortBy, setSortBy] = useState('newest')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  const fetchCatalog = useCallback(
    async (silent = false) => {
      if (!silent) {
        setLoading(true)
        setError('')
      }
      try {
        const [catRes, prodRes] = await Promise.all([
          storefrontApi.listCategories(),
          storefrontApi.listProducts({ q: activeQuery, categoryId: activeCat }),
        ])
        setCategories(catRes.items ?? [])
        setProducts(prodRes.items ?? [])
      } catch (err) {
        if (!silent) setError(err.message || 'Gagal memuat katalog produk.')
      } finally {
        if (!silent) setLoading(false)
      }
    },
    [activeQuery, activeCat],
  )

  useEffect(() => {
    fetchCatalog(false)
  }, [fetchCatalog])

  useEffect(() => {
    if (hash === '#katalog') {
      document.getElementById('katalog')?.scrollIntoView({ behavior: 'smooth' })
    }
  }, [hash])

  usePolling(() => fetchCatalog(true), 10000)

  const sortedProducts = useMemo(() => {
    const list = [...products]
    if (sortBy === 'price_asc') return list.sort((a, b) => a.price - b.price)
    if (sortBy === 'price_desc') return list.sort((a, b) => b.price - a.price)
    if (sortBy === 'stock_desc') return list.sort((a, b) => b.available_stock - a.available_stock)
    return list
  }, [products, sortBy])

  const spotlightProduct = useMemo(
    () => products.find((p) => p.available_stock > 0) || products[0] || null,
    [products],
  )

  function selectCategory(id) {
    const next = new URLSearchParams(searchParams)
    if (id) next.set('kategori', String(id))
    else next.delete('kategori')
    setSearchParams(next)
  }

  return (
    <div className="flex flex-col gap-12 sm:gap-16">
      <HeroBanner storeName={store?.name} />

      <CategoryBar
        categories={categories}
        activeCat={activeCat}
        activeQuery={activeQuery}
        onSelect={selectCategory}
        onReset={() => setSearchParams({})}
      />

      <section id="katalog" className="flex scroll-mt-24 flex-col gap-6">
        <div className="flex flex-wrap items-end justify-between gap-3">
          <div>
            <h2 className="font-serif text-2xl font-medium text-ink sm:text-3xl">
              {activeQuery ? `Hasil untuk "${activeQuery}"` : 'Pilihan Untukmu'}
            </h2>
            <p className="mt-1 flex items-center gap-1.5 text-sm text-ink-muted">
              <RefreshCw className="size-3.5 text-accent" aria-hidden="true" />
              Stok tersinkron otomatis dengan gudang &amp; kasir toko.
            </p>
          </div>
          <div className="flex items-center gap-3">
            {!loading && <span className="text-sm text-ink-muted tabular-nums">{sortedProducts.length} produk</span>}
            <select
              value={sortBy}
              onChange={(e) => setSortBy(e.target.value)}
              aria-label="Urutkan katalog"
              className="h-9 rounded-full border border-border bg-surface px-3.5 text-xs font-medium text-ink focus:border-accent"
            >
              <option value="newest">Terbaru</option>
              <option value="price_asc">Harga terendah</option>
              <option value="price_desc">Harga tertinggi</option>
              <option value="stock_desc">Stok terbanyak</option>
            </select>
          </div>
        </div>

        {error && (
          <Card className="flex items-center justify-between gap-3 border-danger bg-danger-soft text-sm text-danger">
            <span>{error}</span>
            <Button size="sm" variant="secondary" onClick={() => fetchCatalog(false)}>
              Coba lagi
            </Button>
          </Card>
        )}

        {loading ? (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
            {[1, 2, 3, 4].map((n) => (
              <Card key={n} padded={false} className="overflow-hidden">
                <div className="aspect-[4/5] animate-pulse bg-surface-muted" />
                <div className="flex flex-col gap-2.5 p-4">
                  <div className="h-4 w-2/3 animate-pulse rounded bg-surface-muted" />
                  <div className="h-4 w-1/3 animate-pulse rounded bg-surface-muted" />
                </div>
              </Card>
            ))}
          </div>
        ) : sortedProducts.length === 0 ? (
          <Card className="flex flex-col items-center gap-3 py-14 text-center">
            <Package className="size-10 text-ink-muted" aria-hidden="true" />
            <p className="font-medium text-ink">Belum ada produk di etalase</p>
            <p className="max-w-md text-sm text-ink-muted">
              {activeQuery || activeCat
                ? 'Tidak ditemukan barang yang sesuai dengan pencarian atau kategori yang dipilih.'
                : 'Admin belum menambahkan barang aktif ke katalog. Tambahkan barang melalui Panel Admin → Gudang.'}
            </p>
            {(activeQuery || activeCat) && (
              <Button variant="secondary" onClick={() => setSearchParams({})}>
                Tampilkan semua produk
              </Button>
            )}
          </Card>
        ) : (
          <div className="grid gap-5 sm:grid-cols-2 lg:grid-cols-4">
            {sortedProducts.map((product) => (
              <ProductCard
                key={product.id}
                product={product}
                inCartQty={cartItems.find((it) => it.product.id === product.id)?.qty || 0}
                onAdd={addItem}
                onUpdateQty={updateQty}
              />
            ))}
          </div>
        )}
      </section>

      <SpotlightSection product={spotlightProduct} onAdd={addItem} />
      <StorePromiseSection store={store} />
    </div>
  )
}
