import Image from "next/image"
import { Suspense } from "react"
import { SignupForm } from "@/components/auth/signup-form"

export default function SignupPage() {
  return (
    <div className="flex min-h-svh w-full items-center justify-center p-6 md:p-10">
      <div className="w-full max-w-sm">
        <div className="flex justify-center mb-8">
          <Image src="/images/logo/logo.png" alt="CheapestModel" width={48} height={48} className="size-12" />
        </div>
        <Suspense>
          <SignupForm />
        </Suspense>
      </div>
    </div>
  )
}
