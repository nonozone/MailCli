[English Documentation](README.md) | 中文

# MailCLI

**一个本地优先的 AI Agent 邮件接口，连接用户已经在使用的邮箱。**

MailCLI 可以连接 Gmail、Outlook / Microsoft 365、QQ 邮箱、163 邮箱、通用 IMAP 账户，也可以直接处理本地 `.eml` fixture。它给 Agent 提供的是稳定 CLI 和 JSON 契约，而不是又开一个新的托管邮箱地址。

它会把混乱的邮件变成适合 Agent 使用的结构化上下文：

- 原始 MIME 变成 `StandardMessage` JSON 和干净 Markdown
- 本地邮箱变成可搜索索引和 thread context
- 确定性 parser 输出变成 Agent 可推理的 triage evidence
- 出站动作通过 `DraftMessage`、`ReplyDraft`、prepare/confirm 和 operation log 执行

核心用 Go 实现，把 provider 差异、MIME 解析、本地索引和传输细节收在明确命令后面。你可以在这个边界外接模型做 enrichment，但 MailCLI 本身不依赖托管邮箱服务，也不要求内置 LLM 才能工作。

## 它是什么

MailCLI 是：

- 叠在已有邮箱账户之上的 AI 处理层
- provider 无关的邮件自动化 CLI 和 JSON 契约
- 本地优先的解析、索引、搜索、线程读取、triage evidence 和安全出站工具箱
- 可以把读和配置诊断流程暴露给本机 Agent 的 MCP server

MailCLI 不是：

- 一个带新邮箱地址的托管 Agent Mailbox
- Gmail、Outlook、Apple Mail 这类人类邮件客户端的替代品
- 默认允许 Agent 自动发送、删除、移动或标记邮件的服务
- 在 Go 核心里替模型替你做最终判断的系统

默认 MCP server 只暴露读、配置诊断和安全的草稿准备能力：parse、list、get、sync、search、threads、thread、triage、config doctor、config capabilities 以及 send/reply prepare（仅写入本地待确认 intent，不自动发信）。直接 send、delete、move、mark 这类会改变邮箱状态的动作默认不会暴露给 Agent。

## 适合谁

MailCLI 适合这些场景：

- AI Agent 需要稳定读取 inbox context，而不是把原始邮件塞进 prompt
- 自动化工作流需要搜索、摘要和处理真实邮箱
- 工具需要跨 provider 的稳定邮件 JSON 契约
- 本地优先原型想在 OAuth、API quota 或托管邮件基础设施之前先跑起来
- 安全敏感的出站流程需要草稿、intent、人工确认和 audit log

## 2 分钟本地体验

不需要真实邮箱，也不需要联网，就能先看清楚 Agent 边界。

```bash
go build -o mailcli ./cmd/mailcli
./mailcli parse --format json testdata/emails/invoice.eml
./mailcli triage message testdata/emails/invoice.eml
./mailcli sync --config examples/config/fixtures-dir.yaml --account fixtures --index /tmp/mailcli-fixtures-index.db --limit 0
./mailcli threads --index /tmp/mailcli-fixtures-index.db invoice
```

这组命令展示的是读取和本地索引这一侧。完整的 MailCLI 边界还包括安全出站流程：

```mermaid
flowchart LR
  A["已有邮箱或 .eml"] --> B["MailCLI"]
  B --> C["StandardMessage / Triage Evidence"]
  C --> D["本地索引 / Thread Context"]
  D --> E["Agent 或自动化"]
  E --> F["Draft / Intent"]
  F --> G["Confirm / Operation Log"]
```

完整本地往返示例见 [Local Thread Demo](docs/zh-CN/examples/local-thread-demo.md)。固定出站 JSON / MIME 对照见 [Outbound Draft Patterns](docs/zh-CN/examples/outbound-draft-patterns.md)。

## 安装

macOS / Linux：

```bash
curl -fsSL https://raw.githubusercontent.com/nonozone/MailCli/main/install.sh | sh
```

Windows PowerShell：

```powershell
irm https://raw.githubusercontent.com/nonozone/MailCli/main/install.ps1 | iex
```

安装器会自动检测系统和 CPU 架构，下载对应的 GitHub Release 二进制包，在有
`checksums.txt` 时校验 SHA256，然后安装 `mailcli` 并运行：

