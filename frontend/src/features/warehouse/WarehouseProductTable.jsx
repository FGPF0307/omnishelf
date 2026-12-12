import { ArrowUpDown, Package, PackagePlus, Pencil, Trash2 } from 'lucide-react'
import Badge from '../../components/Badge'
import Button from '../../components/Button'
import { Table, TableBody, TableHead, Td, Th } from '../../components/Table'
import { cx } from '../../lib/cx'
import { formatRupiah } from '../../lib/format'

function stockBadge(product) {
  if (product.available_stock <= 0) return <Badge tone="danger">Habis</Badge>
  if (product.available_stock <= product.min_stock) return <Badge tone="warning">Menipis</Badge>
  return <Badge tone="success">Aman</Badge>
}

function StockMeter({ product }) {
  const denom = Math.max(product.stock, product.min_stock * 2, 10)
  const availPct = Math.min(100, Math.round((product.available_stock / denom) * 100))
  const barColor =
    product.available_stock <= 0 ? 'bg-danger' : product.available_stock <= product.min_stock ? 'bg-warning' : 'bg-success'

  return (
    <div className="flex flex-col items-end gap-1">
      <div className="inline-flex items-center gap-2 tabular-nums">
        <span className="font-semibold text-ink">{product.available_stock}</span>
        <span className="text-xs text-ink-muted">/ {product.stock}</span>
        {stockBadge(product)}
      </div>
      <div className="h-1.5 w-28 overflow-hidden rounded-full bg-surface-muted">
        <div className={cx('h-full rounded-full transition-all', barColor)} style={{ width: `${availPct}%` }} />
      </div>
      {product.reserved > 0 && <span className="text-[11px] text-ink-muted tabular-nums">{product.reserved} terkunci pesanan</span>}
    </div>
  )
}

export default function WarehouseProductTable({ products, deletingId, onStockModal, onEdit, onDelete }) {
  return (
    <Table>
      <TableHead>
        <tr>
          <Th>Barang</Th>
          <Th>Kategori</Th>
          <Th align="right">Harga</Th>
          <Th align="right">Kapasitas Stok (Tersedia / Fisik)</Th>
          <Th>Status</Th>
          <Th align="right">Aksi</Th>
        </tr>
      </TableHead>
      <TableBody>
        {products.map((product) => (
          <tr key={product.id} className="hover:bg-surface-muted/50">
            <Td>
              <div className="flex items-center gap-3">
                <div className="flex size-11 shrink-0 items-center justify-center overflow-hidden rounded-input border border-border bg-surface-muted">
                  {product.image_url ? (
                    <img src={product.image_url} alt={product.name} className="size-full object-cover" />
                  ) : (
                    <Package className="size-4 text-ink-muted" aria-hidden="true" />
                  )}
                </div>
                <div className="min-w-0">
                  <p className="truncate font-medium text-ink">{product.name}</p>
                  <p className="font-mono text-xs text-ink-muted">{product.sku}</p>
                </div>
              </div>
            </Td>
            <Td className="text-ink-muted">{product.category_name || 'Tanpa kategori'}</Td>
            <Td align="right" className="font-medium tabular-nums">
              {formatRupiah(product.price)}
            </Td>
            <Td align="right">
              <StockMeter product={product} />
            </Td>
            <Td>
              <Badge tone={product.is_active ? 'accent' : 'neutral'}>{product.is_active ? 'Aktif' : 'Nonaktif'}</Badge>
            </Td>
            <Td align="right">
              <div className="inline-flex items-center gap-1">
                <Button size="sm" variant="ghost" onClick={() => onStockModal('in', product)} title="Catat barang masuk">
                  <PackagePlus className="size-4" aria-hidden="true" />
                  Masuk
                </Button>
                <Button size="sm" variant="ghost" onClick={() => onStockModal('adjust', product)} title="Koreksi stok">
                  <ArrowUpDown className="size-4" aria-hidden="true" />
                  Koreksi
                </Button>
                <Button size="sm" variant="ghost" onClick={() => onEdit(product)} aria-label={`Ubah ${product.name}`}>
                  <Pencil className="size-4" aria-hidden="true" />
                </Button>
                <Button
                  size="sm"
                  variant="ghost"
                  loading={deletingId === product.id}
                  onClick={() => onDelete(product)}
                  className="text-danger hover:bg-danger-soft"
                  aria-label={`Hapus ${product.name}`}
                >
                  <Trash2 className="size-4" aria-hidden="true" />
                </Button>
              </div>
            </Td>
          </tr>
        ))}
      </TableBody>
    </Table>
  )
}
