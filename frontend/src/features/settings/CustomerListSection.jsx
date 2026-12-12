import { useState } from 'react'
import { KeyRound } from 'lucide-react'
import Button from '../../components/Button'
import Card from '../../components/Card'
import Input from '../../components/Input'
import { Table, TableBody, TableHead, Td, Th } from '../../components/Table'
import { formatDateTime } from '../../lib/format'

export default function CustomerListSection({ customers, onResetPassword }) {
  const [target, setTarget] = useState(null)
  const [newPassword, setNewPassword] = useState('')

  async function handleSubmit(e) {
    e.preventDefault()
    if (!target) return
    const ok = await onResetPassword(target, newPassword)
    if (ok) {
      setTarget(null)
      setNewPassword('')
    }
  }

  return (
    <div className="flex flex-col gap-3">
      <h2 className="text-lg font-semibold text-ink">Daftar Pelanggan</h2>
      <Table>
        <TableHead>
          <tr>
            <Th>Nama</Th>
            <Th>Email</Th>
            <Th>Telepon</Th>
            <Th>Terdaftar</Th>
            <Th align="right">Aksi</Th>
          </tr>
        </TableHead>
        <TableBody>
          {customers.length === 0 ? (
            <tr>
              <Td className="py-8 text-center text-ink-muted" colSpan={5}>
                Belum ada pelanggan terdaftar.
              </Td>
            </tr>
          ) : (
            customers.map((c) => (
              <tr key={c.id}>
                <Td className="font-medium">{c.name}</Td>
                <Td className="text-ink-muted">{c.email}</Td>
                <Td className="text-ink-muted">{c.phone || '-'}</Td>
                <Td className="text-xs text-ink-muted">{formatDateTime(c.created_at)}</Td>
                <Td align="right">
                  <Button
                    size="sm"
                    variant="ghost"
                    onClick={() => {
                      setTarget(c)
                      setNewPassword('')
                    }}
                  >
                    <KeyRound className="size-4" aria-hidden="true" />
                    Reset Password
                  </Button>
                </Td>
              </tr>
            ))
          )}
        </TableBody>
      </Table>

      {target && (
        <Card className="border-accent bg-accent-soft">
          <form onSubmit={handleSubmit} className="flex flex-col gap-3 sm:flex-row sm:items-end">
            <Input
              label={`Password baru untuk ${target.name} (${target.email})`}
              type="password"
              minLength={8}
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              placeholder="Minimal 8 karakter"
              className="flex-1"
              required
            />
            <div className="flex gap-2">
              <Button type="submit">Simpan Password</Button>
              <Button variant="secondary" onClick={() => setTarget(null)}>
                Batal
              </Button>
            </div>
          </form>
        </Card>
      )}
    </div>
  )
}
