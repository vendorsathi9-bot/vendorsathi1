# VendorSaathi — Asset Mapping (Phase 0 / PLAN-0003)

**Audit time:** 2026-11-30T00:26:29+05:30 (IST)
**Source folder:** repository-root `product_images/` (plural). `IMAGE.md`'s singular `product_image/` path is stale; do not rename or move the actual folder.
**Method:** `find product_images -type f`, `file`, `stat -c %s`, `sha256sum`. Intended uses are transcribed from `docs/IMAGE.md` §6. No asset was modified, renamed, deleted, optimized or uploaded.

## Scope and caveats

- 40/40 manifest assets are present: 4 hero/marketing, 6 categories, 20 product catalogue, 4 vendor storefronts, 6 UX illustrations. Total **3,996,074 bytes**; **0 duplicate SHA-256 values**; all are valid RIFF WebP, VP8 encoding.
- Dimensions match IMAGE.md §4: hero 1920×1080 (16:9), vendor storefronts 1500×1000 (3:2), all others 1024×1024 (1:1). All files are VP8 (opaque); illustrations cannot rely on an alpha channel.
- **This model cannot visually inspect images.** Intended use is inferred from official filenames plus IMAGE.md §6 only. **Human visual verification is still required** for subject accuracy, no embedded text/price/logo/watermark, cultural realism, acceptable quality and responsive crops before any asset is published.
- IMAGE.md's 40 names are proposals, not an owner-approved seed catalogue. Category and product assignments must be reconciled with actual admin-defined categories and seeded products.
- Proposed Storage keys below are **proposals only**, pending backend key convention and bucket/prefix policy approval. No object has been uploaded; every status is `Awaiting upload`.
- **Local filesystem paths are never production URLs.** Runtime clients must resolve Supabase Storage URLs (or short-lived signed URLs where required), and persisted object keys — not local paths — must be stored in PostgreSQL.
- One image per product: each `product-*.webp` maps to one distinct demo product; product variants share the parent product image. No gallery or unrelated substitute image is authorised.

## Asset manifest

