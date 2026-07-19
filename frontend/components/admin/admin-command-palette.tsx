"use client"

import * as React from "react"
import { useRouter } from "next/navigation"
import { useTranslations } from "next-intl"
import {
  Command,
  CommandDialog,
  CommandInput,
  CommandList,
  CommandEmpty,
  CommandGroup,
  CommandItem,
} from "@/components/ui/command"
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
  WalletIcon,
  CodeIcon,
  AlertCircleIcon,
  ConnectIcon,
  Share08Icon,
  KeyframeIcon,
  UserMultipleIcon,
  Layers01Icon,
  UserIcon,
  Search01Icon,
} from "@hugeicons/core-free-icons"
import { getToken } from "@/services/token"
import { listUsers } from "@/services/admin/users"
import type { AdminUser } from "@/services/types"

type Page = { key: string; url: string; icon: React.ComponentProps<typeof HugeiconsIcon>["icon"] }

// Every admin destination, grouped for the palette. Titles resolve from the
// admin i18n namespace so search matches the localized label.
const PAGES: { group: string; items: Page[] }[] = [
  {
    group: "usersGroup",
    items: [
      { key: "overview", url: "/admin", icon: Settings01Icon },
      { key: "users", url: "/admin/users", icon: UserGroupIcon },
      { key: "apiKeys", url: "/admin/api-keys", icon: KeyframeIcon },
      { key: "referrals", url: "/admin/referrals", icon: Share08Icon },
    ],
  },
  {
    group: "finance",
    items: [
      { key: "payments", url: "/admin/payments", icon: CreditCardIcon },
      { key: "transactions", url: "/admin/transactions", icon: WalletIcon },
      { key: "revenue", url: "/admin/revenue", icon: ChartBarLineIcon },
    ],
  },
  {
    group: "plansCredit",
    items: [
      { key: "plans", url: "/admin/plans", icon: Layers01Icon },
      { key: "creditPackages", url: "/admin/credit-packages", icon: CreditCardIcon },
      { key: "redeemCodes", url: "/admin/redeem-codes", icon: GiftIcon },
    ],
  },
  {
    group: "catalog",
    items: [
      { key: "models", url: "/admin/models", icon: CpuIcon },
      { key: "providers", url: "/admin/providers", icon: ShieldIcon },
      { key: "providerSettings", url: "/admin/provider-settings", icon: KeyframeIcon },
    ],
  },
  {
    group: "apiGroup",
    items: [
      { key: "requests", url: "/admin/logs", icon: CodeIcon },
      { key: "errors", url: "/admin/errors", icon: AlertCircleIcon },
      { key: "webhooks", url: "/admin/webhooks", icon: ConnectIcon },
    ],
  },
  {
    group: "supportGroup",
    items: [{ key: "tickets", url: "/admin/tickets", icon: Ticket02Icon }],
  },
  {
    group: "system",
    items: [
      { key: "admins", url: "/admin/admins", icon: UserMultipleIcon },
      { key: "roles", url: "/admin/roles", icon: ShieldIcon },
      { key: "audit", url: "/admin/audit", icon: DocumentValidationIcon },
      { key: "settings", url: "/admin/settings", icon: SlidersVerticalIcon },
    ],
  },
]

export function AdminCommandPalette() {
  const t = useTranslations("admin")
  const router = useRouter()
  const [open, setOpen] = React.useState(false)
  const [query, setQuery] = React.useState("")
  const [users, setUsers] = React.useState<AdminUser[]>([])
  const token = React.useMemo(() => getToken() || "", [])

  // ⌘K / Ctrl-K toggles the palette.
  React.useEffect(() => {
    function onKey(e: KeyboardEvent) {
      if (e.key === "k" && (e.metaKey || e.ctrlKey)) {
        e.preventDefault()
        setOpen((o) => !o)
      }
    }
    document.addEventListener("keydown", onKey)
    return () => document.removeEventListener("keydown", onKey)
  }, [])

  // Live user search, debounced. Only fires past 2 chars to keep it cheap;
  // clearing happens inside the async timer so no setState runs in the effect body.
  React.useEffect(() => {
    const q = query.trim()
    const handle = setTimeout(() => {
      if (!open || q.length < 2) {
        setUsers([])
        return
      }
      listUsers(token, 6, 0, q)
        .then((r) => setUsers(r.data ?? []))
        .catch(() => setUsers([]))
    }, 250)
    return () => clearTimeout(handle)
  }, [query, open, token])

  function go(url: string) {
    setOpen(false)
    setQuery("")
    router.push(url)
  }

  return (
    <>
      <button
        type="button"
        onClick={() => setOpen(true)}
        className="flex h-9 w-full max-w-xs items-center gap-2 rounded-md border bg-input/30 px-3 text-sm text-muted-foreground transition-colors hover:bg-input/50"
      >
        <HugeiconsIcon icon={Search01Icon} strokeWidth={2} className="size-4 shrink-0 opacity-60" />
        <span className="truncate">{t("searchPlaceholder")}</span>
        <kbd className="ml-auto hidden shrink-0 rounded border bg-muted px-1.5 font-mono text-[10px] sm:inline">⌘K</kbd>
      </button>

      <CommandDialog
        open={open}
        onOpenChange={setOpen}
        title={t("searchTitle")}
        description={t("searchDesc")}
      >
        <Command shouldFilter={false}>
          <CommandInput
            placeholder={t("searchPlaceholder")}
            value={query}
            onValueChange={setQuery}
          />
          <CommandList>
            <CommandEmpty>{t("searchEmpty")}</CommandEmpty>

            {users.length > 0 && (
              <CommandGroup heading={t("users")}>
                {users.map((u) => (
                  <CommandItem key={u.id} value={`user-${u.id}`} onSelect={() => go(`/admin/users/${u.id}`)}>
                    <HugeiconsIcon icon={UserIcon} strokeWidth={1.5} />
                    <div className="flex flex-col">
                      <span>{u.name || u.email}</span>
                      <span className="text-xs text-muted-foreground">{u.email}</span>
                    </div>
                  </CommandItem>
                ))}
              </CommandGroup>
            )}

            {PAGES.map((section) => {
              const q = query.trim().toLowerCase()
              const items = section.items.filter((it) => !q || t(it.key).toLowerCase().includes(q))
              if (items.length === 0) return null
              return (
                <CommandGroup key={section.group} heading={t(section.group)}>
                  {items.map((it) => (
                    <CommandItem key={it.key} value={`page-${it.key}`} onSelect={() => go(it.url)}>
                      <HugeiconsIcon icon={it.icon} strokeWidth={1.5} />
                      <span>{t(it.key)}</span>
                    </CommandItem>
                  ))}
                </CommandGroup>
              )
            })}
          </CommandList>
        </Command>
      </CommandDialog>
    </>
  )
}
