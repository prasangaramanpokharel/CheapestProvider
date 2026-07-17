"use client"

import * as React from "react"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  KeyIcon,
  Coins01Icon,
  File01Icon,
  Analytics01Icon,
  GiftIcon,
  Robot01Icon,
  AiMagicIcon,
  CheckmarkCircle02Icon,
  Wallet01Icon,
} from "@hugeicons/core-free-icons"
import { cn } from "@/lib/utils"

// Named illustrations. Adding a surface = adding one entry here, so call sites
// stay declarative (<AnimatedIllustration name="apiKeys" />) and the icon choice
// lives in one registry instead of being scattered across pages. Icon-based by
// design — no emoji — so it inherits theme colors and scales crisply.
const ICONS = {
  apiKeys: KeyIcon,
  wallet: Coins01Icon,
  walletHero: Wallet01Icon,
  logs: File01Icon,
  usage: Analytics01Icon,
  referral: GiftIcon,
  notFound: Robot01Icon,
  auth: AiMagicIcon,
  success: CheckmarkCircle02Icon,
} as const

export type IllustrationName = keyof typeof ICONS

interface AnimatedIllustrationProps {
  name: IllustrationName
  // Visual scale. "sm" for inline empty states, "lg" for hero/full-page moments.
  size?: "sm" | "md" | "lg"
  // "float" gently bobs (idle empty states); "pop" plays once (success moments).
  motion?: "float" | "pop"
  className?: string
}

const SIZE: Record<NonNullable<AnimatedIllustrationProps["size"]>, { box: string; icon: string }> = {
  sm: { box: "size-16", icon: "size-8" },
  md: { box: "size-24", icon: "size-12" },
  lg: { box: "size-32", icon: "size-16" },
}

// AnimatedIllustration renders a themed icon inside a soft, pulsing halo. It is
// the zero-dependency fallback the LottiePlayer shows until real Lottie JSON is
// dropped in, and is used directly wherever a full Lottie file would be overkill.
export function AnimatedIllustration({
  name,
  size = "md",
  motion = "float",
  className,
}: AnimatedIllustrationProps) {
  const dims = SIZE[size]
  const icon = ICONS[name]

  return (
    <div className={cn("relative flex items-center justify-center", dims.box, className)}>
      {/* Pulsing halo behind the icon for a subtle sense of life. */}
      <span
        aria-hidden
        className="animate-illus-ring absolute inset-0 rounded-full bg-primary/10"
      />
      <div
        className={cn(
          "relative flex items-center justify-center rounded-2xl bg-muted/60 p-4 text-primary shadow-sm",
          motion === "float" ? "animate-illus-float" : "animate-illus-pop"
        )}
      >
        <HugeiconsIcon icon={icon} strokeWidth={1.5} className={cn(dims.icon)} />
      </div>
    </div>
  )
}
