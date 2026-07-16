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
  const claudeSettings = `{
  "env": {
    "ANTHROPIC_API_KEY": "sk-gw-your-gateway-key",
    "ANTHROPIC_BASE_URL": "${ROOT}",
    "CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC": "1"
  }
}`

  const claudeCurl = `curl -X POST ${ROOT}/v1/messages \\
  -H "x-api-key: sk-gw-your-gateway-key" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "content-type: application/json" \\
  -d '{"model":"claude-3-5-sonnet","max_tokens":64,
       "messages":[{"role":"user","content":"Hello"}]}'`

  // Official @openai/codex CLI. It speaks the Responses API, so the provider
  // must set wire_api = "responses" and base_url must include /v1.
  const codexAuth = `{
  "OPENAI_API_KEY": "sk-gw-your-gateway-key"
}`

  const codexConfig = `model_provider = "cheapestmodel"
model = "gpt-5.5"
model_reasoning_effort = "xhigh"
disable_response_storage = true
preferred_auth_method = "apikey"

[model_providers.cheapestmodel]
name = "cheapestmodel"
base_url = "${ROOT}/v1"
wire_api = "responses"`

  const codexEnv = `export OPENAI_BASE_URL="${ROOT}/v1"
export OPENAI_API_KEY="sk-gw-your-gateway-key"`

  const codexCurl = `curl -X POST ${ROOT}/v1/chat/completions \\
  -H "Authorization: Bearer sk-gw-your-gateway-key" \\
  -H "content-type: application/json" \\
  -d '{"model":"gpt-5.5-mini",
       "messages":[{"role":"user","content":"Hello"}]}'`

  const steps = [
    { n: "01", title: "Create an API key", body: "Go to API Keys → Create. Copy the sk-gw-… secret (shown once)." },
    { n: "02", title: "Add credits", body: "Top up your wallet under Billing so requests can be charged." },
    { n: "03", title: "Point your client", body: "Set the base URL + key below. No other config needed." },
  ]

  return (
    <div className="space-y-8">
      <div>
        <h2 className="text-2xl font-bold tracking-tight">Documentation</h2>
        <p className="text-muted-foreground text-sm">
          Connect Claude Code, Codex, Cursor, Cline, or any Anthropic/OpenAI-compatible tool.
        </p>
      </div>

      {/* Base URL */}
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="flex items-center gap-2 text-base">
            <HugeiconsIcon icon={TerminalIcon} className="size-4" />
            API Base URL
          </CardTitle>
          <CardDescription>
            Dashboard/API calls use the versioned base; client tools use the root host (below).
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <div>
            <p className="text-muted-foreground mb-1 text-xs font-medium">REST API</p>
            <CodeBlock code={`${ROOT}/api/v1`} label="API base URL" />
          </div>
          <div>
            <p className="text-muted-foreground mb-1 text-xs font-medium">Client tools (root host)</p>
            <CodeBlock code={ROOT} label="Client base URL" />
          </div>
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
          Client setup
        </h3>
        <p className="text-muted-foreground mb-4 text-sm">
          Every client works with only a base URL + API key change.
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
                <CardTitle className="text-base">Claude Code / Cline / Anthropic SDK</CardTitle>
                <CardDescription>
                  Anthropic clients call <code>{ROOT}/v1/messages</code>. Add this to{" "}
                  <code>~/.claude/settings.json</code> (use your <code>sk-gw-…</code> key).
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={claudeSettings} label="settings.json" />
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">Test with curl</p>
                  <CodeBlock code={claudeCurl} label="curl" />
                </div>
                <p className="text-muted-foreground text-xs">
                  Supports streaming. Auth via <code>x-api-key</code> or{" "}
                  <code>Authorization: Bearer</code>.
                </p>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="codex" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">Codex CLI (official @openai/codex)</CardTitle>
                <CardDescription>
                  Install with <code>npm i -g @openai/codex</code>, then point Codex at the gateway.
                  It speaks the Responses API (<code>{ROOT}/v1/responses</code>).
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">
                    1. Add your key to <code>~/.codex/auth.json</code>
                  </p>
                  <CodeBlock code={codexAuth} label="auth.json" />
                </div>
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">
                    2. Configure the provider in <code>~/.codex/config.toml</code>
                  </p>
                  <CodeBlock code={codexConfig} label="config.toml" />
                </div>
                <p className="text-muted-foreground text-xs">
                  Run <code>codex</code> and it routes through the gateway. Set{" "}
                  <code>model</code> to any catalog id (e.g. <code>gpt-5.5</code>,{" "}
                  <code>gpt-5.5-mini</code>). <code>GET /v1/models</code> lists the catalog.
                </p>
              </CardContent>
            </Card>

            <Card>
              <CardHeader>
                <CardTitle className="text-base">Cursor / OpenAI SDK</CardTitle>
                <CardDescription>
                  OpenAI clients call <code>{ROOT}/v1/chat/completions</code>. Set these env vars
                  (note the <code>/v1</code> suffix on the base URL).
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={codexEnv} label="env" />
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">Test with curl</p>
                  <CodeBlock code={codexCurl} label="curl" />
                </div>
                <p className="text-muted-foreground text-xs">
                  Supports streaming (<code>data: [DONE]</code>). <code>GET /v1/models</code> lists
                  the catalog.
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
          API reference
        </h3>
        <p className="text-muted-foreground mb-4 text-sm">Per-resource endpoint docs.</p>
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
                  <span>View docs &rarr;</span>
                </div>
              </CardContent>
            </Card>
          ))}
        </div>
      </div>
    </div>
  )
}