```bash
mailcli agent doctor
```

`agent doctor` 会检测本机是否有 Codex、Claude Code 等 Agent CLI，并输出把
`mailcli mcp serve` 注册为 MCP server 的命令。

如果要一键安装并自动注册到检测到的 Agent：

```bash
curl -fsSL https://raw.githubusercontent.com/nonozone/MailCli/main/install.sh | sh -s -- --auto-configure
```

Windows：

```powershell
$env:MAILCLI_AGENT_AUTO_CONFIGURE = "1"
irm https://raw.githubusercontent.com/nonozone/MailCli/main/install.ps1 | iex
```

### Agent Skill

仓库内置了开箱即用的 Agent Skill（[`skills/mailcli/`](skills/mailcli/SKILL.md)），可供 Antigravity、Claude Code、Codex 等 Agent 直接调用，引导普通用户配置个人邮箱（Gmail、Outlook、QQ 邮箱、163 邮箱、通用 IMAP）、本地同步检索会话，并通过两步 `prepare` / `confirm` 安全收发邮件：

```bash
npx skills add nonozone/MailCli
```

如果你正在维护仓库本身，现在也有统一的 demo 产物校验入口：

```bash
make demo-local-thread-check
```

## 项目状态

MailCLI 已经发布 **v0.3.0**，包含一键安装、MCP Agent 接入、本机 Web 控制面板、确定性 triage evidence 与通用 HTTP 邮件驱动。

现在已经可用的部分：

- 将本地 `.eml` 或 stdin 解析为 `StandardMessage`（支持 `--save-attachments` 一键导出附件）
- 通过 `mailcli account add|list|use|remove` 管理 Gmail、Outlook / Microsoft 365、QQ 邮箱、163 邮箱、通用 IMAP 和通用 HTTP REST 后端账户
- 从已配置的 IMAP 或 HTTP 账户列出邮件
- 通过序号、UID 或 `Message-ID` 抓取并解析邮件（支持 `--mailbox` 与 `--save-attachments`）
- 将近期邮件同步到本地 SQLite 索引（BulkFetcher + BulkUpsert 单事务，错误隔离）
- 通过 FTS5 全文检索本地索引，附带字段权重重排序
- 查看本地索引中的会话 / thread 摘要
- 编译出站草稿和回复草稿（支持直接命令行参数 `--from`/`--to`/`--subject`/`--body`/`--attach` 或 JSON 草稿输入，自动按发件域名生成 `Message-ID`）
- 通过 SMTP（自动剥离 `Bcc` 邮件头）或通用 HTTP 邮件后端发信
- 为 `send` / `reply` 生成可确认的 intent，并把准备、执行、失败结果写入本地 operation log（MCP 已开放 `mailcli_send_prepare` / `mailcli_reply_prepare` 安全起草）
- 删除、移动、读/未读标记远端邮件
- 将本地索引导出为 JSONL、JSON 或 CSV
- **watch** 一个或多个邮箱（IMAP IDLE 推送事件流，重启后持久化去重）
- `mailcli account add|list|use|remove` / `mailcli config init` / `mailcli config show` / `mailcli config doctor` / `mailcli config test` / `mailcli config capabilities` 创建、查看、诊断、测试配置与账户能力
- 通过实验性的本机 `mailcli web` 控制面板查看账户状态、同步邮件、统一索引收件箱、阅读 message/thread，并检查 operation queue
- 通过稳定 JSON 契约与 Go、shell 和外部 agent 工作流协作
- OpenAI 和 Anthropic 格式的 LLM Tool Use Schema（`tools/` 目录）

在当前 `main` 中，已经足够作为稳定集成边界的部分：

- `mailcli parse`
- `mailcli list`
- `mailcli get`
- `mailcli sync`
- `mailcli search`
- `mailcli threads`
- `mailcli thread`
- `mailcli triage message|thread`
- `mailcli send`
- `mailcli send prepare|confirm`
- `mailcli reply`
- `mailcli reply prepare|confirm`
- `mailcli delete`
- `mailcli move`
- `mailcli mark`
- `mailcli operations list|show`
- `mailcli export`
- `mailcli watch`
- `mailcli account add|list|use|remove`
- `mailcli config init|show|doctor|test|capabilities`
- `StandardMessage`
- `TriageRecord` / `TriageEnrichment`
- `DraftMessage`
- `ReplyDraft`
- `SendResult`
- `OperationIntentResult`
- `OperationLogEntry`
- `OperationResult`

