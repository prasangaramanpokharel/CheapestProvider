"use client"

import { useEffect, useState } from "react"
import Image from "next/image"
import Link from "next/link"
import { useRouter, usePathname } from "next/navigation"
import { createAvatar } from "@dicebear/core"
import { adventurer } from "@dicebear/collection"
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
  DocumentValidationIcon,
  SlidersVerticalIcon,
  Ticket02Icon,
  Logout03Icon,
  ArrowLeft01Icon,
} from "@hugeicons/core-free-icons"
import type { User } from "@/services/types"

const adminItems = [
  { title: "Overview", url: "/admin", icon: Settings01Icon },
  { title: "Users", url: "/admin/users", icon: UserGroupIcon },
  { title: "Models", url: "/admin/models", icon: CpuIcon },
  { title: "Providers", url: "/admin/providers", icon: ShieldIcon },
  { title: "Payments", url: "/admin/payments", icon: CreditCardIcon },
  { title: "Audit", url: "/admin/audit", icon: DocumentValidationIcon },
  { title: "Settings", url: "/admin/settings", icon: SlidersVerticalIcon },
  { title: "Tickets", url: "/admin/tickets", icon: Ticket02Icon },
]

export function AdminSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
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
                <span className="font-medium">Admin Panel</span>
                <span className="text-xs">CheapestModel</span>
              </div>
            </SidebarMenuButton>
          </SidebarMenuItem>
        </SidebarMenu>
      </SidebarHeader>
      <SidebarContent>
        <SidebarGroup>
          <SidebarGroupLabel>Admin</SidebarGroupLabel>
          <SidebarGroupContent>
            <SidebarMenu>
              {adminItems.map((item) => (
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
        <SidebarGroup>
          <SidebarGroupContent>
            <SidebarMenu>
              <SidebarMenuItem>
                <SidebarMenuButton render={<Link href="/" />} tooltip="Back to Dashboard">
                  <HugeiconsIcon icon={ArrowLeft01Icon} strokeWidth={1.5} className="size-4" />
                  <span>Back to Dashboard</span>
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
                      {user?.name || user?.email || "Admin"}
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
