# IMAGE.md --- VendorSaathi Image Generation and Asset Integration Specification

> Version 1.0 · 29 November 2026 · Companion to PRD v2.0 and
> IMPLEMENTATION_PLAN.md

## 1. Purpose and source boundaries

This file is an **image-production brief for Gemini** and a
deterministic asset contract for OpenCode. Generate each listed image
**one at a time**, save it under the **exact filename** in the
repository-root `product_image/` folder, and use the filename when
connecting the UI. Do not generate a new logo.

**Source-backed requirements:** VendorSaathi is a local-commerce
platform; the official logo is authoritative and must not be redesigned;
the customer palette is orange `#F97316`, soft orange `#FDBA74`, cream
`#FFF7ED`, white `#FFFFFF`, charcoal `#1F2937`, muted gray `#6B7280`,
green `#16A34A`, coral `#EF4444`. The PRD requires **one image per
product**, stored in Supabase Storage. It does **not** require shop
photographs for vendor registration. Admin theme must follow the
existing landing page, and the vendor palette is deferred.

**Proposed creative/seed plan (not PRD-mandated counts):** The following
40 images are a recommended demo-ready set. Product categories and
specific product names are illustrative seed-data choices, not a
confirmed PRD catalogue. Reconcile them with admin-managed categories
and actual seeded products before publishing.

## 2. Exact image count

  Group                          Count Usage
  --------------------------- -------- ---------------------------------------------
  Hero and marketing                 4 Public marketing and customer promotions
  Categories                         6 Catalogue category cards
  Product catalogue                 20 One image per demo product
  Vendor storefronts                 4 Optional demo storefront cards
  UX illustrations                   6 Nonessential visual empty/onboarding states
  **Total newly generated**     **40** **No logo generation**

**Mandatory versus optional:** For each product actually seeded, one
product image is needed. All other counts are **design proposals**; use
the already-built landing page's existing imagery if it is suitable
instead of replacing it. The 20 product photos cover a starter demo
subset; if `DEMO_DATA.md` seeds more products, generate an additional
unique image per extra product using the same naming and visual rules.

## 3. Global visual direction

-   **Audience/context:** approachable, authentic neighborhood commerce
    in Karnataka/India; practical, trustworthy and premium without
    looking like a luxury supermarket.
-   **Photographs:** natural realistic textures, physically plausible
    produce, correct anatomy and hands, warm daylight, tidy real-world
    scenes, no obvious synthetic artifacts.
-   **Product photography:** consistent camera angle (three-quarter or
    eye-level as described), centered single product/cluster, gentle
    soft shadows, clean light warm neutral background
    (`#FFF7ED`-adjacent), item fills \~75--85% of frame; no decorative
    props that obscure what is being sold.
-   **Category images:** coherent product clusters, consistent scale and
    background, no text, clean edges, high readability at small tile
    sizes.
-   **Marketing images:** cinematic but believable, welcoming people,
    genuine Indian retail context, sufficient negative space for
    responsive text overlays. Avoid staged Western supermarkets.
-   **Illustrations:** consistent minimal vector style,
    orange/cream/charcoal accents, no embedded labels, clean outlines,
    accessible visual metaphors.
-   **Never embed UI copy, product prices, badges, ratings, vendor
    names, signboard text, brand logos, watermarks, QR codes, payment
    symbols, or personal information** in generated pixels. All dynamic
    text belongs in UI components.
-   **Logo:** use the supplied original file untouched; never ask Gemini
    to invent or reinterpret VendorSaathi's mark.
-   **People and places:** synthetic fictional subjects only; no
    recognizable real persons or real vendor identities.
-   **Accessibility:** visuals supplement---not replace---labels and
    status text; add meaningful alt text for content images and empty
    alt text for purely decorative backgrounds.

## 4. Output format and dimensions

  Type          Target ratio   Preferred master export   Delivery format
  ------------- -------------- ------------------------- --------------------
  `wide`        16:9           1920×1080                 WebP, high quality
  `landscape`   3:2            1500×1000                 WebP, high quality
  `square`      1:1            1024×1024                 WebP, high quality

