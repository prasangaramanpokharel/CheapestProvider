import Image from "next/image"
import { LoginForm } from "@/components/auth/login-form"
import { AuthHero } from "@/components/auth/auth-hero"

export default function LoginPage() {
  return (
    <div className="grid min-h-svh w-full lg:grid-cols-2">
      <div className="flex items-center justify-center p-6 md:p-10">
        <div className="w-full max-w-sm">
          <div className="mb-8 flex justify-center">
            <Image src="/images/logo/logo.png" alt="CheapestModel" width={48} height={48} className="size-12" />
          </div>
          <LoginForm />
        </div>
      </div>
      <AuthHero />
    </div>
  )
}
