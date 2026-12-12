import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { Check } from 'lucide-react'
import { api } from '../../api/client'
import Button from '../../components/Button'
import Input from '../../components/Input'
import { cx } from '../../lib/cx'
import AuthShell from '../auth/AuthShell'
import { useAuth } from '../auth/useAuth'

const steps = ['Kunci', 'Toko', 'Admin', 'Selesai']

const emptyForm = {
  token: '',
  storeName: '',
  storeAddress: '',
  storePhone: '',
  storeHours: '',
  adminName: '',
  adminEmail: '',
  adminPhone: '',
  password: '',
  confirm: '',
}

function validate(step, f) {
  if (step === 0 && !f.token.trim()) return 'Kode setup wajib diisi.'
  if (step === 1 && !f.storeName.trim()) return 'Nama toko wajib diisi.'
  if (step === 2) {
    if (!f.adminName.trim() || !f.adminEmail.trim()) return 'Nama dan email admin wajib diisi.'
    if (f.password.length < 8) return 'Password minimal 8 karakter.'
    if (f.password !== f.confirm) return 'Konfirmasi password tidak sama.'
  }
  return ''
}

function Stepper({ current }) {
  return (
    <ol className="flex items-center gap-2" aria-label="Langkah setup">
      {steps.map((label, i) => (
        <li key={label} className="flex flex-1 flex-col gap-1" aria-current={i === current ? 'step' : undefined}>
          <span className={cx('h-1.5 rounded-full', i <= current ? 'bg-accent' : 'bg-surface-muted')} />
          <span className={cx('flex items-center gap-1 text-xs', i === current ? 'text-ink' : 'text-ink-muted')}>
            {i < current && <Check className="size-3" aria-hidden="true" />}
            {i + 1}. {label}
          </span>
        </li>
      ))}
    </ol>
  )
}

function Summary({ rows }) {
  return (
    <dl className="grid gap-3 rounded-input bg-surface-muted p-4 text-sm sm:grid-cols-[8rem_1fr]">
      {rows.map(([label, value]) => (
        <div key={label} className="contents">
          <dt className="text-ink-muted">{label}</dt>
          <dd className="break-words text-ink">{value || '-'}</dd>
        </div>
      ))}
    </dl>
  )
}

export default function SetupPage() {
  const navigate = useNavigate()
  const { reload } = useAuth()
  const [step, setStep] = useState(0)
  const [form, setForm] = useState(emptyForm)
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  function set(key) {
    return (e) => setForm((f) => ({ ...f, [key]: e.target.value }))
  }

  function next() {
    const message = validate(step, form)
    setError(message)
    if (!message) setStep(step + 1)
  }

  function back() {
    setError('')
    setStep(step - 1)
  }

  async function submit() {
    setError('')
    setLoading(true)
    try {
      await api.post('/setup', {
        setup_token: form.token.trim(),
        store: {
          name: form.storeName,
          address: form.storeAddress,
          phone: form.storePhone,
          open_hours: form.storeHours,
        },
        admin: {
          name: form.adminName,
          email: form.adminEmail,
          phone: form.adminPhone,
          password: form.password,
        },
      })
      await reload()
      navigate('/admin/login', {
        replace: true,
        state: { email: form.adminEmail, notice: 'Setup selesai. Silakan masuk sebagai admin.' },
      })
    } catch (err) {
      setError(err.message)
      if (err.code === 'invalid_setup_token') setStep(0)
      setLoading(false)
    }
  }

  return (
    <AuthShell
      wide
      title="Setup toko"
      subtitle="Langkah sekali jalan untuk menyiapkan toko dan akun admin."
    >
      <Stepper current={step} />

      <form
        className="flex flex-col gap-4"
        noValidate
        onSubmit={(e) => {
          e.preventDefault()
          if (step < 3) next()
          else submit()
        }}
      >
        {step === 0 && (
          <Input
            label="Kode setup"
            type="password"
            autoComplete="off"
            hint="Isi dengan SETUP_TOKEN dari file .env."
            value={form.token}
            onChange={set('token')}
          />
        )}

        {step === 1 && (
          <>
            <Input label="Nama toko" value={form.storeName} onChange={set('storeName')} />
            <Input label="Alamat" value={form.storeAddress} onChange={set('storeAddress')} />
            <div className="grid gap-4 sm:grid-cols-2">
              <Input label="Telepon toko" value={form.storePhone} onChange={set('storePhone')} />
              <Input
                label="Jam buka"
                placeholder="Senin-Sabtu 08.00-20.00"
                value={form.storeHours}
                onChange={set('storeHours')}
              />
            </div>
          </>
        )}

        {step === 2 && (
          <>
            <Input label="Nama admin" autoComplete="name" value={form.adminName} onChange={set('adminName')} />
            <div className="grid gap-4 sm:grid-cols-2">
              <Input
                label="Email admin"
                type="email"
                autoComplete="email"
                value={form.adminEmail}
                onChange={set('adminEmail')}
              />
              <Input
                label="Telepon admin (opsional)"
                type="tel"
                placeholder="08xxxxxxxxxx"
                value={form.adminPhone}
                onChange={set('adminPhone')}
              />
            </div>
            <Input
              label="Password"
              type="password"
              autoComplete="new-password"
              hint="Minimal 8 karakter."
              value={form.password}
              onChange={set('password')}
            />
            <Input
              label="Ulangi password"
              type="password"
              autoComplete="new-password"
              value={form.confirm}
              onChange={set('confirm')}
            />
          </>
        )}

        {step === 3 && (
          <>
            <p className="text-ink-muted">Periksa data di bawah. Kalau sudah benar, selesaikan setup.</p>
            <Summary
              rows={[
                ['Nama toko', form.storeName],
                ['Alamat', form.storeAddress],
                ['Telepon toko', form.storePhone],
                ['Jam buka', form.storeHours],
                ['Nama admin', form.adminName],
                ['Email admin', form.adminEmail],
                ['Telepon admin', form.adminPhone],
              ]}
            />
          </>
        )}

        {error && (
          <p role="alert" className="text-sm text-danger">
            {error}
          </p>
        )}

        <div className="flex justify-between gap-3">
          <Button variant="secondary" onClick={back} disabled={step === 0 || loading}>
            Kembali
          </Button>
          <Button type="submit" loading={loading}>
            {step < 3 ? 'Lanjut' : 'Selesaikan setup'}
          </Button>
        </div>
      </form>
    </AuthShell>
  )
}
