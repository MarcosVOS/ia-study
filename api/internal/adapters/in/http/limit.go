package http

import (
	"context"
	"math"
	"net"
	nethttp "net/http"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// RNF-27: 20 client-error reports per minute per IP, burst 20.
const (
	clientErrorRate  = rate.Limit(20.0 / 60.0)
	clientErrorBurst = 20
	maxTrackedIPs    = 10000
)

// ipLimiter is a token bucket per client IP, in memory. The IP is the connection's
// remote address: X-Forwarded-For is not trusted until the hosting is decided.
type ipLimiter struct {
	mu      sync.Mutex
	limit   rate.Limit
	burst   int
	buckets map[string]*rate.Limiter
}

func newIPLimiter(limit rate.Limit, burst int) *ipLimiter {
	return &ipLimiter{limit: limit, burst: burst, buckets: map[string]*rate.Limiter{}}
}

// allow reports whether ip may make a request now and, if not, how long to wait.
func (l *ipLimiter) allow(ip string) (bool, time.Duration) {
	l.mu.Lock()
	defer l.mu.Unlock()
	b, ok := l.buckets[ip]
	if !ok {
		if len(l.buckets) >= maxTrackedIPs {
			l.buckets = map[string]*rate.Limiter{} // dropping full buckets only forgives
		}
		b = rate.NewLimiter(l.limit, l.burst)
		l.buckets[ip] = b
	}
	r := b.Reserve()
	if d := r.Delay(); d > 0 {
		r.Cancel()
		return false, d
	}
	return true, 0
}

func clientIP(r *nethttp.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}

// limitClientErrors answers 429 too_many_attempts with Retry-After above the limit.
func limitClientErrors(l *ipLimiter) StrictMiddlewareFunc {
	return func(next StrictHandlerFunc, operationID string) StrictHandlerFunc {
		if operationID != "ReportClientError" {
			return next
		}
		return func(ctx context.Context, w nethttp.ResponseWriter, r *nethttp.Request, req any) (any, error) {
			ok, wait := l.allow(clientIP(r))
			if ok {
				return next(ctx, w, r, req)
			}
			seconds := int(math.Ceil(wait.Seconds()))
			return ReportClientError429ApplicationProblemPlusJSONResponse{
				Body:    newProblem(ctx, TooManyAttempts, "", nil),
				Headers: ReportClientError429ResponseHeaders{RetryAfter: &seconds},
			}, nil
		}
	}
}
