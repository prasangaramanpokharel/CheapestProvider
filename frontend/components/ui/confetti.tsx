"use client"

import * as React from "react"
import { cn } from "@/lib/utils"

// Deterministic pseudo-random so we never call Math.random() (SSR-safe, stable
// across renders). Enough spread to look organic for a one-shot celebration.
const PIECES = Array.from({ length: 28 }, (_, i) => {
  const angle = (i / 28) * Math.PI * 2
  const dist = 60 + ((i * 37) % 40)
  return {
    dx: Math.round(Math.cos(angle) * dist),
    dy: Math.round(Math.sin(angle) * dist) - 40,
    delay: (i % 6) * 40,
    hue: (i * 47) % 360,
    size: 6 + (i % 3) * 2,
  }
})

// Confetti plays a single burst of CSS-animated pieces from the center. Purely
// decorative: it renders nothing meaningful for reduced-motion users (the
// keyframe is disabled globally) and unmounts cheaply after the animation.
export function Confetti({ className }: { className?: string }) {
  return (
    <div
      aria-hidden
      className={cn("pointer-events-none absolute inset-0 overflow-visible", className)}
    >
      <div className="absolute left-1/2 top-1/2">
        {PIECES.map((p, i) => (
          <span
            key={i}
            className="animate-confetti absolute block rounded-[2px]"
            style={{
              width: p.size,
              height: p.size,
              backgroundColor: `hsl(${p.hue} 80% 60%)`,
              // Custom props consumed by the @keyframes confetti definition.
              ["--cx" as string]: `${p.dx}px`,
              ["--cy" as string]: `${p.dy}px`,
              animationDelay: `${p.delay}ms`,
            }}
          />
        ))}
      </div>
    </div>
  )
}
