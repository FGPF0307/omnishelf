import { useCallback, useEffect, useState } from 'react'
import { Link, useLocation, useOutletContext } from 'react-router-dom'
import { Check, CheckCircle2, ClipboardList, Copy, QrCode, RefreshCw } from 'lucide-react'
import { storefrontApi } from '../../api/storefront'
import Button, { buttonClass } from '../../components/Button'
import Card from '../../components/Card'
import { usePolling } from '../../hooks/usePolling'
import { useAuth } from '../auth/useAuth'
import OrderCard from './OrderCard'

export default function MyOrdersPage() {
  const { user } = useAuth()
  const { store } = useOutletContext() || {}
  const location = useLocation()
  const createdOrderNumber = location.state?.createdOrderNumber
  const [orders, setOrders] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [cancellingId, setCancellingId] = useState(null)
  const [copiedBank, setCopiedBank] = useState(false)

  function copyBankNumber() {
    if (!store?.bank_account_number) return
    navigator.clipboard?.writeText(store.bank_account_number).then(() => {
      setCopiedBank(true)
      setTimeout(() => setCopiedBank(false), 1800)
    }).catch(() => null)
  }

  const load = useCallback(
    async (silent = false) => {
      if (!user) {
        setLoading(false)
        return
      }
      if (!silent) {
        setLoading(true)
        setError('')
      }
      try {
        const res = await storefrontApi.listMyOrders()
        setOrders(res.items ?? [])
      } catch (err) {
        if (!silent) setError(err.message || 'Gagal memuat daftar pesanan.')
      } finally {
        if (!silent) setLoading(false)
      }
    },
    [user],
  )

  useEffect(() => {
    load(false)
  }, [load])

  usePolling(() => load(true), 15000, Boolean(user))

  async function handleCancel(order) {
    if (!window.confirm(`Batalkan pesanan ${order.order_number}?`)) return
    setCancellingId(order.id)
    try {
      await storefrontApi.cancelMyOrder(order.id)
      await load(false)
    } catch (err) {
      setError(err.message || 'Gagal membatalkan pesanan.')
    } finally {
      setCancellingId(null)
    }
  }

  if (!user) {
    return (
      <Card className="flex flex-col items-center gap-3 py-16 text-center">
        <ClipboardList className="size-10 text-ink-muted" aria-hidden="true" />
        <h1 className="font-serif text-2xl font-medium text-ink">Masuk untuk melihat pesananmu</h1>
        <p className="text-sm text-ink-muted">Riwayat pesanan, unggah bukti bayar, dan kode pengambilan tampil di sini.</p>
        <Link to="/login" className={buttonClass({ className: 'mt-2 rounded-full' })}>
          Masuk ke Akun
        </Link>
      </Card>
    )
  }

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-wrap items-end justify-between gap-2">
        <div>
          <h1 className="font-serif text-3xl font-medium text-ink">Pesanan Saya</h1>
          <p className="mt-1 text-sm text-ink-muted">
            Pantau status pembayaran dan dapatkan QR / kode pengambilan untuk ditukar di kasir.
          </p>
        </div>
        <span className="inline-flex items-center gap-1.5 text-xs text-ink-muted">
          <RefreshCw className="size-3.5 text-accent" aria-hidden="true" />
          Status diperbarui otomatis
        </span>
      </div>

      {createdOrderNumber && (
        <div role="status" className="flex items-center gap-2 rounded-card border border-success bg-success-soft px-4 py-3 text-sm text-success">
          <CheckCircle2 className="size-4 shrink-0" aria-hidden="true" />
          <span>
            Pesanan <strong>{createdOrderNumber}</strong> berhasil dibuat dan stok sudah dikunci untuk Anda. Silakan
            lakukan pembayaran lalu unggah buktinya di bawah ini.
          </span>
        </div>
      )}

      {(store?.bank_name || store?.qris_image_path) && (
        <Card className="flex flex-wrap items-center justify-between gap-4 bg-accent-soft">
          <div className="flex flex-col gap-1 text-sm">
            <span className="font-semibold text-ink">Instruksi Pembayaran Toko</span>
            {store?.bank_name && (
              <span className="flex flex-wrap items-center gap-2 text-ink-muted">
                <span>
                  Transfer ke <strong className="text-ink">{store.bank_name}</strong> •{' '}
                  <strong className="text-ink">{store.bank_account_number}</strong> a.n.{' '}
                  <strong className="text-ink">{store.bank_account_name}</strong>
                </span>
                <Button size="sm" variant="secondary" onClick={copyBankNumber} className="h-7 rounded-full px-2.5 text-xs">
                  {copiedBank ? <Check className="size-3 text-success" aria-hidden="true" /> : <Copy className="size-3" aria-hidden="true" />}
                  {copiedBank ? 'Tersalin' : 'Salin Rekening'}
                </Button>
              </span>
            )}
          </div>
          {store?.qris_image_path && (
            <a
              href={store.qris_image_path}
              target="_blank"
              rel="noreferrer"
              className={buttonClass({ variant: 'secondary', size: 'sm', className: 'rounded-full' })}
            >
              <QrCode className="size-4" aria-hidden="true" />
              Lihat QRIS Toko
            </a>
          )}
        </Card>
      )}

      {error && (
        <div role="alert" className="rounded-card border border-danger bg-danger-soft px-4 py-3 text-sm text-danger">
          {error}
        </div>
      )}

      {loading ? (
        <Card className="h-32 animate-pulse bg-surface-muted" />
      ) : orders.length === 0 ? (
        <Card className="flex flex-col items-center gap-3 py-14 text-center">
          <ClipboardList className="size-10 text-ink-muted" aria-hidden="true" />
          <p className="font-medium text-ink">Belum ada pesanan</p>
          <Link to="/" className={buttonClass({ className: 'rounded-full' })}>
            Mulai Belanja
          </Link>
        </Card>
      ) : (
        <div className="flex flex-col gap-4">
          {orders.map((order) => (
            <OrderCard
              key={order.id}
              order={order}
              cancellingId={cancellingId}
              onCancel={handleCancel}
              onReload={() => load(false)}
            />
          ))}
        </div>
      )}
    </div>
  )
}
