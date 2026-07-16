"use client"

import { useTranslations } from "next-intl"
import {
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
} from "@/components/ui/dropdown-menu"
import { locales, localeNames, type Locale } from "@/i18n/config"
import { useLocale } from "@/components/i18n/locale-provider"

// LanguageMenuSection renders language options for embedding at the top of an
// existing dropdown (avoids a nested dropdown-in-dropdown).
export function LanguageMenuSection() {
  const { locale, setLocale } = useLocale()
  const t = useTranslations("language")

  return (
    <>
      <DropdownMenuRadioGroup value={locale} onValueChange={(v) => setLocale(v as Locale)}>
        <DropdownMenuLabel className="text-xs text-muted-foreground">{t("label")}</DropdownMenuLabel>
        {locales.map((l) => (
          <DropdownMenuRadioItem key={l} value={l}>
            {localeNames[l]}
          </DropdownMenuRadioItem>
        ))}
      </DropdownMenuRadioGroup>
      <DropdownMenuSeparator />
    </>
  )
}
