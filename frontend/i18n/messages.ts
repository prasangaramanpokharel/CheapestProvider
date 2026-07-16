import type { Locale } from "./config"
import en from "@/messages/en.json"
import ne from "@/messages/ne.json"

export type Messages = typeof en

// All catalogs are bundled so switching swaps in memory with no network fetch.
export const messages: Record<Locale, Messages> = { en, ne }

export function getMessages(locale: Locale): Messages {
  return messages[locale]
}
