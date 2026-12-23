# VendorSaathi — Complete UI/UX Implementation Directive for OpenCode

**Purpose:** Implement the approved design and feature experience across VendorSaathi's existing applications.  
**Repository destination:** `docs/UI_IMPLEMENTATION_DIRECTIVE.md`  
**Related specifications:** `docs/PRD.md`, `docs/IMPLEMENTATION_PLAN.md`, `docs/ARCHITECTURE.md`, `docs/API_SPECIFICATION.md`, `docs/SECURITY.md`, `docs/UI_UX_IMPLEMENTATION_BLUEPRINT.md`, and `docs/IMAGE.md`.

---

## 0. Instructions to OpenCode

Read this document completely before changing code. Inspect the actual repository, current app implementations, API contracts, database schema, seeded Supabase data, generated images and existing brand assets.

This document describes the intended design. It does **not** override the PRD, API contracts, authorization rules, database schema, or owner-approved assets.

### Non-negotiable safeguards

1. Preserve all existing local work. Do not reset, overwrite, delete or regenerate working files merely to simplify implementation.
2. Preserve the existing public landing page in `development/landing/`. Inspect its framework, logo, styles, assets and layout before changing it.
3. There are exactly **two Android apps**: (a) Customer app — Flutter; (b) Vendor & Delivery Agent app — Flutter, with two server-authorized role workspaces.
4. Super Admin is a React + Vite web app. The Vendor Dashboard is inside the Vendor & Delivery Agent app, not a third app.
5. Use one shared Go backend and the configured Supabase PostgreSQL database. Apps must never connect directly to PostgreSQL.
6. Use existing authentication and server-side authorization. Never fake roles, bypass login or rely on client-side visibility as authorization.
7. Use real API data. Remove hardcoded mock arrays from implemented screens. Never fabricate products, stock, prices, ratings, orders, payments, delivery locations, metrics, weather or success states.
8. Do not invent endpoints, columns, workflow states, permissions or features. If the UI needs something unsupported, document the gap and show an honest unavailable state.
9. Do not add excluded features in Section 12.
10. Never expose secrets in frontend code, logs, screenshots, reports or this document.
11. Keep demo/test behaviour isolated. Never trigger real Razorpay charges, real SMS/email/push messages or real delivery dispatches.
12. Do not claim completion until the screen is connected to its real API and important states have been tested.

First create a screen/feature matrix with `existing`, `partial`, `missing`, `blocked` and `verified` statuses. Then implement; do not return an audit alone. Work incrementally and run relevant tests/builds after each area.

## 1. Product surfaces and visual identities

### 1.1 Customer Android app — orange

The Customer experience is warm, welcoming, shopping-focused and approachable. Use these source-backed customer tokens consistently:

| Token | Hex | Usage |
|---|---|---|
| Primary orange | `#F97316` | Main CTA, selected navigation, key actions |
| Soft orange | `#FDBA74` | Supporting accent |
| Warm cream | `#FFF7ED` | Warm page/illustration surfaces |
| White | `#FFFFFF` | Cards and primary surfaces |
| Charcoal | `#1F2937` | Main text |
| Muted gray | `#6B7280` | Secondary text |
| Success green | `#16A34A` | Confirmed success only |
| Alert coral | `#EF4444` | Error/destructive only |

Do not recolour product photography unnaturally.

### 1.2 Vendor & Delivery Agent Android app — green

This app has a distinct green identity to distinguish it from the orange Customer app. The feel is dependable, operational, efficient and productivity-focused. The owner selected a green direction in the design discussion. Before finalizing exact hex values, inspect the latest owner-approved palette/assets and current project tokens. Do not silently substitute Customer orange or the generic green palette from an older blueprint. If exact approved Vendor tokens cannot be found, use one centralized provisional green token set and flag it for owner confirmation; do not scatter guessed hex values through components.

Vendor and Agent workspaces should look related but have role-specific navigation and content.

### 1.3 Super Admin web dashboard

Follow the existing public landing page's established brand direction. Do not automatically apply the Customer orange or Vendor green palette to Admin. Keep it restrained, professional, data-dense and readable. Reuse the existing logo and typography where appropriate.

### 1.4 Public landing page

