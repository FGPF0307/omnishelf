import { Link } from 'react-router-dom'
import { buttonClass } from './Button'

export default function NotFoundPage() {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-page px-4 text-center">
      <p className="text-5xl font-semibold text-ink">404</p>
      <p className="text-ink-muted">Halaman yang kamu cari tidak ditemukan.</p>
      <Link to="/" className={buttonClass()}>
        Kembali ke beranda
      </Link>
    </div>
  )
}
