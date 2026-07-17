"use client"

import { useEffect, useState } from "react"
import Image from "next/image"
import Link from "next/link"
import { useRouter, usePathname } from "next/navigation"
import { useTranslations } from "next-intl"
import { personas } from "@dicebear/collection"
import { getToken, clearTokens } from "@/services/token"
import { me } from "@/services/auth/auth"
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
  Logout03Icon,
  ArrowLeft01Icon,
} from "@hugeicons/core-free-icons"
import type { User } from "@/services/types"
import { LanguageMenuSection } from "@/components/i18n/language-menu-section"

const adminItems = [
  { title: "overview", url: "/admin", icon: Settings01Icon },
  { title: "users", url: "/admin/users", icon: UserGroupIcon },
  { title: "models", url: "/admin/models", icon: CpuIcon },
  { title: "providers", url: "/admin/providers", icon: ShieldIcon },
  { title: "payments", url: "/admin/payments", icon: CreditCardIcon },
  { title: "creditPackages", url: "/admin/credit-packages", icon: CreditCardIcon },
  { title: "revenue", url: "/admin/revenue", icon: ChartBarLineIcon },
  { title: "audit", url: "/admin/audit", icon: DocumentValidationIcon },
  { title: "settings", url: "/admin/settings", icon: SlidersVerticalIcon },
  { title: "tickets", url: "/admin/tickets", icon: Ticket02Icon },
]

export function AdminSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const router = useRouter()
  const pathname = usePathname()
  const t = useTranslations()
  const [user, setUser] = useState<User | null>(null)

  useEffect(() => {
    const token = getToken()
    if (!token) return
    me(token).then(setUser).catch(() => {})
  }, [])

  const avatar = user?.email
    ? `https://api.dicebear.com/9.x/personas/svg?seed=${encodeURIComponent(user.email)}`
    : null

  function handleLogout() {
    clearTokens()
    router.push("/login")
  }

  return (
    <Sidebar {...props}>
      <SidebarHeader>
        <SidebarMenu>
          <SidebarMenuItem>
            <SidebarMenuButton size="lg" render={<Link href="/admin" />}>
              <div className="flex aspect-square size-8 items-center justify-center overflow-hidden rounded-lg bg-sidebar-primary/10">
                <Image
                  src="/images/logo/logo.png"
                  alt="CheapestModel"
                  width={32}
                  height={32}
                  className="size-full scale-150 object-cover"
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
        <SidebarGroup>
          <SidebarGroupLabel>{t("sidebar.admin")}</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {adminItems.map((item) => (
                <SidebarMenuItem key={item.title}>
                  <SidebarMenuButton
                    isActive={pathname === item.url}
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
