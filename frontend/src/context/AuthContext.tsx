import { useState, useCallback, createContext, useContext, type ReactNode } from 'react'
import type { Artist } from '@/types/artist'

interface User {
  id: string
  email: string
  type: 'artist' | 'customer'
}

interface AuthContextType {
  user: User | null
  isAuthenticated: boolean
  login: (email: string, password: string) => Promise<void>
  logout: () => void
  register: (email: string, password: string, type: 'artist' | 'customer') => Promise<void>
}

const AuthContext = createContext<AuthContextType | null>(null)

interface AuthProviderProps {
  children: ReactNode
}

export function AuthProvider({ children }: AuthProviderProps) {
  const [user, setUser] = useState<User | null>(() => {
    // Check localStorage for existing session
    const token = localStorage.getItem('auth_token')
    const savedUser = localStorage.getItem('auth_user')
    if (token && savedUser) {
      try {
        return JSON.parse(savedUser)
      } catch {
        return null
      }
    }
    return null
  })

  const login = useCallback(async (email: string, _password: string) => {
    // TODO: Implement actual login API call
    // For now, just set a mock user
    const mockUser: User = {
      id: crypto.randomUUID(),
      email,
      type: 'artist',
    }
    setUser(mockUser)
    localStorage.setItem('auth_user', JSON.stringify(mockUser))
    localStorage.setItem('auth_token', 'mock-token')
  }, [])

  const logout = useCallback(() => {
    setUser(null)
    localStorage.removeItem('auth_token')
    localStorage.removeItem('auth_user')
  }, [])

  const register = useCallback(
    async (email: string, _password: string, type: 'artist' | 'customer') => {
      // TODO: Implement actual registration API call
      const mockUser: User = {
        id: crypto.randomUUID(),
        email,
        type,
      }
      setUser(mockUser)
      localStorage.setItem('auth_user', JSON.stringify(mockUser))
      localStorage.setItem('auth_token', 'mock-token')
    },
    []
  )

  const isAuthenticated = user !== null

  return (
    <AuthContext.Provider value={{ user, isAuthenticated, login, logout, register }}>
      {children}
    </AuthContext.Provider>
  )
}

export function useAuth() {
  const context = useContext(AuthContext)
  if (!context) {
    throw new Error('useAuth must be used within AuthProvider')
  }
  return context
}