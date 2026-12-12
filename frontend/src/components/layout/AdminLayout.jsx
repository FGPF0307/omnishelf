import { useCallback, useEffect, useState } from 'react'
import { Link, NavLink, Outlet } from 'react-router-dom'
import { ClipboardList, ExternalLink, LayoutDashboard, LogOut, Receipt, Settings, Warehouse } from 'lucide-react'
import { adminOpsApi } from '../../api/adminOps'
import { useAuth } from '../../features/auth/useAuth'
import { usePolling } from '../../hooks/usePolling'
import { cx } from '../../lib/cx'
import Badge from '../Badge'
import Button, { buttonClass } from '../Button'
import LogoMark from '../LogoMark'
import ThemeToggle from '../ThemeToggle'
import AdminNotificationBell from './AdminNotificationBell'

const menu = [
  { to: '/admin', label: 'Dashboard', icon: LayoutDashboard, end: true },
  { to: '/admin/gudang', label: 'Gudang', icon: Warehouse, badgeKey: 'low_stock_products_count', tone: 'warning' },
  { to: '/admin/kasir', label: 'Kasir (POS)', icon: Receipt },
  { to: '/admin/pesanan', label: 'Pesanan', icon: ClipboardList, badgeKey: 'pending_confirmations', tone: 'info' },
  { to: '/admin/pengaturan', label: 'Pengaturan', icon: Settings },
]

function menuClass({ isActive }) {
  return cx(
    'flex items-center justify-between gap-2 whitespace-nowrap rounded-card px-3 py-2.5 text-sm font-medium transition-colors',
    isActive ? 'bg-accent-soft text-accent' : 'text-ink-muted hover:bg-surface-muted hover:text-ink',
  )
}

export default function AdminLayout() {
  const { user, logout } = useAuth()
  const [summary, setSummary] = useState(null)
  const [storeName, setStoreName] = useState('Omnishelf')

  const refreshSummary = useCallback(() => {
    adminOpsApi.getSummary().then(setSummary).catch(() => null)
  }, [])

  useEffect(() => {
    refreshSummary()
    adminOpsApi.getStore().then((s) => s?.name && setStoreName(s.name)).catch(() => null)
  }, [refreshSummary])

  usePolling(refreshSummary, 15000)

  return (
    <div className="flex min-h-screen flex-col bg-page md:flex-row">
      <aside className="flex flex-col border-b border-border bg-surface md:min-h-screen md:w-64 md:shrink-0 md:border-b-0 md:border-r">
        <div className="flex items-center justify-between px-4 py-4 md:border-b md:border-border md:px-5 md:py-5">
          <div className="flex min-w-0 items-center gap-2.5">
            <LogoMark />
            <div className="min-w-0">
              <p className="truncate font-serif text-lg font-semibold leading-tight text-ink">{storeName}</p>
              <p className="text-[11px] text-ink-muted">Operasional &amp; Gudang</p>
            </div>
          </div>
          <div className="flex items-center gap-1 md:hidden">
            <AdminNotificationBell summary={summary} />
            <Link to="/" className={buttonClass({ variant: 'ghost', size: 'sm' })} aria-label="Lihat Etalase">
              <ExternalLink className="size-4" aria-hidden="true" />
            </Link>
            <Button variant="ghost" size="sm" onClick={logout} aria-label="Keluar">
              <LogOut className="size-4" aria-hidden="true" />
            </Button>
            <ThemeToggle />
          </div>
        </div>

        <nav className="flex gap-1 overflow-x-auto px-3 py-2 md:flex-1 md:flex-col md:overflow-visible md:py-4" aria-label="Menu admin">
          {menu.map(({ to, label, icon: Icon, end, badgeKey, tone }) => {
            const count = badgeKey ? summary?.[badgeKey] || 0 : 0
            return (
              <NavLink key={to} to={to} end={end} className={menuClass}>
                <span className="flex items-center gap-3">
                  <Icon className="size-4.5 shrink-0" aria-hidden="true" />
                  {label}
                </span>
                {count > 0 && (
                  <Badge tone={tone} className="tabular-nums">
                    {count}
                  </Badge>
                )}
              </NavLink>
            )
          })}
        </nav>

        <div className="hidden border-t border-border p-4 md:block">
          <Link to="/" className={buttonClass({ variant: 'secondary', size: 'sm', className: 'w-full justify-between' })}>
            <span>Lihat Etalase Toko</span>
            <ExternalLink className="size-3.5" aria-hidden="true" />
          </Link>
        </div>
      </aside>

      <div className="flex min-w-0 flex-1 flex-col">
        <header className="hidden items-center justify-between gap-3 border-b border-border bg-surface px-6 py-3 md:flex">
          <span className="text-xs text-ink-muted">
            Masuk sebagai <strong className="font-medium text-ink">{user?.name}</strong>
          </span>
          <div className="flex items-center gap-2">
            <AdminNotificationBell summary={summary} />
            <Button variant="ghost" size="sm" onClick={logout}>
              <LogOut className="size-4" aria-hidden="true" />
              Keluar
            </Button>
            <ThemeToggle />
          </div>
        </header>
        <main className="mx-auto w-full max-w-6xl flex-1 p-5 sm:p-6">
          <Outlet />
        </main>
      </div>
    </div>
  )
}
