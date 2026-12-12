import { useCallback, useEffect, useMemo, useState } from 'react'
import { Package, Plus, Search } from 'lucide-react'
import { adminOpsApi } from '../../api/adminOps'
import { warehouseApi } from '../../api/warehouse'
import Button from '../../components/Button'
import Card from '../../components/Card'
import { cx } from '../../lib/cx'
import CategoryManager from './CategoryManager'
import ProductFormModal from './ProductFormModal'
import StockModal from './StockModal'
import StockMovementsTab from './StockMovementsTab'
import WarehouseMetrics from './WarehouseMetrics'
import WarehouseProductTable from './WarehouseProductTable'

const INITIAL_FILTERS = { q: '', categoryId: '', active: '', lowStock: false }

export default function WarehousePage() {
  const [tab, setTab] = useState('products')
  const [categories, setCategories] = useState([])
  const [products, setProducts] = useState([])
  const [movements, setMovements] = useState([])
  const [loadingCategories, setLoadingCategories] = useState(true)
  const [loadingProducts, setLoadingProducts] = useState(true)
  const [loadingMovements, setLoadingMovements] = useState(false)
  const [error, setError] = useState('')
  const [sortBy, setSortBy] = useState('newest')
  const [filters, setFilters] = useState(INITIAL_FILTERS)
  const [modalOpen, setModalOpen] = useState(false)
  const [editingProduct, setEditingProduct] = useState(null)
  const [deletingId, setDeletingId] = useState(null)
  const [stockModal, setStockModal] = useState({ open: false, mode: 'in', product: null })

  const loadCategories = useCallback(async () => {
    setLoadingCategories(true)
    try {
      const res = await warehouseApi.listCategories()
      setCategories(res.items ?? [])
    } catch (err) {
      setError(err.message || 'Gagal memuat kategori.')
    } finally {
      setLoadingCategories(false)
    }
  }, [])

  const loadProducts = useCallback(async () => {
    setLoadingProducts(true)
    setError('')
    try {
      const res = await warehouseApi.listProducts(filters)
      setProducts(res.items ?? [])
    } catch (err) {
      setError(err.message || 'Gagal memuat daftar barang.')
    } finally {
      setLoadingProducts(false)
    }
  }, [filters])

  const loadMovements = useCallback(async () => {
    setLoadingMovements(true)
    try {
      const res = await adminOpsApi.listMovements()
      setMovements(res.items ?? [])
    } catch (err) {
      setError(err.message || 'Gagal memuat riwayat stok.')
    } finally {
      setLoadingMovements(false)
    }
  }, [])

  useEffect(() => {
    loadCategories()
  }, [loadCategories])

  useEffect(() => {
    const timer = setTimeout(loadProducts, 180)
    return () => clearTimeout(timer)
  }, [loadProducts])

  useEffect(() => {
    if (tab === 'movements') loadMovements()
  }, [tab, loadMovements])

  const sortedProducts = useMemo(() => {
    const list = [...products]
    if (sortBy === 'stock_asc') return list.sort((a, b) => a.available_stock - b.available_stock)
    if (sortBy === 'name_asc') return list.sort((a, b) => a.name.localeCompare(b.name, 'id'))
    if (sortBy === 'price_asc') return list.sort((a, b) => a.price - b.price)
    if (sortBy === 'price_desc') return list.sort((a, b) => b.price - a.price)
    return list
  }, [products, sortBy])

  const metrics = useMemo(() => {
    let totalUnits = 0
    let totalReserved = 0
    let lowCount = 0
    let inventoryValue = 0
    for (const p of products) {
      totalUnits += p.stock
      totalReserved += p.reserved
      inventoryValue += p.price * p.stock
      if (p.available_stock <= p.min_stock) lowCount++
    }
    return { totalUnits, totalReserved, lowCount, inventoryValue }
  }, [products])

  async function handleDeleteProduct(product) {
    if (!window.confirm(`Hapus barang "${product.name}" (${product.sku})?`)) return
    setDeletingId(product.id)
    setError('')
    try {
      await warehouseApi.deleteProduct(product.id)
      await Promise.all([loadProducts(), loadCategories()])
    } catch (err) {
      setError(err.message || 'Gagal menghapus barang.')
    } finally {
      setDeletingId(null)
    }
  }

  const hasFilters = Boolean(filters.q || filters.categoryId || filters.active || filters.lowStock)

  return (
    <div className="flex flex-col gap-5">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 className="text-2xl font-semibold text-ink">Gudang &amp; Penyimpanan</h1>
          <p className="text-sm text-ink-muted">Pantau stok fisik, reservasi pesanan, nilai inventaris, dan riwayat pergerakan barang.</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <div className="inline-flex rounded-card border border-border bg-surface p-1">
            {[
              { id: 'products', label: `Barang (${products.length})` },
              { id: 'categories', label: `Kategori (${categories.length})` },
              { id: 'movements', label: 'Riwayat Stok' },
            ].map((t) => (
              <button
                key={t.id}
                type="button"
                onClick={() => setTab(t.id)}
                className={cx('rounded-input px-3 py-1.5 text-sm font-medium transition-colors', tab === t.id ? 'bg-accent-soft text-accent' : 'text-ink-muted hover:text-ink')}
              >
                {t.label}
              </button>
            ))}
          </div>
          {tab === 'products' && (
            <Button onClick={() => { setEditingProduct(null); setModalOpen(true) }}>
              <Plus className="size-4" aria-hidden="true" />
              Tambah barang
            </Button>
          )}
        </div>
      </div>

      {tab === 'products' && (
        <WarehouseMetrics
          metrics={metrics}
          lowStockOnly={filters.lowStock}
          onToggleLowStock={() => setFilters((f) => ({ ...f, lowStock: !f.lowStock }))}
        />
      )}

      {error && (
        <div role="alert" className="flex items-center justify-between gap-3 rounded-card border border-danger bg-danger-soft px-4 py-3 text-sm text-danger">
          <span>{error}</span>
          <Button size="sm" variant="secondary" onClick={loadProducts}>Muat ulang</Button>
        </div>
      )}

      {tab === 'categories' ? (
        <CategoryManager categories={categories} loading={loadingCategories} onChanged={() => Promise.all([loadCategories(), loadProducts()])} />
      ) : tab === 'movements' ? (
        <StockMovementsTab movements={movements} loading={loadingMovements} />
      ) : (
        <>
          <Card className="flex flex-col gap-3 lg:flex-row lg:items-center">
            <div className="relative flex-1">
              <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-ink-muted" aria-hidden="true" />
              <input
                type="search"
                value={filters.q}
                onChange={(e) => setFilters((f) => ({ ...f, q: e.target.value }))}
                placeholder="Cari nama barang atau SKU..."
                aria-label="Cari nama barang atau SKU"
                className="h-10 w-full rounded-input border border-border bg-surface-muted pr-3 pl-9 text-sm text-ink placeholder:text-ink-muted focus:border-accent"
              />
            </div>
            <div className="flex flex-wrap items-center gap-2">
              <select value={filters.categoryId} onChange={(e) => setFilters((f) => ({ ...f, categoryId: e.target.value }))} aria-label="Filter kategori" className="h-10 rounded-input border border-border bg-surface-muted px-3 text-sm text-ink focus:border-accent">
                <option value="">Semua kategori</option>
                {categories.map((cat) => <option key={cat.id} value={cat.id}>{cat.name}</option>)}
              </select>
              <select value={filters.active} onChange={(e) => setFilters((f) => ({ ...f, active: e.target.value }))} aria-label="Filter status tampil" className="h-10 rounded-input border border-border bg-surface-muted px-3 text-sm text-ink focus:border-accent">
                <option value="">Semua status</option>
                <option value="true">Aktif</option>
                <option value="false">Nonaktif</option>
              </select>
              <select value={sortBy} onChange={(e) => setSortBy(e.target.value)} aria-label="Urutkan barang" className="h-10 rounded-input border border-border bg-surface-muted px-3 text-sm text-ink focus:border-accent">
                <option value="newest">Terbaru</option>
                <option value="stock_asc">Stok terendah</option>
                <option value="name_asc">Nama A–Z</option>
                <option value="price_asc">Harga terendah</option>
                <option value="price_desc">Harga tertinggi</option>
              </select>
            </div>
          </Card>

          {loadingProducts ? (
            <Card className="flex flex-col gap-3">
              <div className="h-5 w-48 animate-pulse rounded bg-surface-muted" />
              <div className="h-11 w-full animate-pulse rounded bg-surface-muted" />
              <div className="h-11 w-full animate-pulse rounded bg-surface-muted" />
            </Card>
          ) : sortedProducts.length === 0 ? (
            <Card className="flex flex-col items-center gap-3 py-12 text-center">
              <Package className="size-9 text-ink-muted" aria-hidden="true" />
              <p className="font-medium text-ink">Belum ada barang yang cocok</p>
              <p className="max-w-md text-sm text-ink-muted">
                {hasFilters ? 'Coba ubah kata kunci atau reset filter pencarian.' : 'Mulai dengan menambahkan barang pertama ke gudang.'}
              </p>
              {hasFilters ? (
                <Button variant="secondary" onClick={() => setFilters(INITIAL_FILTERS)}>Reset filter</Button>
              ) : (
                <Button onClick={() => { setEditingProduct(null); setModalOpen(true) }}>
                  <Plus className="size-4" aria-hidden="true" />
                  Tambah barang pertama
                </Button>
              )}
            </Card>
          ) : (
            <WarehouseProductTable
              products={sortedProducts}
              deletingId={deletingId}
              onStockModal={(mode, product) => setStockModal({ open: true, mode, product })}
              onEdit={(product) => { setEditingProduct(product); setModalOpen(true) }}
              onDelete={handleDeleteProduct}
            />
          )}
        </>
      )}

      <ProductFormModal
        open={modalOpen}
        product={editingProduct}
        categories={categories}
        onClose={() => { setModalOpen(false); setEditingProduct(null) }}
        onSaved={() => { setModalOpen(false); setEditingProduct(null); Promise.all([loadProducts(), loadCategories()]) }}
      />
      <StockModal
        open={stockModal.open}
        mode={stockModal.mode}
        product={stockModal.product}
        onClose={() => setStockModal({ open: false, mode: 'in', product: null })}
        onSaved={() => { setStockModal({ open: false, mode: 'in', product: null }); Promise.all([loadProducts(), loadMovements()]) }}
      />
    </div>
  )
}