Preserve `development/landing/`, the official logo and existing design. Do not replace it with a generic template. Optional generated marketing imagery may be used only after checking the current layout. Keep the Admin Login route and protected Admin dashboard working.

## 2. Shared design system

Create centralized tokens per app. Avoid inline colour values and one-off styling.

### Typography

| Role | Mobile | Web | Weight / use |
|---|---:|---:|---|
| Display | 32sp | 32px | 700; onboarding hero only |
| H1 | 24sp | 24px | 700; page title |
| H2 | 20sp | 20px | 600; section title |
| H3 | 18sp | 18px | 600; card title |
| Body large | 16sp | 16px | 400 |
| Body | 14sp | 14px | 400 |
| Label | 14sp | 14px | 600 |
| Caption | 12sp | 12px | Metadata only |
| Button | 14–16sp | 14–16px | 600 |

Use a legible sans-serif with glyph coverage for supported Indian languages. Inspect existing fonts/licences before adding one. Flutter must respect system text scaling; web uses rem sizing. Never truncate critical labels; allow translated text to wrap.

### Spacing, shape and elevation

Use a 4-point scale: `4, 8, 12, 16, 20, 24, 32, 40, 48, 64`. Default page padding: 16dp mobile, 24dp tablet, 24–32px desktop. Card padding: 16dp mobile, 20–24px desktop. Major section spacing: 20–24px.

Use 12–16px card radii, 10–12px input/button radii, 16–20px dialog radii and pill chips. Prefer subtle borders and surface contrast over heavy shadows. Avoid excessive gradients, glassmorphism, neon, oversized shadows and decorative motion.

### Controls and icons

Provide consistent primary, secondary, tertiary, destructive, disabled and loading button variants. Mobile controls generally 48–52dp high; Admin buttons 40–44px. Critical actions must have text labels: never icon-only Accept, Reject, Cancel, Complete, Confirm, Approve, Suspend or Delete.

Use the icon family already established in each codebase; do not mix unrelated packs. Navigation icons need text labels. Icon-only controls require accessible labels and adequate hit targets.

### Motion

Routine transitions 150–250ms. Respect reduced-motion settings. No decorative pulsing/flashing. Never imply progress percentages without measurable progress. Animation must not delay an action.

## 3. Common screen states

Every data-driven screen must implement applicable states:

- Loading with skeletons matching content geometry.
- Loaded with data.
- Loaded with no data, with a relevant illustration, explanation and action.
- Partial data, clearly identifying what is unavailable.
- Error with retry.
- Offline/unavailable; do not imply cached operation unless architecture supports it.
- Permission denied.
- Action pending with duplicate submission prevented.
- Action succeeded only after server confirmation.
- Action failed with safe recovery.
- Outcome unknown after timeout/network loss; check server state before offering a potentially duplicating retry.

Never show ₹0, success, completed, accepted, paid, delivered or an empty result merely because a request failed or returned malformed data.

## 4. Customer Android app

### App shell

Bottom navigation with icon **and label**: Home, Search, Orders, Account. Respect safe areas; keep bottom bar fixed while content scrolls. Show cart action/badge when applicable. Preserve logical back navigation and safe search/filter/cart state.

### Authentication and first launch

Implement registration, login and Google OAuth only as supported by the current auth/API contract. Include language selection on first launch, session loading and safe sign-out. Do not invent OTP/resend flows. Use generic auth errors that do not reveal whether a sensitive account exists.

### Home

Top-to-bottom: location selector and notifications; product/vendor search; optional customer-home banner from the approved asset manifest; actual admin-managed category tiles only where approved; nearby vendors; API-provided featured content; bottom navigation.

Vendor cards show real name/category, Online/Offline status and Delivery/Pickup indicators. No invented ratings or campaigns. Omit the promotion slot when there is no active approved campaign.

### Search and categories

Search products/vendors using supported API filters. Product result: square thumbnail, name, vendor, price/unit, availability and Add action. Vendor result: identity, category, status and fulfilment options. Use category art only for actual database categories and approved UI. Empty results use the matching illustration and clear-search action. Do not add category search/filter capabilities unless product/API scope confirms them.

### Vendor and product detail

