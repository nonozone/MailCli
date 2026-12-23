# MailCLI Command Reference

All commands support global flags:
- `-q, --quiet`: suppress all non-error output
- `-v, --verbose`: print extra diagnostic output to stderr

Message ID formats accepted by `get`, `mark`, `move`, `delete`, and `reply --reply-to-id`:
- Message-ID header: `<abc@example.com>` or `abc@example.com`
- IMAP UID: `uid:42` or `imap:uid:42`
- IMAP sequence number: `42`

---

## Account & Config

### `mailcli account`
- `mailcli account list`: list configured accounts
- `mailcli account use <name>`: switch default account
- `mailcli account remove <name>`: remove a configured account
- `mailcli account add`: add a mailbox with provider defaults
  - `--provider`: `gmail`, `outlook`, `microsoft365`, `qq`, `163`, `generic-imap`
  - `--email <addr>`: mailbox email address
  - `--account <name>`: local account name (defaults to sanitized email)
  - `--auth`: `app_password`, `authorization_code`, `password`
  - `--password-env <ENV_VAR>`: env var holding password/app password/auth code
  - `--mailbox <name>`: default mailbox (default `INBOX`)
  - `--host`, `--port`, `--smtp-host`, `--smtp-port`, `--outbound` (default `true`), `--force`, `--format text|json`

### `mailcli config`
- `mailcli config init`: create a starter config file
- `mailcli config show`: print current config (passwords redacted)
- `mailcli config doctor`: validate local config offline
- `mailcli config test [--account <name>]`: test remote connection
- `mailcli config capabilities [--account <name>]`: print machine-readable capabilities

---

## Reading, Syncing & Indexing

### `mailcli sync`
Fetch recent messages and store them in the local SQLite index.
- `--account <name>`, `--mailbox <name>`, `--config <path>`, `--index <path>`
- `--limit <int>` (default `10`; `0` = no limit)
- `--since <RFC3339>`, `--before <RFC3339>`
- `--refresh`: re-fetch and reindex messages even if already local
- `--format json|table` (default `json`)

### `mailcli list`
List messages directly from the remote account.
- `--account <name>`, `--mailbox <name>`, `--config <path>`
- `--limit <int>` (default `10`; `0` = no limit)
- `--since <RFC3339>`, `--before <RFC3339>`
- `--format json|table` (default `json`)

### `mailcli get <id>`
Fetch and parse a single remote message.
- `--account <name>`, `--mailbox <name>`, `--config <path>`
- `--save-attachments <dir>`: save attachments to directory
- `--format json|yaml|table` (default `json`)

### `mailcli parse [file|-]`
Parse a local `.eml` file or stdin into normalized `StandardMessage`.
- `--save-attachments <dir>`: save attachments to directory
- `--format json|yaml|table` (default `json`)

### `mailcli search [query]`
Full-text search (FTS5) over the local index.
- `--account <name>`, `--mailbox <name>`, `--thread <thread_id>`, `--index <path>`
- `--since <RFC3339>`, `--before <RFC3339>`
- `--limit <int>` (default `10`)
- `--full`: return full indexed messages instead of compact results
- `--format json|table` (default `json`)

### `mailcli threads [query]`
List local thread summaries from indexed messages.
- `--account <name>`, `--mailbox <name>`, `--index <path>`
- `--category <cat>`, `--action <type>`, `--has-codes`
- `--since <RFC3339>`, `--before <RFC3339>`
- `--limit <int>` (default `10`)
- `--format json|table` (default `json`)

### `mailcli thread <thread_id>`
Return full local messages for a thread.
- `--account <name>`, `--mailbox <name>`, `--index <path>`
- `--limit <int>` (default `50`)
- `--format json` (default `json`)

### `mailcli triage`
Build deterministic triage evidence (verification codes, action cues, categories, etc.).
- `mailcli triage message [file|-] [--enrichment <file|->]`: triage one `.eml` message
- `mailcli triage thread <thread_id> [--account <name>] [--mailbox <name>] [--index <path>] [--enrichment <file|->]`: triage a full local thread

---

## Outbound (Safe Two-Step Flow)

### `mailcli send prepare [file|-]`
Create a send intent in the operation log without sending.
- `--account <name>`, `--config <path>`, `--operations <path>`
- `--from <addr>`, `--to <addr>` (repeatable/comma-separated), `--cc <addr>`, `--bcc <addr>`
- `--subject <text>`, `--body <text>`, `--body-md <markdown>`, `--attach <path>` (repeatable)

### `mailcli send confirm <intent-id>`
Execute a previously prepared send intent (requires explicit user confirmation).
- `--account <name>`, `--config <path>`, `--operations <path>`

### `mailcli reply prepare [file|-]`
Create a reply intent in the operation log without sending.
- Same flags as `send prepare`, plus:
  - `--reply-to-id <id>`: message ID in mailbox to reply to
  - `--reply-to-message-id <msg-id>`: explicit `In-Reply-To` header
  - `--mailbox <name>`: mailbox override when resolving `--reply-to-id`

### `mailcli reply confirm <intent-id>`
Execute a previously prepared reply intent (requires explicit user confirmation).
- `--account <name>`, `--config <path>`, `--operations <path>`

### `mailcli operations`
- `mailcli operations list [--operations <path>]`: list operation log entries
- `mailcli operations show <operation-id|intent-id> [--operations <path>]`: show one entry

---

## Remote Mutations (Require User Confirmation)

- `mailcli mark <id> [--account <name>] [--mailbox <name>] [--unread]`: mark read (default) or unread
- `mailcli move <id> <dest-mailbox> [--account <name>] [--mailbox <src>]`: move message (e.g. `Archive`, `Trash`, `Spam`, `Sent`)
- `mailcli delete <id> [--account <name>] [--mailbox <name>]`: permanently delete (`\Deleted` + expunge)

---

## Export, Watch, Web & MCP

- `mailcli export [query]`: export indexed messages
  - `--format jsonl|json|csv` (default `jsonl`), `--output <file>`, `--account`, `--mailbox`, `--since`, `--before`, `--limit`, `--index`
- `mailcli watch`: stream new messages as JSONL (`watching`, `new_message`, `heartbeat`, `error`, `reconnecting`)
  - `--account`, `--mailbox` (repeatable), `--auto-sync`, `--index`, `--poll` (default `30s`), `--heartbeat`, `--since`
- `mailcli web`: start localhost-only Web control panel
  - `--host` (default `127.0.0.1`), `--port` (default `5566`), `--no-open`, `--config`, `--index`, `--operations`
- `mailcli mcp serve`: run stdio MCP server for safe read/diagnostic/prepare tools
