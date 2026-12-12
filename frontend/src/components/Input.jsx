import { useId } from 'react'
import { cx } from '../lib/cx'

export default function Input({ label, hint, error, id, className, ...props }) {
  const autoId = useId()
  const inputId = id ?? autoId
  const messageId = `${inputId}-message`
  const message = error || hint

  return (
    <div className={cx('flex flex-col gap-1.5', className)}>
      {label && (
        <label htmlFor={inputId} className="text-sm font-medium text-ink">
          {label}
        </label>
      )}
      <input
        id={inputId}
        aria-invalid={error ? true : undefined}
        aria-describedby={message ? messageId : undefined}
        className={cx(
          'h-11 w-full rounded-input border bg-surface-muted px-3 text-base text-ink',
          'placeholder:text-ink-muted focus:border-accent disabled:cursor-not-allowed disabled:opacity-50',
          error ? 'border-danger' : 'border-border',
        )}
        {...props}
      />
      {message && (
        <p id={messageId} className={cx('text-sm', error ? 'text-danger' : 'text-ink-muted')}>
          {message}
        </p>
      )}
    </div>
  )
}
