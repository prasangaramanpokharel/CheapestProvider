"use client"

import * as React from "react"
import { NextIntlClientProvider } from "next-intl"
import { defaultLocale, resolveLocale, storageKey, type Locale } from "@/i18n/config"
import { getMessages } from "@/i18n/messages"

interface LocaleContextValue {
  locale: Locale
  setLocale: (locale: Locale) => void
}

const LocaleContext = React.createContext<LocaleContextValue | null>(null)

// useLocale exposes the active locale and a setter that persists + switches instantly.
export function useLocale() {
  const ctx = React.useContext(LocaleContext)
  if (!ctx) throw new Error("useLocale must be used within LocaleProvider")
  return ctx
}

export function LocaleProvider({ children }: { children: React.ReactNode }) {
  const [locale, setLocaleState] = React.useState<Locale>(defaultLocale)

  React.useEffect(() => {
    const saved = localStorage.getItem(storageKey)
    const next = resolveLocale(saved, navigator.language)
    setLocaleState(next)
    document.documentElement.lang = next
  }, [])

  const setLocale = React.useCallback((next: Locale) => {
    setLocaleState(next)
    localStorage.setItem(storageKey, next)
    document.documentElement.lang = next
  }, [])

  const value = React.useMemo(() => ({ locale, setLocale }), [locale, setLocale])

  return (
    <LocaleContext.Provider value={value}>
      <NextIntlClientProvider
        locale={locale}
        messages={getMessages(locale)}
        timeZone="Asia/Kathmandu"
      >
        {children}
      </NextIntlClientProvider>
    </LocaleContext.Provider>
  )
}
