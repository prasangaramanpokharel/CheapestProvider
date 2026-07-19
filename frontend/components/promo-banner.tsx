"use client"

import * as React from "react"
import Link from "next/link"
import { useTranslations } from "next-intl"
import { HugeiconsIcon } from "@hugeicons/react"
import { DiscountTag01Icon, Cancel01Icon } from "@hugeicons/core-free-icons"

const STORAGE_KEY = "promo-banner:credit-30-dismissed"
const BANNER_H = "2.5rem"

// PromoShell renders a full-width announcement bar fixed above the whole app and
// exposes its height as --promo-h so the fixed sidebar and content can offset
// below it. The variable inherits through the DOM (even across position:fixed),
// so both the sidebar container and the inset read the same value.
export function PromoShell({ children }: { children: React.ReactNode }) {
  const t = useTranslations("promo")
  const [visible, setVisible] = React.useState(false)

  React.useEffect(() => {
    // eslint-disable-next-line react-hooks/set-state-in-effect
    setVisible(localStorage.getItem(STORAGE_KEY) !== "1")
  }, [])

  function dismiss() {
    localStorage.setItem(STORAGE_KEY, "1")
    setVisible(false)
  }

  return (
    <div style={{ "--promo-h": visible ? BANNER_H : "0px" } as React.CSSProperties}>
      {visible && (
        <div className="fixed inset-x-0 top-0 z-50 flex h-10 items-center justify-center gap-2 overflow-hidden bg-primary px-10 text-center text-sm text-primary-foreground">
          <HugeiconsIcon icon={DiscountTag01Icon} strokeWidth={2} className="hidden size-4 shrink-0 sm:block" />
          <p className="truncate">
            <span className="font-semibold">{t("headline")}</span>{" "}
            <span className="text-primary-foreground/90">{t("subtext")}</span>{" "}
            <Link href="/billing" className="font-medium underline underline-offset-2 hover:text-primary-foreground">
              {t("cta")}
            </Link>
          </p>
          <button
            type="button"
            onClick={dismiss}
            aria-label={t("dismiss")}
            className="absolute right-2 top-1/2 -translate-y-1/2 rounded-md p-1 text-primary-foreground/80 transition-colors hover:bg-primary-foreground/15 hover:text-primary-foreground"
          >
            <HugeiconsIcon icon={Cancel01Icon} strokeWidth={2} className="size-4" />
          </button>
        </div>
      )}
      {children}
    </div>
  )
}
