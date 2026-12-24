// Package proxy implements the provider-agnostic reverse proxy that intercepts
// LLM inference traffic, forwards it upstream over HTTPS, tees the streamed
// response to meter token usage without buffering the body, and emits a
// structured telemetry Event once the response completes.
package proxy

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httputil"
	"strings"
	"sync/atomic"
	"time"

	"github.com/Fraser-Isbester/inferenced/internal/identity"
	"github.com/Fraser-Isbester/inferenced/internal/logx"
	"github.com/Fraser-Isbester/inferenced/internal/pricing"
	"github.com/Fraser-Isbester/inferenced/internal/provider"
	"github.com/Fraser-Isbester/inferenced/internal/telemetry"
)

// ctxKey is a private context key type so the Director can stash per-request
// state for ModifyResponse without colliding with other packages' keys.
type ctxKey int

const (
	// eventKey stores the partially populated *telemetry.Event.
	eventKey ctxKey = iota
	// providerKey stores the detected provider.Provider.
	providerKey
	// startKey stores the request start time.Time.
	startKey
)

// reqCounter is a per-process monotonic counter used to mint request IDs.
var reqCounter atomic.Uint64

// Options carries per-deployment attribution overrides. A non-empty DeveloperID
// replaces the anonymized credential hash; Team is attached to every event.
type Options struct {
	DeveloperID string
	Team        string
	// Pricing resolves per-model cost from the layered price sheets. When nil,
	// or when it cannot price a model, the provider's built-in Price is used.
	Pricing *pricing.Resolver
}

