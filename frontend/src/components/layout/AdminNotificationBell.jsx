import { useState } from 'react'
import { Link } from 'react-router-dom'
import { AlertTriangle, Bell, ClipboardCheck, PackageCheck } from 'lucide-react'
import Badge from '../Badge'

export default function AdminNotificationBell({ summary }) {
  const [open, setOpen] = useState(false)

  const pendingConfirm = summary?.pending_confirmations || 0
  const readyPickup = summary?.ready_for_pickup_count || 0
  const lowStock = summary?.low_stock_products_count || 0
  const totalAlerts = pendingConfirm + readyPickup + lowStock

  const items = [
    {
      to: '/admin/pesanan',
      icon: ClipboardCheck,
      tone: 'text-info',
      count: pendingConfirm,
      label: 'Pesanan menunggu verifikasi bukti bayar',
    },
    {
      to: '/admin/kasir',
      icon: PackageCheck,
      tone: 'text-success',
      count: readyPickup,
      label: 'Pesanan siap diambil di kasir',
    },
    {
      to: '/admin/gudang',
      icon: AlertTriangle,
      tone: 'text-warning',
      count: lowStock,
      label: 'Produk dengan stok menipis',
    },
  ].filter((it) => it.count > 0)

  return (
    <div className="relative">
      <button
        type="button"
        onClick={() => setOpen((o) => !o)}
        aria-label="Notifikasi operasional"
        className="relative flex size-9 items-center justify-center rounded-input text-ink-muted hover:bg-surface-muted hover:text-ink"
      >
        <Bell className="size-4.5" aria-hidden="true" />
        {totalAlerts > 0 && (
          <span className="absolute -top-0.5 -right-0.5 flex min-w-4 items-center justify-center rounded-full bg-danger px-1 text-[10px] font-bold text-white tabular-nums">
            {totalAlerts}
          </span>
        )}
      </button>

      {open && (
        <>
          <div className="fixed inset-0 z-30" onClick={() => setOpen(false)} aria-hidden="true" />
          <div className="absolute right-0 z-40 mt-2 w-80 rounded-card border border-border bg-surface p-3 shadow-float">
            <div className="mb-2 flex items-center justify-between border-b border-border pb-2">
              <span className="text-xs font-semibold text-ink">Notifikasi Toko</span>
              <Badge tone={totalAlerts > 0 ? 'accent' : 'neutral'}>{totalAlerts} aktif</Badge>
            </div>
            {items.length === 0 ? (
              <p className="py-4 text-center text-xs text-ink-muted">Semua pesanan dan stok dalam kondisi aman.</p>
            ) : (
              <div className="flex flex-col gap-1.5">
                {items.map(({ to, icon: Icon, tone, count, label }) => (
                  <Link
                    key={to}
                    to={to}
                    onClick={() => setOpen(false)}
                    className="flex items-center justify-between gap-2 rounded-input p-2 text-xs hover:bg-surface-muted"
                  >
                    <span className="flex items-center gap-2 text-ink">
                      <Icon className={`size-4 shrink-0 ${tone}`} aria-hidden="true" />
                      {label}
                    </span>
                    <Badge tone="neutral" className="tabular-nums">
                      {count}
                    </Badge>
                  </Link>
                ))}
              </div>
            )}
          </div>
        </>
      )}
    </div>
  )
}
