---
name: mailcli
description: >-
  Configure and manage personal email inboxes (Gmail, Outlook/Microsoft 365, QQ Mail,
  163 Mail, generic IMAP, HTTP, or local `.eml` files) using the `mailcli` CLI.
  Use whenever the user wants to set up a mailbox account, sync or search emails,
  read or summarize email threads, extract verification codes or attachments,
  triage inbox messages, draft/reply/send emails safely, or manage mailbox state
  (mark read/unread, move, delete, export).
---

# MailCLI Skill

Use the `mailcli` CLI (`mailcli` in `PATH`) to connect the user's existing personal or work mailboxes and operate on emails via structured JSON.

For the full flag reference of every subcommand, read [references/commands.md](./references/commands.md).

## Safety Rules (Mandatory)

1. **Two-step outbound only**: NEVER run `mailcli send` (without `--dry-run` or `prepare`), `mailcli send confirm`, `mailcli reply` (without `--dry-run` or `prepare`), or `mailcli reply confirm` without explicit user confirmation.
   - Always run `mailcli send prepare ...` or `mailcli reply prepare ...` first.
   - Present the prepared summary (account, `from`, `to`, `cc`, `bcc`, `subject`, body preview, attachments, and `intent_id`) to the user.
   - Only run `mailcli send confirm <intent_id>` or `mailcli reply confirm <intent_id>` after the user explicitly approves.
2. **Confirm before mutating remote mailbox state**: NEVER run `mailcli delete`, `mailcli move`, or `mailcli mark` without first showing the target message(s) (ID, sender, subject, date, mailbox) and getting explicit user confirmation.
3. **Never store or print raw secrets**: Never put passwords, app passwords, or authorization codes in skill files or print them back in logs. Always configure accounts via `--password-env <ENV_VAR>` and inspect config via `mailcli config show` (which redacts secrets).

## First-Time Personal Inbox Setup

If `mailcli` is not installed yet, guide the user to install it:
- macOS / Linux: `curl -fsSL https://raw.githubusercontent.com/nonozone/MailCli/main/install.sh | sh`
- Windows PowerShell: `irm https://raw.githubusercontent.com/nonozone/MailCli/main/install.ps1 | iex`

If `mailcli account list` fails because `~/.config/mailcli/config.yaml` does not exist yet, guide the user through setting up their personal inbox:

1. **Add an account with a provider preset** (`gmail`, `outlook`, `microsoft365`, `qq`, `163`, or `generic-imap`):
   ```bash
   # Gmail (requires App Password with 2FA enabled)
   mailcli account add --provider gmail --email user@gmail.com --account gmail --password-env MAILCLI_GMAIL_APP_PASSWORD

   # Outlook / Microsoft 365
   mailcli account add --provider outlook --email user@outlook.com --account outlook --password-env MAILCLI_OUTLOOK_PASSWORD

   # QQ Mail (requires IMAP authorization code from QQ Mail settings)
   mailcli account add --provider qq --email user@qq.com --account qq --password-env MAILCLI_QQ_AUTH_CODE

   # 163 Mail (requires IMAP authorization code from 163 Mail settings)
   mailcli account add --provider 163 --email user@163.com --account mail163 --password-env MAILCLI_163_AUTH_CODE

   # Generic IMAP/SMTP
   mailcli account add --provider generic-imap --email user@example.com --host imap.example.com --smtp-host smtp.example.com --password-env MAILCLI_IMAP_PASSWORD
   ```
2. **Set the credential environment variable** locally (do not paste secrets into shared chats; on macOS/Linux zsh, putting `export MAILCLI_...="..."` in `~/.zshenv` with `chmod 600 ~/.zshenv` ensures non-interactive agent shells can read it).
3. **Validate config and test connection**:
   ```bash
   mailcli config doctor
   mailcli config test --account <name>
   mailcli config capabilities --account <name>
   ```

## Core Workflows

### 1. Check Accounts & Health
When starting a session, switching accounts, or troubleshooting errors:
```bash
mailcli account list
mailcli config doctor
mailcli config capabilities --account <name>
```
If multiple accounts are configured, always pass `--account <name>` (or confirm which account to use).

### 2. Local-First Read, Search & Thread Triage (Preferred)
Prefer syncing into the local SQLite FTS5 index first, then searching and reading threads locally:
```bash
# Sync recent messages into the local index (default limit is 10; 0 = all)
mailcli sync --account <name> --limit 50

# List thread summaries (supports query, --category, --action, --has-codes, --since, --before)
mailcli threads "<query>" --account <name> --limit 20

# Full-text search across indexed messages (add --full for complete bodies)
mailcli search "<query>" --account <name> --limit 20

# Read all messages in a thread
mailcli thread <thread_id> --account <name>

# Build deterministic triage evidence for a thread (codes, actions, urgency, attachments)
mailcli triage thread <thread_id> --account <name>
```
Time filters (`--since`, `--before`) use RFC3339 timestamps (e.g. `2026-12-01T00:00:00Z`).

### 3. Direct Fetch & Local `.eml` Parsing
For quick remote listing, fetching one message, or parsing local `.eml` files:
```bash
# List recent remote messages directly
mailcli list --account <name> --limit 20

# Fetch a single message by Message-ID, uid:<n>, or sequence number; optionally save attachments
mailcli get "<id>" --account <name> --save-attachments ./attachments

# Parse a local .eml file into normalized StandardMessage JSON
mailcli parse path/to/email.eml --save-attachments ./attachments

# Build deterministic triage evidence for a single .eml file
mailcli triage message path/to/email.eml
```

### 4. Safe Outbound Draft & Reply
Always prepare an intent first so it is logged in the local operation log without sending:
```bash
# Prepare a new email
mailcli send prepare \
  --account <name> \
  --to "alice@example.com" \
  --subject "Subject line" \
  --body "Plain text body"
  # Also supports --body-md, --cc, --bcc, --attach <path>, or JSON draft file/stdin

# Prepare a reply to an existing message
mailcli reply prepare \
  --account <name> \
  --reply-to-id "<message-id-or-uid>" \
  --body "Reply text"
```
After showing the prepared intent to the user and receiving explicit confirmation:
```bash
mailcli send confirm <intent_id> --account <name>
# or
mailcli reply confirm <intent_id> --account <name>

# Verify operation status
mailcli operations show <intent_id>
```

### 5. Mailbox Actions (Confirm First)
Only after explicit user confirmation on the exact message ID(s):
```bash
mailcli mark "<id>" --account <name>            # mark as read
mailcli mark "<id>" --account <name> --unread   # mark as unread
mailcli move "<id>" Archive --account <name>    # move to another mailbox
mailcli delete "<id>" --account <name>          # permanently delete (expunge)
```

### 6. Export, Watch & Web UI
- **Export indexed mail**: `mailcli export "<query>" --format jsonl|json|csv --output out.jsonl`
- **Stream new mail**: `mailcli watch --account <name> --auto-sync --index <path> --since <rfc3339>`
- **Local Web control panel**: `mailcli web --port 5566` (localhost only)
- **Inspect operation history**: `mailcli operations list`

## Practical Guidelines

- **JSON by default**: Most read commands output JSON by default for reliable parsing. Use `--format table` when a compact overview is enough.
- **Avoid huge dumps**: Start with `--limit 10` or `--limit 20` on `list`, `search`, and `threads`, then drill into specific `thread_id` or message `id` values.
- **Verify after errors**: If `sync` or `list` fails with auth or connection errors, run `mailcli config doctor` and `mailcli config test --account <name>` before retrying.
