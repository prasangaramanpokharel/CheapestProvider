"use client"

import Image from "next/image"
import Link from "next/link"
import { useRouter, usePathname } from "next/navigation"
import { useTranslations } from "next-intl"
import { clearTokens } from "@/services/token"
import { neonSignOut } from "@/services/auth/neon"
import { PlanBadge } from "@/components/plan-badge"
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
  Home09Icon,
  ApiIcon,
  ChartBarLineIcon,
  Wallet02Icon,
  CreditCardIcon,
  HeadsetIcon,
  UserMultipleIcon,
  BookOpen01Icon,
  Logout03Icon,
  Settings01Icon,
  File01Icon,
  Layers01Icon,
} from "@hugeicons/core-free-icons"
import { LanguageMenuSection } from "@/components/i18n/language-menu-section"
import { preloadRoute } from "@/hooks/use-preloads"

interface NavItem {
  title: string
  url: string
  icon: React.ComponentProps<typeof HugeiconsIcon>["icon"]
}

const groups: { label: string; items: NavItem[] }[] = [
  {
    label: "main",
    items: [
      { title: "dashboard", url: "/", icon: Home09Icon },
      { title: "apiKeys", url: "/api-keys", icon: ApiIcon },
      { title: "usage", url: "/usage", icon: ChartBarLineIcon },
      { title: "logs", url: "/logs", icon: File01Icon },
      { title: "support", url: "/support", icon: HeadsetIcon },
    ],
  },
  {
    label: "finance",
    items: [
      { title: "wallet", url: "/wallet", icon: Wallet02Icon },
      { title: "plans", url: "/plans", icon: Layers01Icon },
      { title: "billing", url: "/billing", icon: CreditCardIcon },
    ],
  },
  {
    label: "resources",
    items: [
      { title: "docs", url: "/docs", icon: BookOpen01Icon },
      { title: "affiliate", url: "/refer", icon: UserMultipleIcon },
    ],
  },
]

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const router = useRouter()
  const pathname = usePathname()
  const t = useTranslations()
  const { user } = useMe()

  const avatar = user?.email
    ? `https://api.dicebear.com/9.x/personas/svg?seed=${encodeURIComponent(user.email)}`
    : null

  function handleLogout() {
    neonSignOut()
    clearTokens()
    router.push("/login")
  }

  return (
    <Sidebar {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton
              size="lg"
              render={
                <Link
                  href="/"
                  onMouseEnter={() => preloadRoute("/")}
                  onFocus={() => preloadRoute("/")}
                />
              }
            >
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
                <span className="font-medium">{t("common.appName")}</span>
                <span className="text-xs">{t("sidebar.version")}</span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        {groups.map((group) => (
          <SidebarGroup key={group.label}>
            <SidebarGroupLabel>{t(`sidebar.${group.label}`)}</SidebarGroupLabel>
            <SidebarGroupContent>
              <SidebarMenu>
                {group.items.map((item) => (
                  <SidebarMenuItem key={item.title}>
                    <SidebarMenuButton
                      isActive={pathname === item.url}
                      render={
                        <Link
                          href={item.url}
                          onMouseEnter={() => preloadRoute(item.url)}
                          onFocus={() => preloadRoute(item.url)}
                        />
                      }
                      tooltip={t(`nav.${item.title}`)}
                    >
                      <HugeiconsIcon
                        icon={item.icon}
                        strokeWidth={1.5}
                        className="size-4"
                      />
                      <span>{t(`nav.${item.title}`)}</span>
                    </SidebarMenuButton>
                  </SidebarMenuItem>
                ))}
              </SidebarMenu>
            </SidebarGroupContent>
          </SidebarGroup>
        ))}
      </SidebarContent>
      <SidebarSeparator />
      <SidebarFooter>
        <SidebarMenu>
          <SidebarMenuItem>
            <DropdownMenu>
              <DropdownMenuTrigger
                render={<SidebarMenuButton tooltip={t("nav.account")} />}
              >
                <div className="flex w-full items-center gap-3">
                  {avatar ? (
                    <img
                      src={avatar}
                      alt=""
                      className="size-8 shrink-0 rounded-full"
                    />
                  ) : (
                    <div className="size-8 shrink-0 rounded-full bg-muted" />
                  )}
                  <div className="flex min-w-0 flex-col items-start text-left">
                    <span className="flex w-full items-center gap-1 truncate text-sm font-medium">
                      <span className="truncate">{user?.name || user?.email || t("common.name")}</span>
                      <PlanBadge plan={user?.plan} />
                    </span>
                    <span className="w-full truncate text-xs text-muted-foreground">
                      {user?.email || ""}
                    </span>
                  </div>
                </div>
              </DropdownMenuTrigger>
              <DropdownMenuContent side="top" align="start" className="w-56">
                <LanguageMenuSection />
                <DropdownMenuItem render={<Link href="/profile" />}>
                  <HugeiconsIcon
                    icon={Settings01Icon}
                    strokeWidth={2}
                    className="size-4"
                  />
                  {t("nav.profile")}
                </DropdownMenuItem>
                <DropdownMenuItem onClick={handleLogout}>
                  <HugeiconsIcon
                    icon={Logout03Icon}
                    strokeWidth={2}
                    className="size-4"
                  />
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
