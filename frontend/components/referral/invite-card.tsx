"use client"

import { useState } from "react"
import { HugeiconsIcon } from "@hugeicons/react"
import { Copy01Icon, CheckmarkCircle01Icon } from "@hugeicons/core-free-icons"
import { toast } from "sonner"

import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Input } from "@/components/ui/input"
import { Button } from "@/components/ui/button"

export function InviteCard({
  link,
  rewardEach,
}: {
  link: string
  rewardEach: number
}) {
  const [copied, setCopied] = useState(false)

  async function copy() {
    await navigator.clipboard.writeText(link)
    setCopied(true)
    toast.success("Invite link copied")
    setTimeout(() => setCopied(false), 2000)
  }

  return (
    <Card>
      <CardHeader>
        <CardTitle>Invite friends, earn credits</CardTitle>
        <CardDescription>
          Invite a friend — you both get ${rewardEach} in credits once they make
          their first top-up. No cap, no expiry.
        </CardDescription>
      </CardHeader>
      <CardContent className="flex flex-col gap-2 sm:flex-row">
        <Input readOnly value={link} className="font-mono" />
        <Button onClick={copy} className="shrink-0">
          <HugeiconsIcon
            icon={copied ? CheckmarkCircle01Icon : Copy01Icon}
            className="size-4"
          />
          {copied ? "Copied" : "Copy link"}
        </Button>
      </CardContent>
    </Card>
  )
}
