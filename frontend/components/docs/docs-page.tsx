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
  FlashIcon,
  CpuIcon,
  Shield01Icon,
  Key01Icon,
  Coins01Icon,
  CodeIcon,
} from "@hugeicons/core-free-icons"

import { CodeBlock } from "@/components/docs/code-block"
import { useTranslations } from "next-intl"

// Derive ROOT from NEXT_PUBLIC_API_URL or default to localhost
const API_URL =
  process.env.NEXT_PUBLIC_API_URL ?? "http://localhost:8080/api/v1"
const ROOT = API_URL.replace(/\/api\/v1\/?$/, "")

interface ClientMatrixItem {
  name: string
  category: "CLI" | "IDE" | "SDK" | "API"
  protocol: string
  endpoint: string
  authHeader: string
  streaming: boolean
  tools: boolean
  status: string
}

const matrix: ClientMatrixItem[] = [
  {
    name: "Claude Code",
    category: "CLI",
    protocol: "Anthropic",
    endpoint: "/v1/messages",
    authHeader: "x-api-key or Bearer",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "OpenAI Codex CLI",
    category: "CLI",
    protocol: "OpenAI Responses",
    endpoint: "/v1/responses",
    authHeader: "Authorization: Bearer",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "Cursor IDE",
    category: "IDE",
    protocol: "OpenAI Chat",
    endpoint: "/v1/chat/completions",
    authHeader: "Authorization: Bearer",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "Cline / Roo Code",
    category: "IDE",
    protocol: "Anthropic",
    endpoint: "/v1/messages",
    authHeader: "x-api-key or Bearer",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "Kimi Code CLI",
    category: "CLI",
    protocol: "OpenAI Chat",
    endpoint: "/v1/chat/completions",
    authHeader: "Authorization: Bearer",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "OpenCode",
    category: "CLI",
    protocol: "OpenAI Chat",
    endpoint: "/v1/chat/completions",
    authHeader: "Authorization: Bearer",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "Aider",
    category: "CLI",
    protocol: "OpenAI Chat",
    endpoint: "/v1/chat/completions",
    authHeader: "Authorization: Bearer",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "Continue.dev",
    category: "IDE",
    protocol: "OpenAI / Anthropic",
    endpoint: "/v1/chat/completions",
    authHeader: "Authorization: Bearer",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "Python SDK (OpenAI/Anthropic)",
    category: "SDK",
    protocol: "OpenAI / Anthropic",
    endpoint: "/v1/*",
    authHeader: "Auto-managed",
    streaming: true,
    tools: true,
    status: "Verified",
  },
  {
    name: "Node.js / TypeScript SDK",
    category: "SDK",
    protocol: "OpenAI / Anthropic",
    endpoint: "/v1/*",
    authHeader: "Auto-managed",
    streaming: true,
    tools: true,
    status: "Verified",
  },
]

