[English](../../en/spec/http-driver.md) | 中文

# HTTP Driver 协议规范

`http` Driver 允许 MailCLI 通过一组极简、无厂商锁定的 REST 接口连接任何自建邮件服务、SES/Postmark/Resend 中继网关或自定义邮箱后端，同时继续复用 MailCLI 完整的 MIME 解析、FTS5 本地索引、Thread 聚合、Triage Evidence、Watch 轮询和 Prepare/Confirm 出站安全边界。

## 配置示例

```yaml
current_account: relay
accounts:
  - name: relay
    driver: http
    base_url: https://mail.example.com/api/v1
    username: hello@example.com # 可选：作为默认 From 地址
    mailbox: INBOX
    timeout: 30s # 可选，默认 30s
    headers:
      # 方式 1：Bearer Token
      Authorization: "Bearer ${MAIL_API_TOKEN}"
      # 方式 2：Cloudflare Access Service Token（或其他自定义鉴权头）
      # CF-Access-Client-Id: "${CF_ACCESS_CLIENT_ID}"
      # CF-Access-Client-Secret: "${CF_ACCESS_CLIENT_SECRET}"
```

也可以直接通过 CLI 生成：

```bash
mailcli config init \
  --account relay \
  --driver http \
  --base-url https://mail.example.com/api/v1 \
  --username hello@example.com \
  --header 'Authorization=Bearer ${MAIL_API_TOKEN}'
```

- `headers` 中的 `${ENV_VAR}` 会在运行时自动从环境变量展开；
- `mailcli config show` 会自动隐藏所有 header 值（显示 `<redacted>`）；
- `mailcli config doctor` 会校验 `base_url`、`timeout` 以及 header 中引用的环境变量是否已设置。

---

## 最小 API 契约（必须实现 3 个接口）

所有路径均相对于 `base_url`（末尾 `/` 会自动去除）。

### 1. 列出邮件：`GET /messages`

查询参数（均为可选）：

| 参数 | 类型 | 说明 |
| --- | --- | --- |
| `mailbox` | string | 文件夹名称（例如 `INBOX`、`Sent`、`Archive`），默认取账号配置的 `mailbox` |
| `limit` | int | 最大返回条数（未传或为 `0` 表示不限制） |
| `since` | string | RFC3339 起始时间 |
| `before` | string | RFC3339 截止时间 |

响应 `200 OK`（`Content-Type: application/json`），支持**直接返回数组**或**包在 `messages` 字段里**：

```json
[
  {
    "id": "msg-001",
    "from": "Alice <alice@example.com>",
    "subject": "Invoice ready",
    "date": "2026-03-26T03:00:00Z"
  }
]
```

或：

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

### 2. 获取原始 MIME：`GET /messages/{id}/raw`

- `{id}` 经过 URL path escape（即 `List` 返回的 `id`）；
- 可选 query 参数：`?mailbox=INBOX`；
- 响应 `200 OK`：返回原始 RFC 5322 `.eml` 字节流（`Content-Type: message/rfc822` 或 `application/octet-stream`）；
- 找不到时返回 `404 Not Found`（MailCLI 映射为 `driver.ErrMessageNotFound`）。

### 3. 发送原始 MIME：`POST /messages/raw`

- 请求头：`Content-Type: message/rfc822`；
- 请求体：MailCLI Composer 生成的完整 RFC 5322 原始邮件字节流；
- 响应：任意 `2xx`（`200` / `201` / `202` / `204`）均视为发送成功；
- **服务端职责**：如果原始邮件包含 `Bcc` 头，服务端应从中提取密送收件人并在对外投递前剥离 `Bcc` 邮件头。

---

## 可选写操作接口（用于 `delete` / `move` / `mark`）

如果服务端不需要远端修改能力，可直接返回 `405 Method Not Allowed` 或 `501 Not Implemented`。

| 操作 | 请求 | 请求体 | 期望响应 |
| --- | --- | --- | --- |
| 删除邮件 | `DELETE /messages/{id}?mailbox=...` | 无 | `2xx` |
| 移动文件夹 | `POST /messages/{id}/move?mailbox=...` | `{"mailbox": "Archive"}` | `2xx` |
| 标记已读/未读 | `POST /messages/{id}/read?mailbox=...` | `{"read": true}` | `2xx` |

---

## 错误码约定

| HTTP 状态码 | MailCLI 语义 |
| --- | --- |
| `401` / `403` | 映射为 `driver.ErrAuthFailed` |
| `404` | 映射为 `driver.ErrMessageNotFound` |
| 其他非 `2xx` | 返回带状态码和前 512 字节响应体的可读错误 |
