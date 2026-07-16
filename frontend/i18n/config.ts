export const locales = ["en", "ne"] as const

export type Locale = (typeof locales)[number]

export const defaultLocale: Locale = "en"

export const localeNames: Record<Locale, string> = {
  en: "English",
  ne: "नेपाली",
}

export const storageKey = "locale"

export function isLocale(value: string | null | undefined): value is Locale {
  return !!value && (locales as readonly string[]).includes(value)
}

// resolveLocale picks a saved locale, else the browser language, else the default.
export function resolveLocale(saved: string | null, navigator?: string): Locale {
  if (isLocale(saved)) return saved
  const browser = navigator?.split("-")[0]
  if (isLocale(browser)) return browser
  return defaultLocale
}
