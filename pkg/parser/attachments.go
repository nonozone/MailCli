package parser

import (
	"fmt"
	"mime"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jhillyerd/enmime"
	"github.com/nonozone/MailCli/pkg/schema"
)

// ExtractedAttachment pairs inbound attachment metadata with its decoded bytes.
type ExtractedAttachment struct {
	Meta    schema.InboundAttachment
	Content []byte
}

// ExtractAttachments parses raw MIME bytes and returns all attachments (including
// inline parts) along with their decoded content.
func ExtractAttachments(raw []byte) ([]ExtractedAttachment, error) {
	env, err := readEnvelope(raw)
	if err != nil {
		return nil, err
	}

	parts := collectAttachmentParts(env)
	out := make([]ExtractedAttachment, 0, len(parts))
	for _, part := range parts {
		disposition := strings.ToLower(strings.TrimSpace(part.Disposition))
		contentID := strings.Trim(strings.TrimSpace(part.ContentID), "<>")
		contentCopy := append([]byte(nil), part.Content...)
		out = append(out, ExtractedAttachment{
			Meta: schema.InboundAttachment{
				PartID:      strings.TrimSpace(part.PartID),
				Filename:    strings.TrimSpace(part.FileName),
				ContentType: strings.ToLower(strings.TrimSpace(part.ContentType)),
				SizeBytes:   int64(len(contentCopy)),
				Disposition: disposition,
				ContentID:   contentID,
				Inline:      disposition == "inline" || (disposition == "" && contentID != ""),
			},
			Content: contentCopy,
		})
	}
	return out, nil
}

// SaveAttachments extracts all attachments from raw MIME bytes and writes them
// safely into dir, returning the saved file paths.
func SaveAttachments(raw []byte, dir string) ([]string, error) {
	targetDir := strings.TrimSpace(dir)
	if targetDir == "" {
		return nil, fmt.Errorf("attachment output directory is required")
	}

	items, err := ExtractAttachments(raw)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, nil
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, fmt.Errorf("create attachment directory: %w", err)
	}

	used := make(map[string]int, len(items))
	saved := make([]string, 0, len(items))
	for idx, item := range items {
		base := sanitizeAttachmentFilename(item.Meta.Filename, item.Meta.ContentType, idx+1)
		destName := uniqueFilename(base, used)
		destPath := filepath.Join(targetDir, destName)
		if err := os.WriteFile(destPath, item.Content, 0o644); err != nil {
			return saved, fmt.Errorf("write attachment %s: %w", destPath, err)
		}
		saved = append(saved, destPath)
	}
	return saved, nil
}

func collectAttachmentParts(env *enmime.Envelope) []*enmime.Part {
	if env == nil {
		return nil
	}
	parts := make([]*enmime.Part, 0, len(env.Attachments)+len(env.Inlines)+len(env.OtherParts))
	seen := map[*enmime.Part]struct{}{}
	for _, group := range [][]*enmime.Part{env.Attachments, env.Inlines, env.OtherParts} {
		for _, part := range group {
			if part == nil {
				continue
			}
			if _, ok := seen[part]; ok {
				continue
			}
			seen[part] = struct{}{}
			parts = append(parts, part)
		}
	}
	sort.SliceStable(parts, func(i, j int) bool {
		return parts[i].PartID < parts[j].PartID
	})
	return parts
}

func sanitizeAttachmentFilename(rawName, contentType string, index int) string {
	// Normalize Windows and POSIX path separators before taking Base to prevent traversal.
	normalized := strings.ReplaceAll(strings.TrimSpace(rawName), "\\", "/")
	name := filepath.Base(normalized)
	name = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 || r == '/' || r == '\\' {
			return -1
		}
		return r
	}, name)
	name = strings.TrimSpace(name)

	if name == "" || name == "." || name == ".." {
		ext := ""
		if exts, err := mime.ExtensionsByType(contentType); err == nil && len(exts) > 0 {
			ext = exts[0]
		}
		name = fmt.Sprintf("attachment-%d%s", index, ext)
	}
	return name
}

func uniqueFilename(base string, used map[string]int) string {
	lower := strings.ToLower(base)
	count := used[lower]
	used[lower] = count + 1
	if count == 0 {
		return base
	}
	ext := filepath.Ext(base)
	stem := strings.TrimSuffix(base, ext)
	return fmt.Sprintf("%s-%d%s", stem, count+1, ext)
}
