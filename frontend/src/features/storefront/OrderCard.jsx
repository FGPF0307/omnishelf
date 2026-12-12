import { useState } from 'react'
import { Check, Clock, Copy, Lock, Upload, XCircle } from 'lucide-react'
import { storefrontApi } from '../../api/storefront'
import Badge from '../../components/Badge'
import Button from '../../components/Button'
import Card from '../../components/Card'
import Input from '../../components/Input'
import QrCodeBox from '../../components/QrCodeBox'
import { useCountdown } from '../../hooks/useCountdown'
import { formatDateTime, formatRupiah } from '../../lib/format'

const statusMeta = {
  waiting_payment: { label: 'Menunggu Pembayaran', tone: 'warning' },
  waiting_confirmation: { label: 'Menunggu Konfirmasi', tone: 'info' },
  ready_for_pickup: { label: 'Siap Diambil', tone: 'success' },
  completed: { label: 'Selesai', tone: 'accent' },
  rejected: { label: 'Bukti Ditolak', tone: 'danger' },
  cancelled: { label: 'Dibatalkan', tone: 'neutral' },
  expired: { label: 'Kedaluwarsa', tone: 'neutral' },
}

function ProofUploadForm({ order, onUploaded }) {
  const [file, setFile] = useState(null)
  const [senderName, setSenderName] = useState('')
  const [note, setNote] = useState('')
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  async function handleSubmit(e) {
    e.preventDefault()
    if (!file) return setError('Pilih foto bukti transfer atau QRIS terlebih dahulu.')

    const fd = new FormData()
    fd.append('file', file)
    fd.append('sender_name', senderName.trim())
    fd.append('note', note.trim())

    setError('')
    setSaving(true)
    try {
      await storefrontApi.uploadProof(order.id, fd)
      setFile(null)
      setSenderName('')
      setNote('')
      await onUploaded()
    } catch (err) {
      setError(err.message || 'Gagal mengunggah bukti pembayaran.')
    } finally {
      setSaving(false)
    }
  }

  return (
    <form onSubmit={handleSubmit} className="mt-2 flex flex-col gap-3 rounded-input border border-border bg-surface-muted p-4">
      <p className="text-sm font-medium text-ink">Unggah Bukti Pembayaran (JPG, PNG, WebP, maks. 5 MB)</p>
      {error && <p className="text-xs text-danger">{error}</p>}
      <div className="grid gap-3 sm:grid-cols-2">
        <Input label="Nama pengirim" placeholder="Nama pemilik rekening / e-wallet" value={senderName} onChange={(e) => setSenderName(e.target.value)} />
        <Input label="Catatan (opsional)" placeholder="Misal: Transfer jam 14.10" value={note} onChange={(e) => setNote(e.target.value)} />
      </div>
      <div className="flex flex-wrap items-center gap-3">
        <input
          type="file"
          accept="image/jpeg,image/png,image/webp"
          onChange={(e) => setFile(e.target.files?.[0] || null)}
          className="text-sm text-ink file:mr-3 file:rounded-full file:border file:border-border file:bg-surface file:px-3 file:py-1.5 file:text-xs file:font-medium file:text-ink"
        />
        <Button type="submit" size="sm" loading={saving}>
          <Upload className="size-4" aria-hidden="true" />
          Kirim Bukti
        </Button>
      </div>
    </form>
  )
}

