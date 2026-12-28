//go:build !wasip1

package sdk

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// defaultDoer is OTel-instrumented: every SDK request becomes a client span
// and carries W3C traceparent so the callee continues the trace. Callers who
// pass WithHTTPClient or WithDoer opt out (wrap theirs to keep spans).
// Requests are built with NewRequestWithContext, so spans parent under the
// caller's active span.
func defaultDoer() Doer {
	return &http.Client{Transport: otelhttp.NewTransport(http.DefaultTransport)}
}

// WithHTTPClient overrides the *http.Client used for all requests. Useful
// for embedded use with custom transports, mTLS, hooks, etc.
//
// It is absent from wasip1 builds: a guest cannot open sockets, and naming
// *http.Client there would link the transport, HTTP/2 and TLS into every
// function bundle (about 6 MB). Guests use WithDoer.
func WithHTTPClient(h *http.Client) Option {
	return func(c *config) {
		if h != nil {
			c.httpClient = h
		}
	}
}
