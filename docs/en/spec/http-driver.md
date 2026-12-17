English | [中文](../../zh-CN/spec/http-driver.md)

# HTTP Driver Protocol Specification

The `http` driver connects MailCLI to any self-hosted mail backend, SES/Postmark/Resend relay, or custom mailbox API through a minimal, vendor-neutral REST protocol—while reusing MailCLI's full MIME parser, SQLite FTS5 index, thread builder, triage evidence, watch polling, and prepare/confirm outbound safety workflow.

## Configuration Example

```yaml
current_account: relay
accounts:
  - name: relay
    driver: http
    base_url: https://mail.example.com/api/v1
    username: hello@example.com # optional default From address
    mailbox: INBOX
    timeout: 30s # optional, defaults to 30s
    headers:
      # Option 1: Bearer token
      Authorization: "Bearer ${MAIL_API_TOKEN}"
      # Option 2: Cloudflare Access Service Token (or any custom header auth)
      # CF-Access-Client-Id: "${CF_ACCESS_CLIENT_ID}"
      # CF-Access-Client-Secret: "${CF_ACCESS_CLIENT_SECRET}"
```

Or initialize via CLI:

```bash
mailcli config init \
  --account relay \
  --driver http \
  --base-url https://mail.example.com/api/v1 \
  --username hello@example.com \
  --header 'Authorization=Bearer ${MAIL_API_TOKEN}'
```

- `${ENV_VAR}` references in `headers` are expanded at load time;
- `mailcli config show` redacts all header values as `<redacted>`;
- `mailcli config doctor` validates `base_url`, `timeout`, and that any referenced header environment variables are set.

---

## Core Endpoints (3 Required)

All paths are relative to `base_url` (trailing `/` is stripped).

### 1. List Messages: `GET /messages`

Optional query parameters:

| Parameter | Type | Description |
| --- | --- | --- |
| `mailbox` | string | Target mailbox/folder (e.g. `INBOX`, `Sent`, `Archive`) |
| `limit` | int | Maximum number of items to return |
| `since` | string | RFC3339 lower bound |
| `before` | string | RFC3339 upper bound |

Response `200 OK` (`Content-Type: application/json`), accepting either a JSON array or a `{"messages": [...]}` envelope:

```json
{
  "messages": [
    {
      "id": "msg-001",
      "from": "Alice <alice@example.com>",
      "subject": "Invoice ready",
      "date": "2026-03-26T03:00:00Z"
    }
  ]
}
```

### 2. Fetch Raw MIME: `GET /messages/{id}/raw`

- `{id}` is URL path-escaped;
- Optional query parameter: `?mailbox=INBOX`;
- Response `200 OK`: raw RFC 5322 `.eml` bytes (`Content-Type: message/rfc822` or `application/octet-stream`);
- `404 Not Found` maps to `driver.ErrMessageNotFound`.

### 3. Send Raw MIME: `POST /messages/raw`

- Request header: `Content-Type: message/rfc822`;
- Request body: raw RFC 5322 MIME bytes produced by MailCLI Composer;
- Response: any `2xx` status code indicates success;
- **Server note**: If the raw message includes a `Bcc` header, the server should extract `Bcc` recipients for delivery and strip the `Bcc` header before external transmission.

---

## Optional Mutation Endpoints (`delete` / `move` / `mark`)

Servers that do not support remote mutations may return `405 Method Not Allowed` or `501 Not Implemented`.

| Operation | Request | Body | Expected Response |
| --- | --- | --- | --- |
| Delete | `DELETE /messages/{id}?mailbox=...` | none | `2xx` |
| Move | `POST /messages/{id}/move?mailbox=...` | `{"mailbox": "Archive"}` | `2xx` |
| Mark read/unread | `POST /messages/{id}/read?mailbox=...` | `{"read": true}` | `2xx` |

---

## Status Code Mapping

| HTTP Status | MailCLI Mapping |
| --- | --- |
| `401` / `403` | `driver.ErrAuthFailed` |
| `404` | `driver.ErrMessageNotFound` |
| Other non-`2xx` | Descriptive error including status code and up to 512 bytes of response body |