// New returns a reverse proxy that detects the target provider, forwards the
// request upstream (scheme per provider), and tees the response body so token
// usage and cost can be metered and emitted to sink. The returned value is an
// *httputil.ReverseProxy so tests may override its Transport.
func New(reg *provider.Registry, sink telemetry.Sink, opts Options) *httputil.ReverseProxy {
	rp := &httputil.ReverseProxy{}

	// FlushInterval -1 flushes writes to the client immediately, which is
	// required for low-latency Server-Sent Events streaming.
	rp.FlushInterval = -1
	rp.Transport = &http.Transport{ForceAttemptHTTP2: true}

	// priceOf prefers the layered price resolver and falls back to the
	// provider's built-in price when the resolver has no entry for the model.
	// Uncached input and output are priced in one built-in call; cached input,
	// when there is any, at the built-in input rate times the standard cache
	// multipliers, as a sheet without cache rates does.
	priceOf := func(p provider.Provider, model string, t pricing.Tokens) float64 {
		if opts.Pricing != nil {
			if cost, ok := opts.Pricing.Price(p.Name(), model, t); ok {
				return cost
			}
		}
		cached := t.CacheRead + t.CacheWrite
		cost := p.Price(model, max(t.Input-cached, 0), t.Output)
		if cached > 0 {
			in := pricing.Price{InputPer1M: p.Price(model, 1_000_000, 0)}
			cost += in.Cost(pricing.Tokens{Input: cached, CacheRead: t.CacheRead, CacheWrite: t.CacheWrite})
		}
		return cost
	}

	rp.Rewrite = func(pr *httputil.ProxyRequest) {
		out := pr.Out
		p, ok := reg.Detect(pr.In)
		if !ok {
			// Undetected traffic is rejected up front by Gate (see below), so this
			// branch is defensive only. Do NOT rewrite the outbound to
			// https://<our-own-host>: that made the proxy TLS-dial its own plaintext
			// listener ("tls: first record does not look like a TLS handshake").
			// Leaving out.URL untouched makes any stray call fail fast and cleanly
			// rather than looping back on the gateway.
			return
		}

		host := provider.UpstreamHostFor(p, pr.In)
		out.URL.Scheme = p.UpstreamScheme()
		out.URL.Host = host
		// Set both so the upstream sees the correct Host header.
		out.Host = host

		// Strip the client's Accept-Encoding. When the inbound request carries
		// it, Go's Transport forwards it verbatim and does NOT auto-decompress
		// the response, so the tee'd observer copy would be gzip/br bytes the SSE
		// parser cannot read — yielding OutputTokens=0. Removing it lets the
		// Transport advertise gzip and transparently decompress, so the observer
		// (and the client) see plain text. Bandwidth is irrelevant on localhost.
		// A SigV4-signed request (Bedrock) that signed the header keeps it, since
		// removing a signed header fails the signature.
		if !sigV4Signs(out.Header, "accept-encoding") {
			out.Header.Del("Accept-Encoding")
		}
		// Rewrite drops inbound X-Forwarded-* headers; restore any the client
		// signed, or the signature fails.
		for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Forwarded-Proto"} {
			if v, ok := pr.In.Header[h]; ok && sigV4Signs(out.Header, strings.ToLower(h)) {
				out.Header[h] = v
			}
		}

		// Read and restore the body so ParseRequest can inspect it while the
		// forwarded request still carries a replayable body.
		var body []byte
		if out.Body != nil {
			b, err := io.ReadAll(out.Body)
			_ = out.Body.Close()
			body = b // keep whatever was read, even on a partial read
			if err != nil {
				// Surface the read failure rather than silently forwarding a
				// truncated/empty inference request.
				fmt.Printf("[WARN]     --> request body read error: %v\n", err)
			}
		}
		out.Body = io.NopCloser(bytes.NewReader(body))
		out.GetBody = func() (io.ReadCloser, error) {
			return io.NopCloser(bytes.NewReader(body)), nil
		}
		out.ContentLength = int64(len(body))

		info := p.ParseRequest(out, body)

		cred := provider.CredentialFor(p, out)
		devID := opts.DeveloperID
		if devID == "" {
			devID = identity.DeveloperID(cred)
		}
		reqID := fmt.Sprintf("%d", reqCounter.Add(1))
		start := time.Now()

		// Capture W3C trace context for correlation only (never trusted for
		// usage/cost). Empty when the client propagates no traceparent.
		traceID, spanID, _ := telemetry.ParseTraceparent(pr.In.Header.Get("traceparent"))

		// Serialize the extracted request metadata blob (bounded coding-agent
		// signals) for the ledger. Empty when nothing was captured or on error.
		var metadataJSON string
		if len(info.Metadata) > 0 {
			if b, err := json.Marshal(info.Metadata); err == nil {
				metadataJSON = string(b)
			}
		}

		ev := &telemetry.Event{
			RequestID:       reqID,
			TimestampUnixMs: start.UnixMilli(),
			Provider:        p.Name(),
			DeveloperID:     devID,
			Team:            opts.Team,
			OSUser:          identity.OSUser(),
			Client:          identity.Client(pr.In),
			Method:          out.Method,
			Path:            out.URL.Path,
			Model:           info.Model,
			Stream:          info.Stream,
			InputTokens:     info.ApproxInputTokens,
			TraceID:         traceID,
			SpanID:          spanID,
			Metadata:        metadataJSON,
			Artifacts:       info.Artifacts,
		}

		logx.Request(reqID, out.Method, out.URL.Path, p.Name(), info.Model, devID, logx.Redact(cred))

		ctx := out.Context()
		ctx = context.WithValue(ctx, eventKey, ev)
		ctx = context.WithValue(ctx, providerKey, p)
		ctx = context.WithValue(ctx, startKey, start)
		pr.Out = out.WithContext(ctx)
	}

	rp.ModifyResponse = func(resp *http.Response) error {
		ev, ok := resp.Request.Context().Value(eventKey).(*telemetry.Event)
		if !ok || ev == nil {
			return nil
		}
		p, ok := resp.Request.Context().Value(providerKey).(provider.Provider)
		if !ok || p == nil {
			return nil
		}
		start, _ := resp.Request.Context().Value(startKey).(time.Time)

		ev.Status = resp.StatusCode
		logx.StreamStart(ev.RequestID)

		parser := provider.StreamParserFor(p, resp.Request, resp.Header.Get("Content-Type"))

		// io.Pipe is unbuffered: the observer goroutine below must continuously
		// drain pr or writes to pw (driven by the client read path via TeeReader)
		// will block, stalling the client. Keep parser.Write cheap.
		pr, pw := io.Pipe()
		model := ev.Model

		go func() {
			// Drain the tee'd bytes into the parser. io.Copy returns when the
			// writer closes pw (normal EOF) or the pipe is broken.
			_, _ = io.Copy(parser, observed(pr, resp.Header.Get("Content-Encoding")))
			// Drain whatever a failed decode left, or the client stalls on pw.
			_, _ = io.Copy(io.Discard, pr)

			u := parser.Finish()
			// Prefer the parser's authoritative input count; otherwise keep the
			// Director's request-body estimate (already on ev.InputTokens). This
			// matters for e.g. OpenAI streams sent without stream_options.include_usage,
			// where the parser reports InputTokens=0 but a usable estimate exists.
			if u.InputTokens > 0 {
				ev.InputTokens = u.InputTokens
			} else {
				ev.TokensApproximated = true
			}
			ev.OutputTokens = u.OutputTokens
			if u.Approximated {
				ev.TokensApproximated = true
			}
			// Only successful responses are billable. Non-2xx attempts (e.g. a 429
			// rate-limit or a 4xx error) are still recorded for observability but
			// contribute $0, so retries and failures never inflate enforced spend.
			if ev.Status >= 200 && ev.Status < 300 {
				ev.CostUSD = priceOf(p, model, pricing.Tokens{
					Input:      ev.InputTokens,
					Output:     ev.OutputTokens,
					CacheRead:  u.CacheReadTokens,
					CacheWrite: u.CacheWriteTokens,
				})
			}
			ev.DurationMs = time.Since(start).Milliseconds()
			sink.Emit(*ev)

			// Release any pending writer; further reads see EOF.
			_ = pr.Close()
		}()

		resp.Body = &teeBody{
			r:      io.TeeReader(resp.Body, pw),
			upBody: resp.Body,
			pw:     pw,
		}
		return nil
	}

	rp.ErrorHandler = func(w http.ResponseWriter, req *http.Request, err error) {
		fmt.Printf("[ERROR]    <-- upstream error: %v\n", err)
		// Upstream transport failures never reach ModifyResponse, so meter the
		// failed request here instead of losing it. Only one of ErrorHandler or
		// ModifyResponse runs per request, so this stays exactly-once.
		if ev, ok := req.Context().Value(eventKey).(*telemetry.Event); ok && ev != nil {
			ev.Status = http.StatusBadGateway
			if start, ok := req.Context().Value(startKey).(time.Time); ok {
				ev.DurationMs = time.Since(start).Milliseconds()
			}
			// A failed upstream transport is never billable: record the attempt at
			// 502 with $0 cost.
			ev.CostUSD = 0
			ev.TokensApproximated = true
			sink.Emit(*ev)
		}
		w.WriteHeader(http.StatusBadGateway)
	}

	return rp
}

