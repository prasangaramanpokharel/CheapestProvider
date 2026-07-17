"use client"

import * as React from "react"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "@/components/ui/card"
import { Badge } from "@/components/ui/badge"
import { Separator } from "@/components/ui/separator"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  BookOpen01Icon,
  CodeIcon,
  KeyIcon,
  CreditCardIcon,
  ChartBarLineIcon,
  Wallet02Icon,
  HeadsetIcon,
  Settings01Icon,
  ShieldIcon,
  Message01Icon,
  UserMultipleIcon,
  HeartPulseIcon,
  Rocket01Icon,
  TerminalIcon,
  SparklesIcon,
} from "@hugeicons/core-free-icons"

import { CodeBlock } from "@/components/docs/code-block"
import { useTranslations } from "next-intl"

// The API client env var already includes /api/v1. Client tools (Claude Code,
// Codex) need the ROOT host, so derive both.
const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1"
const ROOT = API_URL.replace(/\/api\/v1\/?$/, "")

interface DocSection {
  title: string
  description: string
  icon: React.ComponentProps<typeof HugeiconsIcon>["icon"]
  href: string
  method?: string
}

const sections: DocSection[] = [
  { title: "Authentication", description: "Register, login, refresh, logout, manage account.", icon: KeyIcon, href: "/docs/api/v1/auth.md", method: "POST" },
  { title: "API Keys", description: "Create, rotate, disable API keys.", icon: CodeIcon, href: "/docs/api/v1/api-keys.md", method: "GET" },
  { title: "Messages", description: "The AI data plane (Anthropic Messages).", icon: Message01Icon, href: "/docs/api/v1/messages.md", method: "POST" },
  { title: "Dashboard", description: "Wallet, usage, active keys, recent requests.", icon: ChartBarLineIcon, href: "/docs/api/v1/dashboard.md", method: "GET" },
  { title: "Usage", description: "Token/credit usage across models.", icon: ChartBarLineIcon, href: "/docs/api/v1/usage.md", method: "GET" },
  { title: "Logs", description: "Rich, paginated per-request logs.", icon: TerminalIcon, href: "/docs/api/v1/logs.md", method: "GET" },
  { title: "Wallet", description: "Balance and transaction history.", icon: Wallet02Icon, href: "/docs/api/v1/wallet.md", method: "GET" },
  { title: "Payments", description: "Top up credits (crypto via OxaPay).", icon: CreditCardIcon, href: "/docs/api/v1/payments.md", method: "POST" },
  { title: "Referrals", description: "Refer & Earn — invite friends, earn credits.", icon: UserMultipleIcon, href: "/docs/api/v1/referrals.md", method: "GET" },
  { title: "Support", description: "Create and reply to tickets.", icon: HeadsetIcon, href: "/docs/api/v1/support.md", method: "POST" },
  { title: "Health", description: "Public liveness, readiness, metrics.", icon: HeartPulseIcon, href: "/docs/api/v1/health.md", method: "GET" },
  { title: "Admin", description: "Users, roles, credits, catalog, settings.", icon: ShieldIcon, href: "/docs/api/v1/admin.md", method: "GET" },
  { title: "Settings", description: "Platform config: margin, exchange rate.", icon: Settings01Icon, href: "/docs/api/v1/admin.md", method: "PATCH" },
]