Vendor detail: identity/category, backend status, independent Delivery/Pickup availability, permitted location and API-backed products. Offline vendors may remain discoverable but cannot accept new orders.

Product detail: one square image, name, price/unit, availability, description, quantity control and Add action. Disable Add when unavailable. No gallery or multiple product images. Supported variants reuse the parent product image.

### Cart and checkout

Cart is single-vendor only. Show product thumbnail, name, unit price, quantity, line total, remove action and vendor identity. Show fulfilment selection only if supported; address only for Delivery; fee and total from backend. Cross-vendor add must ask before clearing/replacing the current cart. Never silently replace it. Show price/stock changes and require review.

Checkout includes order summary, Delivery/Pickup, address when required, backend fee/total and supported payment method. Explain UPI begins only after vendor acceptance. Prevent duplicate submission. Payment success/failure/pending comes from server-side Razorpay verification, not client callback alone. Never initiate real charges during demo validation.

### Orders and payment states

Order list/detail shows reference, vendor, date, amount, fulfilment, status, items, totals, payment state separately from order state, permitted address and backend-aligned timeline. Show expiry only if server provides it. No customer live delivery map or ETA. If submission outcome is unknown, show a checking state and avoid automatic resubmission.

### Udhaar, notifications, account and accessibility

Customer Udhaar UI shows balance only to the extent permitted by API; do not expose internal ledger rows. Do not show ₹0 when the endpoint fails. Exclude protected financial values from Tap-to-Read where required.

Notifications only from supported backend records. Account includes profile, language, accessibility, help and sign-out. Tap-to-Read/Read Aloud uses approved Flutter TTS. Voice assistant supports Kannada/English, typed alternative and push-to-talk; no always-on/background listening. Sensitive actions require explicit confirmation. Never read OTPs or protected financial values aloud.

## 5. Vendor workspace — same Vendor/Agent Android app

### Role gate and navigation

Resolve role from authenticated server/session data. Do not render role-specific data before resolution. Vendor navigation: Dashboard, Orders, Products, More, Profile. Udhaar is accessed from More (Reports/Customers/Udhaar) and from the dashboard summary link; Profile opens the existing profile/settings screen directly.

### Vendor dashboard

Mandatory hierarchy: availability and pending work before analytics.

1. Header: business logo/avatar, business name, status, notifications.
2. Availability card: Online/Offline, independent Delivery toggle, independent Pickup toggle, helper text and server Saving/Updated/Failed state.
3. Needs your attention/pending order queue.
4. Today's overview KPI grid.
5. Inventory attention.
6. Outstanding Udhaar summary.
7. Recent activity.

Pending cards show reference, received time, item count, total, fulfilment, status and server expiry if available. Prefer opening detail before Accept/Reject to avoid accidental action. Expired requests must not look actionable. KPI suggestions: today's sales, orders today, completed orders and outstanding Udhaar; show only real API values and no invented trend percentages.

### Vendor orders

List and supported status filters. Cards show reference, time, item count, total, fulfilment and status. Detail includes permitted customer details, items, totals, payment state, timeline and server-permitted actions. Pending Accept/Reject requires confirmation. Mark as Ready only when backend permits. Delivery request follows Ready according to backend. Server response determines final state.

### Vendor products and inventory

List cards show 64–80dp square image, name, category, price/unit, stock if returned and availability. Add/edit only authorized fields. One image per product. Upload via authorized Go backend/Supabase Storage flow; show preview, progress, retry and failure. Never store local filesystem paths in product data. No vendor-created categories, unsupported variants, variant-level stock or multiple-image galleries. Low/out-of-stock counts only if supported by API.

### Udhaar and settings

Show outstanding balance and permitted customer summaries; never expose internal ledger implementation. Settings include business profile, availability, independent Delivery/Pickup settings, language, accessibility, help and sign-out. Cash handover confirmation only when backend allows it. Never show false paid/settled states.

## 6. Delivery Agent workspace — same Android app

Navigation: Tasks, Earnings, Profile. Do not create a separate Agent app.

### Registration and approval

Use only backend-required registration fields. Driving licence upload must use private authorized storage, with preview/replacement and status. Do not expose public licence URLs. Never use generated product/storefront imagery as licence documents. Do not show tasks before approval. Pending/rejected states must use backend-provided status/reason.

