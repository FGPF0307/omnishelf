import { Route, Routes } from 'react-router-dom'
import AdminLayout from './components/layout/AdminLayout'
import StoreLayout from './components/layout/StoreLayout'
import NotFoundPage from './components/NotFoundPage'
import { GuestOnly, RequireAdmin, SetupGate } from './features/auth/guards'
import LoginPage from './features/auth/LoginPage'
import RegisterPage from './features/auth/RegisterPage'
import CashierPage from './features/cashier/CashierPage'
import DashboardPage from './features/dashboard/DashboardPage'
import AdminOrdersPage from './features/orders/AdminOrdersPage'
import SettingsPage from './features/settings/SettingsPage'
import SetupPage from './features/setup/SetupPage'
import { CartProvider } from './features/storefront/CartContext'
import CartPage from './features/storefront/CartPage'
import HomePage from './features/storefront/HomePage'
import MyOrdersPage from './features/storefront/MyOrdersPage'
import ProductDetailPage from './features/storefront/ProductDetailPage'
import WarehousePage from './features/warehouse/WarehousePage'

export default function App() {
  return (
    <CartProvider>
      <Routes>
        <Route element={<SetupGate />}>
          <Route path="/setup" element={<SetupPage />} />

          <Route element={<StoreLayout />}>
            <Route index element={<HomePage />} />
            <Route path="/produk/:id" element={<ProductDetailPage />} />
            <Route path="/keranjang" element={<CartPage />} />
            <Route path="/pesanan-saya" element={<MyOrdersPage />} />
          </Route>

          <Route element={<GuestOnly />}>
            <Route path="/login" element={<LoginPage />} />
            <Route path="/register" element={<RegisterPage />} />
            <Route path="/admin/login" element={<LoginPage admin />} />
          </Route>

          <Route element={<RequireAdmin />}>
            <Route path="/admin" element={<AdminLayout />}>
              <Route index element={<DashboardPage />} />
              <Route path="kasir" element={<CashierPage />} />
              <Route path="gudang" element={<WarehousePage />} />
              <Route path="pesanan" element={<AdminOrdersPage />} />
              <Route path="pengaturan" element={<SettingsPage />} />
            </Route>
          </Route>

          <Route path="*" element={<NotFoundPage />} />
        </Route>
      </Routes>
    </CartProvider>
  )
}
