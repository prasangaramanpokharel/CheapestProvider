import Link from "next/link"

export const metadata = { title: "Terms of Service" }

export default function TermsPage() {
  return (
    <div className="mx-auto max-w-2xl px-6 py-16">
      <Link href="/signup" className="text-sm text-muted-foreground underline underline-offset-2">
        &larr; Back
      </Link>
      <h1 className="mt-6 text-2xl font-bold tracking-tight">Terms of Service</h1>
      <p className="mt-4 text-sm text-muted-foreground">
        By creating an account you agree to use CheapestModel in accordance with
        these terms. This document is being finalized; for questions in the
        meantime, contact support.
      </p>
    </div>
  )
}
