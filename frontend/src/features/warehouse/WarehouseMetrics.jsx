import { AlertTriangle, Boxes, Lock } from 'lucide-react'
import Card from '../../components/Card'
import { cx } from '../../lib/cx'
import { formatRupiah } from '../../lib/format'

export default function WarehouseMetrics({ metrics, lowStockOnly, onToggleLowStock }) {
  return (
    <div className="grid gap-3 sm:grid-cols-3">
      <Card className="flex items-center justify-between gap-3 py-4">
        <div>
          <p className="text-xs text-ink-muted">Total Stok Fisik &amp; Nilai</p>
          <p className="mt-0.5 text-xl font-semibold text-ink tabular-nums">{metrics.totalUnits} unit</p>
          <p className="text-xs text-ink-muted tabular-nums">Nilai: {formatRupiah(metrics.inventoryValue)}</p>
        </div>
        <div className="flex size-10 items-center justify-center rounded-full bg-accent-soft text-accent">
          <Boxes className="size-5" aria-hidden="true" />
        </div>
      </Card>

      <Card className="flex items-center justify-between gap-3 py-4">
        <div>
          <p className="text-xs text-ink-muted">Stok Terkunci Pesanan</p>
          <p className="mt-0.5 text-xl font-semibold text-ink tabular-nums">{metrics.totalReserved} unit</p>
          <p className="text-xs text-ink-muted">Menunggu bayar / konfirmasi</p>
        </div>
        <div className="flex size-10 items-center justify-center rounded-full bg-info-soft text-info">
          <Lock className="size-5" aria-hidden="true" />
        </div>
      </Card>

      <button type="button" onClick={onToggleLowStock} className="text-left">
        <Card className={cx('flex items-center justify-between gap-3 py-4 transition-colors', lowStockOnly && 'border-warning bg-warning-soft/40')}>
          <div>
            <p className="text-xs text-ink-muted">Perlu Restok (Klik untuk filter)</p>
            <p className="mt-0.5 text-xl font-semibold text-ink tabular-nums">{metrics.lowCount} SKU</p>
            <p className="text-xs text-ink-muted">{lowStockOnly ? 'Menampilkan stok menipis' : 'Di bawah batas minimum'}</p>
          </div>
          <div className="flex size-10 items-center justify-center rounded-full bg-warning-soft text-warning">
            <AlertTriangle className="size-5" aria-hidden="true" />
          </div>
        </Card>
      </button>
    </div>
  )
}