Gemini may return PNG/JPEG; export/convert to WebP **without renaming
the basename** and verify actual dimensions. If a background-free
illustration is supported, preserve transparency; otherwise use
`#FFF7ED`. Keep original masters outside the app bundle if useful, but
only optimized deployment assets go into `product_image/`. Do not
upscale low-resolution outputs artificially. Avoid huge files:
indicative targets ≤350 KB per product/category, ≤650 KB per
hero/storefront, ≤200 KB per illustration, subject to acceptable
quality.

## 5. Universal Gemini prompt prefix

Use this prefix **before the per-file scene description**:

> Create exactly ONE final production-ready visual asset for a premium
> but approachable Indian local-commerce app named VendorSaathi. Use the
> following subject description faithfully. Composition must match the
> stated aspect ratio. No text, no letters, no numbers, no watermark, no
> brand names, no interface mockups, no extra panels, no collages. Keep
> the subject natural, correctly proportioned, sharp and recognizable,
> with deliberate negative space and professional lighting. Output a
> single image only.

## 6. Image-by-image production manifest

Every item below specifies its **exact filename**, subject/prompt and
intended placement. For Gemini, concatenate the universal prefix, the
row's scene description, and the requested ratio. Create files in the
listed order.

### Hero and marketing

#### 01. `hero-local-market.webp`

-   **Ratio:** `wide`.
-   **Visual prompt:** Photorealistic welcoming neighborhood Indian
    kirana shop, friendly shopkeeper behind counter, neatly arranged
    colorful fresh produce and groceries, warm morning light, authentic
    Karnataka small-town street context, clean premium commercial
    photography, clear open space on right for UI headline.
-   **Placement:** Landing page hero, public home.
-   **Save as:** `product_image/hero-local-market.webp`.

#### 02. `hero-fresh-produce.webp`

-   **Ratio:** `wide`.
-   **Visual prompt:** Photorealistic overhead arrangement of fresh
    tomatoes, leafy greens, carrots, bananas, apples, and seasonal
    vegetables in woven baskets, natural sunlight, bright fresh colors,
    tasteful premium grocery editorial photography.
-   **Placement:** Customer app home promotional panel.
-   **Save as:** `product_image/hero-fresh-produce.webp`.

#### 03. `hero-shopkeeper.webp`

-   **Ratio:** `wide`.
-   **Visual prompt:** Photorealistic Indian neighborhood grocery shop
    owner using a smartphone while standing in a well-stocked shop,
    candid friendly expression, authentic modest retail setting, warm
    documentary commercial photography.
-   **Placement:** Landing page vendor-benefits section.
-   **Save as:** `product_image/hero-shopkeeper.webp`.

#### 04. `hero-delivery.webp`

-   **Ratio:** `wide`.
-   **Visual prompt:** Photorealistic Indian local delivery rider beside
    a generic unbranded two-wheeler with a plain insulated delivery bag,
    urban Karnataka neighborhood, daytime, safe parked posture,
    authentic approachable commercial photography.
-   **Placement:** Landing page delivery/fulfilment section.
-   **Save as:** `product_image/hero-delivery.webp`.

### Categories

#### 05. `category-vegetables.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Studio still life of assorted fresh Indian
    vegetables including tomato, potato, onion, carrot, okra and leafy
    greens on pale warm neutral surface, single balanced centered
    cluster.
-   **Placement:** Category tile: Vegetables.
-   **Save as:** `product_image/category-vegetables.webp`.

#### 06. `category-fruits.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Studio still life of fresh bananas, mango,
    apples, orange, grapes and pomegranate on pale warm neutral surface,
    single centered cluster.
-   **Placement:** Category tile: Fruits.
-   **Save as:** `product_image/category-fruits.webp`.

#### 07. `category-dairy.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Studio still life of generic unbranded milk
    bottle, plain curd bowl, paneer cubes and butter on pale warm
    neutral surface, no labels.
