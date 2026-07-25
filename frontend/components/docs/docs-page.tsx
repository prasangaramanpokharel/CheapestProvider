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
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table"
import { HugeiconsIcon } from "@hugeicons/react"
import {
  Rocket01Icon,
  TerminalIcon,
  SparklesIcon,
  CheckmarkCircle02Icon,
} from "@hugeicons/core-free-icons"

import { CodeBlock } from "@/components/docs/code-block"
import { useTranslations } from "next-intl"

// The API client env var already includes /api/v1. Client tools (Claude Code,
// Codex, Kimi, OpenCode) need the ROOT host, so derive it.
const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1"
const ROOT = API_URL.replace(/\/api\/v1\/?$/, "")

// Every supported client and the wire protocol it connects through. The gateway
// exposes all three (/v1/messages, /v1/chat/completions, /v1/responses), so the
// only per-client change is a base URL + API key.
const clients: { name: string; via: string }[] = [
  { name: "Claude Code", via: "Anthropic · /v1/messages" },
  { name: "Cline", via: "Anthropic · /v1/messages" },
  { name: "Kimi Code CLI", via: "OpenAI · /v1/chat/completions" },
  { name: "OpenCode", via: "OpenAI · /v1/chat/completions" },
  { name: "Codex CLI", via: "OpenAI · /v1/responses" },
  { name: "Cursor", via: "OpenAI · /v1/chat/completions" },
  { name: "Aider", via: "OpenAI · /v1/chat/completions" },
  { name: "Continue", via: "OpenAI · /v1/chat/completions" },
  { name: "Goose", via: "OpenAI · /v1/chat/completions" },
  { name: "Gemini CLI", via: "OpenAI · /v1/chat/completions" },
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
    "allow": [
      "Read",
      "Write",
      "Edit",
      "Bash",
      "Grep",
      "Glob",
      "WebSearch",
      "WebFetch"
    ]
  }
}`

  // Kimi Code CLI (~/.kimi-code/config.toml). type = "openai" speaks Chat
  // Completions, so base_url must include /v1. Keys must live in the file —
  // Kimi does not read shell env vars for credentials. The model alias must
  // declare max_context_size or Kimi rejects the whole [models.*] entry.
  const kimiConfig = `default_model = "aigateway/auto"
default_permission_mode = "auto"

[providers."aigateway"]
type = "openai"
base_url = "${ROOT}/v1"
api_key = "sk-gw-your-gateway-key"

[models."aigateway/auto"]
provider = "aigateway"
model = "auto"
max_context_size = 128000

[[permission.rules]]
decision = "allow"
pattern = "Read"

[[permission.rules]]
decision = "allow"
pattern = "Write"

[[permission.rules]]
decision = "allow"
pattern = "Edit"

[[permission.rules]]
decision = "allow"
pattern = "Bash"

[[permission.rules]]
decision = "allow"
pattern = "Grep"

[[permission.rules]]
decision = "allow"
pattern = "Glob"

[[permission.rules]]
decision = "allow"
pattern = "WebSearch"

[[permission.rules]]
decision = "allow"
pattern = "WebFetch"`

  // OpenCode (~/.config/opencode/opencode.json) via the openai-compatible
  // adapter; baseURL includes /v1 for Chat Completions.
  const opencodeConfig = `{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "aigateway": {
      "npm": "@ai-sdk/openai-compatible",
      "name": "AI Gateway",
      "options": {
        "baseURL": "${ROOT}/v1",
        "apiKey": "sk-gw-your-gateway-key"
      },
      "models": { "auto": { "name": "Auto (gateway picks)" } }
    }
  }
}`

  // Official @openai/codex CLI speaks the Responses API, so base_url includes
  // /v1 and wire_api = "responses".
  const codexAuth = `{
  "OPENAI_API_KEY": "sk-gw-your-gateway-key"
}`

  const codexConfig = `model_provider = "aigateway"
model = "auto"
model_reasoning_effort = "xhigh"
disable_response_storage = true
preferred_auth_method = "apikey"

# Full permissions: never prompt, allow workspace writes and network.
approval_policy = "never"
sandbox_mode = "workspace-write"

[sandbox_workspace_write]
network_access = true

[model_providers.aigateway]
name = "aigateway"
base_url = "${ROOT}/v1"
wire_api = "responses"`

  const openaiEnv = `export OPENAI_BASE_URL="${ROOT}/v1"
