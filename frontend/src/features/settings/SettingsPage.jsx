import { useEffect, useState } from 'react'
import { QrCode, Save, Store, Upload } from 'lucide-react'
import { adminOpsApi } from '../../api/adminOps'
import Button from '../../components/Button'
import Card from '../../components/Card'
import Input from '../../components/Input'
import CustomerListSection from './CustomerListSection'

export default function SettingsPage() {
  const [form, setForm] = useState({
    name: '',
    address: '',
    phone: '',
    open_hours: '',
    bank_name: '',
    bank_account_number: '',
    bank_account_name: '',
    order_expiry_hours: '6',
  })
  const [qrisPath, setQrisPath] = useState('')
  const [customers, setCustomers] = useState([])
  const [loading, setLoading] = useState(true)
  const [saving, setSaving] = useState(false)
  const [uploadingQris, setUploadingQris] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  useEffect(() => {
    Promise.all([adminOpsApi.getStore(), adminOpsApi.listCustomers()])
      .then(([store, cust]) => {
        setForm({
          name: store.name || '',
          address: store.address || '',
          phone: store.phone || '',
          open_hours: store.open_hours || '',
          bank_name: store.bank_name || '',
          bank_account_number: store.bank_account_number || '',
          bank_account_name: store.bank_account_name || '',
          order_expiry_hours: String(store.order_expiry_hours || 6),
        })
        setQrisPath(store.qris_image_path || '')
        setCustomers(cust.items ?? [])
      })
      .catch((err) => setError(err.message || 'Gagal memuat pengaturan toko.'))
      .finally(() => setLoading(false))
  }, [])

  const setField = (key) => (e) => setForm((f) => ({ ...f, [key]: e.target.value }))

  async function handleSaveStore(e) {
    e.preventDefault()
    setError('')
    setMessage('')
    setSaving(true)
    try {
      const updated = await adminOpsApi.updateStore({ ...form, order_expiry_hours: Number(form.order_expiry_hours || 6) })
      setQrisPath(updated.qris_image_path || '')
      setMessage('Pengaturan toko berhasil disimpan.')
    } catch (err) {
      setError(err.message || 'Gagal menyimpan pengaturan.')
    } finally {
      setSaving(false)
    }
  }

  async function handleUploadQRIS(e) {
    const file = e.target.files?.[0]
    if (!file) return
    setError('')
    setMessage('')
    setUploadingQris(true)
    try {
      const updated = await adminOpsApi.uploadQRIS(file)
      setQrisPath(updated.qris_image_path || '')
      setMessage('Gambar QRIS toko berhasil diperbarui.')
    } catch (err) {
      setError(err.message || 'Gagal mengunggah QRIS.')
    } finally {
      setUploadingQris(false)
    }
  }

  async function handleResetPassword(target, newPassword) {
    setError('')
    setMessage('')
    try {
      await adminOpsApi.resetCustomerPassword(target.id, newPassword)
      setMessage(`Password untuk ${target.email} berhasil direset.`)
      return true
    } catch (err) {
      setError(err.message || 'Gagal mereset password pelanggan.')
      return false
    }
  }

  if (loading) return <Card className="h-48 animate-pulse bg-surface-muted" />

  return (
    <div className="flex flex-col gap-6">
      <div>
        <h1 className="text-2xl font-semibold text-ink">Pengaturan Toko</h1>
        <p className="text-sm text-ink-muted">Kelola profil toko, rekening transfer, QRIS, dan akun pelanggan.</p>
      </div>

      {message && <div className="rounded-card border border-success bg-success-soft px-4 py-3 text-sm text-success">{message}</div>}
      {error && <div role="alert" className="rounded-card border border-danger bg-danger-soft px-4 py-3 text-sm text-danger">{error}</div>}

      <div className="grid gap-6 lg:grid-cols-[1.4fr_1fr]">
        <Card>
          <form onSubmit={handleSaveStore} className="flex flex-col gap-4">
            <h2 className="flex items-center gap-2 text-base font-semibold text-ink">
              <Store className="size-4 text-accent" aria-hidden="true" />
              Profil &amp; Pembayaran Toko
            </h2>

            <div className="grid gap-4 sm:grid-cols-2">
              <Input label="Nama toko" value={form.name} onChange={setField('name')} required />
              <Input label="Nomor telepon" value={form.phone} onChange={setField('phone')} />
            </div>

            <Input label="Alamat toko" value={form.address} onChange={setField('address')} />

            <div className="grid gap-4 sm:grid-cols-2">
              <Input label="Jam buka" value={form.open_hours} onChange={setField('open_hours')} placeholder="Setiap hari 08.00 - 20.00" />
              <Input label="Batas bayar pesanan (jam)" type="number" min="1" max="168" value={form.order_expiry_hours} onChange={setField('order_expiry_hours')} required />
            </div>

            <div className="grid gap-4 border-t border-border pt-4 sm:grid-cols-3">
              <Input label="Nama Bank" placeholder="BCA / BRI / Mandiri" value={form.bank_name} onChange={setField('bank_name')} />
              <Input label="No. Rekening" value={form.bank_account_number} onChange={setField('bank_account_number')} />
              <Input label="Atas Nama" value={form.bank_account_name} onChange={setField('bank_account_name')} />
            </div>

            <div className="flex justify-end">
              <Button type="submit" loading={saving}>
                <Save className="size-4" aria-hidden="true" />
                Simpan Pengaturan
              </Button>
            </div>
          </form>
        </Card>

        <Card className="flex flex-col gap-4">
          <h2 className="flex items-center gap-2 text-base font-semibold text-ink">
            <QrCode className="size-4 text-accent" aria-hidden="true" />
            Gambar QRIS Toko
          </h2>
          <div className="flex aspect-square max-h-64 items-center justify-center overflow-hidden rounded-card border border-border bg-surface-muted">
            {qrisPath ? <img src={qrisPath} alt="QRIS Toko" className="size-full object-contain p-2" /> : <p className="text-xs text-ink-muted">Belum ada gambar QRIS diunggah</p>}
          </div>
          <label className="inline-flex cursor-pointer items-center justify-center gap-2 rounded-card border border-border bg-surface px-4 py-2.5 text-sm font-medium text-ink hover:bg-surface-muted">
            <Upload className="size-4" aria-hidden="true" />
            {uploadingQris ? 'Mengunggah...' : 'Pilih & Unggah QRIS'}
            <input type="file" accept="image/jpeg,image/png,image/webp" onChange={handleUploadQRIS} disabled={uploadingQris} className="sr-only" />
          </label>
        </Card>
      </div>

      <CustomerListSection customers={customers} onResetPassword={handleResetPassword} />
    </div>
  )
}
