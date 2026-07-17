"use client"

import Link from "next/link"
import { useRouter } from "next/navigation"
import { useTranslations } from "next-intl"
import { clearTokens } from "@/services/token"
import { neonSignOut } from "@/services/auth/neon"
import { PlanBadge } from "@/components/plan-badge"
import { useMe } from "@/hooks/use-me"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  DashboardSquare01Icon,
  CreditCardIcon,
  Key01Icon,
  ChartLineData01Icon,
  Settings01Icon,
  Logout03Icon,
  UserCircleIcon,
} from "@hugeicons/core-free-icons"

export function HeaderUser() {
  const router = useRouter()
  const t = useTranslations("nav")
  const { user } = useMe()

  const avatar = user?.email
    ? `https://api.dicebear.com/9.x/personas/svg?seed=${encodeURIComponent(user.email)}`
    : null

  function handleLogout() {
    neonSignOut()
    clearTokens()
    router.push("/login")
  }

  const links = [
    { href: "/", label: t("dashboard"), icon: DashboardSquare01Icon },
    { href: "/billing", label: t("billing"), icon: CreditCardIcon },
    { href: "/api-keys", label: t("apiKeys"), icon: Key01Icon },
    { href: "/logs", label: t("logs"), icon: ChartLineData01Icon },
  ]

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={<Button variant="ghost" size="icon-sm" aria-label="Account" />}
      >
        {avatar ? (
          <img
            src={avatar}
            alt=""
            className="size-7 rounded-full overflow-hidden"
          />
        ) : (
          <HugeiconsIcon icon={UserCircleIcon} strokeWidth={2} className="size-5" />
        )}
      </DropdownMenuTrigger>
      <DropdownMenuContent align="end" className="w-56">
        <div className="flex flex-col gap-0.5 px-3 py-2.5">
          <span className="flex items-center gap-1 text-sm font-medium">
            <span className="truncate">{user?.name || user?.email || "User"}</span>
            <PlanBadge plan={user?.plan} />
          </span>
          {user?.email && (
            <span className="truncate text-xs font-normal text-muted-foreground">
              {user.email}
            </span>
          )}
        </div>
        <DropdownMenuSeparator />
        {links.map((l) => (
          <DropdownMenuItem key={l.href} render={<Link href={l.href} />}>
            <HugeiconsIcon icon={l.icon} strokeWidth={2} className="size-4" />
            {l.label}
          </DropdownMenuItem>
        ))}
        <DropdownMenuItem render={<Link href="/profile" />}>
          <HugeiconsIcon icon={Settings01Icon} strokeWidth={2} className="size-4" />
          {t("profile")}
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={handleLogout}>
          <HugeiconsIcon icon={Logout03Icon} strokeWidth={2} className="size-4" />
          {t("logout")}
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
