# VendorSaathi — Supplied Asset Mapping

This document is generated from `assets-manifest.json`, which is derived from the
actual files in `product_images/`. It is the maintainability manifest required by
`IMAGE.md` §8.4 and `DEMO_DATA_v2.1.md` §17. Do not hand-edit the data table;
regenerate the manifest when owner-supplied assets change.

## Storage classes

| Asset class | Bucket | Object key prefix | Access | Purpose |
| --- | --- | --- | --- | --- |
| `hero` | `product-images` (public) | `supplied/hero/` | Public read | Landing/marketing artwork; the preserved landing page keeps its own bundling. |
| `category` | `product-images` (public) | `supplied/category/` | Public read | Admin-managed category tiles. |
| `product` | `product-images` (public) | `supplied/product/` | Public read | Catalogue product images; one image per product. |
| `vendor` | `product-images` (public) | `supplied/vendor/` | Public read | Demo storefront presentation only. |
| `illustration` | `product-images` (public) | `supplied/illustration/` | Public read | UX state artwork. |

Agent licence documents are **private** and never appear in this manifest. They use
the separate `agent-licences-private` bucket with keys under `agent-licences/` and
are only accessible through an authorised short-lived download flow. The runtime URL
resolver refuses to build a public URL for any key outside the public prefixes
`products/` and `supplied/`.

Vendor-uploaded product images use server-issued keys under `products/<vendor-id>/`;
supplied assets use the distinct `supplied/` prefix so demo seeding cannot overwrite
a vendor upload.

## Upload pipeline

`go run ./cmd/assetsync` (from `backend/`) validates every manifest entry against the
source file (exact filename, WebP signature, decoded dimensions, byte size and
SHA-256 checksum), uploads to the configured public product bucket with an idempotent
overwrite, and upserts `storage_assets` metadata in PostgreSQL. It exits before any
network or database write when Supabase URL, service-role key or product bucket is
missing. `--dry-run` runs validation only and never needs credentials.

## Asset inventory

40 supplied assets; schema version 1.

