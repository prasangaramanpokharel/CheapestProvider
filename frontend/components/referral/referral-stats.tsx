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
  const stats = [
    {
      label: "Credits earned",
      value: `$${data.credits_earned.toFixed(2)}`,
      hint: "Lifetime",
      icon: Coins01Icon,
    },
    {
      label: "Pending unlock",
      value: `$${(data.pending * data.reward_each).toFixed(2)}`,
      hint: "Released on their first top-up",
      icon: GiftIcon,
    },
    {
      label: "Friends signed up",
      value: String(data.friends_signed_up),
      hint: `$${data.reward_each} each`,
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
