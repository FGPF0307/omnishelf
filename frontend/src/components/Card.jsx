import { cx } from '../lib/cx'

export default function Card({ as: Tag = 'div', padded = true, floating = false, className, ...props }) {
  return (
    <Tag
      className={cx(
        'rounded-card border border-border bg-surface',
        padded && 'p-5',
        floating && 'shadow-float',
        className,
      )}
      {...props}
    />
  )
}
