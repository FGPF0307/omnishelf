const rupiahFormat = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 })

export function formatRupiah(value) {
  const amount = Math.round(Number(value) || 0)
  const sign = amount < 0 ? '-' : ''
  return `${sign}Rp ${rupiahFormat.format(Math.abs(amount))}`
}

const dateFormat = new Intl.DateTimeFormat('id-ID', {
  timeZone: 'Asia/Jakarta',
  day: 'numeric',
  month: 'short',
  year: 'numeric',
  hour: '2-digit',
  minute: '2-digit',
  hourCycle: 'h23',
})

export function formatDateTime(value) {
  const parts = dateFormat.formatToParts(new Date(value))
  const get = (type) => parts.find((p) => p.type === type)?.value ?? ''
  return `${get('day')} ${get('month')} ${get('year')}, ${get('hour')}.${get('minute')}`
}