export function DocsPage() {
  const t = useTranslations("docs")

  // Configurations
  const claudeSettings = `{
  "env": {
    "ANTHROPIC_API_KEY": "sk-gw-your-api-key",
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

  const claudeEnvQuick = `export ANTHROPIC_BASE_URL="${ROOT}"
export ANTHROPIC_API_KEY="sk-gw-your-api-key"
claude`

  const codexAuth = `{
  "OPENAI_API_KEY": "sk-gw-your-api-key"
}`

  const codexConfig = `model_provider = "aigateway"
model = "auto"
model_reasoning_effort = "xhigh"
disable_response_storage = true
preferred_auth_method = "apikey"

# Full permissions: execute commands & workspace writes
approval_policy = "never"
sandbox_mode = "workspace-write"

[sandbox_workspace_write]
network_access = true

[model_providers.aigateway]
name = "aigateway"
base_url = "${ROOT}/v1"
wire_api = "responses"`

  const codexQuickRun = `# 1. Install official OpenAI Codex CLI
npm i -g @openai/codex

# 2. Launch Codex (uses ~/.codex/config.toml)
codex`

  const cursorEnv = `export OPENAI_BASE_URL="${ROOT}/v1"
export OPENAI_API_KEY="sk-gw-your-api-key"`

  const clineSettings = `Provider: Anthropic (or Anthropic-compatible)
Base URL: ${ROOT}
API Key:  sk-gw-your-api-key
Model ID: auto`

  const kimiConfig = `default_model = "aigateway/auto"
default_permission_mode = "auto"

[providers."aigateway"]
type = "openai"
base_url = "${ROOT}/v1"
api_key = "sk-gw-your-api-key"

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

  const opencodeConfig = `{
  "$schema": "https://opencode.ai/config.json",
  "provider": {
    "aigateway": {
      "npm": "@ai-sdk/openai-compatible",
      "name": "AI Gateway",
      "options": {
        "baseURL": "${ROOT}/v1",
        "apiKey": "sk-gw-your-api-key"
      },
      "models": {
        "auto": { "name": "Auto (Smart Router)" }
      }
    }
  }
}`

  const aiderCommand = `export OPENAI_BASE_URL="${ROOT}/v1"
export OPENAI_API_KEY="sk-gw-your-api-key"
aider --model openai/auto`

  const aiderConfig = `openai-api-base: ${ROOT}/v1
openai-api-key: sk-gw-your-api-key
model: openai/auto`

  const continueConfig = `{
  "models": [
    {
      "title": "AI Gateway (Auto Router)",
      "provider": "openai",
      "model": "auto",
      "apiKey": "sk-gw-your-api-key",
      "apiBase": "${ROOT}/v1"
    },
    {
      "title": "AI Gateway (Claude 3.5 Sonnet)",
      "provider": "anthropic",
      "model": "claude-3-5-sonnet-20241022",
      "apiKey": "sk-gw-your-api-key",
      "apiBase": "${ROOT}"
    }
  ]
}`

  const pythonSdk = `# pip install openai anthropic

# 1. Using OpenAI Python SDK
from openai import OpenAI

client = OpenAI(
    base_url="${ROOT}/v1",
    api_key="sk-gw-your-api-key",
)

response = client.chat.completions.create(
    model="auto",
    messages=[{"role": "user", "content": "Write a python fibonacci function"}],
    stream=True,
)

for chunk in response:
    content = chunk.choices[0].delta.content or ""
    print(content, end="", flush=True)


# 2. Using Anthropic Python SDK
import anthropic

anthropic_client = anthropic.Anthropic(
    base_url="${ROOT}",
    api_key="sk-gw-your-api-key",
)

message = anthropic_client.messages.create(
    model="auto",
    max_tokens=1024,
    messages=[{"role": "user", "content": "Explain AI Gateway routing"}],
)
print(message.content[0].text)`

  const nodeSdk = `// npm install openai @anthropic-ai/sdk

import OpenAI from "openai";
import Anthropic from "@anthropic-ai/sdk";

// 1. OpenAI SDK Client
const openai = new OpenAI({
  baseURL: "${ROOT}/v1",
  apiKey: "sk-gw-your-api-key",
});

const completion = await openai.chat.completions.create({
  model: "auto",
  messages: [{ role: "user", content: "Hello from TypeScript SDK!" }],
  stream: true,
});

for await (const chunk of completion) {
  process.stdout.write(chunk.choices[0]?.delta?.content || "");
}


// 2. Anthropic SDK Client
const anthropic = new Anthropic({
  baseURL: "${ROOT}",
  apiKey: "sk-gw-your-api-key",
});

const message = await anthropic.messages.create({
  model: "auto",
  max_tokens: 1024,
  messages: [{ role: "user", content: "Hello Anthropic format!" }],
});

console.log(message.content);`

  const curlAnthropic = `curl -X POST "${ROOT}/v1/messages" \\
  -H "x-api-key: sk-gw-your-api-key" \\
  -H "anthropic-version: 2023-06-01" \\
  -H "content-type: application/json" \\
  -d '{
    "model": "auto",
    "max_tokens": 1024,
    "messages": [
      {"role": "user", "content": "Hello from Anthropic Messages API!"}
    ]
  }'`

  const curlChat = `curl -X POST "${ROOT}/v1/chat/completions" \\
  -H "Authorization: Bearer sk-gw-your-api-key" \\
  -H "content-type: application/json" \\
  -d '{
    "model": "auto",
    "messages": [
      {"role": "user", "content": "Hello from OpenAI Chat API!"}
    ]
  }'`

  const curlResponses = `curl -X POST "${ROOT}/v1/responses" \\
  -H "Authorization: Bearer sk-gw-your-api-key" \\
  -H "content-type: application/json" \\
  -d '{
    "model": "auto",
    "input": "Explain quantum computing in one sentence"
  }'`

  const curlModels = `curl -X GET "${ROOT}/v1/models" \\
  -H "Authorization: Bearer sk-gw-your-api-key"`

  const steps = [
    {
      n: "01",
      icon: Key01Icon,
      title: t("step1Title"),
      body: t("step1Body"),
    },
    {
      n: "02",
      icon: Coins01Icon,
      title: t("step2Title"),
      body: t("step2Body"),
    },
    {
      n: "03",
      icon: Rocket01Icon,
      title: t("step3Title"),
      body: t("step3Body"),
    },
  ]

  return (
    <div className="space-y-10">
      {/* Header Section */}
      <div className="flex flex-col gap-3">
        <div className="flex flex-wrap items-center gap-2">
          <Badge variant="outline" className="border-primary/40 bg-primary/10 text-primary gap-1 px-2.5 py-0.5">
            <HugeiconsIcon icon={SparklesIcon} className="size-3.5" />
            Universal AI Gateway
          </Badge>
          <Badge variant="secondary" className="gap-1 text-xs">
            <HugeiconsIcon icon={CheckmarkCircle02Icon} className="size-3.5 text-emerald-500" />
            Anthropic & OpenAI Compatible
          </Badge>
          <Badge variant="secondary" className="gap-1 text-xs">
            <HugeiconsIcon icon={FlashIcon} className="size-3.5 text-amber-500" />
            SSE Streaming
          </Badge>
        </div>
        <h1 className="text-3xl font-extrabold tracking-tight sm:text-4xl">{t("title")}</h1>
        <p className="text-muted-foreground max-w-3xl text-base leading-relaxed">
          {t("subtitle")}
        </p>
      </div>

      {/* Quick Start 3-Step Flow */}
      <div className="grid gap-4 sm:grid-cols-3">
        {steps.map((s) => (
          <Card key={s.n} className="relative overflow-hidden border-border/70 transition-all hover:border-primary/40 hover:shadow-md">
            <div className="absolute right-3 top-3 text-3xl font-black text-muted/30 select-none">
              {s.n}
            </div>
            <CardHeader className="pb-2">
              <div className="flex size-9 items-center justify-center rounded-lg bg-primary/10 text-primary mb-2">
                <HugeiconsIcon icon={s.icon} className="size-5" />
              </div>
              <CardTitle className="text-base font-semibold">{s.title}</CardTitle>
            </CardHeader>
            <CardContent className="text-muted-foreground text-sm leading-normal">
              {s.body}
            </CardContent>
          </Card>
        ))}
      </div>

      {/* Base URL Quick Reference */}
      <div className="grid gap-4 md:grid-cols-2">
        <Card className="border-border/70 shadow-sm">
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="flex items-center gap-2 text-base">
                <HugeiconsIcon icon={TerminalIcon} className="size-4 text-primary" />
                Anthropic Base URL (Root)
              </CardTitle>
              <Badge variant="outline" className="font-mono text-[11px]">
                /v1/messages
              </Badge>
            </div>
            <CardDescription>
              For Claude Code, Cline, Roo Code, and Anthropic SDKs (client automatically appends /v1/messages).
            </CardDescription>
          </CardHeader>
          <CardContent>
            <CodeBlock code={ROOT} label="Anthropic Root Base URL" language="URL" />
          </CardContent>
        </Card>

        <Card className="border-border/70 shadow-sm">
          <CardHeader className="pb-3">
            <div className="flex items-center justify-between">
              <CardTitle className="flex items-center gap-2 text-base">
                <HugeiconsIcon icon={TerminalIcon} className="size-4 text-primary" />
                OpenAI Base URL (/v1)
              </CardTitle>
              <Badge variant="outline" className="font-mono text-[11px]">
                /v1/chat/completions & /v1/responses
              </Badge>
            </div>
            <CardDescription>
              For Codex CLI, Cursor, Kimi Code, OpenCode, Aider, Continue, and OpenAI SDKs.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <CodeBlock code={`${ROOT}/v1`} label="OpenAI Base URL" language="URL" />
          </CardContent>
        </Card>
      </div>

      {/* Auto Model Routing Feature Card */}
      <Card className="relative overflow-hidden border-emerald-500/30 bg-gradient-to-br from-emerald-500/5 via-transparent to-transparent shadow-sm">
        <CardHeader className="pb-3">
          <div className="flex flex-wrap items-center justify-between gap-2">
            <CardTitle className="flex items-center gap-2 text-lg font-bold text-emerald-900 dark:text-emerald-300">
              <HugeiconsIcon icon={SparklesIcon} className="size-5 text-emerald-500" />
              {t("autoTitle")}
              <Badge className="bg-emerald-500/20 text-emerald-700 dark:text-emerald-300 hover:bg-emerald-500/30 border-0 font-mono text-xs">
                model: &quot;auto&quot;
              </Badge>
            </CardTitle>
            <Badge variant="outline" className="border-emerald-500/40 text-emerald-600 dark:text-emerald-400">
              Save up to 90% Costs
            </Badge>
          </div>
          <CardDescription className="text-sm">
            {t("autoDesc")}
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          <div className="grid gap-3 sm:grid-cols-2">
            <div className="rounded-lg border border-border/60 bg-card/60 p-3.5 backdrop-blur-xs">
              <div className="flex items-center gap-2 font-medium text-foreground text-sm">
                <HugeiconsIcon icon={CpuIcon} className="size-4 text-emerald-500" />
                {t("autoFree")}
              </div>
              <p className="text-muted-foreground mt-1 text-xs leading-relaxed">
                {t("autoFreeBody")}
              </p>
            </div>
            <div className="rounded-lg border border-border/60 bg-card/60 p-3.5 backdrop-blur-xs">
              <div className="flex items-center gap-2 font-medium text-foreground text-sm">
                <HugeiconsIcon icon={Shield01Icon} className="size-4 text-emerald-500" />
                {t("autoPaid")}
              </div>
              <p className="text-muted-foreground mt-1 text-xs leading-relaxed">
                {t("autoPaidBody")}
              </p>
            </div>
          </div>
          <div className="text-xs text-muted-foreground space-y-1">
            <p>• {t("autoConfigured")}</p>
            <p>• {t("autoNoProvider")}</p>
          </div>
        </CardContent>
      </Card>

      {/* Client Configuration Deep Dive */}
      <div className="space-y-4">
        <div className="flex flex-col gap-1">
          <h2 className="flex items-center gap-2 text-xl font-bold tracking-tight">
            <HugeiconsIcon icon={Rocket01Icon} className="size-5 text-primary" />
            {t("clientSetup")}
          </h2>
          <p className="text-muted-foreground text-sm">
            {t("clientSetupDesc")} Select your preferred client or tool below for instant copy-paste configuration.
          </p>
        </div>

        <Tabs defaultValue="claude" className="space-y-4">
          <div className="overflow-x-auto pb-1">
            <TabsList className="h-auto p-1 gap-1 inline-flex bg-muted/70 rounded-xl border border-border/60">
              <TabsTrigger value="claude" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                Claude Code
              </TabsTrigger>
              <TabsTrigger value="codex" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                Codex CLI
              </TabsTrigger>
              <TabsTrigger value="cursor" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                Cursor
              </TabsTrigger>
              <TabsTrigger value="cline" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                Cline / Roo
              </TabsTrigger>
              <TabsTrigger value="kimi" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                Kimi Code
              </TabsTrigger>
              <TabsTrigger value="opencode" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                OpenCode
              </TabsTrigger>
              <TabsTrigger value="aider" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                Aider
              </TabsTrigger>
              <TabsTrigger value="continue" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                Continue
              </TabsTrigger>
              <TabsTrigger value="sdk" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                SDKs
              </TabsTrigger>
              <TabsTrigger value="curl" className="rounded-lg px-3 py-2 text-xs font-semibold gap-1.5">
                cURL / HTTP
              </TabsTrigger>
            </TabsList>
          </div>

          {/* 1. Claude Code */}
          <TabsContent value="claude" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold flex items-center gap-2">
                    Claude Code CLI & Anthropic Tools
                  </CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    Anthropic Messages · /v1/messages
                  </Badge>
                </div>
                <CardDescription>
                  Configure Claude Code to route all reasoning, tools, and bash commands through the AI Gateway.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-5">
                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Option A: Persistent Configuration (~/.claude/settings.json or ~/.claude.json)
                  </h4>
                  <CodeBlock code={claudeSettings} label="~/.claude/settings.json" language="JSON" />
                </div>

                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Option B: Quick Shell Session Launch
                  </h4>
                  <CodeBlock code={claudeEnvQuick} label="Terminal / Bash" language="BASH" />
                </div>

                <div className="rounded-lg border border-border/60 bg-muted/40 p-3 text-xs text-muted-foreground space-y-1">
                  <p className="font-medium text-foreground">💡 Configuration Tips:</p>
                  <p>• Auth is supported seamlessly via standard <code className="font-mono">x-api-key</code> or <code className="font-mono">Authorization: Bearer</code> headers.</p>
                  <p>• Streaming Server-Sent Events (SSE) and client tool calling are enabled by default.</p>
                  <p>• You can set <code className="font-mono">CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1</code> to eliminate extraneous telemetry.</p>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 2. Codex CLI */}
          <TabsContent value="codex" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold flex items-center gap-2">
                    OpenAI Codex CLI (@openai/codex)
                  </CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    OpenAI Responses · /v1/responses
                  </Badge>
                </div>
                <CardDescription>
                  The official OpenAI Codex CLI connects directly to the gateway&apos;s Responses API endpoint.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-5">
                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Step 1: Install Codex CLI & Launch
                  </h4>
                  <CodeBlock code={codexQuickRun} label="Terminal" language="BASH" />
                </div>

                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Step 2: Save API Key (~/.codex/auth.json)
                  </h4>
                  <CodeBlock code={codexAuth} label="~/.codex/auth.json" language="JSON" />
                </div>

                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Step 3: Configure Provider (~/.codex/config.toml)
                  </h4>
                  <CodeBlock code={codexConfig} label="~/.codex/config.toml" language="TOML" />
                </div>

                <div className="rounded-lg border border-border/60 bg-muted/40 p-3 text-xs text-muted-foreground space-y-1">
                  <p className="font-medium text-foreground">💡 Codex Notes:</p>
                  <p>• Codex CLI uses the wire protocol <code className="font-mono">wire_api = &quot;responses&quot;</code> targeting <code className="font-mono">{`${ROOT}/v1`}</code>.</p>
                  <p>• Setting <code className="font-mono">model = &quot;auto&quot;</code> lets the gateway automatically route requests to the best coding model.</p>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 3. Cursor */}
          <TabsContent value="cursor" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold">Cursor IDE</CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    OpenAI Chat · /v1/chat/completions
                  </Badge>
                </div>
                <CardDescription>
                  Use the gateway in Cursor to unlock auto model failover, cost reduction, and custom models.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <div className="rounded-lg border border-border/60 bg-muted/30 p-4 space-y-2 text-sm">
                  <p className="font-semibold text-foreground">In Cursor Settings → Models:</p>
                  <ol className="list-decimal list-inside space-y-1 text-muted-foreground text-xs pl-1">
                    <li>Open <strong>Cursor Settings</strong> (Ctrl/Cmd + ,) → <strong>Models</strong>.</li>
                    <li>Under <strong>OpenAI API Key</strong>, enter your Gateway key: <code className="font-mono text-foreground">sk-gw-your-api-key</code>.</li>
                    <li>Turn on <strong>Override OpenAI Base URL</strong> and enter: <code className="font-mono text-foreground">{`${ROOT}/v1`}</code>.</li>
                    <li>Under Model Names, add <code className="font-mono text-foreground">auto</code> or any model slug (e.g. <code className="font-mono">claude-3-5-sonnet</code>, <code className="font-mono">deepseek-chat</code>).</li>
                  </ol>
                </div>

                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Alternative: Terminal / Workspace Environment
                  </h4>
                  <CodeBlock code={cursorEnv} label=".env / Shell" language="BASH" />
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 4. Cline / Roo Code */}
          <TabsContent value="cline" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold">Cline & Roo Code (VS Code)</CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    Anthropic Messages · /v1/messages
                  </Badge>
                </div>
                <CardDescription>
                  Autonomous coding agent extension for VS Code with full tool calling and diff application.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={clineSettings} label="Cline Extension Settings" language="CONFIG" />
                <div className="rounded-lg border border-border/60 bg-muted/40 p-3 text-xs text-muted-foreground space-y-1">
                  <p>1. Open the <strong>Cline</strong> sidebar in VS Code and click the Settings icon (⚙️).</p>
                  <p>2. Select <strong>Anthropic</strong> or <strong>Anthropic Compatible</strong> as your API Provider.</p>
                  <p>3. Set <strong>Base URL</strong> to <code className="font-mono text-foreground">{ROOT}</code>.</p>
                  <p>4. Set <strong>API Key</strong> to your gateway key <code className="font-mono text-foreground">sk-gw-...</code> and <strong>Model ID</strong> to <code className="font-mono text-foreground">auto</code>.</p>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 5. Kimi Code */}
          <TabsContent value="kimi" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold">Kimi Code CLI</CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    OpenAI Chat · /v1/chat/completions
                  </Badge>
                </div>
                <CardDescription>
                  Full configuration for Kimi Code CLI with permission whitelist and auto model routing.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={kimiConfig} label="~/.kimi-code/config.toml" language="TOML" />
                <div className="rounded-lg border border-border/60 bg-muted/40 p-3 text-xs text-muted-foreground space-y-1">
                  <p className="font-medium text-foreground">💡 Important Note for Kimi:</p>
                  <p>• Kimi requires <code className="font-mono">max_context_size = 128000</code> in <code className="font-mono">[models.*]</code>; otherwise it ignores the provider config.</p>
                  <p>• Run <code className="font-mono text-foreground">kimi</code> in your terminal and it connects immediately.</p>
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 6. OpenCode */}
          <TabsContent value="opencode" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold">OpenCode CLI</CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    OpenAI Compatible
                  </Badge>
                </div>
                <CardDescription>
                  Connect OpenCode via its official <code className="font-mono text-xs">@ai-sdk/openai-compatible</code> provider adapter.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={opencodeConfig} label="~/.config/opencode/opencode.json" language="JSON" />
                <p className="text-muted-foreground text-xs">
                  Run <code className="font-mono text-foreground">opencode</code>, select the <strong>AI Gateway</strong> provider, and start prompt-driven editing.
                </p>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 7. Aider */}
          <TabsContent value="aider" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold">Aider (Terminal Pair Programmer)</CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    OpenAI Chat · /v1/chat/completions
                  </Badge>
                </div>
                <CardDescription>
                  Pair program in your terminal with git integration and automatic repository map generation.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Quick CLI Run
                  </h4>
                  <CodeBlock code={aiderCommand} label="Terminal / Bash" language="BASH" />
                </div>
                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Or via Repository Config (.aider.conf.yml)
                  </h4>
                  <CodeBlock code={aiderConfig} label=".aider.conf.yml" language="YAML" />
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 8. Continue */}
          <TabsContent value="continue" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold">Continue.dev (VS Code & JetBrains)</CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    OpenAI & Anthropic
                  </Badge>
                </div>
                <CardDescription>
                  Open-source AI code assistant for VS Code and JetBrains IDEs.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-4">
                <CodeBlock code={continueConfig} label="~/.continue/config.json" language="JSON" />
              </CardContent>
            </Card>
          </TabsContent>

          {/* 9. SDKs */}
          <TabsContent value="sdk" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold">Official SDK Integrations</CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    Python & TypeScript
                  </Badge>
                </div>
                <CardDescription>
                  Drop-in replacement for official <code className="font-mono text-xs">openai</code> and <code className="font-mono text-xs">@anthropic-ai/sdk</code> packages.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-5">
                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2 flex items-center gap-1.5">
                    <HugeiconsIcon icon={CodeIcon} className="size-3.5" />
                    Python SDK (OpenAI & Anthropic)
                  </h4>
                  <CodeBlock code={pythonSdk} label="app.py" language="PYTHON" />
                </div>

                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2 flex items-center gap-1.5">
                    <HugeiconsIcon icon={CodeIcon} className="size-3.5" />
                    Node.js & TypeScript SDK
                  </h4>
                  <CodeBlock code={nodeSdk} label="index.ts" language="TYPESCRIPT" />
                </div>
              </CardContent>
            </Card>
          </TabsContent>

          {/* 10. cURL / HTTP */}
          <TabsContent value="curl" className="space-y-4">
            <Card className="border-border/70">
              <CardHeader>
                <div className="flex flex-wrap items-center justify-between gap-2">
                  <CardTitle className="text-base font-bold">Raw cURL & HTTP Endpoints</CardTitle>
                  <Badge variant="outline" className="font-mono text-xs">
                    REST API
                  </Badge>
                </div>
                <CardDescription>
                  Direct HTTP requests for custom backend services and microservices.
                </CardDescription>
              </CardHeader>
              <CardContent className="space-y-5">
                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    Anthropic Messages Endpoint (POST /v1/messages)
                  </h4>
                  <CodeBlock code={curlAnthropic} label="curl /v1/messages" language="BASH" />
                </div>

                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    OpenAI Chat Completions Endpoint (POST /v1/chat/completions)
                  </h4>
                  <CodeBlock code={curlChat} label="curl /v1/chat/completions" language="BASH" />
                </div>

                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    OpenAI Responses Endpoint (POST /v1/responses)
                  </h4>
                  <CodeBlock code={curlResponses} label="curl /v1/responses" language="BASH" />
                </div>

                <div>
                  <h4 className="text-xs font-semibold uppercase tracking-wider text-muted-foreground mb-2">
                    List Available Models (GET /v1/models)
                  </h4>
                  <CodeBlock code={curlModels} label="curl /v1/models" language="BASH" />
                </div>
              </CardContent>
            </Card>
          </TabsContent>
        </Tabs>
      </div>

      {/* Architecture & Routing Flow Diagram */}
      <Card className="border-border/70 shadow-sm overflow-hidden">
        <CardHeader className="pb-3">
          <CardTitle className="flex items-center gap-2 text-base">
            <HugeiconsIcon icon={Rocket01Icon} className="size-4 text-primary" />
            {t("workflowTitle")}
          </CardTitle>
          <CardDescription>{t("workflowDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="pt-2">
          <div className="relative overflow-hidden rounded-xl border border-border/50 bg-muted/20 p-2">
            <img
              src="/images/docs/workflow.png"
              alt={t("workflowAlt")}
              className="mx-auto w-full max-w-2xl select-none rounded-lg object-contain"
            />
          </div>
        </CardContent>
      </Card>

      {/* Protocol & Compatibility Matrix */}
      <Card className="border-border/70 shadow-sm overflow-hidden">
        <CardHeader className="pb-3">
          <div className="flex items-center justify-between">
            <CardTitle className="flex items-center gap-2 text-base">
              <HugeiconsIcon icon={CheckmarkCircle02Icon} className="size-4 text-emerald-500" />
              {t("compatTitle")}
            </CardTitle>
            <Badge variant="outline" className="text-xs font-medium">
              100% Protocol Parity
            </Badge>
          </div>
          <CardDescription>{t("compatDesc")}</CardDescription>
        </CardHeader>
        <CardContent className="p-0">
          <div className="overflow-x-auto">
            <Table>
              <TableHeader>
                <TableRow className="bg-muted/40">
                  <TableHead className="font-semibold">{t("compatColTool")}</TableHead>
                  <TableHead className="font-semibold">Category</TableHead>
                  <TableHead className="font-semibold">{t("compatColVia")}</TableHead>
                  <TableHead className="font-semibold">Endpoint</TableHead>
                  <TableHead className="font-semibold">Auth Header</TableHead>
                  <TableHead className="text-right font-semibold">Status</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {matrix.map((c) => (
                  <TableRow key={c.name} className="hover:bg-muted/30">
                    <TableCell className="font-medium text-foreground flex items-center gap-2">
                      <HugeiconsIcon
                        icon={CheckmarkCircle02Icon}
                        strokeWidth={2}
                        className="size-4 text-emerald-500 shrink-0"
                      />
                      {c.name}
                    </TableCell>
                    <TableCell>
                      <Badge variant="secondary" className="font-mono text-[10px] px-1.5 py-0">
                        {c.category}
                      </Badge>
                    </TableCell>
                    <TableCell className="font-mono text-xs text-muted-foreground">
                      {c.protocol}
                    </TableCell>
                    <TableCell className="font-mono text-xs text-primary">
                      {c.endpoint}
                    </TableCell>
                    <TableCell className="font-mono text-xs text-muted-foreground">
                      {c.authHeader}
                    </TableCell>
                    <TableCell className="text-right">
                      <span className="inline-flex items-center gap-1 rounded-full bg-emerald-500/10 px-2 py-0.5 text-[11px] font-medium text-emerald-600 dark:text-emerald-400">
                        <span className="size-1.5 rounded-full bg-emerald-500 animate-pulse" />
                        {c.status}
                      </span>
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          </div>
        </CardContent>
      </Card>

      <Separator />

      <p className="text-muted-foreground text-center text-xs pb-4">
        {t("footerNote")} • Built for high availability, zero latency overhead, and seamless AI routing.
      </p>
    </div>
  )
}
