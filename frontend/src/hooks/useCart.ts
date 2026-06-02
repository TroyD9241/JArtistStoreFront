import { useAuth } from '@/context/AuthContext'

export function useCart() {
  const { user, isAuthenticated } = useAuth()
  return {
    isAuthenticated,
    user,
  }
}