| Filename | Class | Dimensions | Bytes | SHA-256 | Object key | Mapping |
| --- | --- | --- | --- | --- | --- | --- |
| `category-dairy.webp` | `category` | 1024×1024 | 30380 | `be9899fc1de124a4…` | `supplied/category/category-dairy.webp` | Admin-managed global category / customer category browse: dairy |
| `category-essentials.webp` | `category` | 1024×1024 | 33744 | `bf63321510f29b6d…` | `supplied/category/category-essentials.webp` | Admin-managed global category / customer category browse: essentials |
| `category-fruits.webp` | `category` | 1024×1024 | 53368 | `5d4cd9287f8f74dc…` | `supplied/category/category-fruits.webp` | Admin-managed global category / customer category browse: fruits |
| `category-grains.webp` | `category` | 1024×1024 | 111920 | `49583af435ac25f1…` | `supplied/category/category-grains.webp` | Admin-managed global category / customer category browse: grains |
| `category-snacks.webp` | `category` | 1024×1024 | 83414 | `71d0be02176d7444…` | `supplied/category/category-snacks.webp` | Admin-managed global category / customer category browse: snacks |
| `category-vegetables.webp` | `category` | 1024×1024 | 66676 | `fb1ba77469809828…` | `supplied/category/category-vegetables.webp` | Admin-managed global category / customer category browse: vegetables |
| `hero-delivery.webp` | `hero` | 1920×1080 | 286292 | `3764f0b495d10f53…` | `supplied/hero/hero-delivery.webp` | development/landing (preserved public entry point) |
| `hero-fresh-produce.webp` | `hero` | 1920×1080 | 480446 | `f38a8c7be6a0b135…` | `supplied/hero/hero-fresh-produce.webp` | development/landing (preserved public entry point) |
| `hero-local-market.webp` | `hero` | 1920×1080 | 322194 | `0dea207d48be7820…` | `supplied/hero/hero-local-market.webp` | development/landing (preserved public entry point) |
| `hero-shopkeeper.webp` | `hero` | 1920×1080 | 354636 | `caa1791589a396df…` | `supplied/hero/hero-shopkeeper.webp` | development/landing (preserved public entry point) |
| `illustration-empty-cart.webp` | `illustration` | 1024×1024 | 22956 | `01eaf36f3fa98979…` | `supplied/illustration/illustration-empty-cart.webp` | Customer/vendor neutral empty, error or guidance state |
| `illustration-network-error.webp` | `illustration` | 1024×1024 | 22918 | `335cd43547bc04a3…` | `supplied/illustration/illustration-network-error.webp` | Customer/vendor neutral empty, error or guidance state |
| `illustration-no-orders.webp` | `illustration` | 1024×1024 | 13532 | `0539e67a2d063f5e…` | `supplied/illustration/illustration-no-orders.webp` | Customer/vendor neutral empty, error or guidance state |
| `illustration-no-results.webp` | `illustration` | 1024×1024 | 13066 | `22e413f83f2c4e89…` | `supplied/illustration/illustration-no-results.webp` | Customer/vendor neutral empty, error or guidance state |
| `illustration-pending-review.webp` | `illustration` | 1024×1024 | 14224 | `4de1f5da0b76378e…` | `supplied/illustration/illustration-pending-review.webp` | Customer/vendor neutral empty, error or guidance state |
| `illustration-voice-assistant.webp` | `illustration` | 1024×1024 | 21560 | `96015bbe89fea4ba…` | `supplied/illustration/illustration-voice-assistant.webp` | Customer/vendor neutral empty, error or guidance state |
| `product-apple.webp` | `product` | 1024×1024 | 37734 | `3fe435ebe976bd68…` | `supplied/product/product-apple.webp` | Seeded product row (image_key) / customer catalogue UI: product-apple |
| `product-banana.webp` | `product` | 1024×1024 | 30704 | `60c369861f550c2a…` | `supplied/product/product-banana.webp` | Seeded product row (image_key) / customer catalogue UI: product-banana |
| `product-biscuits.webp` | `product` | 1024×1024 | 94312 | `a120c78d0a827c6d…` | `supplied/product/product-biscuits.webp` | Seeded product row (image_key) / customer catalogue UI: product-biscuits |
| `product-carrot.webp` | `product` | 1024×1024 | 70304 | `e907b0f9c845bc0d…` | `supplied/product/product-carrot.webp` | Seeded product row (image_key) / customer catalogue UI: product-carrot |
| `product-curd.webp` | `product` | 1024×1024 | 32748 | `156d0d212f6eb658…` | `supplied/product/product-curd.webp` | Seeded product row (image_key) / customer catalogue UI: product-curd |
| `product-detergent.webp` | `product` | 1024×1024 | 20366 | `2674c135ce3ea847…` | `supplied/product/product-detergent.webp` | Seeded product row (image_key) / customer catalogue UI: product-detergent |
| `product-mango.webp` | `product` | 1024×1024 | 38892 | `c505bf1fc43417fe…` | `supplied/product/product-mango.webp` | Seeded product row (image_key) / customer catalogue UI: product-mango |
| `product-milk.webp` | `product` | 1024×1024 | 12542 | `9877bc931dafa830…` | `supplied/product/product-milk.webp` | Seeded product row (image_key) / customer catalogue UI: product-milk |
| `product-namkeen.webp` | `product` | 1024×1024 | 66740 | `813ed93817ac30fc…` | `supplied/product/product-namkeen.webp` | Seeded product row (image_key) / customer catalogue UI: product-namkeen |
| `product-okra.webp` | `product` | 1024×1024 | 70800 | `aed62fcdcb795b5c…` | `supplied/product/product-okra.webp` | Seeded product row (image_key) / customer catalogue UI: product-okra |
| `product-onion.webp` | `product` | 1024×1024 | 45982 | `36640cf777669f38…` | `supplied/product/product-onion.webp` | Seeded product row (image_key) / customer catalogue UI: product-onion |
| `product-orange.webp` | `product` | 1024×1024 | 40116 | `cc0cf70c13ebd4f9…` | `supplied/product/product-orange.webp` | Seeded product row (image_key) / customer catalogue UI: product-orange |
| `product-paneer.webp` | `product` | 1024×1024 | 32890 | `17edbd356b02c53e…` | `supplied/product/product-paneer.webp` | Seeded product row (image_key) / customer catalogue UI: product-paneer |
| `product-potato.webp` | `product` | 1024×1024 | 28722 | `58bdfb9f89b03049…` | `supplied/product/product-potato.webp` | Seeded product row (image_key) / customer catalogue UI: product-potato |
| `product-rice.webp` | `product` | 1024×1024 | 68908 | `b00178bb68bd02c5…` | `supplied/product/product-rice.webp` | Seeded product row (image_key) / customer catalogue UI: product-rice |
| `product-soap.webp` | `product` | 1024×1024 | 17266 | `83bd7aececde453c…` | `supplied/product/product-soap.webp` | Seeded product row (image_key) / customer catalogue UI: product-soap |
| `product-spinach.webp` | `product` | 1024×1024 | 55382 | `6792dde84a55596d…` | `supplied/product/product-spinach.webp` | Seeded product row (image_key) / customer catalogue UI: product-spinach |
| `product-tomato.webp` | `product` | 1024×1024 | 33184 | `16bb86b3025924fa…` | `supplied/product/product-tomato.webp` | Seeded product row (image_key) / customer catalogue UI: product-tomato |
| `product-toor-dal.webp` | `product` | 1024×1024 | 37058 | `7ab43b0dfe7a8da1…` | `supplied/product/product-toor-dal.webp` | Seeded product row (image_key) / customer catalogue UI: product-toor dal |
| `product-wheat-flour.webp` | `product` | 1024×1024 | 76926 | `894995e416c75c81…` | `supplied/product/product-wheat-flour.webp` | Seeded product row (image_key) / customer catalogue UI: product-wheat flour |
| `vendor-dairy-shop.webp` | `vendor` | 1500×1000 | 190220 | `d35f249ec4757452…` | `supplied/vendor/vendor-dairy-shop.webp` | Demo vendor storefront only; not an onboarding upload field |
| `vendor-fresh-market.webp` | `vendor` | 1500×1000 | 299370 | `1439a08f1d937d6e…` | `supplied/vendor/vendor-fresh-market.webp` | Demo vendor storefront only; not an onboarding upload field |
| `vendor-general-store.webp` | `vendor` | 1500×1000 | 368548 | `61d6d1a27e8017a0…` | `supplied/vendor/vendor-general-store.webp` | Demo vendor storefront only; not an onboarding upload field |
| `vendor-kirana-store.webp` | `vendor` | 1500×1000 | 295034 | `1db85b077bb0c10d…` | `supplied/vendor/vendor-kirana-store.webp` | Demo vendor storefront only; not an onboarding upload field |

Full checksums are in `assets-manifest.json`.
