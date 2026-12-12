import { createContext, useCallback, useEffect, useMemo, useState } from 'react'
import { api, ApiError } from '../../api/client'

export const AuthContext = createContext(null)

export function AuthProvider({ children }) {
  const [state, setState] = useState({ loading: true, failed: false, initialized: false, user: null })

  const load = useCallback(async () => {
    setState((s) => ({ ...s, loading: true, failed: false }))
    try {
      const status = await api.get('/setup/status')
      let user = null
      if (status.initialized) {
        try {
          user = await api.get('/auth/me')
        } catch (err) {
          if (!(err instanceof ApiError) || err.status !== 401) throw err
        }
      }
      setState({ loading: false, failed: false, initialized: status.initialized, user })
    } catch {
      setState((s) => ({ ...s, loading: false, failed: true }))
    }
  }, [])

  useEffect(() => {
    load()
  }, [load])

  const login = useCallback(async (email, password, requiredRole) => {
    const user = await api.post('/auth/login', { email, password })
    if (requiredRole && user.role !== requiredRole) {
      await api.post('/auth/logout').catch(() => null)
      throw new ApiError(403, 'wrong_role', 'Akun ini tidak boleh masuk lewat halaman ini.')
    }
    setState((s) => ({ ...s, user }))
    return user
  }, [])

  const logout = useCallback(async () => {
    await api.post('/auth/logout').catch(() => null)
    setState((s) => ({ ...s, user: null }))
  }, [])

  const value = useMemo(() => ({ ...state, reload: load, login, logout }), [state, load, login, logout])

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
