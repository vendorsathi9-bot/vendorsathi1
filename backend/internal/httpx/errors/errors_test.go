package errors

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteAPIError(t *testing.T) {
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	Write(w, r, New(http.StatusForbidden, CodeForbidden, "nope"))
	if w.Code != http.StatusForbidden {
		t.Fatalf("status: %d", w.Code)
	}
}