仍在持续完善的部分：

- HTML 清洗与 URL 归一化策略
- 更适合 inbox workflow 的 list/search 语义
- 出站 HTML 渲染质量和附件体验
- 更广的 provider 覆盖与扩展文档
- 本机 Web 面板里的回复流程、原生转发和附件下载体验

### 实验性本机 Web 面板

`mailcli web` 会启动一个只绑定 `127.0.0.1` 的临时浏览器控制面板。它会
打印带一次性 token 的本机 URL，静态资源嵌入在同一个 Go binary 中：

```bash
mailcli web --config ~/.config/mailcli/config.yaml --index ~/.local/state/mailcli/index.db
```

默认使用 `127.0.0.1:5566`。如果希望随机选择可用本机端口，可以传
`--port 0`。

如果只想用仓库 fixture 做本地测试：

```bash
mailcli web --config examples/config/fixtures-dir.yaml --index /tmp/mailcli-web.db --no-open
```

v1 Web 面板仅限本机使用。它不开放局域网/公网服务，不在浏览器里存储秘密值，也不会赋予 AI 自动发送、删除或移动邮件的权限。

当前内置的 driver 类型：

- `imap`，用于真实 IMAP/SMTP 邮箱接入
- `http`，用于对接任意实现 [HTTP Driver 协议规范](docs/zh-CN/spec/http-driver.md) 的自建邮件服务或 REST 网关
- `dir`，用于本地 `.eml` 目录和零网络 agent 工作流
- `stub`，用于本地开发、测试和 driver 扩展示例

当前 parser 样本集已经覆盖：

- 纯文本邮件
- newsletter / 推广邮件
- 订阅 / 退订邮件
- 投递失败邮件
- Postfix 风格 DSN / 退信邮件
- 验证码邮件
- 带全角数字的多语言验证码邮件
- 引用旧验证码的回复链邮件
- 账单 / 支付邮件
- 安全重置邮件
- 带企业 safe-link 包装链接的安全重置邮件
- 附件入口邮件
- `multipart/related` 内联图片邮件

应视为持续演进中的 heuristic 区域：

- action 提取覆盖率和分类细节
- 常见 OTP 之外的验证码提取
- 异常 HTML 模板下的正文选择与清洗
- token 估算

下一阶段详细规划：

- [下一阶段开发路线](docs/zh-CN/project/next-roadmap.md)

## 核心愿景

在 AI 时代，邮件不应该再只是 HTML 模板和传输头的堆叠。

它应该像 API 资源一样被结构化消费。

MailCLI 的存在，就是为了让 agent 处理邮件像读取一份 JSON 文档一样自然。

## 核心特性

- **AI-First Parser**
  将嘈杂的原始邮件转换为适合 agent 推理的标准化 JSON 与 Markdown。
- **协议与内容解耦**
  Driver 负责传输，Parser 负责内容，Composer 负责出站 MIME。
- **动作提取**
  自动提取退订链接、安全入口、验证码、账单/付款入口、附件入口、退信/错误上下文和线程相关元数据。
  验证码提取保持保守策略，但已经支持常见的多语言关键词、“下一非空行”排版，以及相对有效期的 `expires_in_seconds`。
- **开发者友好的 CLI**
  支持 `json`、`yaml`、`table` 输出格式，支持 stdin 管道。
- **双向工作流**
  通过 `list/get/parse` 读邮件，通过 `DraftMessage` 和 `ReplyDraft` 驱动发信与回复。
- **Provider 无关架构**
  核心模型不绑定单一后端，后续可支持 IMAP、SMTP、API 以及其他生态集成。

## 为什么需要 MailCLI

原始邮件不是一个适合 agent 的接口：

- MIME 树太嘈杂
- HTML 模板太耗 token
- 回复线程很容易断
- 各家 provider 的 API 差异太大

MailCLI 提供的是一个稳定边界：

