package middleware

import (
	"log/slog"
	"net/http"

	httpxerrors "github.com/vendorsaathi/vendorsaathi/backend/internal/httpx/errors"
)

func Recover(logger *slog.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				if logger != nil {
					logger.Error("panic recovered", "panic", rec)
				}
				httpxerrors.Write(w, r, httpxerrors.New(http.StatusInternalServerError, httpxerrors.CodeServiceUnavailable, "Internal server error."))
			}
		}()
		next.ServeHTTP(w, r)
	})
}
