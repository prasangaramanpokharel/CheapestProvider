"use client"

import dynamic from "next/dynamic"
import * as React from "react"
import { cn } from "@/lib/utils"

// lottie-react touches `document` on import, so it must never render on the
// server. Loading it through next/dynamic with ssr:false keeps the bundle out of
// the server build and out of the initial client payload until an animation is
// actually shown.
const Lottie = dynamic(() => import("lottie-react"), { ssr: false })

interface LottiePlayerProps {
  // Parsed Lottie JSON. Optional so callers can lazy-load or omit it and fall
  // back to `fallback` (e.g. an animated icon) with no layout shift.
  animationData?: object | null
  loop?: boolean
  autoplay?: boolean
  className?: string
  // Rendered when no animationData is supplied. Lets every surface adopt the
  // Lottie API today and drop real .json into /public/lottie later for free.
  fallback?: React.ReactNode
}

// LottiePlayer is the single entry point for Lottie animations across the app.
// Centralizing it means SSR handling, sizing, and the icon fallback live in one
// place instead of being re-derived at every call site.
export function LottiePlayer({
  animationData,
  loop = true,
  autoplay = true,
  className,
  fallback,
}: LottiePlayerProps) {
  if (!animationData) {
    return <div className={cn("flex items-center justify-center", className)}>{fallback}</div>
  }
  return (
    <Lottie
      animationData={animationData}
      loop={loop}
      autoplay={autoplay}
      className={cn("h-full w-full", className)}
    />
  )
}