- 入站邮件统一变成 `StandardMessage`
- 同时提取 actions、codes、入站 MIME 附件 metadata、退信上下文等机器可直接消费的结果
- 出站意图统一变成 `DraftMessage` 或 `ReplyDraft`
- 传输细节隐藏在 driver 后面

## 当前能力

### 读路径

- `mailcli parse --format json|yaml|table <file|->`
- `mailcli list --config ~/.config/mailcli/config.yaml [--account <name>] [--mailbox <name>] [--limit <n>] [--format json|table]`
- `mailcli get --config ~/.config/mailcli/config.yaml [--account <name>] <id>`
- `mailcli sync --config ~/.config/mailcli/config.yaml [--account <name>] [--mailbox <name>] [--limit <n>] [--index <path>]`
- `mailcli search [--index <path>] [--account <name>] [--mailbox <name>] [--limit <n>] [--full] <query>`
- `mailcli search [--index <path>] [--account <name>] [--mailbox <name>] [--thread <thread_id>] [--limit <n>] [--full] <query>`
- `mailcli threads [query] [--index <path>] [--account <name>] [--mailbox <name>] [--limit <n>]`
- `mailcli thread <thread_id> [--index <path>] [--account <name>] [--mailbox <name>] [--limit <n>]`
- `mailcli triage message [--enrichment <path|->] <file|->`
- `mailcli triage thread [--index <path>] [--account <name>] [--mailbox <name>] [--enrichment <path|->] <thread_id>`

### 写路径

- `mailcli send --dry-run <draft.json>`：直接预览 MIME
- `mailcli send --config ~/.config/mailcli/config.yaml <draft.json>`：受信任脚本或人工场景的直接发送
- `mailcli send prepare --config ~/.config/mailcli/config.yaml [--operations <path>] <draft.json>`：生成待确认发送 intent，不发信
- `mailcli send confirm --config ~/.config/mailcli/config.yaml [--operations <path>] <intent-id>`：确认并执行已准备的发送 intent
- `mailcli reply --dry-run <reply.json>`：直接预览回复 MIME
- `mailcli reply --config ~/.config/mailcli/config.yaml <reply.json>`：受信任脚本或人工场景的直接回复
- `mailcli reply prepare --config ~/.config/mailcli/config.yaml [--operations <path>] <reply.json>`：生成待确认回复 intent，不发信
- `mailcli reply confirm --config ~/.config/mailcli/config.yaml [--operations <path>] <intent-id>`：确认并执行已准备的回复 intent
- `mailcli operations list [--operations <path>]`
- `mailcli operations show [--operations <path>] <operation-id|intent-id>`

### 配置与能力发现

- `mailcli account add [--provider gmail|outlook|microsoft365|qq|163|generic-imap] [--email <address>]`
- `mailcli config init [--config] --account <name> --driver imap --host <host> --username <email> --password-env <ENV>`
- `mailcli config show [--config]`
- `mailcli config doctor [--config]`
- `mailcli config test [--config] [--account]`
- `mailcli config capabilities [--config] [--account]`

`account add` 是推荐的人机友好入口，会根据 provider preset 生成配置，并把秘密值写成 `${MAILCLI_GMAIL_APP_PASSWORD}`、`${MAILCLI_QQ_AUTH_CODE}` 这类环境变量引用，而不是原始密码或授权码。`config init` 仍是底层、完全显式的配置入口。`config doctor` 做本地静态诊断，不连接 IMAP / SMTP，并能区分“没有写 secret 引用”和“引用存在但环境变量未设置”，例如 `imap_password_env_unset`。`config capabilities` 输出稳定 JSON，帮助 Agent 在执行 `send`、`watch`、`delete` 等命令前判断当前账户能力。它只读取本地配置和内置 driver 的已知能力，不连接邮箱服务器，也不输出密码。真正联网检查连接的是 `config test`。

推荐的人类交互路径：

```bash
mailcli account add
```

推荐的 Agent / 脚本路径：

```bash
mailcli account add \
  --provider gmail \
  --email you@gmail.com \
  --password-env MAILCLI_GMAIL_APP_PASSWORD \
  --format json
```

