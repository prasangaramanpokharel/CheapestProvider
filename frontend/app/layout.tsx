import { Geist_Mono, Inter } from "next/font/google"
import type { Metadata } from "next"

import "./globals.css"
import { ThemeProvider } from "@/components/theme-provider"
import { LocaleProvider } from "@/components/i18n/locale-provider"
import { SWRProvider } from "@/components/providers/swr-provider"
import { TooltipProvider } from "@/components/ui/tooltip"
import { Toaster } from "@/components/ui/sonner"
import { cn } from "@/lib/utils"

export const metadata: Metadata = {
  title: "CheapestModel — One API for every frontier model",
  description:
    "CheapestModel is a metered AI gateway: one API key for every frontier model, unified billing, logs, and the cheapest routing.",
}

const inter = Inter({ subsets: ["latin"], variable: "--font-sans", display: "swap" })

const fontMono = Geist_Mono({
  subsets: ["latin"],
  variable: "--font-mono",
  display: "swap",
  preload: false,
})

export default function RootLayout({
  children,
}: Readonly<{
  children: React.ReactNode
}>) {
  return (
    <html
      lang="en"
      suppressHydrationWarning
      className={cn("antialiased", fontMono.variable, "font-sans", inter.variable)}
    >
      <body>
        <ThemeProvider>
          <LocaleProvider>
            <SWRProvider>
              <TooltipProvider>
                {children}
              </TooltipProvider>
              <Toaster />
            </SWRProvider>
          </LocaleProvider>
        </ThemeProvider>
      </body>
    </html>
  )
}
