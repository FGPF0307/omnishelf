import { createContext, useCallback, useContext, useEffect, useMemo, useState } from 'react'

const STORAGE_KEY = 'omnishelf_cart_v1'
const CartContext = createContext(null)

function readInitialCart() {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    const parsed = JSON.parse(raw || '[]')
    return Array.isArray(parsed) ? parsed : []
  } catch {
    return []
  }
}

// CartProvider menyimpan keranjang belanja pelanggan di localStorage secara sinkron antar halaman.
export function CartProvider({ children }) {
  const [items, setItems] = useState(readInitialCart)

  useEffect(() => {
    try {
      localStorage.setItem(STORAGE_KEY, JSON.stringify(items))
    } catch {
      // Abaikan jika penyimpanan browser penuh atau diblokir.
    }
  }, [items])

  const addItem = useCallback((product, qty = 1) => {
    if (!product || product.available_stock <= 0) return
    setItems((prev) => {
      const idx = prev.findIndex((it) => it.product.id === product.id)
      if (idx === -1) {
        return [...prev, { product, qty: Math.min(qty, product.available_stock) }]
      }
      const next = [...prev]
      const updatedQty = Math.min(next[idx].qty + qty, product.available_stock)
      next[idx] = { product, qty: updatedQty }
      return next
    })
  }, [])

  const updateQty = useCallback((productId, qty) => {
    setItems((prev) => {
      if (qty <= 0) return prev.filter((it) => it.product.id !== productId)
      return prev.map((it) => {
        if (it.product.id !== productId) return it
        const max = Math.max(1, it.product.available_stock || qty)
        return { ...it, qty: Math.min(qty, max) }
      })
    })
  }, [])

  const removeItem = useCallback((productId) => {
    setItems((prev) => prev.filter((it) => it.product.id !== productId))
  }, [])

  const clearCart = useCallback(() => setItems([]), [])

  const totalItems = useMemo(() => items.reduce((sum, it) => sum + it.qty, 0), [items])
  const totalAmount = useMemo(
    () => items.reduce((sum, it) => sum + it.product.price * it.qty, 0),
    [items],
  )

  const value = useMemo(
    () => ({ items, totalItems, totalAmount, addItem, updateQty, removeItem, clearCart }),
    [items, totalItems, totalAmount, addItem, updateQty, removeItem, clearCart],
  )

  return <CartContext.Provider value={value}>{children}</CartContext.Provider>
}

export function useCart() {
  const ctx = useContext(CartContext)
  if (!ctx) throw new Error('useCart harus dipanggil di dalam CartProvider')
  return ctx
}
