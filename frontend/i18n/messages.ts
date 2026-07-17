import type { Locale } from "./config"
import en from "@/messages/en.json"
import ne from "@/messages/ne.json"
import zh from "@/messages/zh.json"
import hi from "@/messages/hi.json"
import pt from "@/messages/pt.json"
import vi from "@/messages/vi.json"
import ru from "@/messages/ru.json"

export type Messages = typeof en

// All catalogs are bundled so switching swaps in memory with no network fetch.
export const messages: Record<Locale, Messages> = { en, ne, zh, hi, pt, vi, ru }

export function getMessages(locale: Locale): Messages {
  return messages[locale]
}
