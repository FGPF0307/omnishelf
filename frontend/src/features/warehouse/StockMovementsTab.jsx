import { History } from 'lucide-react'
import Badge from '../../components/Badge'
import Card from '../../components/Card'
import { Table, TableBody, TableHead, Td, Th } from '../../components/Table'
import { formatDateTime } from '../../lib/format'

const typeMeta = {
  in: { label: 'Barang Masuk', tone: 'success' },
  adjust: { label: 'Koreksi', tone: 'warning' },
  sale: { label: 'Penjualan Kasir', tone: 'accent' },
  order_confirm: { label: 'Pesanan Online', tone: 'info' },
}

export default function StockMovementsTab({ movements, loading }) {
  if (loading) {
    return <Card className="h-40 animate-pulse bg-surface-muted" />
  }

  if (movements.length === 0) {
    return (
      <Card className="flex flex-col items-center gap-2 py-12 text-center">
        <History className="size-8 text-ink-muted" aria-hidden="true" />
        <p className="font-medium text-ink">Belum ada riwayat pergerakan stok</p>
        <p className="text-sm text-ink-muted">
          Catatan barang masuk, koreksi stok, dan penjualan akan terekam di sini secara otomatis.
        </p>
      </Card>
    )
  }

  return (
    <Table>
      <TableHead>
        <tr>
          <Th>Waktu</Th>
          <Th>Barang</Th>
          <Th>Jenis</Th>
          <Th align="right">Perubahan</Th>
          <Th align="right">Sebelum → Sesudah</Th>
          <Th>Catatan</Th>
          <Th>Oleh</Th>
        </tr>
      </TableHead>
      <TableBody>
        {movements.map((m) => {
          const meta = typeMeta[m.type] || { label: m.type, tone: 'neutral' }
          return (
            <tr key={m.id} className="hover:bg-surface-muted/50">
              <Td className="whitespace-nowrap text-xs text-ink-muted">{formatDateTime(m.created_at)}</Td>
              <Td>
                <p className="font-medium text-ink">{m.product_name}</p>
                <p className="font-mono text-xs text-ink-muted">{m.sku}</p>
              </Td>
              <Td>
                <Badge tone={meta.tone}>{meta.label}</Badge>
              </Td>
              <Td align="right" className="font-semibold tabular-nums">
                <span className={m.delta >= 0 ? 'text-success' : 'text-danger'}>
                  {m.delta >= 0 ? `+${m.delta}` : m.delta}
                </span>
              </Td>
              <Td align="right" className="text-xs text-ink-muted tabular-nums">
                {m.stock_before} → <strong className="text-ink">{m.stock_after}</strong>
              </Td>
              <Td className="max-w-xs truncate text-xs text-ink-muted">{m.note || '-'}</Td>
              <Td className="text-xs text-ink-muted">{m.user_name || 'Sistem'}</Td>
            </tr>
          )
        })}
      </TableBody>
    </Table>
  )
}
