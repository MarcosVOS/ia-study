package http

import (
	"math"
	"net"
	nethttp "net/http"
	"strconv"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

// RNF-27: 20 client-error reports per minute per IP, burst 20.
const (
	clientErrorRate  = rate.Limit(20.0 / 60.0)
	clientErrorBurst = 20
	maxTrackedIPs    = 10000
	// The field limits count characters (openapi.yaml): 13,000 characters, each at most
	// 12 bytes in JSON (a \u surrogate pair), is ~156 KB. Anything larger is malformed.
	maxClientErrorBody = 160 << 10
)

// ipLimiter is a token bucket per client IP, in memory. The IP is the connection's
// remote address: X-Forwarded-For is not trusted until the hosting is decided.
type ipLimiter struct {
	mu      sync.Mutex
	limit   rate.Limit
	burst   int
	buckets map[string]*rate.Limiter
	now     func() time.Time
}

func newIPLimiter(limit rate.Limit, burst int) *ipLimiter {
	return &ipLimiter{limit: limit, burst: burst, buckets: map[string]*rate.Limiter{}, now: time.Now}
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
	now := l.now()
	r := b.ReserveN(now, 1)
	if d := r.DelayFrom(now); d > 0 {
		r.CancelAt(now)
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

// limitClientErrors answers 429 too_many_attempts with Retry-After above the limit,
// before the body is read, and caps the body size of POST /api/client_errors.
func limitClientErrors(l *ipLimiter) MiddlewareFunc {
	return func(next nethttp.Handler) nethttp.Handler {
		return nethttp.HandlerFunc(func(w nethttp.ResponseWriter, r *nethttp.Request) {
			if r.Pattern != "POST /api/client_errors" {
				next.ServeHTTP(w, r)
				return
			}
			if ok, wait := l.allow(clientIP(r)); !ok {
				w.Header().Set("Retry-After", retryAfter(wait))
				writeProblem(w, r, newProblem(r.Context(), TooManyAttempts, "", nil))
				return
			}
			r.Body = nethttp.MaxBytesReader(w, r.Body, maxClientErrorBody)
			next.ServeHTTP(w, r)
		})
	}
}

// retryAfter rounds the wait up to whole seconds, so a client never retries early.
func retryAfter(wait time.Duration) string {
	return strconv.Itoa(int(math.Ceil(wait.Seconds())))
}
