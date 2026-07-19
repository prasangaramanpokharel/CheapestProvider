import Link from "next/link"

export const metadata = { title: "Privacy Policy" }

export default function PrivacyPage() {
  return (
    <div className="mx-auto max-w-2xl px-6 py-16">
      <Link href="/signup" className="text-sm text-muted-foreground underline underline-offset-2">
        &larr; Back
      </Link>
      <h1 className="mt-6 text-2xl font-bold tracking-tight">Privacy Policy</h1>
      <p className="mt-4 text-sm text-muted-foreground">
        We store only the account and billing data needed to operate the gateway
        and never sell your data. This document is being finalized; for questions
        in the meantime, contact support.
      </p>
    </div>
  )
}
