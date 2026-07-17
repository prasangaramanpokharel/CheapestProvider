export const locales = ["en", "ne", "zh", "hi", "pt", "vi", "ru"] as const

export type Locale = (typeof locales)[number]

export const defaultLocale: Locale = "en"

export const localeNames: Record<Locale, string> = {
  en: "English",
  ne: "नेपाली",
  zh: "中文",
  hi: "हिन्दी",
  pt: "Português",
  vi: "Tiếng Việt",
  ru: "Русский",
}

// ISO 3166-1 alpha-2 country whose flag represents each language, used by the
// language switcher. Kept beside the locale list so adding a language is a
// single-place change.
export const localeFlags: Record<Locale, string> = {
  en: "US",
  ne: "NP",
  zh: "CN",
  hi: "IN",
  pt: "PT",
  vi: "VN",
  ru: "RU",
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
