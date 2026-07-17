import Link from "next/link"
import { Button } from "@/components/ui/button"
import { AnimatedIllustration } from "@/components/ui/animated-illustration"

// Global 404. Server component (no client state needed) so it stays cheap; the
// animation lives inside AnimatedIllustration which is a client boundary itself.
export default function NotFound() {
  return (
    <div className="flex min-h-svh w-full flex-col items-center justify-center gap-6 p-6 text-center">
      <AnimatedIllustration name="notFound" size="lg" />
      <div className="space-y-2">
        <h1 className="font-heading text-2xl font-semibold tracking-tight">Oops! Page not found.</h1>
        <p className="max-w-sm text-sm text-muted-foreground">
          The page you are looking for doesn&apos;t exist or has been moved.
        </p>
      </div>
      <Button render={<Link href="/" />}>Back to dashboard</Button>
    </div>
  )
}
