"use client"

import { HugeiconsIcon } from "@hugeicons/react"
import { AiMagicIcon, ShieldKeyIcon, DashboardSpeed01Icon } from "@hugeicons/core-free-icons"
import { AnimatedIllustration } from "@/components/ui/animated-illustration"

interface AuthHeroPoint {
  icon: typeof AiMagicIcon
  title: string
  description: string
}

// Marketing points shown beside the auth form. Kept static (no i18n indirection)
// so the panel stays a pure presentational component with zero data needs.
const POINTS: AuthHeroPoint[] = [
  {
    icon: AiMagicIcon,
    title: "One key, every model",
    description: "Auto-routing picks the cheapest capable model for each request.",
  },
  {
    icon: ShieldKeyIcon,
    title: "Secure by default",
    description: "Scoped API keys, spend caps, and full request logs.",
  },
  {
    icon: DashboardSpeed01Icon,
    title: "Agentic ready",
    description: "Drop-in for Claude Code and Codex with tool use and failover.",
  },
]

// AuthHero is the right-hand panel of the split auth layout. It gives the login
// and signup screens a branded, animated illustration without touching the logo
// or the form itself, so both pages share one visual identity.
export function AuthHero() {
  return (
    <div className="relative hidden overflow-hidden bg-muted/40 lg:flex lg:flex-col lg:justify-center lg:gap-10 lg:p-12">
      <div className="flex justify-center">
        <AnimatedIllustration name="auth" size="lg" />
      </div>
      <div className="mx-auto flex max-w-sm flex-col gap-6">
        {POINTS.map((p) => (
          <div key={p.title} className="flex items-start gap-3">
            <div className="mt-0.5 flex size-9 shrink-0 items-center justify-center rounded-lg bg-primary/10 text-primary">
              <HugeiconsIcon icon={p.icon} strokeWidth={1.8} className="size-5" />
            </div>
            <div className="space-y-0.5">
              <p className="text-sm font-medium">{p.title}</p>
              <p className="text-sm text-muted-foreground">{p.description}</p>
            </div>
          </div>
        ))}
      </div>
    </div>
  )
}
