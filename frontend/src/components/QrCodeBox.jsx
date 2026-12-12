import { useEffect, useState } from 'react'
import QRCode from 'qrcode'

export default function QrCodeBox({ value, size = 128, label = 'QR Code' }) {
  const [dataUrl, setDataUrl] = useState('')

  useEffect(() => {
    let active = true
    if (!value) return
    QRCode.toDataURL(value, { width: size * 2, margin: 1, color: { dark: '#1C1C1A', light: '#FFFFFF' } })
      .then((url) => {
        if (active) setDataUrl(url)
      })
      .catch(() => null)
    return () => {
      active = false
    }
  }, [value, size])

  if (!value || !dataUrl) return null

  return (
    <div className="inline-flex rounded-card border border-border bg-white p-2 shadow-sm">
      <img src={dataUrl} alt={label} width={size} height={size} className="block rounded" />
    </div>
  )
}
