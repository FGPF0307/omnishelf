import { api } from './client'

// Modul API publik untuk Storefront, keranjang, dan pesanan pelanggan.
export const storefrontApi = {
  getStore: () => api.get('/store'),
  listCategories: () => api.get('/categories'),
  listProducts: (params = {}) => {
    const qs = new URLSearchParams()
    if (params.q?.trim()) qs.set('q', params.q.trim())
    if (params.categoryId) qs.set('category_id', String(params.categoryId))
    const suffix = qs.toString()
    return api.get(suffix ? `/products?${suffix}` : '/products')
  },
  getProduct: (id) => api.get(`/products/${id}`),

  createOrder: (payload) => api.post('/orders', payload),
  listMyOrders: () => api.get('/orders/mine'),
  cancelMyOrder: (id) => api.post(`/orders/${id}/cancel`),
  uploadProof: async (id, formData) => {
    const response = await fetch(`/api/orders/${id}/proof`, {
      method: 'POST',
      body: formData,
      credentials: 'same-origin',
    })
    const data = await response.json().catch(() => null)
    if (!response.ok) {
      throw new Error(data?.error?.message ?? 'Gagal mengunggah bukti pembayaran.')
    }
    return data
  },
}
