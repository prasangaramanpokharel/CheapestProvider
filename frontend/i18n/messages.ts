import type { Locale } from "./config"
import en from "@/messages/en.json"
import ne from "@/messages/ne.json"
import zh from "@/messages/zh.json"
import hi from "@/messages/hi.json"
import pt from "@/messages/pt.json"
import vi from "@/messages/vi.json"
import ru from "@/messages/ru.json"

export type Messages = typeof en

function mergeDeep<T extends Record<string, any>>(base: T, override: Record<string, any>): T {
  const result: any = { ...base }
  for (const key of Object.keys(override)) {
    if (
      override[key] &&
      typeof override[key] === "object" &&
      !Array.isArray(override[key]) &&
      base[key] &&
      typeof base[key] === "object"
    ) {
      result[key] = mergeDeep(base[key], override[key])
    } else if (override[key] !== undefined) {
      result[key] = override[key]
    }
  }
  return result as T
}

// All catalogs are bundled so switching swaps in memory with no network fetch.
// Falling back to English ensures any new keys are immediately type-safe and present.
export const messages: Record<Locale, Messages> = {
  en,
  ne: mergeDeep(en, ne),
  zh: mergeDeep(en, zh),
  hi: mergeDeep(en, hi),
  pt: mergeDeep(en, pt),
  vi: mergeDeep(en, vi),
  ru: mergeDeep(en, ru),
}

export function getMessages(locale: Locale): Messages {
  return messages[locale] ?? en
}
