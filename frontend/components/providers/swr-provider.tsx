"use client"

import { SWRConfig } from "swr"

// Global SWR defaults. Stale-while-revalidate with background refresh on focus
// and reconnect keeps the UI fresh without the user reloading, while dedup and
// keepPreviousData cut server load and avoid loading flicker on navigation.
// No global fetcher: each hook binds the current auth token into its own
// fetcher, so fetchers are supplied per useSWR call.
export function SWRProvider({ children }: { children: React.ReactNode }) {
  return (
    <SWRConfig
      value={{
        dedupingInterval: 5000,
        focusThrottleInterval: 10000,
        revalidateOnFocus: true,
        revalidateOnReconnect: true,
        shouldRetryOnError: true,
        errorRetryCount: 2,
        keepPreviousData: true,
      }}
    >
      {children}
    </SWRConfig>
  )
}
