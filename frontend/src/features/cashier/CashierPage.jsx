import { useCallback, useEffect, useState } from 'react'
import { useSearchParams } from 'react-router-dom'
import { CheckCircle2, Printer } from 'lucide-react'
import { adminOpsApi } from '../../api/adminOps'
import { warehouseApi } from '../../api/warehouse'
import Badge from '../../components/Badge'
import Button from '../../components/Button'
import Card from '../../components/Card'
import { Table, TableBody, TableHead, Td, Th } from '../../components/Table'
import { usePolling } from '../../hooks/usePolling'
import { formatDateTime, formatRupiah } from '../../lib/format'
import PickupRedeemCard from '../orders/PickupRedeemCard'
import PosCartPanel from './PosCartPanel'
import PosCatalogGrid from './PosCatalogGrid'
import ReceiptModal from './ReceiptModal'

export default function CashierPage() {
  const [searchParams] = useSearchParams()
  const [store, setStore] = useState(null)
  const [products, setProducts] = useState([])
  const [sales, setSales] = useState([])
  const [query, setQuery] = useState('')
  const [cart, setCart] = useState([])
  const [paymentMethod, setPaymentMethod] = useState('cash')
  const [paidAmount, setPaidAmount] = useState('')
  const [note, setNote] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [error, setError] = useState('')
  const [lastSale, setLastSale] = useState(null)
  const [receiptSale, setReceiptSale] = useState(null)

  const loadData = useCallback(
    async (silent = false) => {
      try {
        const [prodRes, saleRes] = await Promise.all([
          warehouseApi.listProducts({ active: 'true', q: query }),
          adminOpsApi.listSales(),
        ])
        setProducts(prodRes.items ?? [])
        setSales(saleRes.items ?? [])
      } catch (err) {
        if (!silent) setError(err.message || 'Gagal memuat data kasir.')
      }
    },
    [query],
  )

  useEffect(() => {
    adminOpsApi.getStore().then(setStore).catch(() => null)
  }, [])

  useEffect(() => {
    const t = setTimeout(() => loadData(false), 150)
    return () => clearTimeout(t)
  }, [loadData])

  usePolling(() => loadData(true), 10000)

  const totalAmount = cart.reduce((sum, it) => sum + it.product.price * it.qty, 0)
  const numericPaid = paymentMethod === 'cash' ? Number(paidAmount || 0) : totalAmount
  const changeAmount = Math.max(0, numericPaid - totalAmount)

  function addToCart(product) {
    if (product.available_stock <= 0) return
    setCart((prev) => {
      const idx = prev.findIndex((it) => it.product.id === product.id)
      if (idx === -1) return [...prev, { product, qty: 1 }]
      const next = [...prev]
      next[idx] = { product, qty: Math.min(next[idx].qty + 1, product.available_stock) }
      return next
    })
  }

  function updateCartQty(productId, qty) {
    setCart((prev) => {
      if (qty <= 0) return prev.filter((it) => it.product.id !== productId)
      return prev.map((it) => (it.product.id === productId ? { ...it, qty: Math.min(qty, it.product.available_stock) } : it))
    })
  }

  async function handleCheckout(e) {
    e.preventDefault()
    if (cart.length === 0) return
    if (paymentMethod === 'cash' && numericPaid < totalAmount) {
      return setError('Jumlah uang tunai kurang dari total belanja.')
    }

    setError('')
    setSubmitting(true)
    try {
      const sale = await adminOpsApi.createSale({
        payment_method: paymentMethod,
        paid_amount: paymentMethod === 'cash' ? numericPaid : totalAmount,
        note: note.trim(),
        items: cart.map((it) => ({ product_id: it.product.id, qty: it.qty })),
      })
      setLastSale(sale)
      setCart([])
      setPaidAmount('')
      setNote('')
      await loadData(false)
    } catch (err) {
      setError(err.message || 'Transaksi kasir gagal.')
    } finally {
      setSubmitting(false)
    }
  }

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-2xl font-semibold text-ink">Kasir (POS)</h1>
        <p className="text-sm text-ink-muted">Transaksi langsung di toko &amp; penukaran kode pesanan online.</p>
      </div>

      <PickupRedeemCard initialCode={searchParams.get('pickup') || ''} onRedeemed={() => loadData(true)} />

      {error && (
        <div role="alert" className="rounded-card border border-danger bg-danger-soft px-4 py-3 text-sm text-danger">
          {error}
        </div>
      )}

      {lastSale && (
        <Card className="flex flex-wrap items-center justify-between gap-3 border-success bg-success-soft">
          <div className="flex items-center gap-2 text-sm text-success">
            <CheckCircle2 className="size-5 shrink-0" aria-hidden="true" />
            <span>
              Transaksi <strong>{lastSale.invoice_number}</strong> berhasil • Total{' '}
              <strong className="tabular-nums">{formatRupiah(lastSale.total_amount)}</strong>
              {lastSale.change_amount > 0 && ` • Kembalian ${formatRupiah(lastSale.change_amount)}`}
            </span>
          </div>
          <div className="flex items-center gap-2">
            <Button size="sm" variant="secondary" onClick={() => setReceiptSale(lastSale)}>
              <Printer className="size-4" aria-hidden="true" />
              Lihat &amp; Cetak Struk
            </Button>
            <Button size="sm" variant="ghost" onClick={() => setLastSale(null)}>
              Tutup
            </Button>
          </div>
        </Card>
      )}

      <div className="grid gap-6 lg:grid-cols-[1.3fr_1fr]">
        <PosCatalogGrid query={query} onQueryChange={setQuery} products={products} cart={cart} onAdd={addToCart} />
        <PosCartPanel
          cart={cart}
          totalAmount={totalAmount}
          paymentMethod={paymentMethod}
          paidAmount={paidAmount}
          changeAmount={changeAmount}
          note={note}
          submitting={submitting}
          onClear={() => setCart([])}
          onUpdateQty={updateCartQty}
          onMethodChange={setPaymentMethod}
          onPaidChange={setPaidAmount}
          onNoteChange={setNote}
          onSubmit={handleCheckout}
        />
      </div>

      <div className="flex flex-col gap-3">
        <h2 className="text-lg font-semibold text-ink">Riwayat Transaksi Kasir Terbaru</h2>
        <Table>
          <TableHead>
            <tr>
              <Th>No. Struk</Th>
              <Th>Waktu</Th>
              <Th>Kasir</Th>
              <Th>Metode</Th>
              <Th align="right">Total</Th>
              <Th align="right">Kembalian</Th>
              <Th align="right">Struk</Th>
            </tr>
          </TableHead>
          <TableBody>
            {sales.length === 0 ? (
              <tr>
                <Td className="py-8 text-center text-ink-muted" colSpan={7}>
                  Belum ada transaksi kasir.
                </Td>
              </tr>
            ) : (
              sales.map((s) => (
                <tr key={s.id} className="hover:bg-surface-muted/50">
                  <Td className="font-mono text-xs font-semibold">{s.invoice_number}</Td>
                  <Td className="text-xs text-ink-muted">{formatDateTime(s.created_at)}</Td>
                  <Td className="text-sm">{s.cashier_name || '-'}</Td>
                  <Td>
                    <Badge tone="neutral">{s.payment_method.toUpperCase()}</Badge>
                  </Td>
                  <Td align="right" className="font-semibold tabular-nums">
                    {formatRupiah(s.total_amount)}
                  </Td>
                  <Td align="right" className="text-xs text-ink-muted tabular-nums">
                    {formatRupiah(s.change_amount)}
                  </Td>
                  <Td align="right">
                    <Button size="sm" variant="ghost" onClick={() => setReceiptSale(s)} aria-label={`Cetak ${s.invoice_number}`}>
                      <Printer className="size-4" aria-hidden="true" />
                    </Button>
                  </Td>
                </tr>
              ))
            )}
          </TableBody>
        </Table>
      </div>

      <ReceiptModal sale={receiptSale} store={store} onClose={() => setReceiptSale(null)} />
    </div>
  )
}
