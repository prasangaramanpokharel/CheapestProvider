"use client"

import { useTranslations } from "next-intl"

import {
  Accordion,
  AccordionContent,
  AccordionItem,
  AccordionTrigger,
} from "@/components/ui/accordion"

const ITEMS = ["expiry", "howMuch", "whenCredited", "limit", "whoQualifies"] as const

export function ReferralFaq() {
  const t = useTranslations("referral.faq")
  return (
    <div className="flex flex-col gap-3">
      <h3 className="font-heading text-lg font-semibold tracking-tight">{t("title")}</h3>
      <Accordion>
        {ITEMS.map((k) => (
          <AccordionItem key={k} value={k}>
            <AccordionTrigger>{t(`${k}.q`)}</AccordionTrigger>
            <AccordionContent>{t(`${k}.a`)}</AccordionContent>
          </AccordionItem>
        ))}
      </Accordion>
    </div>
  )
}
