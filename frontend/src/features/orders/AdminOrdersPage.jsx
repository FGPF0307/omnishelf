import { useCallback, useEffect, useState } from 'react'
import { ClipboardList, Search } from 'lucide-react'
import { adminOpsApi } from '../../api/adminOps'
import Button from '../../components/Button'
import Card from '../../components/Card'
import Input from '../../components/Input'
import Modal from '../../components/Modal'
import { usePolling } from '../../hooks/usePolling'
import AdminOrderCard from './AdminOrderCard'
import PickupRedeemCard from './PickupRedeemCard'

const statusMeta = {
  waiting_payment: { label: 'Menunggu Pembayaran', tone: 'warning' },
  waiting_confirmation: { label: 'Menunggu Konfirmasi', tone: 'info' },
  ready_for_pickup: { label: 'Siap Diambil', tone: 'success' },
  completed: { label: 'Selesai', tone: 'accent' },
  rejected: { label: 'Ditolak', tone: 'danger' },
  cancelled: { label: 'Dibatalkan', tone: 'neutral' },
  expired: { label: 'Kedaluwarsa', tone: 'neutral' },
}

export default function AdminOrdersPage() {
  const [orders, setOrders] = useState([])
  const [status, setStatus] = useState('')
  const [q, setQ] = useState('')
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')
  const [busyId, setBusyId] = useState(null)
  const [rejectModal, setRejectModal] = useState({ open: false, mode: 'reject', order: null })
  const [reason, setReason] = useState('')

  const load = useCallback(
    async (silent = false) => {
      if (!silent) {
        setLoading(true)
        setError('')
      }
      try {
        const res = await adminOpsApi.listOrders({ status, q })
        setOrders(res.items ?? [])
      } catch (err) {
        if (!silent) setError(err.message || 'Gagal memuat pesanan.')
      } finally {
        if (!silent) setLoading(false)
      }
    },
    [status, q],
  )

  useEffect(() => {
    const t = setTimeout(() => load(false), 180)
    return () => clearTimeout(t)
  }, [load])

  usePolling(() => load(true), 15000)

  async function handleConfirm(order) {
    setBusyId(order.id)
    setError('')
    try {
      await adminOpsApi.confirmOrder(order.id)
      await load(false)
    } catch (err) {
      setError(err.message || 'Gagal mengonfirmasi pesanan.')
    } finally {
      setBusyId(null)
    }
  }

  async function submitRejectOrCancel(e) {
    e.preventDefault()
    if (!rejectModal.order) return
    setBusyId(rejectModal.order.id)
    setError('')
    try {
      if (rejectModal.mode === 'reject') {
        await adminOpsApi.rejectOrder(rejectModal.order.id, reason)
      } else {
        await adminOpsApi.cancelOrder(rejectModal.order.id, reason)
      }
      setRejectModal({ open: false, mode: 'reject', order: null })
      setReason('')
      await load(false)
    } catch (err) {
      setError(err.message || 'Gagal memperbarui status pesanan.')
    } finally {
      setBusyId(null)
    }
  }

  return (
    <div className="flex flex-col gap-5">
      <div>
        <h1 className="text-2xl font-semibold text-ink">Pesanan Online</h1>
        <p className="text-sm text-ink-muted">
          Verifikasi bukti pembayaran, terbitkan kode pengambilan, dan selesaikan serah terima barang.
        </p>
      </div>

      <PickupRedeemCard onRedeemed={() => load(false)} />

      <Card className="flex flex-col gap-3 sm:flex-row sm:items-center">
        <div className="relative flex-1">
          <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-ink-muted" aria-hidden="true" />
          <input
            type="search"
            value={q}
            onChange={(e) => setQ(e.target.value)}
            placeholder="Cari nomor pesanan, nama pelanggan, atau kode ambil..."
            className="h-10 w-full rounded-input border border-border bg-surface-muted pr-3 pl-9 text-sm text-ink placeholder:text-ink-muted focus:border-accent"
          />
        </div>
        <select
          value={status}
          onChange={(e) => setStatus(e.target.value)}
          aria-label="Filter status pesanan"
          className="h-10 rounded-input border border-border bg-surface-muted px-3 text-sm text-ink focus:border-accent"
        >
          <option value="">Semua status</option>
          {Object.entries(statusMeta).map(([key, val]) => (
            <option key={key} value={key}>
              {val.label}
            </option>
          ))}
        </select>
      </Card>

      {error && (
        <div role="alert" className="rounded-card border border-danger bg-danger-soft px-4 py-3 text-sm text-danger">
          {error}
        </div>
      )}

      {loading ? (
        <Card className="h-40 animate-pulse bg-surface-muted" />
      ) : orders.length === 0 ? (
        <Card className="flex flex-col items-center gap-2 py-12 text-center">
          <ClipboardList className="size-8 text-ink-muted" aria-hidden="true" />
          <p className="font-medium text-ink">Belum ada pesanan</p>
        </Card>
      ) : (
        <div className="flex flex-col gap-4">
          {orders.map((o) => (
            <AdminOrderCard
              key={o.id}
              order={o}
              statusMeta={statusMeta}
              busyId={busyId}
              onConfirm={handleConfirm}
              onOpenModal={(mode, order) => {
                setReason('')
                setRejectModal({ open: true, mode, order })
              }}
            />
          ))}
        </div>
      )}

      <Modal
        open={rejectModal.open}
        onClose={() => setRejectModal({ open: false, mode: 'reject', order: null })}
        title={rejectModal.mode === 'reject' ? 'Tolak Bukti Pembayaran' : 'Batalkan Pesanan'}
        size="sm"
      >
        <form onSubmit={submitRejectOrCancel} className="flex flex-col gap-4">
          <Input
            label={rejectModal.mode === 'reject' ? 'Alasan penolakan (wajib)' : 'Alasan pembatalan'}
            placeholder="Misal: Nominal transfer tidak sesuai"
            value={reason}
            onChange={(e) => setReason(e.target.value)}
            required={rejectModal.mode === 'reject'}
          />
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setRejectModal({ open: false, mode: 'reject', order: null })}>
              Tutup
            </Button>
            <Button type="submit" variant="danger" loading={Boolean(busyId)}>
              Simpan
            </Button>
          </div>
        </form>
      </Modal>
    </div>
  )
}
