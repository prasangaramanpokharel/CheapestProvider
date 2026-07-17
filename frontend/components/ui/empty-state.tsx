"use client"

import * as React from "react"
import {
  Empty,
  EmptyContent,
  EmptyDescription,
  EmptyHeader,
  EmptyMedia,
  EmptyTitle,
} from "@/components/ui/empty"
import {
  AnimatedIllustration,
  type IllustrationName,
} from "@/components/ui/animated-illustration"
import { cn } from "@/lib/utils"

interface EmptyStateProps {
  // Which animated illustration to show (registry name in animated-illustration).
  illustration: IllustrationName
  title: string
  description?: string
  // Optional call-to-action (button/link) rendered under the copy.
  action?: React.ReactNode
  className?: string
}

// EmptyState is the single, animated empty-state used across every surface
// (API keys, logs, usage, wallet, …). It composes the shadcn Empty primitive
// with an AnimatedIllustration so all empties share spacing, motion, and tone —
// change it here and every page updates.
export function EmptyState({
  illustration,
  title,
  description,
  action,
  className,
}: EmptyStateProps) {
  return (
    <Empty className={cn("border-0", className)}>
      <EmptyHeader>
        <EmptyMedia>
          <AnimatedIllustration name={illustration} size="md" />
        </EmptyMedia>
        <EmptyTitle>{title}</EmptyTitle>
        {description ? <EmptyDescription>{description}</EmptyDescription> : null}
      </EmptyHeader>
      {action ? <EmptyContent>{action}</EmptyContent> : null}
    </Empty>
  )
}
