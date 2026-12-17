package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveAttachmentsExtractsFilesAndSanitizesNames(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "testdata", "emails", "mime_attachment.eml"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}

	outDir := filepath.Join(t.TempDir(), "attachments")
	saved, err := SaveAttachments(raw, outDir)
	if err != nil {
		t.Fatalf("SaveAttachments failed: %v", err)
	}
	if len(saved) != 1 {
		t.Fatalf("expected 1 saved attachment, got %v", saved)
	}
	info, err := os.Stat(saved[0])
	if err != nil {
		t.Fatalf("expected saved file to exist: %v", err)
	}
	if info.Size() == 0 {
		t.Fatalf("expected non-empty attachment file")
	}

	// Verify traversal sanitization and duplicate collision handling.
	if got := sanitizeAttachmentFilename("../../etc/passwd", "text/plain", 1); got != "passwd" {
		t.Fatalf("expected sanitized basename 'passwd', got %q", got)
	}
	if got := sanitizeAttachmentFilename(`..\secret\report.pdf`, "application/pdf", 1); got != "report.pdf" {
		t.Fatalf("expected sanitized basename 'report.pdf', got %q", got)
	}
	used := map[string]int{}
	if first := uniqueFilename("note.txt", used); first != "note.txt" {
		t.Fatalf("unexpected first name %q", first)
	}
	if second := uniqueFilename("note.txt", used); second != "note-2.txt" {
		t.Fatalf("unexpected second name %q", second)
	}
}
