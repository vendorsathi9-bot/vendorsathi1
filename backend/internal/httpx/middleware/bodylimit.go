package middleware

import "net/http"

func BodyLimit(maxBytes int64, next http.Handler) http.Handler {
	return BodyLimitFunc(func(*http.Request) int64 { return maxBytes }, next)
}

// BodyLimitFunc allows a larger, explicitly bounded limit for file-upload
// routes without raising the limit for every JSON endpoint.
func BodyLimitFunc(limitFor func(*http.Request) int64, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		maxBytes := int64(1 << 20)
		if limitFor != nil {
			if v := limitFor(r); v > 0 {
				maxBytes = v
			}
		}
		if r.Body != nil {
			r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
		}
		next.ServeHTTP(w, r)
	})
}
