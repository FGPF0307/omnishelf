import { api } from './client'

// Modul API khusus Gudang (kategori & barang) untuk admin.
export const warehouseApi = {
  listCategories: () => api.get('/admin/categories'),
  createCategory: (name) => api.post('/admin/categories', { name }),
  updateCategory: (id, name) => api.put(`/admin/categories/${id}`, { name }),
  deleteCategory: (id) => api.delete(`/admin/categories/${id}`),

  listProducts: (params = {}) => {
    const qs = new URLSearchParams()
    if (params.q?.trim()) qs.set('q', params.q.trim())
    if (params.categoryId) qs.set('category_id', String(params.categoryId))
    if (params.active === 'true' || params.active === 'false') qs.set('active', params.active)
    if (params.lowStock) qs.set('low_stock', 'true')
    const suffix = qs.toString()
    return api.get(suffix ? `/admin/products?${suffix}` : '/admin/products')
  },
  createProduct: (payload) => api.post('/admin/products', payload),
  updateProduct: (id, payload) => api.put(`/admin/products/${id}`, payload),
  deleteProduct: (id) => api.delete(`/admin/products/${id}`),
}