### Tasks and active delivery

Available/Active/Completed filters only if supported. Cards show reference, vendor/pickup point, status and creation time. Available request expiry uses server timestamp (10-minute acceptance window). Accept/Decline only when permitted. First valid acceptance wins atomically. If another agent wins, show unavailable and refresh. Respect backend active-delivery cap.

Active task shows stage and next permitted action. Pickup/delivery confirmation only when allowed. Explain location permission; update GPS every 30 seconds during active delivery only and stop outside active delivery. Never simulate GPS. Do not expose customer live map/ETA. Use OpenStreetMap/OSRM only through approved integration.

### Earnings and profile

Show backend-provided earnings and task-level detail. Explain approved minimum-pay/distance calculation without invented estimates. No automatic bank payout claims. Profile shows approval/licence status, language, accessibility, help and sign-out.

## 7. Super Admin web dashboard — React + Vite

### Shell

Secure Admin login. Desktop: fixed/collapsible sidebar around 248px expanded and 72px collapsed; top bar around 64px; 24–32px page padding; full width for dense tables. Tablet: sidebar rail/drawer. Mobile: drawer and table-to-card layout or controlled horizontal scroll. Active nav follows existing landing-page brand tokens. Routes remain protected after login.

### Administrative areas

Inspect existing routes and API permissions. Intended areas include Overview, User Management, Vendor Management/Approvals, Delivery Agents/Approvals, Products/Categories, Orders, Payments/Refunds where implemented, Delivery Operations, Commission Configuration, delivery fee and agent earning-rate configuration where authorized, Udhaar monitoring, Disputes, Reviews/Moderation, supported Notifications, Admin Activity/Audit Logs and supported System Configuration.

Do not invent a page/action just because it appears in this list; verify PRD, API and role permissions.

### Overview, tables and forms

Overview uses real API KPIs, attention queue, correctly scoped charts and recent activity. Date filters only if supported. No fake graphs or arbitrary trend percentages. Tables support only API-backed search/filter/sort/pagination. Forms show loading, validation, permission, error and server-confirmed success. Sensitive/destructive actions require confirmation. Product rows show real thumbnails. Private documents are shown only through authorized retrieval, never public URLs.

## 8. Generated image integration — `docs/IMAGE.md`

Treat `docs/IMAGE.md` as the image-generation and asset-integration contract. Inspect actual files before assuming folder layout or count: versions of the image specification differ. Do not rename, overwrite, regenerate or discard existing generated assets.

### Art direction

- Customer brand: orange `#F97316`, soft orange `#FDBA74`, cream `#FFF7ED`, white `#FFFFFF`, charcoal `#1F2937`, muted gray `#6B7280`, success green `#16A34A`, coral `#EF4444`.
- Product photography: realistic Indian grocery/local-commerce context, warm daylight, clean warm-neutral background and consistent camera angle/scale.
- Category images: coherent product clusters, no text.
- Marketing images: authentic Indian neighbourhood retail and negative space for real UI overlays.
- Illustrations: restrained orange/cream/charcoal, minimal and consistent.
- No text, prices, badges, ratings, vendor names, signage, logos, watermarks, QR codes, payment symbols or personal information embedded in pixels.
- Use the supplied official logo untouched. Generated people/places must be fictional.

### Inventory before integration

Inspect all assets in actual `product_image/` or documented equivalent. Create an inventory with exact filename/path, family/type, dimensions, ratio, MIME, size, checksum, represented subject, screen placement, matching product/category slug or ID, and status (`present`, `missing`, `invalid`, `unused`, `uploaded`, `linked`, `verified`).

Do not assume a proposed 40-image count is mandatory. One image per actual seeded product is mandatory. Optional banners, category art, vendor covers and illustrations are used only where appropriate and supported by approved UX.

### Asset placement

