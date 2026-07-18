"use client"

import { useState } from "react"
import useSWR from "swr"
import Link from "next/link"
import { Card, CardContent } from "@/components/ui/card"
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "@/components/ui/tooltip"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog"
import { NativeSelect, NativeSelectOption } from "@/components/ui/native-select"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"
import { Badge } from "@/components/ui/badge"
import { Skeleton } from "@/components/ui/skeleton"
import { Avatar, AvatarFallback } from "@/components/ui/avatar"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  UserGroupIcon,
  Search01Icon,
  EyeIcon,
  Add01Icon,
} from "@hugeicons/core-free-icons"
import { listUsers, createUser } from "@/services/admin/users"
import { authKey } from "@/hooks/swr-keys"
import { ApiError } from "@/services/http"

const STATUSES = [
  { value: "", label: "All" },
  { value: "active", label: "Active" },
  { value: "suspended", label: "Suspended" },
]

export function AdminUsersPage() {
  const [offset, setOffset] = useState(0)
  const [search, setSearch] = useState("")
  const [status, setStatus] = useState("")

  const [open, setOpen] = useState(false)
  const [email, setEmail] = useState("")
  const [name, setName] = useState("")
  const [password, setPassword] = useState("")
  const [newStatus, setNewStatus] = useState("active")
  const [creating, setCreating] = useState(false)
  const [error, setError] = useState("")

  const PAGE_SIZE = 50
  const token = typeof window !== "undefined" ? localStorage.getItem("access_token") || "" : ""

  const { data: res, isLoading: loading, mutate } = useSWR(
    authKey(token || null, "admin:users", PAGE_SIZE, offset, search || undefined, status || undefined),
    () => listUsers(token, PAGE_SIZE, offset, search || undefined, status || undefined),
  )
  const users = res?.data ?? []
  const total = res?.total ?? 0
  const counts = res?.counts ?? {}

  const handleCreate = async () => {
    setCreating(true)
    setError("")
    try {
      await createUser(token, { email, name: name || undefined, password, status: newStatus })
      setOpen(false)
      setEmail("")
      setName("")
      setPassword("")
      setNewStatus("active")
      await mutate()
    } catch (e) {
      setError(e instanceof ApiError ? e.message : "Failed to create user")
    } finally {
      setCreating(false)
    }
  }

  return (
    <div className="space-y-6">
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-2xl font-bold tracking-tight">Users</h2>
          <p className="text-sm text-muted-foreground">Manage platform users</p>
        </div>
        <div className="flex flex-wrap items-center gap-2">
          <div className="relative w-64">
            <HugeiconsIcon icon={Search01Icon} strokeWidth={2} className="absolute left-2.5 top-2.5 size-4 text-muted-foreground" />
            <Input
              placeholder="Search users..."
              value={search}
              onChange={(e) => { setSearch(e.target.value); setOffset(0) }}
              className="pl-8"
            />
          </div>
          <NativeSelect
            value={status}
            onChange={(e) => { setStatus(e.target.value); setOffset(0) }}
          >
            {STATUSES.map((s) => (
              <NativeSelectOption key={s.value} value={s.value}>{s.label}</NativeSelectOption>
            ))}
          </NativeSelect>
          <Dialog open={open} onOpenChange={setOpen}>
            <DialogTrigger render={<Button />}>
              <HugeiconsIcon icon={Add01Icon} strokeWidth={2} className="mr-2 size-4" />
              Create user
            </DialogTrigger>
            <DialogContent>
              <DialogHeader>
                <DialogTitle>Create user</DialogTitle>
                <DialogDescription>Provision a new account with an email and password.</DialogDescription>
              </DialogHeader>
              <div className="space-y-4 py-4">
                <div className="space-y-2">
                  <label className="text-sm font-medium">Email</label>
                  <Input type="email" placeholder="user@example.com" value={email} onChange={(e) => setEmail(e.target.value)} />
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium">Name</label>
                  <Input placeholder="Optional" value={name} onChange={(e) => setName(e.target.value)} />
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium">Password</label>
                  <Input type="password" placeholder="At least 8 characters" value={password} onChange={(e) => setPassword(e.target.value)} />
                </div>
                <div className="space-y-2">
                  <label className="text-sm font-medium">Status</label>
                  <NativeSelect value={newStatus} onChange={(e) => setNewStatus(e.target.value)} className="w-full">
                    <NativeSelectOption value="active">Active</NativeSelectOption>
                    <NativeSelectOption value="suspended">Suspended</NativeSelectOption>
                  </NativeSelect>
                </div>
                {error && <p className="text-sm text-destructive">{error}</p>}
              </div>
              <DialogFooter>
                <Button variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
                <Button onClick={handleCreate} disabled={creating || !email || password.length < 8}>
                  {creating ? "Creating..." : "Create"}
                </Button>
              </DialogFooter>
            </DialogContent>
          </Dialog>
        </div>
      </div>

      <div className="flex flex-wrap gap-2">
        {STATUSES.filter((s) => s.value).map((s) => (
          <Badge key={s.value} variant="secondary" className="gap-1.5">
            {s.label}
            <span className="tabular-nums font-semibold">{counts[s.value] ?? 0}</span>
          </Badge>
        ))}
      </div>

      <Card>
        <CardContent className="p-0">
          {loading ? (
            <div className="space-y-3 p-6">
              {[1, 2, 3, 4].map((i) => <Skeleton key={i} className="h-14 w-full" />)}
            </div>
          ) : users.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <HugeiconsIcon icon={UserGroupIcon} strokeWidth={1} className="size-12 text-muted-foreground/30 mb-4" />
              <p className="text-lg font-medium text-muted-foreground">No users found</p>
            </div>
          ) : (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>User</TableHead>
                  <TableHead>Email</TableHead>
                  <TableHead>Status</TableHead>
                  <TableHead>Roles</TableHead>
                  <TableHead>Balance</TableHead>
                  <TableHead>Actions</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {users.map((u) => (
                  <TableRow key={u.id}>
                    <TableCell className="flex items-center gap-2">
                      <Avatar className="size-8">
                        <AvatarFallback className="text-xs">{u.name?.charAt(0)?.toUpperCase() || u.email.charAt(0).toUpperCase()}</AvatarFallback>
                      </Avatar>
                      <span className="font-medium">{u.name || "Unnamed"}</span>
                    </TableCell>
                    <TableCell className="text-sm text-muted-foreground">{u.email}</TableCell>
                    <TableCell>
                      <Badge variant={u.status === "active" ? "default" : u.status === "suspended" ? "destructive" : "outline"} className="capitalize">
                        {u.status}
                      </Badge>
                    </TableCell>
                    <TableCell>
                      <div className="flex gap-1 flex-wrap">
                        {u.roles?.map((r) => (
                          <Badge key={r} variant="secondary" className="capitalize text-[10px]">{r}</Badge>
                        ))}
                        {(!u.roles || u.roles.length === 0) && <span className="text-xs text-muted-foreground">—</span>}
                      </div>
                    </TableCell>
                    <TableCell className="text-sm font-medium">${u.balance?.toFixed(2) ?? "0.00"}</TableCell>
                    <TableCell>
                      <Tooltip>
                        <TooltipTrigger
                          render={
                            <Button
                              variant="ghost"
                              size="icon-sm"
                              nativeButton={false}
                              render={<Link href={`/admin/users/${u.id}`} />}
                            />
                          }
                        >
                          <HugeiconsIcon icon={EyeIcon} strokeWidth={2} className="size-4" />
                        </TooltipTrigger>
                        <TooltipContent>View details</TooltipContent>
                      </Tooltip>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          )}
        </CardContent>
      </Card>

      {total > PAGE_SIZE && (
        <div className="flex items-center justify-between text-sm text-muted-foreground">
          <span>
            {offset + 1}–{Math.min(offset + PAGE_SIZE, total)} of {total}
          </span>
          <div className="flex gap-2">
            <Button
              variant="outline"
              size="sm"
              disabled={offset === 0}
              onClick={() => setOffset(Math.max(0, offset - PAGE_SIZE))}
            >
              Previous
            </Button>
            <Button
              variant="outline"
              size="sm"
              disabled={offset + PAGE_SIZE >= total}
              onClick={() => setOffset(offset + PAGE_SIZE)}
            >
              Next
            </Button>
          </div>
        </div>
      )}
    </div>
  )
}
