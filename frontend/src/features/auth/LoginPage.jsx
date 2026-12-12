import { useEffect, useState } from 'react'
import { Link, useLocation } from 'react-router-dom'
import { ShieldCheck, Sparkles, User } from 'lucide-react'
import Button from '../../components/Button'
import Input from '../../components/Input'
import { cx } from '../../lib/cx'
import AuthShell from './AuthShell'
import { useAuth } from './useAuth'

const DEMO_ACCOUNTS = {
  customer: { label: 'Uji Coba Pengunjung', button: 'Masuk Sekali Klik (Akun Demo Pengunjung)', email: 'pelanggan@omnishelf.id', password: 'pelanggan123' },
  admin: { label: 'Uji Coba Admin', button: 'Masuk Sekali Klik (Akun Demo Admin)', email: 'Barangbekas@gmail.com', password: 'BarangBekas123' },
}

export default function LoginPage({ admin = false }) {
  const { login } = useAuth()
  const location = useLocation()
  const [email, setEmail] = useState(location.state?.email ?? '')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)
  const notice = location.state?.notice
  const demo = admin ? DEMO_ACCOUNTS.admin : DEMO_ACCOUNTS.customer

  useEffect(() => {
    setError('')
    setPassword('')
  }, [admin])

  async function submitCredentials(targetEmail, targetPassword) {
    setError('')
    setLoading(true)
    try {
      await login(targetEmail, targetPassword, admin ? 'admin' : undefined)
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  async function onSubmit(e) {
    e.preventDefault()
    if (!email.trim() || !password) {
      setError('Email dan password wajib diisi.')
      return
    }
    await submitCredentials(email, password)
  }

  function handleDemoLogin() {
    setEmail(demo.email)
    setPassword(demo.password)
    submitCredentials(demo.email, demo.password)
  }

  return (
    <AuthShell
      title={admin ? 'Masuk Admin' : 'Masuk'}
      subtitle={admin ? 'Khusus pengelola toko.' : 'Masuk untuk mulai belanja.'}
      footer={
        admin ? (
          <Link to="/" className="text-accent underline">
            Kembali ke toko
          </Link>
        ) : (
          <>
            Belum punya akun?{' '}
            <Link to="/register" className="text-accent underline">
              Daftar
            </Link>
          </>
        )
      }
    >
      <div className="grid grid-cols-2 gap-1 rounded-input border border-border bg-surface-muted p-1" role="tablist" aria-label="Pilih tipe login">
        <Link
          to="/login"
          role="tab"
          aria-selected={!admin}
          className={cx(
            'flex items-center justify-center gap-1.5 rounded-input px-3 py-2 text-xs font-medium transition-colors',
            !admin ? 'bg-surface text-ink shadow-sm' : 'text-ink-muted hover:text-ink',
          )}
        >
          <User className="size-3.5" aria-hidden="true" />
          Pengunjung
        </Link>
        <Link
          to="/admin/login"
          role="tab"
          aria-selected={admin}
          className={cx(
            'flex items-center justify-center gap-1.5 rounded-input px-3 py-2 text-xs font-medium transition-colors',
            admin ? 'bg-surface text-ink shadow-sm' : 'text-ink-muted hover:text-ink',
          )}
        >
          <ShieldCheck className="size-3.5" aria-hidden="true" />
          Admin Toko
        </Link>
      </div>

      <form onSubmit={onSubmit} className="flex flex-col gap-4" noValidate>
        {notice && (
          <p role="status" className="rounded-input bg-accent-soft p-3 text-sm text-accent">
            {notice}
          </p>
        )}
        <Input label="Email" type="email" autoComplete="email" value={email} onChange={(e) => setEmail(e.target.value)} />
        <Input label="Password" type="password" autoComplete="current-password" value={password} onChange={(e) => setPassword(e.target.value)} />
        {error && (
          <p role="alert" className="text-sm text-danger">
            {error}
          </p>
        )}
        <Button type="submit" size="lg" loading={loading}>
          Masuk
        </Button>
      </form>

      <div className="flex flex-col gap-2 rounded-input border border-border bg-surface-muted p-3.5">
        <div className="flex items-center justify-between gap-2">
          <span className="text-xs font-medium text-ink">{demo.label}</span>
          <span className="font-mono text-[11px] text-ink-muted">{demo.email}</span>
        </div>
        <Button type="button" variant="secondary" size="sm" loading={loading} onClick={handleDemoLogin}>
          <Sparkles className="size-3.5 text-accent" aria-hidden="true" />
          {demo.button}
        </Button>
      </div>
    </AuthShell>
  )
}