| Asset family | Intended placement |
|---|---|
| Product images | Customer search/product detail/cart/checkout/order items; Vendor catalogue/editor/order items; Admin product inspection |
| Category images | Existing/approved category tiles and Admin previews, mapped to real category IDs/slugs |
| Customer banner | Customer home decoration only if it fits approved UX |
| Landing hero | Optional only; preserve current landing visuals unless owner approves replacement |
| Vendor banner | Optional dashboard card; never obscure availability, pending orders or KPIs |
| Delivery banner | Optional Agent decoration; must not imply real tracking/location |
| Weather banner | Decoration only; actual values/timestamps from OpenWeather |
| Empty cart/orders/products/deliveries | Only when API confirms the corresponding empty state |
| Payment success | Only after backend-confirmed successful payment/repayment |

Do not force decorative images into Admin tables, maps, charts or payment workflows. Do not use a generated image to imply a feature exists.

### Product-to-image correctness

One image per product, not per variant; variants reuse the parent image. Match by verified product name/slug. Never show an unrelated product image. If missing, use a neutral fallback and report it. Category art maps only to actual admin-managed categories. Shopfront imagery is optional; vendor registration must not require a shop photo. Agent licence documents are private user uploads, never generated public assets.

### Storage and runtime references

- Use the configured Supabase Storage bucket and approved Go API upload flow.
- Public catalogue images may use the approved public-read bucket; upload/update privileges remain on the backend.
- Persist object keys/references in PostgreSQL, never local filesystem paths.
- Use deterministic object keys and idempotent import.
- Resolve public/signed URLs through the existing backend/storage contract.
- Never put service-role credentials in Flutter or React.
- Banners/state illustrations may be bundled as optimized static assets or served from Storage. Choose/document one strategy per surface; avoid duplication.
- Maintain `docs/ASSET_MAPPING.md` or `asset-manifest.json` with source, storage key, entity mapping, checksum, dimensions, status and alt text.
- Validate MIME, file size, readability and upload result. Do not overwrite unrelated Storage objects or database rows.
- Private licence files stay in a private bucket with authorized retrieval.

### Quality and responsive behaviour

Preferred image ratios: wide 16:9 (1920×1080), landscape 3:2 (1500×1000), square 1:1 (1024×1024). Use optimized WebP where appropriate. Do not artificially upscale. Indicative size targets: product/category ≤350KB, hero/storefront ≤650KB, illustration ≤200KB, subject to acceptable quality.

Product thumbnails 64–80dp square; detail image square; vendor logo 48–64dp square; vendor cover 16:9 only if approved; licence preview uses contain/fit and must never crop identity details. Provide loading/failure states, correct crop, meaningful accessibility semantics and no broken-image icon. Avoid layout shifts.

## 9. Localization, accessibility and voice

Support the three languages approved by the PRD, default English and approved first-launch selection. Kannada/English voice assistant must follow the existing assistant contract. Use approved native speech-to-text/TTS integrations. Push-to-talk and typed alternative only; no always-on/background listening. Sensitive actions require explicit confirmation. Tap-to-Read supplements, not replaces, TalkBack. Never read OTPs or protected financial values aloud. Respect text scaling, contrast, touch targets, keyboard navigation and reduced motion. Never bake translated labels into images.

## 10. Business rules the UI must preserve

Backend is authoritative:

- One vendor per cart.
- Vendor response timeout: 10 minutes.
- UPI begins only after vendor acceptance.
- Payment timeout: 10 minutes after payment step begins, using server expiry.
- Payment success from server-side Razorpay verification.
- Stock reservation at vendor acceptance according to backend logic.
- Offline vendors may remain discoverable but cannot accept new orders.
- Delivery and Pickup toggles are independent; Pickup fee is zero.
- Delivery request only after Vendor marks order Ready.
- Agent acceptance window: 10 minutes; first valid acceptance wins atomically.
- Active-delivery cap is backend-enforced.
- Agent GPS updates every 30 seconds during active delivery; only latest location retained.
- Agent earnings: `max(minimum pay, OSRM road distance × configured agent rate)`.
- Customer delivery fee: OSRM road distance × configured customer rate.
- Commission snapshot follows backend contract.
- Customer Udhaar UI shows balance; no internal ledger details.
- Cash handover Agent-to-Vendor confirmation follows backend workflow.
- No customer live delivery map/ETA; no automatic bank payout or marketplace split payout claims.

## 11. Responsive layouts

