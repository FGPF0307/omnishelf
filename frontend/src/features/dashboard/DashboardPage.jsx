import { useEffect, useState } from 'react'
import { AlertTriangle, BarChart3, Clock, PackageCheck, TrendingUp } from 'lucide-react'
import { Link } from 'react-router-dom'
import { adminOpsApi } from '../../api/adminOps'
import Badge from '../../components/Badge'
import Card from '../../components/Card'
import { Table, TableBody, TableHead, Td, Th } from '../../components/Table'
import { formatRupiah } from '../../lib/format'

export default function DashboardPage() {
  const [summary, setSummary] = useState(null)
  const [daily, setDaily] = useState([])
  const [topProducts, setTopProducts] = useState([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState('')

  useEffect(() => {
    Promise.all([adminOpsApi.getSummary(), adminOpsApi.getDailySales(14), adminOpsApi.getTopProducts()])
      .then(([s, d, t]) => {
        setSummary(s)
        setDaily(d.items ?? [])
        setTopProducts(t.items ?? [])
      })
      .catch((err) => setError(err.message || 'Gagal memuat laporan dashboard.'))
      .finally(() => setLoading(false))
  }, [])

  if (loading) {
    return (
      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        {[1, 2, 3, 4].map((i) => (
          <Card key={i} className="h-28 animate-pulse bg-surface-muted" />
        ))}
      </div>
    )
  }

  if (error) {
    return (
      <Card className="border-danger bg-danger-soft text-sm text-danger">
        {error}
      </Card>
    )
  }

  const maxDaily = Math.max(1, ...daily.map((d) => d.total_revenue))

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-2xl font-semibold text-ink">Dashboard</h1>
        <p className="text-sm text-ink-muted">Ringkasan omzet kasir, pesanan online, dan kondisi stok toko.</p>
      </div>

      <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
        <Card className="flex flex-col gap-1">
          <span className="flex items-center justify-between text-xs text-ink-muted">
            Total Omzet
            <TrendingUp className="size-4 text-accent" aria-hidden="true" />
          </span>
          <span className="text-2xl font-semibold text-ink tabular-nums">
            {formatRupiah(summary?.total_revenue)}
          </span>
          <span className="text-xs text-ink-muted tabular-nums">
            Kasir {formatRupiah(summary?.pos_revenue)} • Online {formatRupiah(summary?.online_revenue)}
          </span>
        </Card>

        <Card className="flex flex-col gap-1">
          <span className="flex items-center justify-between text-xs text-ink-muted">
            Perlu Konfirmasi
            <Clock className="size-4 text-warning" aria-hidden="true" />
          </span>
          <span className="text-2xl font-semibold text-ink tabular-nums">
            {summary?.pending_confirmations ?? 0}
          </span>
          <Link to="/admin/pesanan" className="text-xs font-medium text-accent hover:underline">
            Tinjau bukti bayar →
          </Link>
        </Card>

        <Card className="flex flex-col gap-1">
          <span className="flex items-center justify-between text-xs text-ink-muted">
            Siap Diambil
            <PackageCheck className="size-4 text-success" aria-hidden="true" />
          </span>
          <span className="text-2xl font-semibold text-ink tabular-nums">
            {summary?.ready_for_pickup_count ?? 0}
          </span>
          <Link to="/admin/kasir" className="text-xs font-medium text-accent hover:underline">
            Tukar kode di kasir →
          </Link>
        </Card>

        <Card className="flex flex-col gap-1">
          <span className="flex items-center justify-between text-xs text-ink-muted">
            Stok Menipis
            <AlertTriangle className="size-4 text-danger" aria-hidden="true" />
          </span>
          <span className="text-2xl font-semibold text-ink tabular-nums">
            {summary?.low_stock_products_count ?? 0}
          </span>
          <Link to="/admin/gudang" className="text-xs font-medium text-accent hover:underline">
            Cek gudang ({summary?.active_products_count ?? 0} produk aktif) →
          </Link>
        </Card>
      </div>

      <div className="grid gap-6 lg:grid-cols-[1.3fr_1fr]">
        <Card className="flex flex-col gap-4">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <h2 className="flex items-center gap-2 text-base font-semibold text-ink">
              <BarChart3 className="size-4 text-accent" aria-hidden="true" />
              Pendapatan 14 Hari Terakhir
            </h2>
            <div className="flex items-center gap-4 text-xs text-ink-muted">
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2.5 rounded-sm bg-accent" />
                Kasir
              </span>
              <span className="inline-flex items-center gap-1.5">
                <span className="size-2.5 rounded-sm bg-info" />
                Online
              </span>
            </div>
          </div>

          <div className="flex h-52 items-end gap-2 pt-6">
            {daily.map((pt) => {
              const posPct = Math.round((pt.pos_revenue / maxDaily) * 100)
              const onlinePct = Math.round((pt.online_revenue / maxDaily) * 100)
              return (
                <div key={pt.date} className="group relative flex h-full flex-1 flex-col items-center justify-end gap-1.5">
                  <div className="pointer-events-none absolute -top-2 z-10 hidden whitespace-nowrap rounded-input border border-border bg-surface px-2.5 py-1.5 text-[11px] shadow-float group-hover:block">
                    <p className="font-semibold text-ink">{pt.date}</p>
                    <p className="text-ink-muted tabular-nums">Kasir: {formatRupiah(pt.pos_revenue)}</p>
                    <p className="text-ink-muted tabular-nums">Online: {formatRupiah(pt.online_revenue)}</p>
                  </div>
                  <div className="flex h-40 w-full flex-col justify-end overflow-hidden rounded-t bg-surface-muted/40">
                    {onlinePct > 0 && (
                      <div className="w-full bg-info transition-opacity group-hover:opacity-85" style={{ height: `${onlinePct}%` }} />
                    )}
                    <div
                      className="w-full bg-accent transition-opacity group-hover:opacity-85"
                      style={{ height: `${Math.max(pt.total_revenue > 0 ? 4 : 2, posPct)}%` }}
                    />
                  </div>
                  <span className="text-[10px] text-ink-muted tabular-nums">{pt.date.slice(8)}</span>
                </div>
              )
            })}
          </div>
        </Card>

        <Card className="flex flex-col gap-3">
          <h2 className="text-base font-semibold text-ink">Produk Terlaris</h2>
          {topProducts.length === 0 ? (
            <p className="py-10 text-center text-sm text-ink-muted">Belum ada data penjualan.</p>
          ) : (
            <Table>
              <TableHead>
                <tr>
                  <Th>Barang</Th>
                  <Th align="right">Terjual</Th>
                  <Th align="right">Omzet</Th>
                </tr>
              </TableHead>
              <TableBody>
                {topProducts.map((tp) => (
                  <tr key={tp.product_id}>
                    <Td>
                      <p className="font-medium text-ink">{tp.name}</p>
                      <p className="font-mono text-xs text-ink-muted">{tp.sku}</p>
                    </Td>
                    <Td align="right" className="tabular-nums">
                      <Badge tone="accent">{tp.qty_sold}</Badge>
                    </Td>
                    <Td align="right" className="font-medium tabular-nums">
                      {formatRupiah(tp.revenue)}
                    </Td>
                  </tr>
                ))}
              </TableBody>
            </Table>
          )}
        </Card>
      </div>
    </div>
  )
}
