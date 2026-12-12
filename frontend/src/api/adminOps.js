import { api } from './client'

// Modul API operasional admin: stok, kasir, pesanan online, laporan, pengaturan toko, dan pelanggan.
export const adminOpsApi = {
  stockIn: (payload) => api.post('/admin/stock/in', payload),
  stockAdjust: (payload) => api.post('/admin/stock/adjust', payload),
  listMovements: (params = {}) => {
    const qs = new URLSearchParams()
    if (params.productId) qs.set('product_id', String(params.productId))
    if (params.type) qs.set('type', params.type)
    const suffix = qs.toString()
    return api.get(suffix ? `/admin/stock/movements?${suffix}` : '/admin/stock/movements')
  },

  listSales: () => api.get('/admin/sales'),
  createSale: (payload) => api.post('/admin/sales', payload),

  listOrders: (params = {}) => {
    const qs = new URLSearchParams()
    if (params.status) qs.set('status', params.status)
    if (params.q?.trim()) qs.set('q', params.q.trim())
    const suffix = qs.toString()
    return api.get(suffix ? `/admin/orders?${suffix}` : '/admin/orders')
  },
  confirmOrder: (id) => api.post(`/admin/orders/${id}/confirm`),
  rejectOrder: (id, reason) => api.post(`/admin/orders/${id}/reject`, { reason }),
  cancelOrder: (id, reason) => api.post(`/admin/orders/${id}/cancel`, { reason }),
  redeemPickup: (code) => api.post('/admin/pickup/redeem', { code }),

  getSummary: () => api.get('/admin/reports/summary'),
  getDailySales: (days = 14) => api.get(`/admin/reports/sales?days=${days}`),
  getTopProducts: () => api.get('/admin/reports/top-products'),

  getStore: () => api.get('/admin/store'),
  updateStore: (payload) => api.put('/admin/store', payload),
  uploadQRIS: async (file) => {
    const fd = new FormData()
    fd.append('file', file)
    const response = await fetch('/api/admin/store/qris', {
      method: 'POST',
      body: fd,
      credentials: 'same-origin',
    })
    const data = await response.json().catch(() => null)
    if (!response.ok) {
      throw new Error(data?.error?.message ?? 'Gagal mengunggah gambar QRIS.')
    }
    return data
  },

  listCustomers: () => api.get('/admin/customers'),
  resetCustomerPassword: (id, newPassword) =>
    api.post(`/admin/customers/${id}/reset-password`, { new_password: newPassword }),
}
