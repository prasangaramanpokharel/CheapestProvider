import { ReferView } from "@/components/referral/refer-view"

export default function ReferPage() {
  return (
    <main className="mx-auto w-full max-w-4xl p-6">
      <div className="mb-6">
        <h1 className="text-2xl font-semibold">Refer &amp; Earn</h1>
        <p className="text-muted-foreground">
          Share your link. When a friend tops up, you both get credits.
        </p>
      </div>
      <ReferView />
    </main>
  )
}
