import { AppSidebar } from "@/components/sidebar/app-sidebar"
import { AuthGuard } from "@/components/auth/auth-guard"
import { ThemeToggle } from "@/components/theme-toggle"
import { RedeemDrawer } from "@/components/redeem-drawer"
import { HeaderUser } from "@/components/header-user"
import { PromoShell } from "@/components/promo-banner"
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbLink,
  BreadcrumbList,
} from "@/components/ui/breadcrumb"
import { Separator } from "@/components/ui/separator"
import {
  SidebarInset,
  SidebarProvider,
  SidebarTrigger,
} from "@/components/ui/sidebar"

export default function DashboardLayout({
  children,
}: {
  children: React.ReactNode
}) {
  return (
    <AuthGuard>
      <PromoShell>
        <SidebarProvider className="min-h-svh pt-(--promo-h)">
          <AppSidebar className="top-(--promo-h) h-[calc(100svh-var(--promo-h))]" />
          <SidebarInset>
            <header className="flex h-16 shrink-0 items-center gap-2 border-b px-4">
              <SidebarTrigger className="-ml-1" />
              <Separator
                orientation="vertical"
                className="mr-2 data-vertical:h-4 data-vertical:self-auto"
              />
              <Breadcrumb>
                <BreadcrumbList>
                  <BreadcrumbItem className="hidden md:block">
                    <BreadcrumbLink href="/">Dashboard</BreadcrumbLink>
                  </BreadcrumbItem>
                </BreadcrumbList>
              </Breadcrumb>
              <div className="ml-auto flex items-center gap-1">
                <RedeemDrawer />
                <ThemeToggle />
                <HeaderUser />
              </div>
            </header>
            <div className="flex flex-1 flex-col gap-4 p-4">{children}</div>
          </SidebarInset>
        </SidebarProvider>
      </PromoShell>
    </AuthGuard>
  )
}