| # | Filename | Group | Dimensions | Size (bytes) | SHA-256 | Intended use (IMAGE.md §6) | Proposed Supabase Storage object key | Status |
|---|---|---|---|---:|---|---|---|---|
| 1 | `hero-local-market.webp` | Hero and marketing | 1920×1080 | 322194 | `0dea207d48be78208c3102e234d4fe59ff605f6955ccddb94a46ade14f84df18` | Landing page hero, public home | `public/demo/marketing/hero-local-market.webp` | Awaiting upload |
| 2 | `hero-fresh-produce.webp` | Hero and marketing | 1920×1080 | 480446 | `f38a8c7be6a0b135d0e7814b9d069bce872a46127731881fa14ec988b38f9fd3` | Customer app home promotional panel | `public/demo/marketing/hero-fresh-produce.webp` | Awaiting upload |
| 3 | `hero-shopkeeper.webp` | Hero and marketing | 1920×1080 | 354636 | `caa1791589a396dfd6d92bfc68210fc2f367e9757dd53075ffea66c51d294c1b` | Landing page vendor-benefits section | `public/demo/marketing/hero-shopkeeper.webp` | Awaiting upload |
| 4 | `hero-delivery.webp` | Hero and marketing | 1920×1080 | 286292 | `3764f0b495d10f535185bcdad6a82e5b9108e2cde92ff8e81647df84efd467a1` | Landing page delivery/fulfilment section | `public/demo/marketing/hero-delivery.webp` | Awaiting upload |
| 5 | `category-vegetables.webp` | Categories | 1024×1024 | 66676 | `fb1ba7746980982846a5f9ad4d8d7231b1edf1ff3c57b9c14182b05557046e41` | Category tile: Vegetables | `public/demo/categories/category-vegetables.webp` | Awaiting upload |
| 6 | `category-fruits.webp` | Categories | 1024×1024 | 53368 | `5d4cd9287f8f74dcbf726491e2bfdf485b974e51f3904f658af5892516457685` | Category tile: Fruits | `public/demo/categories/category-fruits.webp` | Awaiting upload |
| 7 | `category-dairy.webp` | Categories | 1024×1024 | 30380 | `be9899fc1de124a430e2be99edd7140adf211c30130c7d1ea7738bb8a9349ccf` | Category tile: Dairy | `public/demo/categories/category-dairy.webp` | Awaiting upload |
| 8 | `category-grains.webp` | Categories | 1024×1024 | 111920 | `49583af435ac25f148b70ed194321a62bfcb6d10e24b217c33fed6bfe29b3e75` | Category tile: Grains and Pulses | `public/demo/categories/category-grains.webp` | Awaiting upload |
| 9 | `category-snacks.webp` | Categories | 1024×1024 | 83414 | `71d0be02176d74445cbbe797ae243aa8ff65388ac637121ca3ddcba3b43fb1c9` | Category tile: Snacks | `public/demo/categories/category-snacks.webp` | Awaiting upload |
| 10 | `category-essentials.webp` | Categories | 1024×1024 | 33744 | `bf63321510f29b6d27287e905ccac6aeccd7191ae1b5b8914bd4e9c84a6128d0` | Category tile: Household Essentials | `public/demo/categories/category-essentials.webp` | Awaiting upload |
| 11 | `product-tomato.webp` | Product catalogue | 1024×1024 | 33184 | `16bb86b3025924fa3affedcc2a0c9b6f8c68ef9c720a18105f8250da826649c2` | Tomato product | `public/demo/products/tomato.webp` | Awaiting upload |
| 12 | `product-potato.webp` | Product catalogue | 1024×1024 | 28722 | `58bdfb9f89b030494cfb120e9ad1cc1d6f3e349de041d68f9db2e63a24ffdfa4` | Potato product | `public/demo/products/potato.webp` | Awaiting upload |
| 13 | `product-onion.webp` | Product catalogue | 1024×1024 | 45982 | `36640cf777669f38784619763db0c244e24eb8d5713dc939be5fc3c55bcaa7da` | Onion product | `public/demo/products/onion.webp` | Awaiting upload |
| 14 | `product-carrot.webp` | Product catalogue | 1024×1024 | 70304 | `e907b0f9c845bc0d8ac26a68e704b92b5fbccc3860afb54cdf817b2595ed7556` | Carrot product | `public/demo/products/carrot.webp` | Awaiting upload |
| 15 | `product-okra.webp` | Product catalogue | 1024×1024 | 70800 | `aed62fcdcb795b5c3ced742347023a60177d29c05e291520bb20b0d82121d600` | Okra product | `public/demo/products/okra.webp` | Awaiting upload |
| 16 | `product-spinach.webp` | Product catalogue | 1024×1024 | 55382 | `6792dde84a55596dc2ea30fa66c0dfa73722334740023b803527b46c548f3bc1` | Spinach product | `public/demo/products/spinach.webp` | Awaiting upload |
| 17 | `product-banana.webp` | Product catalogue | 1024×1024 | 30704 | `60c369861f550c2a6ef9009d85993f7556cfea63b1312f2ce4a03a80e13b7630` | Banana product | `public/demo/products/banana.webp` | Awaiting upload |
| 18 | `product-apple.webp` | Product catalogue | 1024×1024 | 37734 | `3fe435ebe976bd685133820f1a065961cdc312ed683a7804087f628f5da6fc77` | Apple product | `public/demo/products/apple.webp` | Awaiting upload |
| 19 | `product-orange.webp` | Product catalogue | 1024×1024 | 40116 | `cc0cf70c13ebd4f9ca248b091a1d1d7e5dcb718f9c13f683ead27ec2883408fb` | Orange product | `public/demo/products/orange.webp` | Awaiting upload |
| 20 | `product-mango.webp` | Product catalogue | 1024×1024 | 38892 | `c505bf1fc43417fe19b63735619aa154579af583d834a84d8540375d9676028a` | Mango product | `public/demo/products/mango.webp` | Awaiting upload |
| 21 | `product-milk.webp` | Product catalogue | 1024×1024 | 12542 | `9877bc931dafa830a0aaaaf4d8e3920b8025e1f9fd9df40dcfc75e2e5c9d3975` | Milk product | `public/demo/products/milk.webp` | Awaiting upload |
| 22 | `product-paneer.webp` | Product catalogue | 1024×1024 | 32890 | `17edbd356b02c53e22bcb661a3218b16bc532b0b034bfd9b31af92a4da2d4f3d` | Paneer product | `public/demo/products/paneer.webp` | Awaiting upload |
| 23 | `product-curd.webp` | Product catalogue | 1024×1024 | 32748 | `156d0d212f6eb65884ac9c982b93454c4722aac041d6b1cdb770dd2596eafc7e` | Curd product | `public/demo/products/curd.webp` | Awaiting upload |
| 24 | `product-rice.webp` | Product catalogue | 1024×1024 | 68908 | `b00178bb68bd02c533bcb655e253072aefac8d3cd073ab09a77f85fde6ae614f` | Rice product | `public/demo/products/rice.webp` | Awaiting upload |
| 25 | `product-toor-dal.webp` | Product catalogue | 1024×1024 | 37058 | `7ab43b0dfe7a8da10f147308be2ef60f3afd306195692a3cbca98cdb3aefde74` | Toor dal product | `public/demo/products/toor-dal.webp` | Awaiting upload |
| 26 | `product-wheat-flour.webp` | Product catalogue | 1024×1024 | 76926 | `894995e416c75c8142f7285d3bbb3709f79c11ec517a5b6340bd1ee5b00dc72d` | Wheat flour product | `public/demo/products/wheat-flour.webp` | Awaiting upload |
| 27 | `product-biscuits.webp` | Product catalogue | 1024×1024 | 94312 | `a120c78d0a827c6dd5ff727004e0a10d16205bdcb499c59da85252091ad0e950` | Biscuits product | `public/demo/products/biscuits.webp` | Awaiting upload |
| 28 | `product-namkeen.webp` | Product catalogue | 1024×1024 | 66740 | `813ed93817ac30fcd17f7124d776c35d36d86f5ab6cb7cebfb775e5ebea98855` | Namkeen product | `public/demo/products/namkeen.webp` | Awaiting upload |
| 29 | `product-soap.webp` | Product catalogue | 1024×1024 | 17266 | `83bd7aececde453c375a1a2315613bc1ec7deee159bd0bffed1d26aad1ad4efe` | Soap product | `public/demo/products/soap.webp` | Awaiting upload |
| 30 | `product-detergent.webp` | Product catalogue | 1024×1024 | 20366 | `2674c135ce3ea84747d0f047f524f66ef2dd61d4df11fd851073c70edf67affd` | Detergent product | `public/demo/products/detergent.webp` | Awaiting upload |
| 31 | `vendor-kirana-store.webp` | Vendor storefronts | 1500×1000 | 295034 | `1db85b077bb0c10d3257072b0c3f1763a8c91407d24889053c9066b02bd4b9c6` | Demo vendor A cover | `public/demo/vendors/vendor-kirana-store.webp` | Awaiting upload |
| 32 | `vendor-fresh-market.webp` | Vendor storefronts | 1500×1000 | 299370 | `1439a08f1d937d6e861e81821569a797afd870d50611b53d282f28d4402ee5d2` | Demo vendor B cover | `public/demo/vendors/vendor-fresh-market.webp` | Awaiting upload |
| 33 | `vendor-dairy-shop.webp` | Vendor storefronts | 1500×1000 | 190220 | `d35f249ec47574528e8dfe7f14bafa91e847e63036511cf050b6503aaf7abcea` | Optional demo vendor C cover | `public/demo/vendors/vendor-dairy-shop.webp` | Awaiting upload |
| 34 | `vendor-general-store.webp` | Vendor storefronts | 1500×1000 | 368548 | `61d6d1a27e8017a09a4f959d1241a270e7acbf0cd466308787caeeaadc8ee408` | Optional demo vendor D cover | `public/demo/vendors/vendor-general-store.webp` | Awaiting upload |
| 35 | `illustration-empty-cart.webp` | UX illustrations | 1024×1024 | 22956 | `01eaf36f3fa98979148faf6e1143748543fc30063b0c381e8ca882bb35c5c9ea` | Customer empty cart state | `public/demo/illustrations/illustration-empty-cart.webp` | Awaiting upload |
| 36 | `illustration-no-orders.webp` | UX illustrations | 1024×1024 | 13532 | `0539e67a2d063f5e3c91dcb527fd0b5645ab08d19d8c064a169687c81fe324a0` | Customer/vendor empty orders state | `public/demo/illustrations/illustration-no-orders.webp` | Awaiting upload |
| 37 | `illustration-no-results.webp` | UX illustrations | 1024×1024 | 13066 | `22e413f83f2c4e8902d534ce6f59733fe15e9be5f1512591279e3a8b285ba929` | Search no results state | `public/demo/illustrations/illustration-no-results.webp` | Awaiting upload |
| 38 | `illustration-pending-review.webp` | UX illustrations | 1024×1024 | 14224 | `4de1f5da0b76378e7cac3af570d45e892f5e6c4f7268356bef32becf90b165db` | Vendor/agent approval pending state | `public/demo/illustrations/illustration-pending-review.webp` | Awaiting upload |
| 39 | `illustration-network-error.webp` | UX illustrations | 1024×1024 | 22918 | `335cd43547bc04a3ae3c803d6303cc305e6bc8dc428b5533075025af3de17084` | Connectivity/error state | `public/demo/illustrations/illustration-network-error.webp` | Awaiting upload |
| 40 | `illustration-voice-assistant.webp` | UX illustrations | 1024×1024 | 21560 | `96015bbe89fea4bab88dbe59545a82c5a6731d13a062baa3a86616fe9b2d1a61` | Voice assistant introduction/empty state | `public/demo/illustrations/illustration-voice-assistant.webp` | Awaiting upload |

## Next actions (not performed by this audit)

1. Owner/human visual review of all 40 assets; reject or regenerate any mismatched or text-bearing image rather than substituting an unrelated one.
2. Confirm final categories and demo product slugs; only then upload approved assets to Supabase Storage with approved public/private bucket policy.
3. Persist the chosen object key on the corresponding product/category/vendor row; serve images through Storage URLs only.
4. Add the approved no-image fallback for any missing asset and verify responsive crops, alt/accessibility text and private-document isolation.

**End of ASSET_MAPPING.md.**
