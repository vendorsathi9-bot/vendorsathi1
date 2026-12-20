package main

import (
	"crypto/sha256"
	"encoding/hex"
	"path/filepath"
	"testing"

	"github.com/vendorsaathi/vendorsaathi/backend/internal/assets"
)

// The demo catalogue must reference the owner-supplied photographs that are
// published in the public bucket. A regression here previously made every
// customer catalogue image a small generated placeholder graphic.
func TestDemoProductSeedsUseSuppliedPhotographs(t *testing.T) {
	repoRoot := filepath.Join("..", "..", "..")
	manifest, err := assets.LoadManifest(filepath.Join(repoRoot, "assets-manifest.json"))
	if err != nil {
		t.Fatalf("load manifest: %v", err)
	}
	byKey := make(map[string]assets.Asset, len(manifest.Assets))
	for _, a := range manifest.Assets {
		byKey[a.ObjectKey] = a
	}

	// Demo products with an owner-supplied photograph. The three products
	// absent from this map intentionally keep a generated placeholder.
	want := map[string]string{
		detUUID("p-tomato"):    "supplied/product/product-tomato.webp",
		detUUID("p-onion"):     "supplied/product/product-onion.webp",
		detUUID("p-banana"):    "supplied/product/product-banana.webp",
		detUUID("p-apple"):     "supplied/product/product-apple.webp",
		detUUID("p-rice"):      "supplied/product/product-rice.webp",
		detUUID("p-atta"):      "supplied/product/product-wheat-flour.webp",
		detUUID("p-milk"):      "supplied/product/product-milk.webp",
		detUUID("p-curd"):      "supplied/product/product-curd.webp",
		detUUID("p-biscuits"):  "supplied/product/product-biscuits.webp",
		detUUID("p-chips"):     "supplied/product/product-namkeen.webp",
		detUUID("p-soap"):      "supplied/product/product-soap.webp",
		detUUID("p-detergent"): "supplied/product/product-detergent.webp",
		detUUID("p-carrot"):    "supplied/product/product-carrot.webp",
		detUUID("p-dal"):       "supplied/product/product-toor-dal.webp",
		detUUID("p-mango"):     "supplied/product/product-mango.webp",
	}
	placeholders := map[string]bool{
		detUUID("p-eggs"):  true,
		detUUID("p-oil"):   true,
		detUUID("p-bread"): true,
	}

	seeds := demoProductSeeds()
	if len(seeds) != len(want)+len(placeholders) {
		t.Fatalf("got %d seeds, want %d", len(seeds), len(want)+len(placeholders))
	}
	for _, s := range seeds {
		key, ok := want[s.ID]
		if !ok {
			if !placeholders[s.ID] {
				t.Errorf("product %q has no expected image mapping", s.Name)
			}
			continue
		}
		if got := "supplied/product/" + s.ImageFile; got != key {
			t.Errorf("product %q: image file %q resolves to %q, want %q", s.Name, s.ImageFile, got, key)
			continue
		}
		asset, ok := byKey[key]
		if !ok {
			t.Errorf("product %q: object key %q is not in the asset manifest", s.Name, key)
			continue
		}
		content, err := assets.LoadAssetFile(repoRoot, manifest, asset)
		if err != nil {
			t.Errorf("product %q: load %q: %v", s.Name, asset.Filename, err)
			continue
		}
		sum := sha256.Sum256(content)
		if got := hex.EncodeToString(sum[:]); got != asset.SHA256 {
			t.Errorf("product %q: %s checksum changed", s.Name, asset.Filename)
		}
	}
}
