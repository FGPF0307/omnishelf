import { useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import { api } from '../../api/client'
import Button from '../../components/Button'
import Input from '../../components/Input'
import AuthShell from './AuthShell'

export default function RegisterPage() {
  const navigate = useNavigate()
  const [form, setForm] = useState({ name: '', email: '', phone: '', password: '', confirm: '' })
  const [error, setError] = useState('')
  const [loading, setLoading] = useState(false)

  function set(key) {
    return (e) => setForm((f) => ({ ...f, [key]: e.target.value }))
  }

  async function onSubmit(e) {
    e.preventDefault()
    setError('')
    if (!form.name.trim() || !form.email.trim() || !form.phone.trim() || !form.password) {
      setError('Semua kolom wajib diisi.')
      return
    }
    if (form.password.length < 8) {
      setError('Password minimal 8 karakter.')
      return
    }
    if (form.password !== form.confirm) {
      setError('Konfirmasi password tidak sama.')
      return
    }
    setLoading(true)
    try {
      await api.post('/auth/register', {
        name: form.name,
        email: form.email,
        phone: form.phone,
        password: form.password,
      })
      navigate('/login', {
        replace: true,
        state: { email: form.email, notice: 'Akun berhasil dibuat. Silakan masuk.' },
      })
    } catch (err) {
      setError(err.message)
      setLoading(false)
    }
  }

  return (
    <AuthShell
      title="Buat akun"
      subtitle="Daftar untuk belanja di toko kami."
      footer={
        <>
          Sudah punya akun?{' '}
          <Link to="/login" className="text-accent underline">
            Masuk
          </Link>
        </>
      }
    >
      <form onSubmit={onSubmit} className="flex flex-col gap-4" noValidate>
        <Input label="Nama" autoComplete="name" value={form.name} onChange={set('name')} />
        <Input label="Email" type="email" autoComplete="email" value={form.email} onChange={set('email')} />
        <Input
          label="No. telepon"
          type="tel"
          autoComplete="tel"
          placeholder="08xxxxxxxxxx"
          hint="Format 08.. atau +62.."
          value={form.phone}
          onChange={set('phone')}
        />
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
        {error && (
          <p role="alert" className="text-sm text-danger">
            {error}
          </p>
        )}
        <Button type="submit" size="lg" loading={loading}>
          Daftar
        </Button>
      </form>
    </AuthShell>
  )
}