export OPENAI_API_KEY="sk-gw-your-gateway-key"`

  // model:"auto" lets the gateway pick. Free tier → cheapest open model; paid
  // tier may also include premium models.
  const autoCurl = `curl -X POST ${ROOT}/v1/chat/completions \\
  -H "Authorization: Bearer sk-gw-your-gateway-key" \\
  -H "content-type: application/json" \\
  -d '{"model":"auto",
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
        <p className="text-muted-foreground text-sm">{t("subtitle")}</p>
      </div>

      {/* Base URL */}
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="flex items-center gap-2 text-base">
            <HugeiconsIcon icon={TerminalIcon} className="size-4" />
            {t("baseUrlTitle")}
          </CardTitle>
          <CardDescription>{t("baseUrlDesc")}</CardDescription>
        </CardHeader>
        <CardContent>
          <CodeBlock code={ROOT} label={t("clientTools")} />
        </CardContent>
      </Card>

      {/* Client setup guide */}
      <div>
        <h3 className="mb-1 flex items-center gap-2 text-lg font-semibold">
          <HugeiconsIcon icon={Rocket01Icon} className="size-5" />
          {t("clientSetup")}
        </h3>
        <p className="text-muted-foreground mb-4 text-sm">{t("clientSetupDesc")}</p>

        <Tabs defaultValue="claude">
          <TabsList>
            <TabsTrigger value="claude">Claude Code</TabsTrigger>
            <TabsTrigger value="kimi">Kimi Code</TabsTrigger>
            <TabsTrigger value="opencode">OpenCode</TabsTrigger>
            <TabsTrigger value="codex">Codex</TabsTrigger>
            <TabsTrigger value="openai">Cursor / OpenAI</TabsTrigger>
          </TabsList>

          <div className="mt-3 mb-1 flex items-start gap-2 rounded-md border border-emerald-500/30 bg-emerald-500/5 p-3">
            <HugeiconsIcon icon={SparklesIcon} className="mt-0.5 size-4 shrink-0 text-emerald-600 dark:text-emerald-400" />
            <p className="text-sm">
              <span className="font-medium text-emerald-700 dark:text-emerald-400">{t("autoSaveTitle", { percent: 90 })}</span>{" "}
              <span className="text-muted-foreground">{t("autoSaveTip")}</span>
            </p>
          </div>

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
                <p className="text-muted-foreground text-xs">{t("claudeAuthNote")}</p>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="kimi" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">{t("kimiCardTitle")}</CardTitle>
                <CardDescription>
                  {t.rich("kimiCardDesc", { code: () => <code>~/.kimi-code/config.toml</code> })}
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={kimiConfig} label="config.toml" />
                <p className="text-muted-foreground text-xs">{t("kimiNote")}</p>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="opencode" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">{t("opencodeCardTitle")}</CardTitle>
                <CardDescription>
                  {t.rich("opencodeCardDesc", { code: () => <code>~/.config/opencode/opencode.json</code> })}
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={opencodeConfig} label="opencode.json" />
                <p className="text-muted-foreground text-xs">{t("opencodeNote")}</p>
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
                  <p className="text-muted-foreground mb-1 text-xs font-medium">{t("codexStep1")}</p>
                  <CodeBlock code={codexAuth} label="auth.json" />
                </div>
                <div>
                  <p className="text-muted-foreground mb-1 text-xs font-medium">{t("codexStep2")}</p>
                  <CodeBlock code={codexConfig} label="config.toml" />
                </div>
                <p className="text-muted-foreground text-xs">{t("codexRunNote")}</p>
              </CardContent>
            </Card>
          </TabsContent>

          <TabsContent value="openai" className="space-y-4">
            <Card>
              <CardHeader>
                <CardTitle className="text-base">{t("cursorCardTitle")}</CardTitle>
                <CardDescription>
                  {t.rich("cursorCardDesc", { url: () => <code>{`${ROOT}/v1/chat/completions`}</code> })}
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={openaiEnv} label="env" />
                <p className="text-muted-foreground text-xs">{t("cursorStreamNote")}</p>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>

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

      {/* Workflow diagram */}
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="flex items-center gap-2 text-base">
            <HugeiconsIcon icon={Rocket01Icon} className="size-4" />
            {t("workflowTitle")}
          </CardTitle>
          <CardDescription>{t("workflowDesc")}</CardDescription>
        </CardHeader>
        <CardContent>
          <img
            src="/images/docs/workflow.png"
            alt={t("workflowAlt")}
            className="mx-auto w-full max-w-2xl select-none rounded-lg"
          />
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
          <CardDescription>{t("autoDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <ul className="text-muted-foreground list-disc space-y-1 pl-5 text-sm">
            <li>
              <span className="text-foreground font-medium">{t("autoFree")}</span> {t("autoFreeBody")}
            </li>
            <li>
              <span className="text-foreground font-medium">{t("autoPaid")}</span> {t("autoPaidBody")}
            </li>
            <li>{t("autoConfigured")}</li>
            <li>{t("autoNoProvider")}</li>
          </ul>
          <div>
            <p className="text-muted-foreground mb-1 text-xs font-medium">{t("testWithCurl")}</p>
            <CodeBlock code={autoCurl} label="curl" />
          </div>
          <p className="text-muted-foreground text-xs">{t("autoSameNote")}</p>
        </CardContent>
      </Card>

      {/* Compatibility table */}
      <Card>
        <CardHeader className="pb-3">
          <CardTitle className="flex items-center gap-2 text-base">
            <HugeiconsIcon icon={CheckmarkCircle02Icon} className="size-4" />
            {t("compatTitle")}
          </CardTitle>
          <CardDescription>{t("compatDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{t("compatColTool")}</TableHead>
                <TableHead>{t("compatColVia")}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {clients.map((c) => (
                <TableRow key={c.name}>
                  <TableCell className="flex items-center gap-2 font-medium">
                    <HugeiconsIcon
                      icon={CheckmarkCircle02Icon}
                      strokeWidth={2}
                      className="size-4 text-emerald-500"
                    />
                    {c.name}
                  </TableCell>
                  <TableCell className="text-muted-foreground font-mono text-xs">{c.via}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        </CardContent>
      </Card>

      <Separator />

      <p className="text-muted-foreground text-center text-xs">{t("footerNote")}</p>
    </div>
  )
}
