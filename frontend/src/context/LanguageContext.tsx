import { useState, useCallback } from 'react'
import type { ReactNode } from 'react'
import { createContext, useContext } from 'react'

interface LanguageContextType {
  language: 'en' | 'ja'
  setLanguage: (lang: 'en' | 'ja') => void
  t: (key: string) => string
}

const LanguageContext = createContext<LanguageContextType | null>(null)

// Simple translation dictionary
const translations: Record<string, Record<'en' | 'ja', string>> = {
  'common.search': { en: 'Search', ja: '検索' },
  'common.cart': { en: 'Cart', ja: 'カート' },
  'common.home': { en: 'Home', ja: 'ホーム' },
  'common.account': { en: 'Account', ja: 'アカウント' },
  'common.logout': { en: 'Logout', ja: 'ログアウト' },
  'common.login': { en: 'Login', ja: 'ログイン' },
  'common.register': { en: 'Register', ja: '登録' },
}

interface LanguageProviderProps {
  children: ReactNode
}

export function LanguageProvider({ children }: LanguageProviderProps) {
  const [language, setLanguage] = useState<'en' | 'ja'>('en')

  const t = useCallback(
    (key: string): string => {
      return translations[key]?.[language] ?? key
    },
    [language]
  )

  return (
    <LanguageContext.Provider value={{ language, setLanguage, t }}>
      {children}
    </LanguageContext.Provider>
  )
}

export function useLanguage() {
  const context = useContext(LanguageContext)
  if (!context) {
    throw new Error('useLanguage must be used within LanguageProvider')
  }
  return context
}