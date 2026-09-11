"use client"

import Link from "next/link"
import { usePathname } from "next/navigation"

import {
  SidebarGroup,
  SidebarGroupContent,
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
} from "@/components/ui/sidebar"
import { HugeiconsIcon } from "@hugeicons/react"
import { preloadRoute } from "@/hooks/use-preloads"

export function NavMain({
  items,
}: {
  items: {
    title: string
    url: string
    icon?: React.ComponentProps<typeof HugeiconsIcon>["icon"]
    isActive?: boolean
  }[]
}) {
  const pathname = usePathname()

  return (
    <SidebarGroup>
      <SidebarGroupContent>
        <SidebarMenu>
          {items.map((item) => (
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
                tooltip={item.title}
              >
                {item.icon && (
                  <HugeiconsIcon icon={item.icon} strokeWidth={1.5} className="size-4" />
                )}
                <span>{item.title}</span>
              </SidebarMenuButton>
            </SidebarMenuItem>
          ))}
        </SidebarMenu>
      </SidebarGroupContent>
    </SidebarGroup>
  )
}
