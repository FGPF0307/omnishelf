import { Hammer } from 'lucide-react'
import Card from './Card'

export default function ComingSoon({ title, step }) {
  return (
    <div className="flex flex-col gap-4">
      <h1 className="text-2xl font-semibold text-ink">{title}</h1>
      <Card className="flex flex-col items-center gap-3 py-12 text-center">
        <Hammer className="size-8 text-ink-muted" aria-hidden="true" />
        <p className="font-medium text-ink">Halaman ini belum dibuat</p>
        <p className="text-sm text-ink-muted">Dikerjakan pada {step}.</p>
      </Card>
    </div>
  )
}
