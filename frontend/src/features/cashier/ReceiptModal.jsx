import { Printer } from 'lucide-react'
import Button from '../../components/Button'
import Modal from '../../components/Modal'
import { formatDateTime, formatRupiah } from '../../lib/format'

export default function ReceiptModal({ sale, store, onClose }) {
  if (!sale) return null

  return (
    <Modal open={Boolean(sale)} onClose={onClose} title="Struk Transaksi" size="sm">
      <div className="print-receipt flex flex-col gap-3 font-mono text-xs text-ink">
        <div className="border-b border-dashed border-border pb-3 text-center">
          <p className="font-serif text-base font-semibold">{store?.name || 'Omnishelf'}</p>
          {store?.address && <p className="mt-0.5 text-[11px] text-ink-muted">{store.address}</p>}
          {store?.phone && <p className="text-[11px] text-ink-muted">Telp: {store.phone}</p>}
        </div>

        <div className="flex flex-col gap-1 border-b border-dashed border-border pb-2.5 text-[11px]">
          <div className="flex justify-between">
            <span className="text-ink-muted">No. Struk</span>
            <span className="font-semibold">{sale.invoice_number}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-ink-muted">Waktu</span>
            <span>{formatDateTime(sale.created_at)}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-ink-muted">Kasir</span>
            <span>{sale.cashier_name || 'Admin'}</span>
          </div>
          <div className="flex justify-between">
            <span className="text-ink-muted">Metode</span>
            <span>{sale.payment_method?.toUpperCase()}</span>
          </div>
        </div>

        <div className="flex flex-col gap-1.5 border-b border-dashed border-border pb-2.5">
          {(sale.items || []).map((it) => (
            <div key={it.id} className="flex justify-between gap-2">
              <div className="min-w-0">
                <p className="truncate font-sans font-medium">{it.product_name}</p>
                <p className="text-[11px] text-ink-muted tabular-nums">
                  {it.qty} × {formatRupiah(it.unit_price)}
                </p>
              </div>
              <span className="shrink-0 tabular-nums">{formatRupiah(it.subtotal)}</span>
            </div>
          ))}
        </div>

        <div className="flex flex-col gap-1 text-xs">
          <div className="flex justify-between text-sm font-bold">
            <span>TOTAL</span>
            <span className="tabular-nums">{formatRupiah(sale.total_amount)}</span>
          </div>
          <div className="flex justify-between text-ink-muted">
            <span>Dibayar</span>
            <span className="tabular-nums">{formatRupiah(sale.paid_amount)}</span>
          </div>
          <div className="flex justify-between text-ink-muted">
            <span>Kembalian</span>
            <span className="tabular-nums">{formatRupiah(sale.change_amount)}</span>
          </div>
        </div>

        {sale.note && (
          <p className="border-t border-dashed border-border pt-2 text-[11px] text-ink-muted">Catatan: {sale.note}</p>
        )}

        <p className="pt-1 text-center text-[11px] text-ink-muted">Terima kasih telah berbelanja.</p>
      </div>

      <div className="print-hidden mt-5 flex justify-end gap-2">
        <Button variant="secondary" onClick={onClose}>
          Tutup
        </Button>
        <Button onClick={() => window.print()}>
          <Printer className="size-4" aria-hidden="true" />
          Cetak Struk
        </Button>
      </div>
    </Modal>
  )
}
