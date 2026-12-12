package enrichment

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestWithOSVQueriesHandlerInProcess(t *testing.T) {
	var gotPath, gotBody string
	api := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		gotPath, gotBody = r.Method+" "+r.URL.Path, string(body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = io.WriteString(w, `{"vulns":[{"id":"GHSA-35jh-r3h4-6jhm","summary":"Command injection in lodash",`+
			`"affected":[{"package":{"ecosystem":"npm","name":"lodash"},"ranges":[{"type":"SEMVER","events":[{"introduced":"0"},{"fixed":"4.17.21"}]}]}]}]}`)
	})
	svc := New(slog.New(slog.NewTextHandler(io.Discard, nil)), WithOSV(api))

	vulns, err := svc.CheckVulnerabilities(context.Background(), "npm", "lodash", "4.17.20")
	if err != nil {
		t.Fatalf("CheckVulnerabilities: %v", err)
	}
	if len(vulns) != 1 || vulns[0].ID != "GHSA-35jh-r3h4-6jhm" {
		t.Errorf("vulns = %+v, want the handler's GHSA-35jh-r3h4-6jhm", vulns)
	}
	if gotPath != "POST /query" || !strings.Contains(gotBody, `"lodash"`) {
		t.Errorf("handler got %q with %q, want POST /query for lodash", gotPath, gotBody)
	}
}

func TestWithOSVPassesOnStatus(t *testing.T) {
	api := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "failed to fetch from upstream", http.StatusBadGateway)
	})
	svc := New(slog.New(slog.NewTextHandler(io.Discard, nil)), WithOSV(api))
	_, err := svc.CheckVulnerabilities(context.Background(), "npm", "lodash", "4.17.20")
	if err == nil || !strings.Contains(err.Error(), "502") {
		t.Errorf("err = %v, want the handler's 502", err)
	}
}

func TestHandlerTransport(t *testing.T) {
	transport := handlerTransport{handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Before", "1")
		w.WriteHeader(http.StatusTeapot)
		w.Header().Set("X-After", "1")
		_, _ = io.WriteString(w, r.URL.RequestURI())
	})}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://in-process/a?b=c", nil)
	if err != nil {
		t.Fatal(err)
	}
	resp, err := transport.RoundTrip(req)
	if err != nil {
		t.Fatalf("RoundTrip: %v", err)
	}
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusTeapot || string(body) != "/a?b=c" || resp.ContentLength != int64(len(body)) {
		t.Errorf("response = %d %q (length %d), want 418 with the request URI", resp.StatusCode, body, resp.ContentLength)
	}
	if resp.Header.Get("X-Before") != "1" || resp.Header.Get("X-After") != "" {
		t.Errorf("headers = %v, want only those set before WriteHeader", resp.Header)
	}
	if resp.Request != req {
		t.Error("response does not refer to the request")
	}
}

func TestHandlerTransportAbortedResponse(t *testing.T) {
	transport := handlerTransport{handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, "partial")
		panic(http.ErrAbortHandler)
	})}
	req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, "http://in-process/", nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := transport.RoundTrip(req); !errors.Is(err, errHandlerAborted) {
		t.Errorf("err = %v, want errHandlerAborted", err)
	}
}

// A lookup in the handler may go on after the request ends, to store what it
// fetched. The caller's deadline still ends the request.
func TestHandlerTransportReturnsWhenRequestEnds(t *testing.T) {
	release := make(chan struct{})
	finished := make(chan struct{})
	transport := handlerTransport{handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		defer close(finished)
		<-release
		_, _ = io.WriteString(w, "late")
	})}
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://in-process/query", strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	resp, err := transport.RoundTrip(req)
	if !errors.Is(err, context.DeadlineExceeded) || resp != nil {
		t.Errorf("RoundTrip = %v, %v, want context.DeadlineExceeded", resp, err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("RoundTrip returned after %v, want at the deadline", elapsed)
	}
	close(release)
	<-finished
}

// A panic after the request ended has no caller to reach. It is logged
// rather than lost or taken out on the process.
func TestHandlerTransportLogsPanicAfterRequestEnds(t *testing.T) {
	var logs syncBuffer
	release := make(chan struct{})
	transport := handlerTransport{
		handler: http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
			<-release
			panic("broken handler")
		}),
		logger: slog.New(slog.NewTextHandler(&logs, nil)),
	}
	ctx, cancel := context.WithCancel(context.Background())
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://in-process/vulns/X", nil)
	if err != nil {
		t.Fatal(err)
	}
	cancel()
	if _, err := transport.RoundTrip(req); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	close(release)
	deadline := time.Now().Add(5 * time.Second)
	for !strings.Contains(logs.String(), "broken handler") {
		if time.Now().After(deadline) {
			t.Fatalf("panic not logged; log = %q", logs.String())
		}
		time.Sleep(time.Millisecond)
	}
}

type syncBuffer struct {
	mu  sync.Mutex
	buf strings.Builder
}

func (b *syncBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *syncBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}