-   **Placement:** Category tile: Dairy.
-   **Save as:** `product_image/category-dairy.webp`.

#### 08. `category-grains.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Studio still life of rice, wheat grains, lentils
    and pulses in small ceramic bowls with wooden scoop on pale warm
    neutral surface.
-   **Placement:** Category tile: Grains and Pulses.
-   **Save as:** `product_image/category-grains.webp`.

#### 09. `category-snacks.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Studio still life of generic unbranded Indian
    savory snacks, biscuits and packaged-style snacks with no readable
    labels or logos, pale warm neutral background.
-   **Placement:** Category tile: Snacks.
-   **Save as:** `product_image/category-snacks.webp`.

#### 10. `category-essentials.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Studio still life of generic unbranded household
    daily essentials such as soap, dishwashing bottle, detergent box and
    cleaning cloth, no labels, pale warm neutral background.
-   **Placement:** Category tile: Household Essentials.
-   **Save as:** `product_image/category-essentials.webp`.

### Product catalogue

#### 11. `product-tomato.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Single natural group of ripe red Indian tomatoes,
    realistic produce photography, clean pale warm neutral seamless
    background.
-   **Placement:** Tomato product.
-   **Save as:** `product_image/product-tomato.webp`.

#### 12. `product-potato.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Four clean fresh potatoes with natural texture,
    realistic produce photography, clean pale warm neutral seamless
    background.
-   **Placement:** Potato product.
-   **Save as:** `product_image/product-potato.webp`.

#### 13. `product-onion.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Three fresh red onions, one halved showing
    layers, realistic produce photography, clean pale warm neutral
    seamless background.
-   **Placement:** Onion product.
-   **Save as:** `product_image/product-onion.webp`.

#### 14. `product-carrot.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Small bundle of fresh orange carrots with green
    tops, realistic produce photography, clean pale warm neutral
    seamless background.
-   **Placement:** Carrot product.
-   **Save as:** `product_image/product-carrot.webp`.

#### 15. `product-okra.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Fresh green okra or bhindi arranged as a compact
    bunch, realistic produce photography, clean pale warm neutral
    seamless background.
-   **Placement:** Okra product.
-   **Save as:** `product_image/product-okra.webp`.

#### 16. `product-spinach.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Fresh Indian spinach leafy bunch, realistic
    produce photography, clean pale warm neutral seamless background.
-   **Placement:** Spinach product.
-   **Save as:** `product_image/product-spinach.webp`.

#### 17. `product-banana.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Single bunch of ripe yellow bananas, realistic
    produce photography, clean pale warm neutral seamless background.
-   **Placement:** Banana product.
-   **Save as:** `product_image/product-banana.webp`.

#### 18. `product-apple.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Three red apples, one sliced, realistic produce
    photography, clean pale warm neutral seamless background.
-   **Placement:** Apple product.
-   **Save as:** `product_image/product-apple.webp`.

#### 19. `product-orange.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Three ripe oranges, one halved, realistic produce
    photography, clean pale warm neutral seamless background.
-   **Placement:** Orange product.
-   **Save as:** `product_image/product-orange.webp`.

#### 20. `product-mango.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Two ripe Indian mangoes, one cut showing golden
    flesh, realistic produce photography, clean pale warm neutral
    seamless background.
-   **Placement:** Mango product.
-   **Save as:** `product_image/product-mango.webp`.

#### 21. `product-milk.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Generic unbranded transparent glass milk bottle
    and small glass of milk, clean pale warm neutral seamless
    background, realistic grocery product photography.
-   **Placement:** Milk product.
-   **Save as:** `product_image/product-milk.webp`.

#### 22. `product-paneer.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Fresh paneer cubes on a small white ceramic
    plate, clean pale warm neutral seamless background, realistic
    grocery product photography.
-   **Placement:** Paneer product.
-   **Save as:** `product_image/product-paneer.webp`.

#### 23. `product-curd.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Plain fresh white curd in an earthenware bowl
    with small spoon, clean pale warm neutral seamless background,
    realistic grocery product photography.
