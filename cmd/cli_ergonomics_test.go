package cmd

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSendAndReplySupportDirectCLIFlags(t *testing.T) {
	attachPath := filepath.Join(t.TempDir(), "report.txt")
	if err := os.WriteFile(attachPath, []byte("hello attachment"), 0o644); err != nil {
		t.Fatal(err)
	}

	sendCmd := NewRootCmd()
	var out bytes.Buffer
	sendCmd.SetOut(&out)
	sendCmd.SetErr(&out)
	sendCmd.SetArgs([]string{
		"send", "--dry-run",
		"--from", "Nono <hi@example.com>",
		"--to", "alice@example.org",
		"--cc", "bob@example.org",
		"--subject", "Direct Flag Test",
		"--body", "Sent via CLI flags",
		"--attach", attachPath,
	})
	if err := sendCmd.Execute(); err != nil {
		t.Fatalf("send with flags failed: %v\n%s", err, out.String())
	}

	mime := out.String()
	for _, want := range []string{
		"From: Nono <hi@example.com>",
		"To: alice@example.org",
		"Cc: bob@example.org",
		"Subject: Direct Flag Test",
		"Sent via CLI flags",
		`filename="report.txt"`,
	} {
		if !strings.Contains(mime, want) {
			t.Fatalf("expected MIME to contain %q, got:\n%s", want, mime)
		}
	}

	// Test send prepare with flags (no JSON file required).
	cfgPath := writeTempFile(t, "config.yaml", "current_account: demo\naccounts:\n  - name: demo\n    driver: stub\n    username: hi@example.com\n")
	opsPath := filepath.Join(t.TempDir(), "operations.json")

	prepCmd := NewRootCmd()
	var prepOut bytes.Buffer
	prepCmd.SetOut(&prepOut)
	prepCmd.SetErr(&prepOut)
	prepCmd.SetArgs([]string{
		"send", "prepare",
		"--config", cfgPath,
		"--operations", opsPath,
		"--to", "alice@example.org",
		"--subject", "Prepared via Flags",
		"--body", "Draft body",
	})
	if err := prepCmd.Execute(); err != nil {
		t.Fatalf("send prepare with flags failed: %v\n%s", err, prepOut.String())
	}
	if !strings.Contains(prepOut.String(), `"status": "prepared"`) {
		t.Fatalf("expected prepared status, got %s", prepOut.String())
	}
}

func TestParseSaveAttachmentsFlagWritesFilesWithoutPollutingJSONStdout(t *testing.T) {
	outDir := filepath.Join(t.TempDir(), "saved")
	cmd := NewRootCmd()
	var stdout, stderr bytes.Buffer
	cmd.SetOut(&stdout)
	cmd.SetErr(&stderr)
	cmd.SetArgs([]string{
		"parse", "--format", "json",
		"--save-attachments", outDir,
		"../testdata/emails/mime_attachment.eml",
	})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("parse --save-attachments failed: %v\n%s", err, stderr.String())
	}

	var parsed map[string]any
	if err := json.Unmarshal(stdout.Bytes(), &parsed); err != nil {
		t.Fatalf("stdout must remain valid JSON, got error %v:\n%s", err, stdout.String())
	}
	entries, err := os.ReadDir(outDir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected 1 saved attachment in %s, got entries=%v err=%v", outDir, entries, err)
	}
	if !strings.Contains(stderr.String(), "saved attachment:") {
		t.Fatalf("expected stderr notice for saved attachment, got %q", stderr.String())
	}
}

