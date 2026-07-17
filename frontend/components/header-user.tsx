"use client"

import { useEffect, useState } from "react"
import Link from "next/link"
import { useRouter } from "next/navigation"
import { personas } from "@dicebear/collection"
import { getToken, clearTokens } from "@/services/token"
import { me } from "@/services/auth/auth"
import { Button } from "@/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "@/components/ui/dropdown-menu"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  Settings01Icon,
  Logout03Icon,
  UserCircleIcon,
} from "@hugeicons/core-free-icons"
import type { User } from "@/services/types"

export function HeaderUser() {
  const router = useRouter()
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
        <DropdownMenuLabel className="flex flex-col gap-0.5">
          <span className="truncate text-sm font-medium">
            {user?.name || user?.email || "User"}
          </span>
          {user?.email && (
            <span className="truncate text-xs font-normal text-muted-foreground">
              {user.email}
            </span>
          )}
        </DropdownMenuLabel>
        <DropdownMenuSeparator />
        <DropdownMenuItem render={<Link href="/profile" />}>
          <HugeiconsIcon icon={Settings01Icon} strokeWidth={2} className="size-4" />
          Profile
        </DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem onClick={handleLogout}>
          <HugeiconsIcon icon={Logout03Icon} strokeWidth={2} className="size-4" />
          Logout
        </DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}
