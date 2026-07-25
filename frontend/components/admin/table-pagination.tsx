"use client"

import { Button } from "@/components/ui/button"
import { HugeiconsIcon } from "@hugeicons/react"
import { ArrowLeft01Icon, ArrowRight01Icon } from "@hugeicons/core-free-icons"

interface TablePaginationProps {
  offset: number
  pageSize: number
  total: number
  onOffsetChange: (offset: number) => void
  // Optional overrides so localized pages can pass translated labels.
  itemLabel?: string
  summary?: string
  prevLabel?: string
  nextLabel?: string
}

// TablePagination is the offset-based pager every admin list uses. The shadcn
// Pagination primitive is anchor/href based, so this wraps buttons over the same
// offset state the tables already hold.
export function TablePagination({
  offset,
  pageSize,
  total,
  onOffsetChange,
  itemLabel,
  summary,
  prevLabel = "Previous",
  nextLabel = "Next",
}: TablePaginationProps) {
  if (total <= pageSize) return null

  const from = offset + 1
  const to = Math.min(offset + pageSize, total)
  const page = Math.floor(offset / pageSize) + 1
  const pages = Math.max(1, Math.ceil(total / pageSize))

  return (
    <div className="flex items-center justify-between text-sm text-muted-foreground">
      <span>
        {summary ?? `${from}–${to} of ${total}${itemLabel ? ` ${itemLabel}` : ""}`}
      </span>
      <div className="flex items-center gap-2">
        <span className="hidden sm:inline">
          Page {page} of {pages}
        </span>
        <Button
          variant="outline"
          size="sm"
          disabled={offset === 0}
          onClick={() => onOffsetChange(Math.max(0, offset - pageSize))}
        >
          <HugeiconsIcon icon={ArrowLeft01Icon} strokeWidth={2} className="mr-1 size-4" />
          {prevLabel}
        </Button>
        <Button
          variant="outline"
          size="sm"
          disabled={offset + pageSize >= total}
          onClick={() => onOffsetChange(offset + pageSize)}
        >
          {nextLabel}
          <HugeiconsIcon icon={ArrowRight01Icon} strokeWidth={2} className="ml-1 size-4" />
        </Button>
      </div>
    </div>
  )
}
