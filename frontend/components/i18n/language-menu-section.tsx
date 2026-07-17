"use client"

import * as React from "react"
import { useTranslations } from "next-intl"
import * as Flags from "country-flag-icons/react/3x2"
import {
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu"
import { locales, localeNames, localeFlags, type Locale } from "@/i18n/config"
import { useLocale } from "@/components/i18n/locale-provider"

// Indexable view of the flag component set so we can pick one by ISO code.
const flagByCode = Flags as Record<string, React.ComponentType<{ className?: string; title?: string }>>

// LanguageMenuSection renders language options for embedding at the top of an
// existing dropdown (avoids a nested dropdown-in-dropdown). Each option is
// prefixed with its country flag so the language is recognizable at a glance.
export function LanguageMenuSection() {
  const { locale, setLocale } = useLocale()
  const t = useTranslations("language")

  return (
    <>
      <DropdownMenuRadioGroup value={locale} onValueChange={(v) => setLocale(v as Locale)}>
        <DropdownMenuLabel className="text-xs text-muted-foreground">{t("label")}</DropdownMenuLabel>
        {locales.map((l) => {
          const Flag = flagByCode[localeFlags[l]]
          return (
            <DropdownMenuRadioItem key={l} value={l}>
              <span className="flex items-center gap-2">
                {Flag ? <Flag className="h-3.5 w-5 shrink-0 rounded-[2px]" title={localeNames[l]} /> : null}
                {localeNames[l]}
              </span>
            </DropdownMenuRadioItem>
          )
        })}
      </DropdownMenuRadioGroup>
      <DropdownMenuSeparator />
    </>
  )
}