-   **Placement:** Curd product.
-   **Save as:** `product_image/product-curd.webp`.

#### 24. `product-rice.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Small open burlap pouch filled with uncooked
    white rice grains and a wooden scoop, clean pale warm neutral
    seamless background, realistic grocery product photography.
-   **Placement:** Rice product.
-   **Save as:** `product_image/product-rice.webp`.

#### 25. `product-toor-dal.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Small ceramic bowl of yellow split pigeon peas or
    toor dal, a few grains scattered naturally, clean pale warm neutral
    seamless background.
-   **Placement:** Toor dal product.
-   **Save as:** `product_image/product-toor-dal.webp`.

#### 26. `product-wheat-flour.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Unbranded simple paper sack open to show wheat
    flour with a small wooden scoop, clean pale warm neutral seamless
    background, realistic grocery product photography.
-   **Placement:** Wheat flour product.
-   **Save as:** `product_image/product-wheat-flour.webp`.

#### 27. `product-biscuits.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Neat stack of generic golden tea biscuits beside
    plain unbranded kraft-paper packet, clean pale warm neutral seamless
    background, realistic grocery product photography.
-   **Placement:** Biscuits product.
-   **Save as:** `product_image/product-biscuits.webp`.

#### 28. `product-namkeen.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Small bowl of traditional Indian savory namkeen
    mixture with peanuts and sev, clean pale warm neutral seamless
    background, realistic grocery product photography.
-   **Placement:** Namkeen product.
-   **Save as:** `product_image/product-namkeen.webp`.

#### 29. `product-soap.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Two generic unbranded rectangular bath soap bars
    on clean pale warm neutral seamless background, realistic product
    photography, no labels.
-   **Placement:** Soap product.
-   **Save as:** `product_image/product-soap.webp`.

#### 30. `product-detergent.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Generic unbranded neutral detergent powder pouch
    and small scoop of powder, clean pale warm neutral seamless
    background, realistic product photography, no readable text.
-   **Placement:** Detergent product.
-   **Save as:** `product_image/product-detergent.webp`.

### Vendor storefronts

#### 31. `vendor-kirana-store.webp`

-   **Ratio:** `landscape`.
-   **Visual prompt:** Photorealistic facade and open interior of a
    small independent Indian kirana grocery store, colorful everyday
    goods, tidy shelves, daytime, no readable signboards, no
    recognizable brands.
-   **Placement:** Demo vendor A cover.
-   **Save as:** `product_image/vendor-kirana-store.webp`.

#### 32. `vendor-fresh-market.webp`

-   **Ratio:** `landscape`.
-   **Visual prompt:** Photorealistic independent Indian fruit and
    vegetable market stall with colorful produce neatly displayed in
    baskets, welcoming natural daylight, no readable signboards.
-   **Placement:** Demo vendor B cover.
-   **Save as:** `product_image/vendor-fresh-market.webp`.

#### 33. `vendor-dairy-shop.webp`

-   **Ratio:** `landscape`.
-   **Visual prompt:** Photorealistic small Indian neighborhood dairy
    and provisions shop with clean counter and generic milk and dairy
    products, daylight, no readable signage.
-   **Placement:** Optional demo vendor C cover.
-   **Save as:** `product_image/vendor-dairy-shop.webp`.

#### 34. `vendor-general-store.webp`

-   **Ratio:** `landscape`.
-   **Visual prompt:** Photorealistic Indian neighborhood general store
    with household supplies and packaged groceries, clean shelving,
    inviting storefront, daylight, no readable signage.
-   **Placement:** Optional demo vendor D cover.
-   **Save as:** `product_image/vendor-general-store.webp`.

### UX illustrations

#### 35. `illustration-empty-cart.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Modern minimal friendly flat vector illustration
    of a simple empty shopping basket with tiny grocery leaves,
    restrained orange and warm cream palette, ample whitespace, no text,
    transparent-background-ready composition.
-   **Placement:** Customer empty cart state.
-   **Save as:** `product_image/illustration-empty-cart.webp`.

