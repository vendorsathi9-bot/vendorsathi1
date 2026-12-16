package storageurls

import "testing"

func TestPublicProductImageURL(t *testing.T) {
	r := New("https://example.supabase.co", "product-images")
	got := r.PublicProductImageURL("products/11111111-1111-1111-1111-111111111111/abc.webp")
	want := "https://example.storage.supabase.co/storage/v1/object/public/product-images/products/11111111-1111-1111-1111-111111111111/abc.webp"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
	got = r.PublicProductImageURL("supplied/product/product-apple.webp")
	if got == "" {
		t.Fatal("supplied asset key should resolve")
	}
	// rest/v1 project URL should normalize to storage host.
	r2 := New("https://example.supabase.co/rest/v1/", "product-images")
	if got2 := r2.PublicProductImageURL("supplied/product/product-apple.webp"); got2 != want[:len("https://example.storage.supabase.co/storage/v1/object/public/product-images/")]+"supplied/product/product-apple.webp" {
		t.Fatalf("normalized rest/v1 url mismatch: %q", got2)
	}
}

func TestPublicURLRejectsPrivateAndUnsafeKeys(t *testing.T) {
	r := New("https://example.supabase.co", "product-images")
	unsafe := []string{
		"agent-licences/11111111-1111-1111-1111-111111111111/licence.pdf",
		"../../etc/passwd",
		"products/11111111-1111-1111-1111-111111111111/../../private.pdf",
		"products/11111111-1111-1111-1111-111111111111/%2e%2e/x.webp",
		"products/11111111-1111-1111-1111-111111111111/C:\\secret.png",
		"/products/11111111-1111-1111-1111-111111111111/x.png",
		"https://example.test/x.png",
		"client-filename.png",
		"supplied/unknown/asset.webp",
	}
	for _, key := range unsafe {
		if got := r.PublicProductImageURL(key); got != "" {
			t.Errorf("unsafe key resolved: %q -> %q", key, got)
		}
	}
	if !IsPrivateKey("agent-licences/11111111-1111-1111-1111-111111111111/licence.pdf") {
		t.Fatal("private licence prefix not recognised")
	}
	if IsPrivateKey("products/11111111-1111-1111-1111-111111111111/x.webp") {
		t.Fatal("public key classified as private")
	}
}

func TestResolverIsFailClosed(t *testing.T) {
	cases := []*Resolver{
		nil,
		{},
		{BaseURL: "https://example.supabase.co"},
		{ProductBucket: "product-images"},
		{BaseURL: "https://example.supabase.co", ProductBucket: "Bad/Bucket"},
	}
	for _, r := range cases {
		if got := r.PublicProductImageURL("supplied/product/product-apple.webp"); got != "" {
			t.Errorf("unconfigured resolver returned %q", got)
		}
	}
}
