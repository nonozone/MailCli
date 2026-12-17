package composer

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/nonozone/MailCli/pkg/schema"
)

func TestComposeDraftIncludesCoreHeaders(t *testing.T) {
	raw, _, err := ComposeDraft(schema.DraftMessage{
		From: &schema.Address{
			Name:    "Nono",
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject:  "Welcome",
		BodyText: "Hello from MailCLI.",
	})
	if err != nil {
		t.Fatalf("expected draft compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"From: Nono <support@nono.im>",
		"To: user@example.com",
		"Subject: Welcome",
		"Message-ID:",
		"Date:",
		"Content-Type: text/plain; charset=UTF-8",
		"Hello from MailCLI.",
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected MIME to contain %q", token)
		}
	}
}

func TestComposeReplyAddsThreadHeaders(t *testing.T) {
	raw, _, err := ComposeReply(schema.ReplyDraft{
		From: &schema.Address{
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject:          "Re: Question",
		BodyText:         "Thanks for the email.",
		ReplyToMessageID: "<orig-123@example.com>",
		References:       []string{"<older-1@example.com>", "<orig-123@example.com>"},
	})
	if err != nil {
		t.Fatalf("expected reply compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"In-Reply-To: <orig-123@example.com>",
		"References: <older-1@example.com> <orig-123@example.com>",
		"Subject: Re: Question",
		"Thanks for the email.",
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected MIME to contain %q", token)
		}
	}
}

func TestComposeDraftUsesMultipartAlternativeWhenMarkdownBodyIsPresent(t *testing.T) {
	raw, _, err := ComposeDraft(schema.DraftMessage{
		From: &schema.Address{
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject:  "Welcome",
		BodyText: "Hello from MailCLI.",
		BodyMD:   "## Hello from MailCLI",
	})
	if err != nil {
		t.Fatalf("expected draft compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"Content-Type: multipart/alternative;",
		"Content-Type: text/plain; charset=UTF-8",
		"Content-Type: text/html; charset=UTF-8",
		"Hello from MailCLI.",
		"Hello from MailCLI",
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected multipart alternative MIME to contain %q", token)
		}
	}
}

func TestComposeReplyPackagesAttachments(t *testing.T) {
	path := filepath.Join(t.TempDir(), "note.txt")
	content := "attachment body"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	raw, _, err := ComposeReply(schema.ReplyDraft{
		From: &schema.Address{
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject:          "Question",
		BodyText:         "Thanks for the email.",
		ReplyToMessageID: "<orig-123@example.com>",
		Attachments: []schema.Attachment{
			{
				Name:        "note.txt",
				ContentType: "text/plain",
				Path:        path,
			},
		},
	})
	if err != nil {
		t.Fatalf("expected reply compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"Content-Type: multipart/mixed;",
		"Content-Disposition: attachment; filename=\"note.txt\"",
		"Content-Transfer-Encoding: base64",
		base64.StdEncoding.EncodeToString([]byte(content)),
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected attachment MIME to contain %q", token)
		}
	}
}

func TestComposeDraftRendersMarkdownLinksIntoHTMLAndPlainText(t *testing.T) {
	raw, _, err := ComposeDraft(schema.DraftMessage{
		From: &schema.Address{
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject: "Welcome",
		BodyMD:  "## Access your workspace\n\n[Open dashboard](https://example.com/dashboard)",
	})
	if err != nil {
		t.Fatalf("expected draft compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"Content-Type: multipart/alternative;",
		"Open dashboard: https://example.com/dashboard",
		`<a href="https://example.com/dashboard">Open dashboard</a>`,
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected markdown link rendering to contain %q", token)
		}
	}
}

func TestComposeDraftRendersMarkdownBulletListsIntoHTML(t *testing.T) {
	raw, _, err := ComposeDraft(schema.DraftMessage{
		From: &schema.Address{
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject: "Checklist",
		BodyMD:  "## Next steps\n\n- Confirm billing email\n- Verify sign-in settings",
	})
	if err != nil {
		t.Fatalf("expected draft compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"<ul>",
		"<li>Confirm billing email</li>",
		"<li>Verify sign-in settings</li>",
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected markdown list rendering to contain %q", token)
		}
	}
}

func TestComposeDraftRendersMarkdownOrderedListsIntoHTML(t *testing.T) {
	raw, _, err := ComposeDraft(schema.DraftMessage{
		From: &schema.Address{
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject: "Checklist",
		BodyMD:  "## Next steps\n\n1. Confirm billing email\n2. Verify sign-in settings",
	})
	if err != nil {
		t.Fatalf("expected draft compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"<ol>",
		"<li>Confirm billing email</li>",
		"<li>Verify sign-in settings</li>",
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected markdown ordered list rendering to contain %q", token)
		}
	}
}

func TestComposeDraftRendersMarkdownBlockquotesIntoHTML(t *testing.T) {
	raw, _, err := ComposeDraft(schema.DraftMessage{
		From: &schema.Address{
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject: "Status",
		BodyMD:  "## Status\n\n> Billing has been verified.\n> No further action is needed.",
	})
	if err != nil {
		t.Fatalf("expected draft compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"<blockquote>",
		"<p>Billing has been verified.</p>",
		"<p>No further action is needed.</p>",
		"</blockquote>",
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected markdown blockquote rendering to contain %q", token)
		}
	}
}

func TestComposeDraftRendersMarkdownTablesIntoHTML(t *testing.T) {
	raw, _, err := ComposeDraft(schema.DraftMessage{
		From: &schema.Address{
			Address: "support@nono.im",
		},
		To: []schema.Address{
			{Address: "user@example.com"},
		},
		Subject: "Summary",
		BodyMD: "## Billing summary\n\n| Item | Status |\n| --- | --- |\n| Invoice #123 | Paid |\n| Plan | Pro |",
	})
	if err != nil {
		t.Fatalf("expected draft compose to succeed: %v", err)
	}

	mime := string(raw)
	for _, token := range []string{
		"<table>",
		"<thead>",
		"<th>Item</th>",
		"<th>Status</th>",
		"<td>Invoice #123</td>",
		"<td>Paid</td>",
		"<td>Plan</td>",
		"<td>Pro</td>",
		"</table>",
	} {
		if !strings.Contains(mime, token) {
			t.Fatalf("expected markdown table rendering to contain %q", token)
		}
	}
}

func TestComposeMessageIDDerivesDomainFromSenderAndAddsEntropy(t *testing.T) {
	raw1, id1, err := ComposeDraft(schema.DraftMessage{
		From:     &schema.Address{Address: "hello@Example.COM"},
		To:       []schema.Address{{Address: "user@example.org"}},
		Subject:  "One",
		BodyText: "First",
	})
	if err != nil {
		t.Fatalf("expected compose to succeed: %v", err)
	}
	_, id2, err := ComposeDraft(schema.DraftMessage{
		From:     &schema.Address{Address: "hello@Example.COM"},
		To:       []schema.Address{{Address: "user@example.org"}},
		Subject:  "Two",
		BodyText: "Second",
	})
	if err != nil {
		t.Fatalf("expected second compose to succeed: %v", err)
	}

	if !strings.HasPrefix(id1, "<") || !strings.HasSuffix(id1, "@example.com>") {
		t.Fatalf("expected Message-ID to use sender domain @example.com, got %q", id1)
	}
	if id1 == id2 {
		t.Fatalf("expected distinct Message-IDs, got duplicate %q", id1)
	}
	if !strings.Contains(string(raw1), "Message-ID: "+id1) {
		t.Fatalf("expected MIME to contain generated Message-ID %q", id1)
	}

	// Fallback to mailcli.local when From is absent.
	_, fallbackID, err := ComposeDraft(schema.DraftMessage{
		To:       []schema.Address{{Address: "user@example.org"}},
		Subject:  "No From",
		BodyText: "Body",
	})
	if err != nil {
		t.Fatalf("expected compose without From to succeed: %v", err)
	}
	if !strings.HasSuffix(fallbackID, "@mailcli.local>") {
		t.Fatalf("expected fallback domain @mailcli.local, got %q", fallbackID)
	}

	// Preserve explicit custom Message-ID header.
	_, customID, err := ComposeReply(schema.ReplyDraft{
		From:     &schema.Address{Address: "hello@example.com"},
		To:       []schema.Address{{Address: "user@example.org"}},
		Subject:  "Custom",
		BodyText: "Body",
		Headers:  map[string]string{"Message-ID": "<pinned-123@example.com>"},
	})
	if err != nil {
		t.Fatalf("expected compose with custom Message-ID to succeed: %v", err)
	}
	if customID != "<pinned-123@example.com>" {
		t.Fatalf("expected pinned Message-ID, got %q", customID)
	}
}