#### 36. `illustration-no-orders.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Modern minimal friendly flat vector illustration
    of a small receipt and grocery bag, restrained orange and warm cream
    palette, ample whitespace, no text.
-   **Placement:** Customer/vendor empty orders state.
-   **Save as:** `product_image/illustration-no-orders.webp`.

#### 37. `illustration-no-results.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Modern minimal friendly flat vector illustration
    of a magnifying glass next to a small grocery basket, restrained
    orange and warm cream palette, ample whitespace, no text.
-   **Placement:** Search no results state.
-   **Save as:** `product_image/illustration-no-results.webp`.

#### 38. `illustration-pending-review.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Modern minimal friendly flat vector illustration
    of a clipboard with a simple clock and checkmark outline, restrained
    orange and warm cream palette, ample whitespace, no text.
-   **Placement:** Vendor/agent approval pending state.
-   **Save as:** `product_image/illustration-pending-review.webp`.

#### 39. `illustration-network-error.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Modern minimal friendly flat vector illustration
    of disconnected network signal beside a grocery bag, restrained
    orange and warm cream palette, ample whitespace, no text.
-   **Placement:** Connectivity/error state.
-   **Save as:** `product_image/illustration-network-error.webp`.

#### 40. `illustration-voice-assistant.webp`

-   **Ratio:** `square`.
-   **Visual prompt:** Modern minimal friendly flat vector illustration
    of a microphone with subtle speech wave shapes and small grocery
    leaf, restrained orange and warm cream palette, ample whitespace, no
    text.
-   **Placement:** Voice assistant introduction/empty state.
-   **Save as:** `product_image/illustration-voice-assistant.webp`.

## 7. Folder and naming contract

``` text
VendorSaathi/
  development/                 # existing landing page; preserve
  product_image/               # generated source assets
    hero-local-market.webp             # Hero and marketing (plus 3 more)
    category-vegetables.webp             # Categories (plus 5 more)
    product-tomato.webp             # Product catalogue (plus 19 more)
    vendor-kirana-store.webp             # Vendor storefronts (plus 3 more)
    illustration-empty-cart.webp             # UX illustrations (plus 5 more)
  docs/IMAGE.md                # copy this specification here
```

-   Use **lowercase kebab-case** filenames and the exact `.webp`
    extension. Never use `image1.png`, `final-final.webp`, spaces, or
    arbitrary generated names.
-   The list is an asset **contract**, not a demand to place every file
    on every screen. Do not force decorative images into admin tables,
    maps, charts, or payment workflows.
-   New assets beyond this manifest follow `product-<slug>.webp`,
    `category-<slug>.webp`, `vendor-<slug>-store.webp`, or
    `illustration-<state>.webp`.
-   Avoid multiple images per product; product variants share the parent
    product image as required by PRD.
-   Use product imagery only where it represents the exact product; do
    not show `product-mango.webp` for an unrelated item.

## 8. OpenCode implementation mapping

### 8.1 Existing landing page

1.  Inspect `development/` first: identify framework, existing image
    references, styles, color tokens, component structure and build
    config.
2.  Preserve the current landing page and logo; replace an existing
    asset **only** if the owner approves or it is clearly a missing
    placeholder.
3.  Wire marketing imagery through an explicit manifest such as
    `src/assets/imageManifest.ts` using the exact names above. Adjust
    path/import strategy to actual project framework.
4.  Public landing page leads to Admin Login; admin UI uses landing page
    palette. No new admin-specific hero artwork is required.

### 8.2 Customer Flutter app

1.  Category images map to admin-managed category records **only when
    those category names actually exist**.
2.  Each seeded product maps to one distinct product image. Display
    image in product list, detail, cart summary as needed; do not create
    a gallery.
3.  Home promotional art is optional and must not add unapproved coupon,
    loyalty, weather recommendation or predictive features.
4.  Empty/error illustrations are decorative; text, button labels and
    retry actions remain real Flutter widgets.

### 8.3 Shared Vendor & Delivery Agent Flutter app

