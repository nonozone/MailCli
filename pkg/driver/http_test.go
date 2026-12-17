package driver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/nonozone/MailCli/internal/config"
	"github.com/nonozone/MailCli/pkg/driver/drivertest"
	"github.com/nonozone/MailCli/pkg/schema"
)

func TestHTTPDriverContractSuite(t *testing.T) {
	const sampleID = "msg-1@example.com"
	sampleRaw := []byte("From: sender@example.com\r\nTo: user@example.com\r\nSubject: Hello HTTP\r\nMessage-ID: <msg-1@example.com>\r\nDate: Wed, 26 Mar 2026 11:00:00 +0800\r\nContent-Type: text/plain; charset=UTF-8\r\n\r\nHello from HTTP driver.")

	var (
		mu       sync.Mutex
		sentRaw  []byte
		gotAuth  string
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		gotAuth = r.Header.Get("Authorization")
		mu.Unlock()

		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/messages":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode([]schema.MessageMetaSummary{
				{
					ID:      sampleID,
					From:    "sender@example.com",
					Subject: "Hello HTTP",
					Date:    "2026-03-26T03:00:00Z",
				},
			})
		case r.Method == http.MethodGet && r.URL.Path == "/messages/"+sampleID+"/raw":
			w.Header().Set("Content-Type", "message/rfc822")
			_, _ = w.Write(sampleRaw)
		case r.Method == http.MethodPost && r.URL.Path == "/messages/raw":
			body, _ := io.ReadAll(r.Body)
			mu.Lock()
			sentRaw = body
			mu.Unlock()
			w.WriteHeader(http.StatusAccepted)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	newDrv := func(t *testing.T) drivertest.Driver {
		t.Helper()
		drv, err := NewFromAccount(config.AccountConfig{
			Name:    "relay",
			Driver:  "http",
			BaseURL: srv.URL,
			Mailbox: "INBOX",
			Headers: map[string]string{
				"Authorization": "Bearer secret-token",
			},
		})
		if err != nil {
			t.Fatalf("expected http driver to initialize: %v", err)
		}
		return drv
	}

	drivertest.RunContractSuite(t, drivertest.Harness{
		NewDriver:      newDrv,
		MissingFetchID: "missing-id",
		NotFoundError:  ErrMessageNotFound,
		SendRaw:        sampleRaw,
		AssertList: func(t *testing.T, got []schema.MessageMetaSummary) {
			if len(got) != 1 || got[0].ID != sampleID {
				t.Fatalf("unexpected list result: %+v", got)
			}
		},
		AssertFetchRaw: func(t *testing.T, listed schema.MessageMetaSummary, raw []byte) {
			if string(raw) != string(sampleRaw) {
				t.Fatalf("unexpected raw bytes: %q", string(raw))
			}
		},
		AssertAfterSend: func(t *testing.T, drv drivertest.Driver) {
			mu.Lock()
			defer mu.Unlock()
			if string(sentRaw) != string(sampleRaw) {
				t.Fatalf("expected sent raw MIME to match, got %q", string(sentRaw))
			}
			if gotAuth != "Bearer secret-token" {
				t.Fatalf("expected Authorization header to be forwarded, got %q", gotAuth)
			}
		},
	})
}

