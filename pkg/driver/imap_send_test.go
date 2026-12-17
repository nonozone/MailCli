package driver

import (
	"context"
	"testing"

	"github.com/nonozone/MailCli/internal/config"
)

func TestIMAPDriverSendRawUsesSMTPSettings(t *testing.T) {
	restore := smtpSendFunc
	t.Cleanup(func() {
		smtpSendFunc = restore
	})

	account := config.AccountConfig{
		Name:         "work",
		Driver:       "imap",
		Host:         "imap.example.com",
		Port:         993,
		Username:     "imap-user@example.com",
		Password:     "imap-secret",
		TLS:          true,
		Mailbox:      "INBOX",
		SMTPHost:     "smtp.example.com",
		SMTPPort:     587,
		SMTPUsername: "smtp-user@example.com",
		SMTPPassword: "smtp-secret",
	}

	drv, err := newIMAPDriver(account)
	if err != nil {
		t.Fatalf("expected imap driver to build: %v", err)
	}

	var called bool
	smtpSendFunc = func(cfg smtpConfig, from string, to []string, raw []byte) error {
		called = true
		if cfg.host != "smtp.example.com" || cfg.port != 587 {
			t.Fatalf("expected smtp settings from config")
		}
		if from != "support@nono.im" {
			t.Fatalf("expected from address from message")
		}
		if len(to) != 1 || to[0] != "user@example.com" {
			t.Fatalf("expected recipient extracted from message")
		}
		return nil
	}

	raw := []byte("From: support@nono.im\r\nTo: user@example.com\r\nSubject: Hello\r\n\r\nBody")
	if err := drv.SendRaw(context.Background(), raw); err != nil {
		t.Fatalf("expected send raw to succeed: %v", err)
	}
	if !called {
		t.Fatalf("expected smtp sender to be called")
	}
}

func TestIMAPDriverSendRawFailsWithoutSMTPSettings(t *testing.T) {
	account := config.AccountConfig{
		Name:     "work",
		Driver:   "imap",
		Host:     "imap.example.com",
		Port:     993,
		Username: "imap-user@example.com",
		Password: "imap-secret",
		TLS:      true,
	}

	drv, err := newIMAPDriver(account)
	if err != nil {
		t.Fatalf("expected imap driver to build: %v", err)
	}

	raw := []byte("From: support@nono.im\r\nTo: user@example.com\r\nSubject: Hello\r\n\r\nBody")
	if err := drv.SendRaw(context.Background(), raw); err == nil {
		t.Fatalf("expected send raw to fail without smtp settings")
	}
}

func TestIMAPDriverSendRawStripsBccHeaderButKeepsEnvelopeRecipients(t *testing.T) {
	restore := smtpSendFunc
	t.Cleanup(func() {
		smtpSendFunc = restore
	})

	account := config.AccountConfig{
		Name:         "work",
		Driver:       "imap",
		Host:         "imap.example.com",
		Port:         993,
		Username:     "imap-user@example.com",
		Password:     "imap-secret",
		TLS:          true,
		SMTPHost:     "smtp.example.com",
		SMTPPort:     587,
		SMTPUsername: "smtp-user@example.com",
		SMTPPassword: "smtp-secret",
	}

	drv, err := newIMAPDriver(account)
	if err != nil {
		t.Fatalf("expected imap driver to build: %v", err)
	}

	var (
		gotTo  []string
		gotRaw string
	)
	smtpSendFunc = func(cfg smtpConfig, from string, to []string, raw []byte) error {
		gotTo = append([]string(nil), to...)
		gotRaw = string(raw)
		return nil
	}

	raw := []byte(
		"From: support@nono.im\r\n" +
			"To: alice@example.com\r\n" +
			"Cc: bob@example.com\r\n" +
			"Bcc: secret1@example.com,\r\n" +
			" secret2@example.com\r\n" +
			"Subject: Hello\r\n" +
			"\r\n" +
			"Body mentioning Bcc: should stay intact.",
	)
	if err := drv.SendRaw(context.Background(), raw); err != nil {
		t.Fatalf("expected send raw to succeed: %v", err)
	}

	if len(gotTo) != 4 {
		t.Fatalf("expected 4 envelope recipients (To+Cc+2 Bcc), got %v", gotTo)
	}
	if gotTo[2] != "secret1@example.com" || gotTo[3] != "secret2@example.com" {
		t.Fatalf("expected Bcc recipients in SMTP envelope, got %v", gotTo)
	}
	if gotRaw == "" {
		t.Fatalf("expected raw payload passed to SMTP")
	}
	headerPart := gotRaw[:len(gotRaw)-len("Body mentioning Bcc: should stay intact.")]
	if headerPart == "" {
		t.Fatalf("expected non-empty headers")
	}
	for _, forbidden := range []string{"Bcc:", "secret1@example.com", "secret2@example.com"} {
		if containsString(headerPart, forbidden) {
			t.Fatalf("expected SMTP headers to strip %q, got:\n%s", forbidden, headerPart)
		}
	}
	if !containsString(gotRaw, "Body mentioning Bcc: should stay intact.") {
		t.Fatalf("expected body text to be preserved verbatim, got:\n%s", gotRaw)
	}
}

func containsString(haystack, needle string) bool {
	for i := 0; i+len(needle) <= len(haystack); i++ {
		if haystack[i:i+len(needle)] == needle {
			return true
		}
	}
	return false
}