// Gate returns a middleware that rejects requests no provider recognizes,
// before they reach the proxy. Without it, undetected traffic falls through to
// a best-effort passthrough that (in env-override mode, where the inbound Host
// is the gateway itself) would make the proxy dial its own plaintext listener
// over TLS. There is no real upstream to forward such traffic to, so it fails
// fast with a clear 404 and logs the route so detection can be broadened later.
func Gate(reg *provider.Registry) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, ok := reg.Detect(r); !ok {
				host := r.Host
				if host == "" && r.URL != nil {
					host = r.URL.Host
				}
				fmt.Printf("[SKIP]     --> undetected: %s %s host=%s\n", r.Method, r.URL.Path, host)
				body, _ := json.Marshal(map[string]string{
					"error": "inferenced: no provider matched this request; is the client pointed at the right base URL?",
				})
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write(body)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// teeBody wraps the upstream response body. Reads pass through an io.TeeReader
// so every byte delivered to the client is also mirrored to the observer pipe.
// Close closes BOTH the upstream body and the pipe writer, which is essential:
// closing pw unblocks the observer goroutine and lets it see EOF, so an early
// client disconnect (ReverseProxy closes resp.Body) cannot leak the goroutine
// or hang.
type teeBody struct {
	r      io.Reader
	upBody io.ReadCloser
	pw     *io.PipeWriter
}

// Read reads from the tee'd stream, mirroring bytes to the observer pipe.
func (t *teeBody) Read(p []byte) (int, error) {
	return t.r.Read(p)
}

// Close closes both the upstream body and the pipe writer so the observer
// goroutine unblocks and emits exactly once.
func (t *teeBody) Close() error {
	err := t.upBody.Close()
	// Closing the writer signals EOF to the observer's io.Copy(parser, pr).
	_ = t.pw.Close()
	return err
}

// observed returns the observer's view of the response body. The Transport
// decompresses only when it chose the encoding itself; a client-signed
// Accept-Encoding (Bedrock) stays, so a gzip body arrives here compressed and
// is decoded for the parser alone, leaving the client's bytes untouched.
func observed(r io.Reader, contentEncoding string) io.Reader {
	if !strings.EqualFold(strings.TrimSpace(contentEncoding), "gzip") {
		return r
	}
	zr, err := gzip.NewReader(r)
	if err != nil {
		return r
	}
	return zr
}

// sigV4Signs reports whether h carries an AWS SigV4 Authorization whose
// SignedHeaders list includes name (lower-case).
func sigV4Signs(h http.Header, name string) bool {
	auth := h.Get("Authorization")
	if !strings.HasPrefix(auth, "AWS4-HMAC-SHA256 ") {
		return false
	}
	for _, part := range strings.Split(auth[len("AWS4-HMAC-SHA256 "):], ",") {
		list, ok := strings.CutPrefix(strings.TrimSpace(part), "SignedHeaders=")
		if !ok {
			continue
		}
		for _, hdr := range strings.Split(list, ";") {
			if hdr == name {
				return true
			}
		}
	}
	return false
}