func TestAccountListUseAndRemove(t *testing.T) {
	cfgPath := writeTempFile(t, "config.yaml", `current_account: a1
accounts:
  - name: a1
    driver: stub
    username: one@example.com
    mailbox: INBOX
  - name: a2
    driver: http
    base_url: https://mail.example.com/api/v1
    username: two@example.com
    mailbox: INBOX
`)

	// account list --format json
	listCmd := NewRootCmd()
	var listOut bytes.Buffer
	listCmd.SetOut(&listOut)
	listCmd.SetErr(&listOut)
	listCmd.SetArgs([]string{"account", "list", "--config", cfgPath, "--format", "json"})
	if err := listCmd.Execute(); err != nil {
		t.Fatalf("account list failed: %v", err)
	}
	var items []accountListItem
	if err := json.Unmarshal(listOut.Bytes(), &items); err != nil {
		t.Fatalf("decode account list: %v", err)
	}
	if len(items) != 2 || !items[0].Current || items[1].Current {
		t.Fatalf("unexpected account list: %+v", items)
	}

	// account use a2
	useCmd := NewRootCmd()
	var useOut bytes.Buffer
	useCmd.SetOut(&useOut)
	useCmd.SetErr(&useOut)
	useCmd.SetArgs([]string{"account", "use", "--config", cfgPath, "a2"})
	if err := useCmd.Execute(); err != nil {
		t.Fatalf("account use failed: %v", err)
	}
	if !strings.Contains(useOut.String(), `"current_account": "a2"`) {
		t.Fatalf("unexpected account use output: %s", useOut.String())
	}

	// account remove a2 -> current_account falls back to a1
	rmCmd := NewRootCmd()
	var rmOut bytes.Buffer
	rmCmd.SetOut(&rmOut)
	rmCmd.SetErr(&rmOut)
	rmCmd.SetArgs([]string{"account", "remove", "--config", cfgPath, "a2"})
	if err := rmCmd.Execute(); err != nil {
		t.Fatalf("account remove failed: %v", err)
	}
	if !strings.Contains(rmOut.String(), `"current_account": "a1"`) {
		t.Fatalf("expected current_account fallback to a1, got %s", rmOut.String())
	}
}

func TestMCPServeExposesAndRunsSendPrepareSafely(t *testing.T) {
	cfgPath := writeTempFile(t, "config.yaml", "current_account: demo\naccounts:\n  - name: demo\n    driver: stub\n    username: hi@example.com\n")
	opsPath := filepath.Join(t.TempDir(), "ops.json")

	callReq, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      "prep-1",
		"method":  "tools/call",
		"params": map[string]any{
			"name": "mailcli_send_prepare",
			"arguments": map[string]any{
				"config":     cfgPath,
				"operations": opsPath,
				"to":         []string{"alice@example.org"},
				"subject":    "MCP Prepared Draft",
				"body":       "Awaiting human confirmation",
			},
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	input := strings.Join([]string{
		`{"jsonrpc":"2.0","id":1,"method":"tools/list"}`,
		string(callReq),
	}, "\n") + "\n"

	cmd := NewRootCmd()
	var out bytes.Buffer
	cmd.SetIn(strings.NewReader(input))
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"mcp", "serve"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("mcp serve failed: %v\n%s", err, out.String())
	}

	responses := decodeJSONLines(t, out.Bytes())
	if len(responses) != 2 {
		t.Fatalf("expected 2 MCP responses, got %d", len(responses))
	}
	toolsJSON, _ := json.Marshal(responses[0]["result"])
	if !strings.Contains(string(toolsJSON), "mailcli_send_prepare") || !strings.Contains(string(toolsJSON), "mailcli_reply_prepare") {
		t.Fatalf("expected prepare tools in tools/list, got %s", string(toolsJSON))
	}

	callResult := responses[1]["result"].(map[string]any)
	if isErr, _ := callResult["isError"].(bool); isErr {
		t.Fatalf("expected mailcli_send_prepare to succeed, got %#v", callResult)
	}
	content := callResult["content"].([]any)
	text := content[0].(map[string]any)["text"].(string)
	if !strings.Contains(text, `"status": "prepared"`) || !strings.Contains(text, `"confirm_command"`) {
		t.Fatalf("expected prepared intent with confirm_command, got %s", text)
	}
}
