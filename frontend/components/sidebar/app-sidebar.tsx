"use client"

import { useEffect, useState } from "react"
import Image from "next/image"
import Link from "next/link"
import { useRouter, usePathname } from "next/navigation"
import { createAvatar } from "@dicebear/core"
import { adventurer } from "@dicebear/collection"
import { clearTokens, getToken } from "@/services/token"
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

} from "@hugeicons/core-free-icons"
import type { User } from "@/services/types"

interface NavItem {
  title: string
  url: string
  icon: React.ComponentProps<typeof HugeiconsIcon>["icon"]
}

const groups: { label: string; items: NavItem[] }[] = [
  {
    label: "Main",
    items: [
      { title: "Dashboard", url: "/", icon: Home09Icon },
      { title: "API Keys", url: "/api-keys", icon: ApiIcon },
      { title: "Usage", url: "/usage", icon: ChartBarLineIcon },
      { title: "Logs", url: "/logs", icon: File01Icon },
      { title: "Support", url: "/support", icon: HeadsetIcon },
    ],
  },
  {
    label: "Finance",
    items: [
      { title: "Wallet", url: "/wallet", icon: Wallet02Icon },
      { title: "Billing", url: "/billing", icon: CreditCardIcon },
    ],
  },
  {
    label: "Resources",
    items: [
      { title: "Docs", url: "/docs", icon: BookOpen01Icon },
      { title: "Affiliate", url: "/refer", icon: UserMultipleIcon },
    ],
  },
]

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const router = useRouter()
  const pathname = usePathname()
  const [user, setUser] = useState<User | null>(null)

  useEffect(() => {
    const token = getToken()
    if (!token) return
    me(token).then(setUser).catch(() => {})
  }, [])

  const avatarSvg = user?.email
    ? createAvatar(adventurer, { seed: user.email }).toString()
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
            <SidebarMenuButton size="lg" render={<Link href="/" />}>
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
                <span className="font-medium">CheapestModel</span>
                <span className="text-xs">v1.0.0</span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        {groups.map((group) => (
          <SidebarGroup key={group.label}>
            <SidebarGroupLabel>{group.label}</SidebarGroupLabel>
            <SidebarGroupContent>
              <SidebarMenu>
                {group.items.map((item) => (
                  <SidebarMenuItem key={item.title}>
                    <SidebarMenuButton
                      isActive={pathname === item.url}
                      render={<Link href={item.url} />}
                      tooltip={item.title}
                    >
                      <HugeiconsIcon icon={item.icon} strokeWidth={1.5} className="size-4" />
                      <span>{item.title}</span>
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
              <DropdownMenuTrigger render={<SidebarMenuButton tooltip="Account" />}>
                <div className="flex items-center gap-3 w-full">
                  {avatarSvg ? (
                    <div
                      className="size-8 rounded-full overflow-hidden shrink-0"
                      dangerouslySetInnerHTML={{ __html: avatarSvg }}
                    />
                  ) : (
                    <div className="size-8 rounded-full bg-muted shrink-0" />
                  )}
                  <div className="flex flex-col items-start text-left min-w-0">
                    <span className="text-sm font-medium truncate w-full">
                      {user?.name || user?.email || "User"}
                    </span>
                    <span className="text-xs text-muted-foreground truncate w-full">
                      {user?.email || ""}
                    </span>
                  </div>
                </div>
              </DropdownMenuTrigger>
              <DropdownMenuContent side="top" align="start" className="w-56">
                <DropdownMenuItem render={<Link href="/profile" />}>
                  <HugeiconsIcon icon={Settings01Icon} strokeWidth={2} className="size-4" />
                  Profile
                </DropdownMenuItem>
                <DropdownMenuItem onClick={handleLogout}>
                  <HugeiconsIcon icon={Logout03Icon} strokeWidth={2} className="size-4" />
                  Logout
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
