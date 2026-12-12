import { Loader2 } from 'lucide-react'
import { Link, Navigate, Outlet, useLocation } from 'react-router-dom'
import Button, { buttonClass } from '../../components/Button'
import { useAuth } from './useAuth'

function FullPage({ children }) {
  return (
    <div className="flex min-h-screen flex-col items-center justify-center gap-4 bg-page px-4 text-center">
      {children}
    </div>
  )
}

export function SetupGate() {
  const { loading, failed, initialized, reload } = useAuth()
  const { pathname } = useLocation()

  if (loading) {
    return (
      <FullPage>
        <Loader2 className="size-8 animate-spin text-accent" aria-label="Memuat" />
      </FullPage>
    )
  }

  if (failed) {
    return (
      <FullPage>
        <p className="text-lg font-semibold text-ink">Tidak bisa terhubung ke server.</p>
        <p className="text-ink-muted">Pastikan backend sudah jalan, lalu coba lagi.</p>
        <Button onClick={reload}>Coba lagi</Button>
      </FullPage>
    )
  }

  if (!initialized && pathname !== '/setup') return <Navigate to="/setup" replace />
  if (initialized && pathname === '/setup') return <Navigate to="/" replace />

  return <Outlet />
}

export function GuestOnly() {
  const { user } = useAuth()
  const location = useLocation()
  if (user) {
    const dest = user.role === 'admin' ? '/admin' : location.state?.from || '/'
    return <Navigate to={dest} replace />
  }
  return <Outlet />
}

export function RequireAdmin() {
  const { user } = useAuth()
  const location = useLocation()

  if (!user) return <Navigate to="/admin/login" replace state={{ from: location.pathname }} />

  if (user.role !== 'admin') {
    return (
      <FullPage>
        <p className="text-5xl font-semibold text-ink">403</p>
        <p className="text-ink-muted">Halaman ini hanya untuk admin.</p>
        <Link to="/" className={buttonClass()}>
          Kembali ke beranda
        </Link>
      </FullPage>
    )
  }

  return <Outlet />
}
