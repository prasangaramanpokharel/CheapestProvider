"use client"

import * as React from "react"
import { HugeiconsIcon } from "@hugeicons/react"
import { Copy01Icon, CheckmarkCircle01Icon, TerminalIcon } from "@hugeicons/core-free-icons"
import { toast } from "sonner"

import { cn } from "@/lib/utils"
import { Button } from "@/components/ui/button"

interface CodeBlockProps {
  code: string
  label?: string
  language?: string
  className?: string
  showLineNumbers?: boolean
}

/** Premium copyable code & config block with file header and copy actions */
export function CodeBlock({
  code,
  label,
  language,
  className,
}: CodeBlockProps) {
  const [copied, setCopied] = React.useState(false)

  async function copy() {
    try {
      await navigator.clipboard.writeText(code)
      setCopied(true)
      toast.success(label ? `Copied ${label}` : "Copied to clipboard")
      setTimeout(() => setCopied(false), 2000)
    } catch {
      toast.error("Failed to copy")
    }
  }

  return (
    <div
      className={cn(
        "group relative overflow-hidden rounded-xl border border-border/80 bg-zinc-950 shadow-sm dark:bg-zinc-950/90",
        className
      )}
    >
      {/* Optional Header bar with file path / title and language pill */}
      {label && (
        <div className="flex items-center justify-between border-b border-border/40 bg-zinc-900/80 px-4 py-2 text-xs font-medium text-zinc-400">
          <div className="flex items-center gap-2 font-mono">
            <HugeiconsIcon icon={TerminalIcon} className="size-3.5 text-zinc-500" />
            <span className="text-zinc-300 font-semibold">{label}</span>
          </div>
          {language && (
            <span className="rounded bg-zinc-800 px-1.5 py-0.5 font-mono text-[10px] uppercase tracking-wider text-zinc-400">
              {language}
            </span>
          )}
        </div>
      )}

      {/* Code contents */}
      <div className="relative">
        <pre className="overflow-x-auto p-4 pr-14 font-mono text-[13px] leading-relaxed text-zinc-100 selection:bg-primary/30 selection:text-white">
          <code>{code}</code>
        </pre>

        {/* Copy action button */}
        <Button
          variant="secondary"
          size="icon"
          onClick={copy}
          className={cn(
            "absolute right-2.5 top-2.5 size-8 rounded-lg border border-border/50 bg-zinc-800/80 text-zinc-300 backdrop-blur transition-all duration-200 hover:bg-zinc-700 hover:text-white dark:bg-zinc-900/90",
            copied && "border-emerald-500/50 bg-emerald-950/80 text-emerald-400 hover:bg-emerald-900 hover:text-emerald-300"
          )}
          aria-label={copied ? "Copied" : "Copy code"}
        >
          <HugeiconsIcon
            icon={copied ? CheckmarkCircle01Icon : Copy01Icon}
            className="size-4"
          />
        </Button>
      </div>
    </div>
  )
}
