package enrichment

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"runtime/debug"
)

// errHandlerAborted is returned for a request whose handler aborted the
// response, as net/http's server would have closed the connection.
var errHandlerAborted = errors.New("handler aborted the response")

// handlerTransport answers requests with handler, in this process. The
// response is buffered whole before it is returned.
type handlerTransport struct {
	handler http.Handler
	logger  *slog.Logger
}

// RoundTrip runs the handler for req and returns its response. It returns
// when req's context ends, as a client of a remote server would, without
// waiting for the handler: a lookup there may go on detached from the
// request to store what it fetched, bounded only by the proxy's own HTTP
// timeout.
func (t handlerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	in := req.Clone(req.Context())
	if in.Body == nil {
		in.Body = http.NoBody
	}
	in.RequestURI = in.URL.RequestURI()
	w := &responseBuffer{header: make(http.Header)}
	// done hands over the handler's panic, nil when it returned. left is
	// closed when RoundTrip has returned without it, so that a panic after
	// that is logged rather than lost.
	done := make(chan any)
	left := make(chan struct{})
	go func() {
		defer func() {
			recovered := recover()
			select {
			case done <- recovered:
			case <-left:
				if recovered != nil && recovered != http.ErrAbortHandler { //nolint:errorlint // sentinel compared as net/http does
					t.logger.Error("in-process handler panicked after its request ended",
						"url", req.URL.String(), "panic", recovered, "stack", string(debug.Stack()))
				}
			}
		}()
		if req.Body != nil {
			defer func() { _ = req.Body.Close() }()
		}
		t.handler.ServeHTTP(w, in)
	}()
	select {
	case recovered := <-done:
		if recovered == nil {
			return w.response(req), nil
		}
		if recovered != http.ErrAbortHandler { //nolint:errorlint // sentinel compared as net/http does
			panic(recovered)
		}
		return nil, errHandlerAborted
	case <-req.Context().Done():
		close(left)
		return nil, req.Context().Err()
	}
}

// responseBuffer is the http.ResponseWriter handlerTransport hands its
// handler.
type responseBuffer struct {
	header http.Header
	// sent is header as it was when the status was written.
	sent   http.Header
	status int
	body   bytes.Buffer
}

func (b *responseBuffer) Header() http.Header { return b.header }

func (b *responseBuffer) WriteHeader(status int) {
	if b.status != 0 {
		return
	}
	b.status = status
	b.sent = b.header.Clone()
}

func (b *responseBuffer) Write(p []byte) (int, error) {
	b.WriteHeader(http.StatusOK)
	return b.body.Write(p)
}

func (b *responseBuffer) response(req *http.Request) *http.Response {
	b.WriteHeader(http.StatusOK)
	return &http.Response{
		Status:        fmt.Sprintf("%d %s", b.status, http.StatusText(b.status)),
		StatusCode:    b.status,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        b.sent,
		Body:          io.NopCloser(bytes.NewReader(b.body.Bytes())),
		ContentLength: int64(b.body.Len()),
		Request:       req,
	}
}