export function DocsPage() {
  const t = useTranslations("docs")
  const claudeSettings = `{
  "env": {
    "ANTHROPIC_API_KEY": "sk-gw-your-gateway-key",
    "ANTHROPIC_BASE_URL": "${ROOT}",
    "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1"
  },
  "permissions": {
    "allow": [],
    "deny": []
  },
  "apiKeyHelper": "echo 'sk-gw-your-gateway-key'"
}`

  const claudeCurl = `curl -X POST ${ROOT}/v1/messages \\
  -H "x-api-key: sk-gw-your-gateway-key" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "content-type: application/json" \\
  -d '{"model":"auto","max_tokens":64,
       "messages":[{"role":"user","content":"Hello"}]}'`

  // Official @openai/codex CLI. It speaks the Responses API, so the provider
  // must set wire_api = "responses" and base_url must include /v1.
  const codexAuth = `{
  "OPENAI_API_KEY": "sk-gw-your-gateway-key"
}`

  const codexConfig = `model_provider = "aigateway"
model = "auto"
model_reasoning_effort = "xhigh"
disable_response_storage = true
preferred_auth_method = "apikey"

[model_providers.aigateway]
name = "aigateway"
base_url = "${ROOT}/v1"
wire_api = "responses"`

  const codexEnv = `export OPENAI_BASE_URL="${ROOT}/v1"
export OPENAI_API_KEY="sk-gw-your-gateway-key"`

  const codexCurl = `curl -X POST ${ROOT}/v1/chat/completions \\
  -H "Authorization: Bearer sk-gw-your-gateway-key" \\
  -H "content-type: application/json" \\
  -d '{"model":"auto",
       "messages":[{"role":"user","content":"Hello"}]}'`

  // model:"auto" lets the gateway pick the model. Free tier → cheapest open
  // model; paid tier may also include premium models.
  const autoCurl = `curl -X POST ${ROOT}/v1/messages \\
  -H "x-api-key: sk-gw-your-gateway-key" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "content-type: application/json" \\
  -d '{"model":"auto","max_tokens":64,
       "messages":[{"role":"user","content":"Hello"}]}'`


  const steps = [
    { n: "01", title: t("step1Title"), body: t("step1Body") },
    { n: "02", title: t("step2Title"), body: t("step2Body") },
    { n: "03", title: t("step3Title"), body: t("step3Body") },
  ]

  return (
    <div className="space-y-8">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">{t("title")}</h2>
        <p className="text-muted-foreground text-sm">
          {t("subtitle")}
        </p>
      </div>

      {/* Base URL */}
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="flex items-center gap-2 text-base">
            <HugeiconsIcon icon={TerminalIcon} className="size-4" />
            {t("baseUrlTitle")}
          </CardTitle>
          <CardDescription>
            {t("baseUrlDesc")}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <div>
            <p className="text-muted-foreground mb-1 text-xs font-medium">{t("restApi")}</p>
            <CodeBlock code={`${ROOT}/api/v1`} label="API base URL" />
          </div>
          <div>
            <p className="text-muted-foreground mb-1 text-xs font-medium">{t("clientTools")}</p>
            <CodeBlock code={ROOT} label="Client base URL" />
          </div>
        </CardContent>
      </Card>

      {/* Auto model routing */}
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="flex items-center gap-2 text-base">
            <HugeiconsIcon icon={SparklesIcon} className="size-4" />
            {t("autoTitle")}
            <Badge variant="outline" className="font-mono text-[10px]">
              model: &quot;auto&quot;
            </Badge>
          </CardTitle>
          <CardDescription>
            {t("autoDesc")}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <ul className="text-muted-foreground list-disc space-y-1 pl-5 text-sm">
            <li>
              <span className="text-foreground font-medium">{t("autoFree")}</span> {t("autoFreeBody")}
            </li>
            <li>
              <span className="text-foreground font-medium">{t("autoPaid")}</span> {t("autoPaidBody")}
            </li>
            <li>
              {t("autoConfigured")}
            </li>
            <li>
              {t("autoNoProvider")}
            </li>
          </ul>
          <div>
            <p className="text-muted-foreground mb-1 text-xs font-medium">{t("testWithCurl")}</p>
            <CodeBlock code={autoCurl} label="curl" />
          </div>
          <p className="text-muted-foreground text-xs">
            {t("autoSameNote")}
          </p>
        </CardContent>
      </Card>

      {/* Quick start steps */}
      <div className="grid gap-4 sm:grid-cols-3">
        {steps.map((s) => (
          <Card key={s.n}>
            <CardHeader className="pb-2">
              <div className="text-primary font-mono text-xs">{s.n}</div>
              <CardTitle className="text-base">{s.title}</CardTitle>
            </CardHeader>
            <CardContent className="text-muted-foreground text-sm">{s.body}</CardContent>
          </Card>
        ))}
      </div>

      {/* Client setup guide */}
      <div>
        <h3 className="mb-1 flex items-center gap-2 text-lg font-semibold">
          <HugeiconsIcon icon={Rocket01Icon} className="size-5" />
          {t("clientSetup")}
        </h3>
        <p className="text-muted-foreground mb-4 text-sm">
          {t("clientSetupDesc")}
        </p>

        <Tabs defaultValue="claude">
          <TabsList>
            <TabsTrigger value="claude">
              <HugeiconsIcon icon={SparklesIcon} className="size-4" />
              Claude Code
            </TabsTrigger>
            <TabsTrigger value="codex">
              <HugeiconsIcon icon={CodeIcon} className="size-4" />
              Codex / Cursor
            </TabsTrigger>
          </TabsList>

          <TabsContent value="claude" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">{t("claudeCardTitle")}</CardTitle>
                <CardDescription>
                  {t.rich("claudeCardDesc", { url: () => <code>{`${ROOT}/v1/messages`}</code> })}
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={claudeSettings} label="settings.json" />
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">{t("testWithCurl")}</p>
                  <CodeBlock code={claudeCurl} label="curl" />
                </div>
                <p className="text-muted-foreground text-xs">
                  {t("claudeAuthNote")}
                </p>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="codex" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">{t("codexCardTitle")}</CardTitle>
                <CardDescription>
                  {t.rich("codexCardDesc", { url: () => <code>{`${ROOT}/v1/responses`}</code> })}
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">
                    {t("codexStep1")}
                  </p>
                  <CodeBlock code={codexAuth} label="auth.json" />
                </div>
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">
                    {t("codexStep2")}
                  </p>
                  <CodeBlock code={codexConfig} label="config.toml" />
                </div>
                <p className="text-muted-foreground text-xs">
                  {t("codexRunNote")}
                </p>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">{t("cursorCardTitle")}</CardTitle>
                <CardDescription>
                  {t.rich("cursorCardDesc", { url: () => <code>{`${ROOT}/v1/chat/completions`}</code> })}
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={codexEnv} label="env" />
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">{t("testWithCurl")}</p>
                  <CodeBlock code={codexCurl} label="curl" />
                </div>
                <p className="text-muted-foreground text-xs">
                  {t("cursorStreamNote")}
                </p>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>

      <Separator />

      {/* Endpoint reference */}
      <div>
        <h3 className="mb-1 flex items-center gap-2 text-lg font-semibold">
          <HugeiconsIcon icon={BookOpen01Icon} className="size-5" />
          {t("apiReference")}
        </h3>
        <p className="text-muted-foreground mb-4 text-sm">{t("apiReferenceDesc")}</p>
        <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
          {sections.map((s) => (
            <Card
              key={s.title}
              className="hover:bg-muted/50 cursor-pointer transition-colors"
              onClick={() => window.open(s.href, "_blank")}
            >
              <CardHeader className="pb-2">
                <div className="flex items-center justify-between">
                  <HugeiconsIcon icon={s.icon} strokeWidth={1.5} className="text-muted-foreground size-5" />
                  {s.method && (
                    <Badge variant="outline" className="font-mono text-[10px]">
                      {s.method}
                    </Badge>
                  )}
                </div>
                <CardTitle className="mt-2 text-base">{s.title}</CardTitle>
                <CardDescription className="text-xs">{s.description}</CardDescription>
              </CardHeader>
              <CardContent>
                <div className="text-muted-foreground flex items-center gap-1 text-xs">
                  <HugeiconsIcon icon={BookOpen01Icon} strokeWidth={2} className="size-3" />
                  <span>{t("viewDocs")}</span>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      </div>
    </div>
  )
}
