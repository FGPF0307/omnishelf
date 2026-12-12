export default function LogoMark({ className = 'size-8' }) {
  return (
    <svg viewBox="0 0 32 32" className={className} aria-hidden="true">
      <rect width="32" height="32" rx="8" className="fill-accent" />
      <rect x="7" y="9" width="18" height="3" rx="1.5" className="fill-on-accent" />
      <rect x="7" y="14.5" width="18" height="3" rx="1.5" className="fill-on-accent" />
      <rect x="7" y="20" width="18" height="3" rx="1.5" className="fill-on-accent" />
    </svg>
  )
}