1.  Vendor role product create/edit uploads **one** image per product to
    Supabase Storage through an authorized backend flow.
2.  Display saved product image in Vendor role catalogue and order line
    items; avoid duplicating files for variants.
3.  Shopfront images are **demo presentation assets only**, not a
    mandatory vendor onboarding upload field.
4.  Agent role licence images/PDFs are private user-uploaded
    documents, **never generated demo public images**. Synthetic private
    test files can be created separately for seed data.

### 8.4 Backend, database and storage

1.  Scan `product_image/`, validate exact filenames, format, MIME,
    dimensions, sizes and image readability; report missing files.
2.  For seeded catalogue products, upload image bytes to Supabase
    Storage and persist **storage object key** in product row
    (`image_key` or equivalent schema field), not local path.
3.  Suggested public object key: `products/demo/<product-slug>.webp`;
    use the backend's approved key convention and avoid exposing
    secrets.
4.  Resolve product image URLs via the chosen authorized/public storage
    delivery mechanism; do not hardcode localhost filesystem paths into
    API responses.
5.  Seed only real matching asset names, make seeding idempotent, and
    avoid overwriting production uploads. Separate
    development/demo/production storage buckets or prefixes.
6.  For any missing asset, render a neutral fallback UI and log it; do
    not silently substitute an unrelated product photo.
7.  Maintain a mapping file `docs/ASSET_MAPPING.md` or machine-readable
    `assets-manifest.json` with filename, usage, storage key, seeded
    entity ID, status, dimensions and checksum.

Implementation status (PLAN-2.6): the repository root now contains both
`assets-manifest.json` (machine-readable checksum/dimension inventory for all
40 supplied files) and `docs/ASSET_MAPPING.md` (class, purpose, mapping and
public object key per file). The source directory actually supplied by the
owner is `product_images/` (plural); the `product_image/` path in this
document is retained only as the original naming contract and was not
renamed. `backend/cmd/assetsync -dry-run` revalidates the manifest against
the real files without credentials; publication requires configured
Supabase Storage and is otherwise fail-closed.

## 9. Changes to IMPLEMENTATION_PLAN.md (required insertion)

Insert the following tasks into the existing implementation plan. **Do
not delete or reorder established phases.**

### Phase 0 --- repository discovery and asset contract

-   [ ] Read `docs/IMAGE.md` and inspect the supplied official logo and
    `development/` landing-page assets.
-   [ ] Create `product_image/` if missing; inventory all generated
    images and compare against the 40-file manifest.
-   [ ] Add image validation script and asset mapping document; decide
    safe import strategy for Flutter and React.
-   [ ] Preserve existing landing page visuals unless replacement is
    explicitly authorized.

### Phase 2 --- vendor catalogue and storage

-   [ ] Implement one-image-per-product upload, validation,
    authorization and Supabase Storage key persistence.
-   [ ] Seed the matching product/category image mappings; validate
    missing or duplicate references.
-   [ ] Confirm product variants share the parent product image and no
    gallery is introduced.

### Phase 3 --- customer commerce

-   [ ] Wire real product image URLs into product lists, details, cart
    and checkout.
-   [ ] Add category tile art only for actual admin-defined categories;
    use hero/empty states only where they fit existing UX.
-   [ ] Test responsive crops, image loading, alt/accessibility and
    graceful fallbacks.

### Phase 7 --- admin/landing integration

-   [ ] Preserve `development/` design; integrate approved marketing
    images without breaking layout or animations.
-   [ ] Verify Admin Login remains visible from public landing page and
    dashboard remains protected.

### Phase 9 --- demo validation

-   [ ] Validate all image keys resolve in the deployed demo; check no
    broken image on all seeded screens.
-   [ ] Verify private licence documents are never public and demo reset
    does not delete production assets.
-   [ ] Compare screenshot/layout fidelity on Android devices and
    desktop; confirm no unexpected logos/text embedded in generated
    visuals.

