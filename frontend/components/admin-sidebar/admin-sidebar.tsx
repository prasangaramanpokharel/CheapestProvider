"use client"

import Image from "next/image"
import Link from "next/link"
import { useRouter, usePathname } from "next/navigation"
import { useTranslations } from "next-intl"
import { clearTokens } from "@/services/token"
import { useMe } from "@/hooks/use-me"
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarGroup,
  SidebarGroupContent,
  SidebarGroupLabel,
  SidebarHeader,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  SidebarSeparator,
  SidebarRail,
} from "@/components/ui/sidebar"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  Settings01Icon,
  UserGroupIcon,
  CpuIcon,
  ShieldIcon,
  CreditCardIcon,
  ChartBarLineIcon,
  DocumentValidationIcon,
  SlidersVerticalIcon,
  Ticket02Icon,
  GiftIcon,
  Logout03Icon,
  ArrowLeft01Icon,
  WalletIcon,
  CodeIcon,
  AlertCircleIcon,
  ConnectIcon,
  Share08Icon,
  KeyframeIcon,
  UserMultipleIcon,
  Layers01Icon,
} from "@hugeicons/core-free-icons"
import { LanguageMenuSection } from "@/components/i18n/language-menu-section"

interface NavItem {
  title: string
  url: string
  icon: React.ComponentProps<typeof HugeiconsIcon>["icon"]
}

// Flat labeled sections, mirroring the user sidebar. Each section is a clearly
// divided admin domain.
const groups: { label: string; items: NavItem[] }[] = [
  {
    label: "usersGroup",
    items: [
      { title: "overview", url: "/admin", icon: Settings01Icon },
      { title: "users", url: "/admin/users", icon: UserGroupIcon },
      { title: "apiKeys", url: "/admin/api-keys", icon: KeyframeIcon },
      { title: "referrals", url: "/admin/referrals", icon: Share08Icon },
    ],
  },
  {
    label: "finance",
    items: [
      { title: "payments", url: "/admin/payments", icon: CreditCardIcon },
      { title: "transactions", url: "/admin/transactions", icon: WalletIcon },
      { title: "revenue", url: "/admin/revenue", icon: ChartBarLineIcon },
    ],
  },
  {
    label: "plansCredit",
    items: [
      { title: "plans", url: "/admin/plans", icon: Layers01Icon },
      { title: "creditPackages", url: "/admin/credit-packages", icon: CreditCardIcon },
      { title: "redeemCodes", url: "/admin/redeem-codes", icon: GiftIcon },
    ],
  },
  {
    label: "catalog",
    items: [
      { title: "models", url: "/admin/models", icon: CpuIcon },
      { title: "providers", url: "/admin/providers", icon: ShieldIcon },
      { title: "providerSettings", url: "/admin/provider-settings", icon: KeyframeIcon },
    ],
  },
  {
    label: "apiGroup",
    items: [
      { title: "requests", url: "/admin/logs", icon: CodeIcon },
      { title: "errors", url: "/admin/errors", icon: AlertCircleIcon },
      { title: "webhooks", url: "/admin/webhooks", icon: ConnectIcon },
    ],
  },
  {
    label: "supportGroup",
    items: [
      { title: "tickets", url: "/admin/tickets", icon: Ticket02Icon },
    ],
  },
  {
    label: "system",
    items: [
      { title: "admins", url: "/admin/admins", icon: UserMultipleIcon },
      { title: "roles", url: "/admin/roles", icon: ShieldIcon },
      { title: "audit", url: "/admin/audit", icon: DocumentValidationIcon },
      { title: "settings", url: "/admin/settings", icon: SlidersVerticalIcon },
    ],
  },
]

export function AdminSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const router = useRouter()
  const pathname = usePathname()
  const t = useTranslations()
  const { user } = useMe()

  const avatar = user?.email
    ? `https://api.dicebear.com/9.x/personas/svg?seed=${encodeURIComponent(user.email)}`
    : null

  function handleLogout() {
    clearTokens()
    router.push("/login")
  }

  // The overview link is active only on an exact match; every other link matches
  // its own path so sub-routes (e.g. /admin/users/[id]) still highlight Users.
  function isActive(url: string) {
    return url === "/admin" ? pathname === "/admin" : pathname.startsWith(url)
  }

  return (
    <Sidebar {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" render={<Link href="/admin" />}>
              <div className="flex aspect-square size-8 items-center justify-center overflow-hidden rounded-lg bg-sidebar-primary/10">
                <Image
                  src="/images/sidebar/1.png"
                  alt="CheapestModel"
                  width={32}
                  height={32}
                  className="size-full object-contain"
                />
              </div>
              <div className="flex flex-col gap-0.5 leading-none">
                <span className="font-medium">{t("admin.panel")}</span>
                <span className="text-xs">{t("common.appName")}</span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        {groups.map((group) => (
          <SidebarGroup key={group.label}>
            <SidebarGroupLabel>{t(`admin.${group.label}`)}</SidebarGroupLabel>
            <SidebarGroupContent>
              <SidebarMenu>
                {group.items.map((item) => (
                  <SidebarMenuItem key={item.title}>
                    <SidebarMenuButton
                      isActive={isActive(item.url)}
                      render={<Link href={item.url} />}
                      tooltip={t(`admin.${item.title}`)}
                    >
                      <HugeiconsIcon icon={item.icon} strokeWidth={1.5} className="size-4" />
                      <span>{t(`admin.${item.title}`)}</span>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                ))}
              </SidebarMenu>
            </SidebarGroupContent>
          </SidebarGroup>
        ))}
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link href="/" />} tooltip={t("nav.backToDashboard")}>
                  <HugeiconsIcon icon={ArrowLeft01Icon} strokeWidth={1.5} className="size-4" />
                  <span>{t("nav.backToDashboard")}</span>
                </SidebarMenuButton>
              </SidebarMenuItem>
            </SidebarMenu>
          </SidebarGroupContent>
        </SidebarGroup>
      </SidebarContent>
      <SidebarSeparator />
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <DropdownMenu>
              <DropdownMenuTrigger render={<SidebarMenuButton tooltip={t("nav.account")} />}>
                <div className="flex items-center gap-3 w-full">
                  {avatar ? (
                    <img
                      src={avatar}
                      alt=""
                      className="size-8 rounded-full shrink-0"
                    />
                  ) : (
                    <div className="size-8 rounded-full bg-muted shrink-0" />
                  )}
                  <div className="flex flex-col items-start text-left min-w-0">
                    <span className="text-sm font-medium truncate w-full">
                      {user?.name || user?.email || t("admin.panel")}
                    </span>
                    <span className="text-xs text-muted-foreground truncate w-full">
                      {user?.email || ""}
                    </span>
                  </div>
                </div>
              </DropdownMenuTrigger>
              <DropdownMenuContent side="top" align="start" className="w-56">
                <LanguageMenuSection />
                <DropdownMenuItem render={<Link href="/profile" />}>
                  <HugeiconsIcon icon={Settings01Icon} strokeWidth={2} className="size-4" />
                  {t("nav.profile")}
                </DropdownMenuItem>
                <DropdownMenuItem onClick={handleLogout}>
                  <HugeiconsIcon icon={Logout03Icon} strokeWidth={2} className="size-4" />
                  {t("nav.logout")}
                </DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  )
}