func TestHTTPDriverListEnvelopeAndQueryParameters(t *testing.T) {
	var gotQuery string
	var gotCFID string
	var gotCFSecret string

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotQuery = r.URL.RawQuery
		gotCFID = r.Header.Get("CF-Access-Client-Id")
		gotCFSecret = r.Header.Get("CF-Access-Client-Secret")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"messages":[{"id":"m1","from":"a@b.com","subject":"Subj","date":"2026-03-26T00:00:00Z"}]}`))
	}))
	t.Cleanup(srv.Close)

	drv, err := newHTTPDriver(config.AccountConfig{
		Name:    "relay",
		Driver:  "http",
		BaseURL: srv.URL + "/",
		Mailbox: "INBOX",
		Headers: map[string]string{
			"CF-Access-Client-Id":     "id-123",
			"CF-Access-Client-Secret": "sec-456",
		},
	})
	if err != nil {
		t.Fatalf("expected driver init to succeed: %v", err)
	}

	items, err := drv.List(context.Background(), schema.SearchQuery{
		Mailbox: "Sent",
		Limit:   25,
		Since:   "2026-03-01T00:00:00Z",
		Before:  "2026-03-31T00:00:00Z",
	})
	if err != nil {
		t.Fatalf("expected List to succeed: %v", err)
	}
	if len(items) != 1 || items[0].ID != "m1" {
		t.Fatalf("unexpected items: %+v", items)
	}
	for _, want := range []string{"mailbox=Sent", "limit=25", "since=2026-03-01T00%3A00%3A00Z", "before=2026-03-31T00%3A00%3A00Z"} {
		if !strings.Contains(gotQuery, want) {
			t.Fatalf("expected query %q to contain %q", gotQuery, want)
		}
	}
	if gotCFID != "id-123" || gotCFSecret != "sec-456" {
		t.Fatalf("expected custom CF-Access headers to be sent, got id=%q secret=%q", gotCFID, gotCFSecret)
	}
}

func TestHTTPDriverWriterOperations(t *testing.T) {
	var (
		deletedPath string
		movedDest   string
		markedRead  *bool
	)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodDelete && r.URL.Path == "/messages/m1":
			deletedPath = r.URL.Path + "?" + r.URL.RawQuery
			w.WriteHeader(http.StatusNoContent)
		case r.Method == http.MethodPost && r.URL.Path == "/messages/m1/move":
			var body struct {
				Mailbox string `json:"mailbox"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			movedDest = body.Mailbox
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPost && r.URL.Path == "/messages/m1/read":
			var body struct {
				Read bool `json:"read"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			markedRead = &body.Read
			w.WriteHeader(http.StatusOK)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	drv, err := newHTTPDriver(config.AccountConfig{
		Name:    "relay",
		Driver:  "http",
		BaseURL: srv.URL,
		Mailbox: "INBOX",
	})
	if err != nil {
		t.Fatal(err)
	}

	writer, ok := drv.(Writer)
	if !ok {
		t.Fatalf("expected httpDriver to implement Writer")
	}

	if err := writer.Delete(context.Background(), "m1"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	if deletedPath != "/messages/m1?mailbox=INBOX" {
		t.Fatalf("unexpected delete path: %q", deletedPath)
	}

	if err := writer.Move(context.Background(), "m1", "Archive"); err != nil {
		t.Fatalf("Move failed: %v", err)
	}
	if movedDest != "Archive" {
		t.Fatalf("expected move destination Archive, got %q", movedDest)
	}

	if err := writer.MarkRead(context.Background(), "m1", true); err != nil {
		t.Fatalf("MarkRead failed: %v", err)
	}
	if markedRead == nil || !*markedRead {
		t.Fatalf("expected markedRead=true, got %v", markedRead)
	}
}

func TestHTTPDriverMapsAuthAndConfigErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "invalid token", http.StatusUnauthorized)
	}))
	t.Cleanup(srv.Close)

	drv, err := newHTTPDriver(config.AccountConfig{
		Name:    "relay",
		Driver:  "http",
		BaseURL: srv.URL,
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = drv.List(context.Background(), schema.SearchQuery{})
	if !errors.Is(err, ErrAuthFailed) {
		t.Fatalf("expected ErrAuthFailed on 401, got %v", err)
	}

	if _, err := newHTTPDriver(config.AccountConfig{Name: "bad", Driver: "http"}); !errors.Is(err, ErrDriverConfigInvalid) {
		t.Fatalf("expected ErrDriverConfigInvalid for missing base_url, got %v", err)
	}
	if _, err := newHTTPDriver(config.AccountConfig{Name: "bad", Driver: "http", BaseURL: "ftp://example.com"}); !errors.Is(err, ErrDriverConfigInvalid) {
		t.Fatalf("expected ErrDriverConfigInvalid for non-http scheme, got %v", err)
	}
	if _, err := newHTTPDriver(config.AccountConfig{Name: "bad", Driver: "http", BaseURL: srv.URL, Timeout: "not-a-duration"}); !errors.Is(err, ErrDriverConfigInvalid) {
		t.Fatalf("expected ErrDriverConfigInvalid for bad timeout, got %v", err)
	}
}