**Phase completion gates:** Phase 0 must establish image contract; Phase
2 cannot be complete with broken seeded product images; Phase 3 cannot
be complete with missing catalogue imagery; Phase 9 requires an asset
audit.

## 10. One-by-one Gemini generation workflow

1.  Start with asset 01. Copy the universal prompt prefix and the exact
    per-image visual prompt.
2.  Generate one image; visually inspect for quality, cultural realism,
    anatomy, incorrect item, unwanted text and artifacts.
3.  Export to the specified ratio/format, save under the exact filename
    in `product_image/`.
4.  Mark it completed in the checklist below, then proceed to the next
    item. Do not rename previous assets.
5.  Once all assets exist, hand `docs/IMAGE.md`, the folder and the
    mapping list to OpenCode. OpenCode must scan real files rather than
    assume completion.

## 11. Production checklist

**Hero and marketing** - \[ \] `hero-local-market.webp` - \[ \]
`hero-fresh-produce.webp` - \[ \] `hero-shopkeeper.webp` - \[ \]
`hero-delivery.webp`

**Categories** - \[ \] `category-vegetables.webp` - \[ \]
`category-fruits.webp` - \[ \] `category-dairy.webp` - \[ \]
`category-grains.webp` - \[ \] `category-snacks.webp` - \[ \]
`category-essentials.webp`

**Product catalogue** - \[ \] `product-tomato.webp` - \[ \]
`product-potato.webp` - \[ \] `product-onion.webp` - \[ \]
`product-carrot.webp` - \[ \] `product-okra.webp` - \[ \]
`product-spinach.webp` - \[ \] `product-banana.webp` - \[ \]
`product-apple.webp` - \[ \] `product-orange.webp` - \[ \]
`product-mango.webp` - \[ \] `product-milk.webp` - \[ \]
`product-paneer.webp` - \[ \] `product-curd.webp` - \[ \]
`product-rice.webp` - \[ \] `product-toor-dal.webp` - \[ \]
`product-wheat-flour.webp` - \[ \] `product-biscuits.webp` - \[ \]
`product-namkeen.webp` - \[ \] `product-soap.webp` - \[ \]
`product-detergent.webp`

**Vendor storefronts** - \[ \] `vendor-kirana-store.webp` - \[ \]
`vendor-fresh-market.webp` - \[ \] `vendor-dairy-shop.webp` - \[ \]
`vendor-general-store.webp`

**UX illustrations** - \[ \] `illustration-empty-cart.webp` - \[ \]
`illustration-no-orders.webp` - \[ \] `illustration-no-results.webp` -
\[ \] `illustration-pending-review.webp` - \[ \]
`illustration-network-error.webp` - \[ \]
`illustration-voice-assistant.webp`

## 12. Acceptance criteria

-   Exactly **40 proposed generated assets** are accounted for, or
    missing optional assets are explicitly documented.
-   Every image matches its filename and subject, is visually consistent
    with its group, and contains no embedded brand/logo/text.
-   The official supplied VendorSaathi logo is preserved without
    regeneration.
-   Each actual seeded product has exactly one relevant image and one
    valid persisted Supabase Storage key.
-   No shop photo becomes a required vendor registration field.
-   Existing landing-page design remains functional; responsive crops
    work without hiding critical subject matter.
-   Demo asset references load via backend/storage in deployed apps;
    private agent documents stay private.
-   No prohibited or deferred product features are introduced merely to
    use imagery.

## 13. Open questions to resolve during implementation

-   Confirm final seed catalogue and categories; these image names are
    **proposals**, not owner-approved product data.
-   Confirm whether the existing landing page already contains approved
    hero photography. If yes, reuse it and mark corresponding generated
    images optional.
-   Confirm vendor app palette when supplied; do not retroactively
    recolor official logo.
-   Confirm exact admin landing page design tokens from `development/`
    rather than assuming customer orange is its admin palette.

------------------------------------------------------------------------

**Reference precedence:** PRD v2.0 controls product requirements;
supplied logo controls brand mark; existing landing page controls its
own approved design; this document controls generated asset
names/prompts only where not in conflict.
