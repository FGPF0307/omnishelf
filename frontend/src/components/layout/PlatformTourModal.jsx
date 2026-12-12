import { Link } from 'react-router-dom'
import { ArrowRight, Layers, Lock, QrCode, Receipt, Warehouse } from 'lucide-react'
import { buttonClass } from '../Button'
import Modal from '../Modal'

const steps = [
  {
    icon: Warehouse,
    title: '1. Satu Stok Pusat di Gudang',
    desc: 'Semua produk toko dikelola dari satu inventaris dengan riwayat pergerakan stok yang tercatat rapi.',
  },
  {
    icon: Lock,
    title: '2. Checkout Mengunci Stok Sementara',
    desc: 'Saat pelanggan memesan online, stok dikunci (reserved) agar tidak terbeli ganda di kasir toko.',
  },
  {
    icon: QrCode,
    title: '3. Konfirmasi & QR Ambil di Toko',
    desc: 'Setelah bukti bayar diverifikasi admin, sistem menerbitkan QR & kode pengambilan unik.',
  },
  {
    icon: Receipt,
    title: '4. Kasir POS Terhubung Langsung',
    desc: 'Pembelian langsung di toko dan penukaran kode pesanan online memakai layar kasir yang sama.',
  },
]

export default function PlatformTourModal({ open, onClose }) {
  return (
    <Modal open={open} onClose={onClose} title="Cara Kerja Platform Omnishelf" size="md">
      <div className="flex flex-col gap-4">
        <p className="flex items-center gap-2 text-sm text-ink-muted">
          <Layers className="size-4 shrink-0 text-accent" aria-hidden="true" />
          Platform omnichannel untuk toko ritel &amp; UMKM yang menyatukan etalase online, kasir, dan gudang.
        </p>

        <div className="grid gap-3 sm:grid-cols-2">
          {steps.map(({ icon: Icon, title, desc }) => (
            <div key={title} className="rounded-card border border-border bg-surface-muted p-3.5">
              <p className="flex items-center gap-2 text-sm font-semibold text-ink">
                <Icon className="size-4 shrink-0 text-accent" aria-hidden="true" />
                {title}
              </p>
              <p className="mt-1 text-xs leading-relaxed text-ink-muted">{desc}</p>
            </div>
          ))}
        </div>

        <div className="flex flex-wrap items-center justify-between gap-3 border-t border-border pt-3">
          <span className="text-xs text-ink-muted">Ingin mencoba sisi pengelolaan toko &amp; kasir?</span>
          <Link to="/admin/login" onClick={onClose} className={buttonClass({ size: 'sm' })}>
            Buka Portal Staff / Admin
            <ArrowRight className="size-4" aria-hidden="true" />
          </Link>
        </div>
      </div>
    </Modal>
  )
}