**Mobile:** 16dp page padding, safe areas, fixed bottom nav with content padding, no horizontal scroll for main dashboard sections, accessible text scaling, full-width primary form actions, keyboard-safe forms. KPI grid may use two columns normally and one when text scaling requires.

**Admin web:** desktop sidebar/topbar/full-width tables; tablet rail/drawer and reduced columns; mobile drawer and cards or controlled horizontal scroll. Dropdowns must layer correctly. Dialogs must support keyboard focus and return focus to trigger.

## 12. Explicitly excluded — do not add

- AI forecasting/recommendations.
- Dynamic pricing.
- Split tender.
- Loyalty points/coupons.
- GST.
- Offline-first order operations.
- Customer live delivery map or ETA.
- Automatic Agent bank payouts.
- Marketplace split payouts.
- Separate Delivery Agent app.
- Vendor-created categories.
- Unsupported multiple product images or variant-level stock.
- Unapproved PDF/Excel exports.
- Unapproved push/SMS/general email integrations.
- Google Maps.
- Generated/recreated logo or replacement of official logo.

Do not implement a feature merely because an old mockup, image or existing placeholder implies it. Require owner approval and updated product/API specification.

## 13. Implementation order

### Stage 1 — Discovery and design foundation

Inspect repository and all relevant specs; inspect Customer, Vendor/Agent, Admin and landing implementations; inspect palettes, logo, fonts and generated assets; create screen/feature matrix; add centralized tokens for all three app surfaces; build/reuse typography, buttons, inputs, cards, status chips, skeletons, empty states, dialogs and image widgets.

### Stage 2 — Customer app

Authentication/first launch; shell/navigation; Home/search/vendor/product discovery; product detail/images; cart/checkout; orders/details; Udhaar/notifications/account/language/accessibility; approved voice assistant UI/integration.

### Stage 3 — Vendor workspace

Role gate/navigation; availability; dashboard/pending queue; orders/lifecycle actions; product CRUD/inventory/image upload; Udhaar/settings.

### Stage 4 — Agent workspace

Registration/private licence upload; approval; tasks/detail; active delivery and permitted location updates; earnings/profile.

### Stage 5 — Admin dashboard

Secure shell; overview; user/vendor/agent management; products/categories/image thumbnails; orders/payment/refund/delivery screens where supported; configuration/Udhaar/disputes/reviews/audit views where supported.

### Stage 6 — Landing page

Preserve existing design/assets. Integrate optional generated marketing images only after review. Verify Admin Login and protected dashboard.

### Stage 7 — Asset pipeline and verification

Validate inventory/mappings; safely upload approved missing assets; verify object keys and resolved URLs; verify every seeded product's correct image; test crops across surfaces; verify no private document is public.

### Stage 8 — End-to-end verification

Test every role/navigation/permission; test customer-to-vendor-to-agent workflow in sandbox/demo only; test empty/loading/error/permission/pending/success/unknown states; verify Section 10 business rules; run Go tests/vet, Admin lint/build/tests and both Flutter test/build suites. Never run a destructive test against configured Supabase. Capture representative phone/tablet/desktop screenshots.

## 14. Definition of done

A screen is complete only when:

- It follows the correct app-specific identity.
- It matches approved hierarchy/navigation.
- It uses real API data and authorized actions.
- It implements loading, empty, error and relevant pending/success states.
- It invents no feature, status, metric or value.
- It uses the correct generated image where specified and available.
- It has accessible labels, semantics, contrast and text scaling.
- It works at target screen sizes.
- Important actions prevent duplicate submission and show server-confirmed outcomes.
- Relevant tests pass.
- Screenshots and verification evidence are recorded.

### Required deliverables

1. Implemented UI across Customer, Vendor/Agent and Admin, while preserving the landing page.
2. Centralized design tokens and reusable components.
3. `docs/ASSET_MAPPING.md` or `asset-manifest.json`.
4. Concise report in `audit_reports/` listing completed, partial, blocked and unverified screens.
5. Test/build results and representative screenshots.
6. Explicit list of owner decisions still required, especially any exact Vendor palette values not recoverable from approved repository assets.

**Do not mark the overall UI implementation complete while important screens remain mock-driven, disconnected from the API or visually unverified.**
