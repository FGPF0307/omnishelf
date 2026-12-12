import { useEffect, useState } from 'react'

function formatRemaining(ms) {
  const totalSec = Math.max(0, Math.floor(ms / 1000))
  const hours = Math.floor(totalSec / 3600)
  const mins = Math.floor((totalSec % 3600) / 60)
  const secs = totalSec % 60
  const pad = (n) => String(n).padStart(2, '0')
  return hours > 0 ? `${hours}j ${pad(mins)}m ${pad(secs)}d` : `${pad(mins)}m ${pad(secs)}d`
}

/**
 * Menghitung sisa waktu menuju targetIso secara real-time tiap detik.
 */
export function useCountdown(targetIso, active = true) {
  const targetMs = targetIso ? new Date(targetIso).getTime() : 0
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    if (!active || !targetMs) return
    setNow(Date.now())
    const timer = setInterval(() => setNow(Date.now()), 1000)
    return () => clearInterval(timer)
  }, [active, targetMs])

  if (!active || !targetMs) {
    return { remainingMs: 0, expired: false, formatted: '' }
  }

  const remainingMs = Math.max(0, targetMs - now)
  return {
    remainingMs,
    expired: remainingMs <= 0,
    formatted: formatRemaining(remainingMs),
  }
}
