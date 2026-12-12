import { useEffect, useRef } from 'react'

/**
 * Menjalankan fungsi callback secara berkala saat tab browser aktif.
 */
export function usePolling(callback, intervalMs, enabled = true) {
  const saved = useRef(callback)

  useEffect(() => {
    saved.current = callback
  }, [callback])

  useEffect(() => {
    if (!enabled || intervalMs <= 0) return

    const run = () => {
      if (document.visibilityState === 'visible') {
        saved.current?.()
      }
    }

    const timer = setInterval(run, intervalMs)
    const onVisible = () => {
      if (document.visibilityState === 'visible') saved.current?.()
    }
    document.addEventListener('visibilitychange', onVisible)

    return () => {
      clearInterval(timer)
      document.removeEventListener('visibilitychange', onVisible)
    }
  }, [intervalMs, enabled])
}