`account add` 会写入 `provider` 和 `auth_method`，但仍然只保存 secret reference。Gmail 使用 app password；QQ 邮箱和 163 邮箱使用授权码；Outlook / Microsoft 365 当前先按“读取优先”处理，因为很多账户需要 OAuth 或管理员策略放行，MailCLI 还没有内建 OAuth 流程。

### 出站 Markdown 基线

- 标题
- Markdown 链接会渲染成可点击的 HTML anchor，同时保留可读的纯文本回退
- 无序列表会输出为 `ul/li`
- 有序列表会输出为 `ol/li`
- 引用块
- 简单 Markdown 表格

### 回复能力

- 支持 `reply_to_message_id`
- 支持 `reply_to_id`
- 当使用 `reply_to_id` 时，MailCLI 可以先抓取原邮件，再自动推导：
  - `In-Reply-To`
  - `References`
  - 默认回复主题
  - 当 `to` 省略时，默认回复收件人
- 对非 dry-run 的发送命令，MailCLI 也可以从配置的 `smtp_username` 或 `username` 补 `from.address`

## 架构设计

MailCLI 采用分层架构，方便贡献者在明确边界内工作：

1. **Driver Layer**
   获取原始邮件、发送原始字节。
2. **Parser Engine**
   负责 MIME 解码、字符集归一化、HTML 清洗、Markdown 转换和动作提取。
3. **Composer**
   负责把 `DraftMessage` 和 `ReplyDraft` 编译成标准出站 MIME。
4. **CLI Core**
   负责账户选择、命令编排、输出格式化和流程调度。

核心原则：

**协议归 driver，内容归 parser，编译归 composer，流程调度归 CLI core**

## Agent 协作模型

MailCLI 不只是一个 parser，它是 agent 和邮件系统之间的桥梁。

### 读循环

```text
Agent -> mailcli list/get/parse -> Driver -> Raw Email -> Parser -> StandardMessage -> Agent
```

### 本地检索循环

```text
Agent -> mailcli sync -> Local Index -> mailcli search -> Indexed Message Context -> Agent
```

当前紧凑版 `mailcli search` 结果会直接暴露 `thread_id`，agent 不需要自己重建线程归属，就可以把后续检索收敛到单个会话。

### 本地线程循环

```text
Agent -> mailcli sync -> mailcli threads -> 选择 thread -> mailcli search/get/reply
```

### 回复循环

```mermaid
flowchart LR
  A["Agent"] --> B["最小 ReplyDraft JSON"]
  B --> C["mailcli reply prepare"]
  C --> D["MailCLI 自动补 From / To / 线程头"]
  D --> E["Intent 摘要"]
  E --> F["确认"]
  F --> G["mailcli reply confirm"]
  G --> H["Operation log / Provider"]
```

### 新邮件发送循环

```text
Agent -> DraftMessage -> mailcli send prepare -> intent 摘要 -> 确认 -> mailcli send confirm -> operation log -> Provider
```

直接 `mailcli send <draft.json>` 仍然保留，适合受信任脚本和人工操作。Agent 自动化应优先使用 `send prepare` / `send confirm`，让用户或上层 harness 在真正发信前先看到可确认的 intent。

详细说明见：

- [Agent 协作流程](docs/zh-CN/agent-workflows.md)
- [发送侧消息规范](docs/zh-CN/spec/outbound-message.md)
- [本地索引规范](docs/zh-CN/spec/local-index.md)

## 从源码构建

```bash
go build -o mailcli ./cmd/mailcli
./mailcli --help
```

## 最小配置示例

```yaml
current_account: work
accounts:
  - name: work
    driver: imap
    host: imap.example.com
    port: 993
    username: you@example.com
    password: ${MAILCLI_IMAP_PASSWORD}
    tls: true
    mailbox: INBOX
    smtp_host: smtp.example.com
    smtp_port: 465
    smtp_username: you@example.com
    smtp_password: ${MAILCLI_SMTP_PASSWORD}
```

### 开发用配置示例

如果你想在不接入真实邮箱的前提下验证 agent 流程、CLI 输出或 parser 集成，可以直接使用内置的 `stub` driver：

```yaml
current_account: demo
accounts:
  - name: demo
    driver: stub
    mailbox: INBOX
```

如果你想让 MailCLI 直接读取本地一批 `.eml` fixture 或归档邮件，可以使用内置的 `dir` driver：

