"use client"

import Image from "next/image"
import { useEffect, useState } from "react"
import { useTranslations } from "next-intl"

import { Alert, AlertDescription, AlertTitle } from "@/components/ui/alert"
import { Skeleton } from "@/components/ui/skeleton"
import {
  getReferralOverview,
  type ReferralOverview,
} from "@/services/referrals/referrals"
import { getToken } from "@/services/token"
import { ApiError } from "@/services/http"

import { InviteCard } from "@/components/referral/invite-card"
import { ReferralStats } from "@/components/referral/referral-stats"
import { RecentReferrals } from "@/components/referral/recent-referrals"
import { ReferralFaq } from "@/components/referral/referral-faq"

export function ReferView() {
  const t = useTranslations("referral")
  const [data, setData] = useState<ReferralOverview | null>(null)
  const [error, setError] = useState<string | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    const token = getToken()
    if (!token) {
      // eslint-disable-next-line react-hooks/set-state-in-effect
      setError(t("signInRequired"))
      setLoading(false)
      return
    }
    getReferralOverview(token)
      .then(setData)
      .catch((e) =>
        setError(e instanceof ApiError ? e.message : t("loadError")),
      )
      .finally(() => setLoading(false))
  }, [t])

  if (loading) {
    return (
      <div className="flex flex-col gap-4">
        <Skeleton className="h-36 w-full" />
        <Skeleton className="h-28 w-full" />
      </div>
    )
  }

  if (error) {
    return (
      <Alert variant="destructive">
        <AlertTitle>{t("loadErrorTitle")}</AlertTitle>
        <AlertDescription>{error}</AlertDescription>
      </Alert>
    )
  }

  if (!data) return null

  return (
    <div className="flex flex-col gap-6">
      <div className="flex flex-col items-center gap-3 pt-2 text-center">
        <Image
          src="/images/affilate/1.png"
          alt=""
          width={160}
          height={160}
          className="size-40 select-none"
          priority
        />
        <div className="space-y-1">
          <h2 className="font-heading text-xl font-semibold tracking-tight">{t("heroTitle")}</h2>
          <p className="max-w-sm text-sm text-muted-foreground">
            {t("heroSubtitle", { reward: data.reward_each })}
          </p>
        </div>
      </div>
      <InviteCard link={data.invite_link} rewardEach={data.reward_each} />
      <ReferralStats data={data} />
      <RecentReferrals items={data.recent} />
      <ReferralFaq />
    </div>
  )
}
