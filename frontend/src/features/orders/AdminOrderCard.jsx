import { Check, ExternalLink, X } from 'lucide-react'
import Badge from '../../components/Badge'
import Button from '../../components/Button'
import Card from '../../components/Card'
import { formatDateTime, formatRupiah } from '../../lib/format'

export default function AdminOrderCard({ order, statusMeta, busyId, onConfirm, onOpenModal }) {
  const meta = statusMeta[order.status] || { label: order.status, tone: 'neutral' }
  const isWaitingConfirm = order.status === 'waiting_confirmation'
  const canAdminCancel =
    order.status === 'waiting_payment' || order.status === 'waiting_confirmation' || order.status === 'rejected'

  return (
    <Card className="flex flex-col gap-3">
      <div className="flex flex-wrap items-start justify-between gap-3 border-b border-border pb-3">
        <div>
          <div className="flex flex-wrap items-center gap-2">
            <span className="font-mono text-sm font-semibold">{order.order_number}</span>
            <Badge tone={meta.tone}>{meta.label}</Badge>
            {order.pickup_code && (
              <span className="rounded bg-accent-soft px-2 py-0.5 font-mono text-xs font-semibold text-accent">
                {order.pickup_code}
              </span>
            )}
          </div>
          <p className="mt-1 text-xs text-ink-muted">
            {order.customer_name} ({order.customer_email}) • {formatDateTime(order.created_at)}
          </p>
        </div>
        <p className="text-lg font-semibold text-ink tabular-nums">{formatRupiah(order.total_amount)}</p>
      </div>

      <ul className="flex flex-col gap-1 text-sm">
        {order.items.map((it) => (
          <li key={it.id} className="flex justify-between text-ink-muted">
            <span>
              {it.product_name} × <strong className="text-ink tabular-nums">{it.qty}</strong>
            </span>
            <span className="tabular-nums text-ink">{formatRupiah(it.subtotal)}</span>
          </li>
        ))}
      </ul>

      {order.note && <p className="text-xs text-ink-muted">Catatan: {order.note}</p>}
      {order.reject_reason && <p className="text-xs text-danger">Alasan: {order.reject_reason}</p>}

      <div className="flex flex-wrap items-center justify-between gap-2 pt-2">
        <div>
          {order.has_proof ? (
            <a
              href={`/api/orders/${order.id}/proof`}
              target="_blank"
              rel="noreferrer"
              className="inline-flex items-center gap-1.5 text-xs font-medium text-accent hover:underline"
            >
              Lihat bukti pembayaran ({order.latest_proof?.sender_name || 'Lampiran'})
              <ExternalLink className="size-3.5" aria-hidden="true" />
            </a>
          ) : (
            <span className="text-xs text-ink-muted">Belum ada bukti pembayaran</span>
          )}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          {isWaitingConfirm && (
            <>
              <Button size="sm" loading={busyId === order.id} onClick={() => onConfirm(order)}>
                <Check className="size-4" aria-hidden="true" />
                Konfirmasi &amp; Buat Kode
              </Button>
              <Button size="sm" variant="secondary" onClick={() => onOpenModal('reject', order)}>
                <X className="size-4" aria-hidden="true" />
                Tolak Bukti
              </Button>
            </>
          )}
          {canAdminCancel && (
            <Button
              size="sm"
              variant="ghost"
              className="text-danger hover:bg-danger-soft"
              onClick={() => onOpenModal('cancel', order)}
            >
              Batalkan
            </Button>
          )}
        </div>
      </div>
    </Card>
  )
}