export default function OrderCard({ order, cancellingId, onCancel, onReload }) {
  const meta = statusMeta[order.status] || { label: order.status, tone: 'neutral' }
  const canUpload = order.status === 'waiting_payment' || order.status === 'rejected'
  const canCancel = canUpload || order.status === 'waiting_confirmation'
  const timer = useCountdown(order.expires_at, canUpload)
  const [copiedCode, setCopiedCode] = useState(false)

  function copyPickupCode() {
    if (!order.pickup_code) return
    navigator.clipboard?.writeText(order.pickup_code).then(() => {
      setCopiedCode(true)
      setTimeout(() => setCopiedCode(false), 1800)
    }).catch(() => null)
  }

  return (
    <Card className="flex flex-col gap-4">
      <div className="flex flex-wrap items-start justify-between gap-3 border-b border-border pb-3">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-mono text-sm font-semibold text-ink">{order.order_number}</span>
            <Badge tone={meta.tone}>{meta.label}</Badge>
          </div>
          <p className="mt-1 text-xs text-ink-muted">Dibuat: {formatDateTime(order.created_at)}</p>
        </div>
        <p className="text-lg font-semibold text-ink tabular-nums">{formatRupiah(order.total_amount)}</p>
      </div>

      {canUpload && (
        <div
          className={`flex flex-wrap items-center justify-between gap-2 rounded-input border px-3 py-2 text-xs ${
            timer.expired ? 'border-danger bg-danger-soft text-danger' : 'border-warning bg-warning-soft text-warning'
          }`}
        >
          <span className="inline-flex items-center gap-1.5 font-medium">
            <Lock className="size-3.5" aria-hidden="true" />
            {timer.expired ? 'Batas pembayaran habis — stok segera dilepas sistem.' : 'Stok dikunci untukmu — segera unggah bukti bayar'}
          </span>
          {!timer.expired && (
            <span className="inline-flex items-center gap-1 font-mono font-semibold tabular-nums">
              <Clock className="size-3.5" aria-hidden="true" />
              {timer.formatted}
            </span>
          )}
        </div>
      )}

      <ul className="flex flex-col gap-1.5 text-sm">
        {order.items.map((it) => (
          <li key={it.id} className="flex items-center justify-between text-ink-muted">
            <span>
              {it.product_name} × <strong className="text-ink tabular-nums">{it.qty}</strong>
            </span>
            <span className="tabular-nums text-ink">{formatRupiah(it.subtotal)}</span>
          </li>
        ))}
      </ul>

      {order.reject_reason && (
        <p className="rounded-input border border-danger bg-danger-soft px-3 py-2 text-xs text-danger">
          Alasan penolakan: {order.reject_reason}
        </p>
      )}

      {order.pickup_code && order.status === 'ready_for_pickup' && (
        <div className="flex flex-wrap items-center justify-between gap-4 rounded-card border border-accent bg-accent-soft p-4">
          <div className="flex flex-col gap-1.5">
            <p className="text-xs font-medium text-accent">Tunjukkan QR atau kode ini ke kasir untuk mengambil pesanan</p>
            <div className="flex flex-wrap items-center gap-2">
              <p className="font-mono text-2xl font-bold tracking-wider text-ink">{order.pickup_code}</p>
              <Button size="sm" variant="secondary" onClick={copyPickupCode}>
                {copiedCode ? <Check className="size-3.5 text-success" aria-hidden="true" /> : <Copy className="size-3.5" aria-hidden="true" />}
                {copiedCode ? 'Tersalin' : 'Salin'}
              </Button>
            </div>
            <Badge tone="success" className="w-fit">Siap Diambil</Badge>
          </div>
          <QrCodeBox value={order.pickup_code} size={96} label={`QR Pengambilan ${order.pickup_code}`} />
        </div>
      )}

      {order.has_proof && (
        <p className="text-xs text-ink-muted">
          Bukti bayar terakhir diunggah pada {formatDateTime(order.latest_proof?.uploaded_at || order.updated_at)}.{' '}
          <a href={`/api/orders/${order.id}/proof`} target="_blank" rel="noreferrer" className="font-medium text-accent hover:underline">
            Lihat bukti
          </a>
        </p>
      )}

      {canUpload && <ProofUploadForm order={order} onUploaded={onReload} />}

      {canCancel && (
        <div className="flex justify-end">
          <Button
            size="sm"
            variant="ghost"
            loading={cancellingId === order.id}
            onClick={() => onCancel(order)}
            className="text-danger hover:bg-danger-soft"
          >
            <XCircle className="size-4" aria-hidden="true" />
            Batalkan pesanan
          </Button>
        </div>
      )}
    </Card>
  )
}