```yaml
current_account: fixtures
accounts:
  - name: fixtures
    driver: dir
    path: ./testdata/emails
    mailbox: INBOX
```

仓库里已经直接附带一份可运行的零网络配置：

```text
examples/config/fixtures-dir.yaml
```

当前支持环境变量展开的秘密字段：

- `password`
- `smtp_password`

推荐方式：

- 使用 app password 或 provider 提供的 token
- 通过环境变量注入
- 不要把真实邮箱密码直接提交进配置文件

## 命令手册

### 推荐路径

- 零网络优先路径：
  从 `examples/config/fixtures-dir.yaml` 开始，再看 [Local Thread Demo](docs/zh-CN/examples/local-thread-demo.md)。
- 单封邮件 agent 路径：
  从 `mailcli parse` 或 `mailcli get` 开始，再看 [Agent Inbox 示例](docs/zh-CN/examples/agent-inbox-assistant.md)。
- thread 感知 agent 路径：
  从 `mailcli sync`、`mailcli threads` 和 `mailcli thread` 开始，再看 [Agent Thread 示例](docs/zh-CN/examples/agent-thread-assistant.md)。
- 出站草稿路径：
  如果你想先看固定的 `ReplyDraft` 和 `DraftMessage` 对象，再接 provider，直接看 [Outbound Draft Patterns](docs/zh-CN/examples/outbound-draft-patterns.md)。
- 模型驱动分析路径：
  保持 MailCLI 作为稳定边界，把推理委托给外部子进程 provider，再看 [OpenAI External Provider 示例](docs/zh-CN/examples/openai-external-provider.md) 和 [Examples 索引](docs/zh-CN/examples/README.md)。

### 解析本地邮件

```bash
cat test.eml | mailcli parse --format json -
```

### 零网络本地 thread 闭环

```bash
./mailcli sync --config examples/config/fixtures-dir.yaml --account fixtures --index /tmp/mailcli-fixtures-index.db --limit 0
./mailcli threads --index /tmp/mailcli-fixtures-index.db invoice
./mailcli thread --index /tmp/mailcli-fixtures-index.db "<invoice-123@example.com>"
```

如果你想直接看 agent 侧完整 JSON 和 reply 边界，可以运行：

```bash
go run ./examples/go/agent_thread_assistant \
  --mailcli-bin ./mailcli \
  --config examples/config/fixtures-dir.yaml \
  --account fixtures \
  --index /tmp/mailcli-fixtures-index.db \
  --sync-limit 0 \
  --query invoice
```

如果你想在不读示例代码的情况下直接查看固定的出站 JSON / MIME 对照，可以运行：

```bash
./mailcli reply --config examples/config/fixtures-dir.yaml --account fixtures --dry-run examples/artifacts/outbound-patterns/ack-reply.draft.json
./mailcli send --dry-run examples/artifacts/outbound-patterns/release-update.draft.json
```

### 从已配置账户列出邮件

```bash
mailcli list --config ~/.config/mailcli/config.yaml --format table
```

### 按 id 抓取并解析邮件

```bash
mailcli get --config ~/.config/mailcli/config.yaml "<message-id>"
```

### 把近期邮件同步到本地索引

```bash
mailcli sync --config ~/.config/mailcli/config.yaml --limit 10
```

`sync` 默认会跳过同一 account 下已经索引过的消息。如果你希望重新抓取并覆盖本地记录，可以显式加上 `--refresh`。

当前 `sync` 输出也会显式返回 `listed_count`、`fetched_count`、`indexed_count`、`skipped_count`、`refreshed_count` 和 `index_path`，这样 agent 不用直接读取索引文件，也能理解本地缓存状态。

### 检索本地索引

```bash
mailcli search invoice
```

如果 agent 需要直接拿到本地索引里的完整消息，而不是紧凑摘要，可以使用 `--full`：

```bash
mailcli search --full invoice
```

在多账户场景下，可以使用 `--account` 和 `--mailbox` 对本地结果做过滤。

当前紧凑搜索结果还会返回一个确定性的 `score` 字段，并优先按相关性、再按时间排序。

### 查看本地线程

```bash
mailcli threads
mailcli threads invoice
```

