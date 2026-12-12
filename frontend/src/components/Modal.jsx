import { useEffect, useId, useRef } from 'react'
import { X } from 'lucide-react'
import { cx } from '../lib/cx'
import Button from './Button'

// Modal menggunakan elemen <dialog> bawaan browser agar aksesibel dan tidak terpotong container.
export default function Modal({ open, onClose, title, size = 'md', children }) {
  const ref = useRef(null)
  const titleId = useId()

  useEffect(() => {
    const dialog = ref.current
    if (!dialog) return

    if (open && !dialog.open) {
      dialog.showModal()
    } else if (!open && dialog.open) {
      dialog.close()
    }
  }, [open])

  if (!open) return null

  const widths = {
    sm: 'max-w-md',
    md: 'max-w-xl',
    lg: 'max-w-2xl',
  }

  return (
    <dialog
      ref={ref}
      aria-labelledby={titleId}
      onCancel={(e) => {
        e.preventDefault()
        onClose()
      }}
      onClick={(e) => {
        if (e.target === ref.current) onClose()
      }}
      className={cx(
        'm-auto w-[calc(100%-2rem)] rounded-card border border-border bg-surface p-0 text-ink shadow-lg',
        'backdrop:bg-black/45',
        widths[size],
      )}
    >
      <div className="flex items-center justify-between border-b border-border px-5 py-4">
        <h2 id={titleId} className="text-base font-semibold text-ink">
          {title}
        </h2>
        <Button variant="ghost" size="sm" onClick={onClose} aria-label="Tutup dialog">
          <X className="size-4" aria-hidden="true" />
        </Button>
      </div>
      <div className="p-5">{children}</div>
    </dialog>
  )
}
