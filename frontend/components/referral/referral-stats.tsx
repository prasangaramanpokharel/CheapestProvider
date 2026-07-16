import { useTranslations } from "next-intl"
import { HugeiconsIcon } from "@hugeicons/react"
import { Coins01Icon, GiftIcon, UserGroupIcon } from "@hugeicons/core-free-icons"

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import type { ReferralOverview } from "@/services/referrals/referrals"

export function ReferralStats({ data }: { data: ReferralOverview }) {
  const t = useTranslations("referral")
  const stats = [
    {
      label: t("creditsEarned"),
      value: `$${data.credits_earned.toFixed(2)}`,
      hint: t("lifetime"),
      icon: Coins01Icon,
    },
    {
      label: t("pendingUnlock"),
      value: `$${(data.pending * data.reward_each).toFixed(2)}`,
      hint: t("pendingHint"),
      icon: GiftIcon,
    },
    {
      label: t("friendsSignedUp"),
      value: String(data.friends_signed_up),
      hint: t("rewardEach", { reward: data.reward_each }),
      icon: UserGroupIcon,
    },
  ]

  return (
    <div className="grid gap-4 sm:grid-cols-3">
      {stats.map((s) => (
        <Card key={s.label}>
          <CardHeader>
            <CardDescription className="flex items-center gap-2">
              <HugeiconsIcon icon={s.icon} className="size-4" />
              {s.label}
            </CardDescription>
            <CardTitle className="text-3xl">{s.value}</CardTitle>
          </CardHeader>
          <CardContent className="text-muted-foreground text-sm">
            {s.hint}
          </CardContent>
        </Card>
      ))}
    </div>
  )
}
