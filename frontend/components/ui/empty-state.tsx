import * as React from "react"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  KeyIcon,
  Coins01Icon,
  File01Icon,
  Analytics01Icon,
  GiftIcon,
  CreditCardIcon,
  Wallet01Icon,
} from "@hugeicons/core-free-icons"
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty"
import { cn } from "@/lib/utils"

// One icon registry for every empty surface. Static Hugeicons — no animation —
// so all empties share the same calm, on-brand look; add a surface by adding an
// entry here and every page stays declarative (<EmptyState illustration="wallet" />).
const ICONS = {
  apiKeys: KeyIcon,
  wallet: Coins01Icon,
  walletHero: Wallet01Icon,
  logs: File01Icon,
  usage: Analytics01Icon,
  referral: GiftIcon,
  billing: CreditCardIcon,
} as const

export type EmptyIconName = keyof typeof ICONS

interface EmptyStateProps {
  illustration: EmptyIconName
  title: string
  description?: string
  action?: React.ReactNode
  className?: string
}

// EmptyState is the single empty-state used across every surface (API keys,
// logs, usage, wallet, billing …). Change it here and every page updates.
export function EmptyState({
  illustration,
  title,
  description,
  action,
  className,
}: EmptyStateProps) {
  return (
    <Empty className={cn("border-0", className)}>
      <EmptyHeader>
        <EmptyMedia variant="icon">
          <HugeiconsIcon icon={ICONS[illustration]} strokeWidth={1.5} />
        </EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        {description ? <EmptyDescription>{description}</EmptyDescription> : null}
      </EmptyHeader>
      {action ? <EmptyContent>{action}</EmptyContent> : null}
    </Empty>
  )
}