当前线程摘要已经包含最新消息的预览和发件人，所以 agent 往往可以先在 `threads` 阶段完成初筛，再决定是否读取完整线程。

线程摘要现在也会聚合确定性的 triage 信号，包括 thread 级别的 `labels`、`categories`、`action_types`、`has_codes`、`code_count`、`action_count` 和 `participant_count`。

现在也可以直接在 thread 层过滤：

```bash
mailcli threads --has-codes
mailcli threads --category verification
mailcli threads --action verify_sign_in
```

### 在选中的线程内继续搜索

```bash
mailcli search --thread "<root@example.com>" update
```

### 读取本地完整线程

```bash
mailcli thread "<root@example.com>"
```

### Dry-run 新邮件

```bash
mailcli send --dry-run draft.json
```

### Dry-run 回复

```bash
mailcli reply --dry-run reply.json
```

### 运行 agent 示例

```bash
go run ./examples/go/agent_inbox_assistant \
  --mailcli-bin ./mailcli \
  --email testdata/emails/verification.eml
```

### 运行 thread agent 示例

```bash
go run ./examples/go/agent_thread_assistant \
  --mailcli-bin ./mailcli \
  --config ~/.config/mailcli/config.yaml \
  --account work \
  --index /tmp/mailcli-index.db \
  --query invoice \
  --from-address support@nono.im \
  --reply-text "Thanks for your email."
```

更多可运行入口：

- [Examples 索引](docs/zh-CN/examples/README.md)

## 当前优先级

- 保持当前 agent-facing 机器接口稳定
- 继续用 fixture 驱动的方式提升 parser 质量
- 提升本地 search 和 thread 工作流的可靠性
- 让 driver、parser 和契约变更的贡献路径更明确

详细规划见：

- [下一阶段开发路线](docs/zh-CN/project/next-roadmap.md)
- [内部主导开发顺序](docs/zh-CN/project/internal-priority.md)

## 如何贡献

MailCLI 还处在早期阶段，但方向已经明确。

我们重点欢迎这些贡献：

1. **Parser 质量**
   更好的 MIME 处理、HTML 清洗、字符集处理和 Markdown 质量。
2. **语义契约**
   更清晰的 agent-facing 邮件标准。
3. **Driver**
   更多 provider、更稳的传输行为、更好的兼容层。
4. **Agent 工具链**
   更好的 examples、prompt 模式和工作流集成。

重大改动建议先讨论。

建议先看：

- [贡献指南](CONTRIBUTING.zh-CN.md)
- [Parser 贡献指南](docs/zh-CN/contributing/parser.md)
- [如何添加 Driver](docs/zh-CN/contributing/drivers.md)

项目对社区开放，但方向上会持续围绕以下目标收敛：

- AI-native workflows
- 清晰的关注点分离
- 稳定的机器接口

## 文档导航

- 从这里开始：
  [Examples 索引](docs/zh-CN/examples/README.md)，
  [Local Thread Demo](docs/zh-CN/examples/local-thread-demo.md)，
  [Outbound Draft Patterns](docs/zh-CN/examples/outbound-draft-patterns.md)，
  [Agent 协作流程](docs/zh-CN/agent-workflows.md)
- 规范：
  [发送侧消息规范](docs/zh-CN/spec/outbound-message.md)，
  [Agent Provider 契约](docs/zh-CN/spec/agent-provider.md)，
  [Driver 扩展规范](docs/zh-CN/spec/driver-extension.md)，
  [配置规范](docs/zh-CN/spec/config.md)，
  [本地索引规范](docs/zh-CN/spec/local-index.md)，
  [Watch 规范](docs/zh-CN/spec/watch.md)
- 贡献：
  [贡献指南](CONTRIBUTING.zh-CN.md)，
  [Parser 贡献指南](docs/zh-CN/contributing/parser.md)，
  [如何添加 Driver](docs/zh-CN/contributing/drivers.md)
- 发布与规划：
  [v0.1 RC 发布说明](docs/zh-CN/release/v0.1-rc.md)，
  [Announcement Kit](docs/zh-CN/release/announcement-kit.md)，
  [下一阶段开发路线](docs/zh-CN/project/next-roadmap.md)

## 许可证

Apache-2.0
