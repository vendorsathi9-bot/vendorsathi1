package storage

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSupabasePutUsesObjectPathAndUpsertFlag(t *testing.T) {
	var gotPath, gotUpsert string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.EscapedPath()
		gotUpsert = r.Header.Get("x-upsert")
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	s := &Supabase{BaseURL: srv.URL, ServiceKey: "test-key", Bucket: "product-images", HTTPClient: srv.Client()}
	if err := s.Put(context.Background(), "products/abc-123/x.webp", []byte("image"), "image/webp"); err != nil {
		t.Fatal(err)
	}
	if want := "/storage/v1/object/product-images/products/abc-123/x.webp"; gotPath != want {
		t.Fatalf("path %q, want %q", gotPath, want)
	}
	if gotUpsert != "false" {
		t.Fatalf("vendor upload upsert=%q, want false", gotUpsert)
	}

	if err := s.PutOverwrite(context.Background(), "supplied/product/product-apple.webp", []byte("image"), "image/webp"); err != nil {
		t.Fatal(err)
	}
	if want := "/storage/v1/object/product-images/supplied/product/product-apple.webp"; gotPath != want {
		t.Fatalf("path %q, want %q", gotPath, want)
	}
	if gotUpsert != "true" {
		t.Fatalf("asset sync upsert=%q, want true", gotUpsert)
	}
}

func TestSupabaseDisabledFailsClosed(t *testing.T) {
	s := &Supabase{}
	if s.Enabled() {
		t.Fatal("empty adapter must be disabled")
	}
	if err := s.Put(context.Background(), "products/x/y.webp", []byte("x"), "image/webp"); err == nil {
		t.Fatal("disabled Put succeeded")
	}
	if err := s.PutOverwrite(context.Background(), "supplied/product/x.webp", []byte("x"), "image/webp"); err == nil {
		t.Fatal("disabled PutOverwrite succeeded")
	}
}
