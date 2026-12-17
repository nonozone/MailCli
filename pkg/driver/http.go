package driver

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/nonozone/MailCli/internal/config"
	"github.com/nonozone/MailCli/pkg/schema"
)

const (
	defaultHTTPTimeout    = 30 * time.Second
	maxHTTPErrorBodyBytes = 512
)

type httpDriver struct {
	baseURL string
	mailbox string
	headers map[string]string
	client  *http.Client
}

func newHTTPDriver(account config.AccountConfig) (Driver, error) {
	rawURL := strings.TrimSpace(account.BaseURL)
	if rawURL == "" {
		return nil, fmt.Errorf("%w: http account requires base_url", ErrDriverConfigInvalid)
	}
	parsed, err := url.Parse(rawURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || strings.TrimSpace(parsed.Host) == "" {
		return nil, fmt.Errorf("%w: http account base_url must be a valid http or https URL", ErrDriverConfigInvalid)
	}

	timeout := defaultHTTPTimeout
	if rawTimeout := strings.TrimSpace(account.Timeout); rawTimeout != "" {
		d, err := time.ParseDuration(rawTimeout)
		if err != nil || d <= 0 {
			return nil, fmt.Errorf("%w: invalid timeout %q", ErrDriverConfigInvalid, account.Timeout)
		}
		timeout = d
	}

	mailbox := strings.TrimSpace(account.Mailbox)
	if mailbox == "" {
		mailbox = "INBOX"
	}

	headers := make(map[string]string, len(account.Headers))
	for k, v := range account.Headers {
		key := strings.TrimSpace(k)
		if key != "" {
			headers[key] = v
		}
	}

	return &httpDriver{
		baseURL: strings.TrimRight(rawURL, "/"),
		mailbox: mailbox,
		headers: headers,
		client:  &http.Client{Timeout: timeout},
	}, nil
}

// ─── Driver interface ────────────────────────────────────────────────────────

func (d *httpDriver) List(ctx context.Context, query schema.SearchQuery) ([]schema.MessageMetaSummary, error) {
	params := url.Values{}
	mb := strings.TrimSpace(query.Mailbox)
	if mb == "" {
		mb = d.mailbox
	}
	if mb != "" {
		params.Set("mailbox", mb)
	}
	if query.Limit > 0 {
		params.Set("limit", strconv.Itoa(query.Limit))
	}
	if since := strings.TrimSpace(query.Since); since != "" {
		params.Set("since", since)
	}
	if before := strings.TrimSpace(query.Before); before != "" {
		params.Set("before", before)
	}

	endpoint := d.baseURL + "/messages"
	if encoded := params.Encode(); encoded != "" {
		endpoint += "?" + encoded
	}

	req, err := d.newRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, httpStatusError(resp, "list messages")
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read list response: %w", err)
	}

	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return []schema.MessageMetaSummary{}, nil
	}

	switch trimmed[0] {
	case '[':
		var items []schema.MessageMetaSummary
		if err := json.Unmarshal(trimmed, &items); err != nil {
			return nil, fmt.Errorf("decode list response: %w", err)
		}
		if items == nil {
			items = []schema.MessageMetaSummary{}
		}
		return items, nil
	case '{':
		var envelope struct {
			Messages []schema.MessageMetaSummary `json:"messages"`
		}
		if err := json.Unmarshal(trimmed, &envelope); err != nil {
			return nil, fmt.Errorf("decode list response: %w", err)
		}
		if envelope.Messages == nil {
			envelope.Messages = []schema.MessageMetaSummary{}
		}
		return envelope.Messages, nil
	default:
		return nil, fmt.Errorf("decode list response: unexpected JSON payload")
	}
}

func (d *httpDriver) FetchRaw(ctx context.Context, id string) ([]byte, error) {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return nil, fmt.Errorf("%w: empty message id", ErrMessageNotFound)
	}

	endpoint := d.messageEndpoint(trimmedID, "/raw")
	req, err := d.newRequest(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "message/rfc822, application/octet-stream, */*")

	resp, err := d.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, httpStatusError(resp, "fetch raw message")
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read raw message: %w", err)
	}
	return raw, nil
}

func (d *httpDriver) SendRaw(ctx context.Context, raw []byte) error {
	endpoint := d.baseURL + "/messages/raw"
	req, err := d.newRequest(ctx, http.MethodPost, endpoint, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "message/rfc822")
	req.Header.Set("Accept", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusError(resp, "send raw message")
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

// ─── Writer interface ────────────────────────────────────────────────────────

func (d *httpDriver) Delete(ctx context.Context, id string) error {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return fmt.Errorf("%w: empty message id", ErrMessageNotFound)
	}

	req, err := d.newRequest(ctx, http.MethodDelete, d.messageEndpoint(trimmedID, ""), nil)
	if err != nil {
		return err
	}

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusError(resp, "delete message")
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func (d *httpDriver) Move(ctx context.Context, id, destMailbox string) error {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return fmt.Errorf("%w: empty message id", ErrMessageNotFound)
	}

	payload, err := json.Marshal(map[string]string{"mailbox": strings.TrimSpace(destMailbox)})
	if err != nil {
		return err
	}

	req, err := d.newRequest(ctx, http.MethodPost, d.messageEndpoint(trimmedID, "/move"), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusError(resp, "move message")
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func (d *httpDriver) MarkRead(ctx context.Context, id string, read bool) error {
	trimmedID := strings.TrimSpace(id)
	if trimmedID == "" {
		return fmt.Errorf("%w: empty message id", ErrMessageNotFound)
	}

	payload, err := json.Marshal(map[string]bool{"read": read})
	if err != nil {
		return err
	}

	req, err := d.newRequest(ctx, http.MethodPost, d.messageEndpoint(trimmedID, "/read"), bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return httpStatusError(resp, "mark message read")
	}
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

// ─── HTTP helpers ────────────────────────────────────────────────────────────

func (d *httpDriver) messageEndpoint(id, suffix string) string {
	endpoint := d.baseURL + "/messages/" + url.PathEscape(id) + suffix
	if d.mailbox != "" {
		endpoint += "?mailbox=" + url.QueryEscape(d.mailbox)
	}
	return endpoint
}

func (d *httpDriver) newRequest(ctx context.Context, method, endpoint string, body io.Reader) (*http.Request, error) {
	req, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "MailCLI")
	for k, v := range d.headers {
		req.Header.Set(k, v)
	}
	return req, nil
}

func httpStatusError(resp *http.Response, action string) error {
	snippetBytes, _ := io.ReadAll(io.LimitReader(resp.Body, maxHTTPErrorBodyBytes))
	snippet := strings.TrimSpace(string(snippetBytes))

	formatErr := func(base error) error {
		if snippet != "" {
			return fmt.Errorf("%w: %s (HTTP %d): %s", base, action, resp.StatusCode, snippet)
		}
		return fmt.Errorf("%w: %s (HTTP %d)", base, action, resp.StatusCode)
	}

	switch resp.StatusCode {
	case http.StatusUnauthorized, http.StatusForbidden:
		return formatErr(ErrAuthFailed)
	case http.StatusNotFound:
		return formatErr(ErrMessageNotFound)
	default:
		if snippet != "" {
			return fmt.Errorf("http driver %s failed (HTTP %d): %s", action, resp.StatusCode, snippet)
		}
		return fmt.Errorf("http driver %s failed (HTTP %d)", action, resp.StatusCode)
	}
}
