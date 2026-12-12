import { cx } from '../lib/cx'

// Table menyediakan wadah tabel yang konsisten untuk halaman operasional admin.
export function Table({ children, className }) {
  return (
    <div className={cx('overflow-x-auto rounded-card border border-border bg-surface', className)}>
      <table className="w-full border-collapse text-left text-sm">{children}</table>
    </div>
  )
}

export function TableHead({ children }) {
  return (
    <thead className="border-b border-border bg-surface-muted text-xs font-medium uppercase tracking-wide text-ink-muted">
      {children}
    </thead>
  )
}

export function TableBody({ children }) {
  return <tbody className="divide-y divide-border">{children}</tbody>
}

export function Th({ children, className, align = 'left' }) {
  return (
    <th
      scope="col"
      className={cx(
        'whitespace-nowrap px-4 py-3 font-medium',
        align === 'right' && 'text-right',
        className,
      )}
    >
      {children}
    </th>
  )
}

export function Td({ children, className, align = 'left' }) {
  return (
    <td
      className={cx(
        'px-4 py-3 align-middle text-ink',
        align === 'right' && 'text-right',
        className,
      )}
    >
      {children}
    </td>
  )
}
