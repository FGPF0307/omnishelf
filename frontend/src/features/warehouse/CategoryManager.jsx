import { useState } from 'react'
import { Check, Pencil, Plus, Tag, Trash2, X } from 'lucide-react'
import { warehouseApi } from '../../api/warehouse'
import Badge from '../../components/Badge'
import Button from '../../components/Button'
import Card from '../../components/Card'
import Input from '../../components/Input'
import { Table, TableBody, TableHead, Td, Th } from '../../components/Table'

export default function CategoryManager({ categories, loading, onChanged }) {
  const [newName, setNewName] = useState('')
  const [submitting, setSubmitting] = useState(false)
  const [editingId, setEditingId] = useState(null)
  const [editingName, setEditingName] = useState('')
  const [busyId, setBusyId] = useState(null)
  const [error, setError] = useState('')

  async function handleCreate(e) {
    e.preventDefault()
    const trimmed = newName.trim()
    if (!trimmed) return

    setError('')
    setSubmitting(true)
    try {
      await warehouseApi.createCategory(trimmed)
      setNewName('')
      await onChanged()
    } catch (err) {
      setError(err.message || 'Gagal menambah kategori.')
    } finally {
      setSubmitting(false)
    }
  }

  function startEdit(cat) {
    setError('')
    setEditingId(cat.id)
    setEditingName(cat.name)
  }

  async function saveEdit(id) {
    const trimmed = editingName.trim()
    if (!trimmed) return setError('Nama kategori wajib diisi.')

    setError('')
    setBusyId(id)
    try {
      await warehouseApi.updateCategory(id, trimmed)
      setEditingId(null)
      await onChanged()
    } catch (err) {
      setError(err.message || 'Gagal memperbarui kategori.')
    } finally {
      setBusyId(null)
    }
  }

  async function handleDelete(cat) {
    if (!window.confirm(`Hapus kategori "${cat.name}"?`)) return
    setError('')
    setBusyId(cat.id)
    try {
      await warehouseApi.deleteCategory(cat.id)
      await onChanged()
    } catch (err) {
      setError(err.message || 'Kategori gagal dihapus.')
    } finally {
      setBusyId(null)
    }
  }

  return (
    <div className="flex flex-col gap-4">
      <Card>
        <form onSubmit={handleCreate} className="flex flex-col gap-3 sm:flex-row sm:items-end">
          <Input
            label="Tambah kategori baru"
            placeholder="Misal: Minuman, Pakaian, Alat Tulis"
            value={newName}
            onChange={(e) => setNewName(e.target.value)}
            className="flex-1"
          />
          <Button type="submit" loading={submitting} disabled={!newName.trim()}>
            <Plus className="size-4" aria-hidden="true" />
            Tambah kategori
          </Button>
        </form>
        {error && (
          <p role="alert" className="mt-3 rounded-input border border-danger bg-danger-soft px-3 py-2 text-sm text-danger">
            {error}
          </p>
        )}
      </Card>

      {loading ? (
        <Card className="flex flex-col gap-3">
          <div className="h-5 w-40 animate-pulse rounded bg-surface-muted" />
          <div className="h-10 w-full animate-pulse rounded bg-surface-muted" />
          <div className="h-10 w-full animate-pulse rounded bg-surface-muted" />
        </Card>
      ) : categories.length === 0 ? (
        <Card className="flex flex-col items-center gap-2 py-12 text-center">
          <Tag className="size-8 text-ink-muted" aria-hidden="true" />
          <p className="font-medium text-ink">Belum ada kategori</p>
          <p className="max-w-md text-sm text-ink-muted">
            Buat kategori di atas untuk mengelompokkan barang di gudang dan mempermudah filter di katalog toko.
          </p>
        </Card>
      ) : (
        <Table>
          <TableHead>
            <tr>
              <Th>Nama kategori</Th>
              <Th>Slug</Th>
              <Th align="right">Jumlah barang</Th>
              <Th align="right">Aksi</Th>
            </tr>
          </TableHead>
          <TableBody>
            {categories.map((cat) => {
              const isEditing = editingId === cat.id
              const isBusy = busyId === cat.id
              return (
                <tr key={cat.id} className="hover:bg-surface-muted/50">
                  <Td className="font-medium">
                    {isEditing ? (
                      <input
                        type="text"
                        value={editingName}
                        onChange={(e) => setEditingName(e.target.value)}
                        onKeyDown={(e) => {
                          if (e.key === 'Enter') saveEdit(cat.id)
                          if (e.key === 'Escape') setEditingId(null)
                        }}
                        aria-label="Ubah nama kategori"
                        className="h-9 w-full max-w-xs rounded-input border border-accent bg-surface px-2.5 text-sm text-ink"
                        autoFocus
                      />
                    ) : (
                      cat.name
                    )}
                  </Td>
                  <Td className="font-mono text-xs text-ink-muted">{cat.slug}</Td>
                  <Td align="right" className="tabular-nums">
                    <Badge tone={cat.product_count > 0 ? 'accent' : 'neutral'}>{cat.product_count} barang</Badge>
                  </Td>
                  <Td align="right">
                    <div className="inline-flex items-center gap-1">
                      {isEditing ? (
                        <>
                          <Button
                            size="sm"
                            variant="primary"
                            onClick={() => saveEdit(cat.id)}
                            loading={isBusy}
                            aria-label="Simpan nama kategori"
                          >
                            <Check className="size-4" aria-hidden="true" />
                            Simpan
                          </Button>
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => setEditingId(null)}
                            disabled={isBusy}
                            aria-label="Batal ubah"
                          >
                            <X className="size-4" aria-hidden="true" />
                          </Button>
                        </>
                      ) : (
                        <>
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => startEdit(cat)}
                            disabled={isBusy}
                            aria-label={`Ubah kategori ${cat.name}`}
                          >
                            <Pencil className="size-4" aria-hidden="true" />
                            Ubah
                          </Button>
                          <Button
                            size="sm"
                            variant="ghost"
                            onClick={() => handleDelete(cat)}
                            disabled={isBusy}
                            className="text-danger hover:bg-danger-soft"
                            aria-label={`Hapus kategori ${cat.name}`}
                          >
                            <Trash2 className="size-4" aria-hidden="true" />
                            Hapus
                          </Button>
                        </>
                      )}
                    </div>
                  </Td>
                </tr>
              )
            })}
          </TableBody>
        </Table>
      )}
    </div>
  )
}
