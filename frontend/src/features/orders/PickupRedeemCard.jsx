import { useEffect, useState } from 'react'
import { QrCode } from 'lucide-react'
import { adminOpsApi } from '../../api/adminOps'
import Badge from '../../components/Badge'
import Button from '../../components/Button'
import Card from '../../components/Card'
import Input from '../../components/Input'

function extractCode(raw) {
  const cleaned = raw.trim().toUpperCase()
  const match = cleaned.match(/OMN-[A-Z0-9]+/)
  return match ? match[0] : cleaned
}

export default function PickupRedeemCard({ initialCode = '', onRedeemed }) {
  const [pickupCode, setPickupCode] = useState(initialCode)
  const [redeeming, setRedeeming] = useState(false)
  const [result, setResult] = useState(null)
  const [error, setError] = useState('')

  useEffect(() => {
    if (initialCode) setPickupCode(extractCode(initialCode))
  }, [initialCode])

  async function handleRedeem(e) {
    e.preventDefault()
    const code = extractCode(pickupCode)
    if (!code) return
    setError('')
    setResult(null)
    setRedeeming(true)
    try {
      const order = await adminOpsApi.redeemPickup(code)
      setResult(order)
      setPickupCode('')
      onRedeemed?.(order)
    } catch (err) {
      setError(err.message || 'Kode pengambilan tidak valid.')
    } finally {
      setRedeeming(false)
    }
  }

  return (
    <Card className="flex flex-col gap-3">
      <form onSubmit={handleRedeem} className="flex flex-col gap-3 sm:flex-row sm:items-end">
        <Input
          label="Tukar Kode / Scan QR Pengambilan Pesanan Online"
          placeholder="Masukkan atau scan kode, misal: OMN-8K4P2X"
          value={pickupCode}
          onChange={(e) => setPickupCode(e.target.value.toUpperCase())}
          className="flex-1"
        />
        <Button type="submit" variant="secondary" loading={redeeming} disabled={!pickupCode.trim()}>
          <QrCode className="size-4" aria-hidden="true" />
          Verifikasi &amp; Serahkan
        </Button>
      </form>
      {error && <p className="text-sm text-danger">{error}</p>}
      {result && (
        <div className="flex flex-wrap items-center justify-between gap-2 rounded-input border border-success bg-success-soft px-3 py-2 text-sm text-success">
          <span>
            Pesanan <strong>{result.order_number}</strong> a.n. <strong>{result.customer_name}</strong> selesai diserahkan.
          </span>
          <Badge tone="success">Selesai</Badge>
        </div>
      )}
    </Card>
  )
}
