# VendorSaathi — UI/UX Guidelines

**File:** `UI_UX_GUIDELINES.md`  
**Product source:** VendorSaathi Full Product Requirements Document, Version 2.1, dated 29 November 2026  
**Platforms:** Two independent Flutter Android projects (Customer App; shared Vendor & Delivery Agent App with separate role-based experiences), React + Vite (public landing page and Admin Dashboard)  
**Localization:** English, Kannada and Hindi  
**Accessibility:** Native platform accessibility plus optional Tap-to-Read  
**Status:** Detailed design and implementation specification

---

## 1. Purpose and design authority

This document translates the VendorSaathi PRD into practical UI/UX implementation rules for all product surfaces.

It defines:
- Brand and visual direction.
- Design tokens and theme architecture.
- Navigation and information architecture.
- Screen-level requirements.
- Role-specific workflows.
- Component behaviour and states.
- Responsive layouts.
- Localization and typography.
- Accessibility and Tap-to-Read.
- Motion, animation and interaction rules.
- Existing landing page preservation and Admin integration.
- Asset inventory and image handling.
- UI quality assurance and OpenCode implementation requirements.

### 1.1 Source precedence

Follow this precedence:

1. PRD v2.1 and owner-confirmed decisions.
2. Official VendorSaathi logo and supplied Customer-app palette image.
3. Existing VendorSaathi landing page in the project folder `development/landing/`.
4. Supplied images in root folder `product_images/`.
5. This document's implementation recommendations.
6. OpenCode-generated design choices only where no confirmed reference exists.

The official VendorSaathi logo must not be redrawn, replaced, reinterpreted or altered. Do not invent final Vendor-app or Admin palette hex values. The Admin Dashboard must use the same palette as the already-built landing page; inspect and reuse its actual tokens.

### 1.2 Product surfaces

VendorSaathi has three client surfaces:

1. **Customer Android App:** Dedicated Flutter application.
2. **Vendor & Delivery Agent Android App:** One shared Flutter application with separate role-based interfaces, navigation, dashboards and permissions; after authentication it shows the experience for the authorized role, with permissions enforced by the backend.
3. **Public Landing Page + Admin Web Dashboard:** React + Vite. The public landing page and protected Admin Dashboard are distinct product surfaces; the preserved landing build is served at `/` by the Admin deployment, with protected routes under `/admin`.

Do not create a separate Vendor application or a separate Delivery Agent application.

### 1.3 Confirmed versus recommended

- **PRD-confirmed:** A product requirement explicitly stated in the PRD.
- **Design requirement:** A presentation/interaction rule necessary to implement that requirement.
- **Recommendation:** A UI design choice proposed to make the experience consistent. It must not change business behaviour.
- **Deferred:** A visual token or detailed interaction that the PRD intentionally leaves for development.

---

## 2. Product design principles

### 2.1 Core principles

1. **Local commerce should feel approachable.** Use clear language, familiar commerce patterns and readable product information.
2. **Role-specific simplicity.** Each role should see the tasks relevant to it, not a generic platform menu.
3. **Fast operational actions.** Vendor actions such as Accept, Reject, Mark Ready, update stock and record repayment must be easy to reach.
4. **Status clarity.** Order, payment, delivery, approval and availability states must be expressed through text and iconography, not colour alone.
5. **Truthful information.** Do not show fabricated distance, ETA, payment success, stock, weather or earnings.
6. **Progressive disclosure.** Show essential information first; place detailed/secondary information behind a detail view.
7. **Localization-first layouts.** Design for English, Kannada and Hindi from the beginning, not as a final translation patch.
8. **Accessible interaction.** Support touch, keyboard where applicable, screen readers, large text and Tap-to-Read.
9. **Consistent system behaviour.** Shared concepts such as order status, payment state, errors and confirmation dialogs should look and behave consistently.
10. **Respect existing work.** Preserve the supplied landing page and supplied brand assets.

### 2.2 What the product should not look like

- Do not create a generic template dashboard with dozens of unrelated cards.
- Do not add decorative charts without meaningful database-backed values.
- Do not use colour as the only indicator of status.
- Do not add predictive AI, smart recommendations, heatmaps or dynamic pricing UI.
- Do not add a Customer-facing live delivery map, live ETA or countdown.
- Do not add loyalty, coupon, reward, GST or split-payment UI.
- Do not add low-stock alerts or stock-adjustment history screens.
- Do not add PDF/Excel report export controls.
- Do not add push/SMS/email notification settings in the initial scope.
- Do not add a separate Vendor app, a separate Agent app or a permanent AI assistant bottom-navigation tab.

---

## 3. Brand and visual identity

### 3.1 Brand

- Product name: **VendorSaathi**
- Tagline: **Local Vendors • Fresh Daily**
- Official logo: supplied project asset; preserve exactly.
- Product character: dependable, local, clear, useful and welcoming.

### 3.2 Customer app palette — PRD-confirmed

Use these exact tokens for the Customer Flutter app:

| Token | Hex | Intended use |
|---|---|---|
| Primary Orange | `#F97316` | Branding, headers and primary actions |
| Soft Orange | `#FDBA74` | Highlights and selected states |
| Warm Cream | `#FFF7ED` | Backgrounds |
| Pure White | `#FFFFFF` | Cards and surfaces |
| Charcoal | `#1F2937` | Primary text |
| Muted Grey | `#6B7280` | Secondary text |
| Success Green | `#16A34A` | Available and successful states |
| Alert Coral | `#EF4444` | Errors and warnings |

Do not casually replace these with a new palette. Derived shades may be created for borders, pressed states and disabled states, but preserve the source tokens and document derivations.

### 3.3 Vendor role palette in shared app — deferred

The Vendor role palette for the shared Vendor & Delivery Agent app will be provided during development.

Implementation rules:
- Create a tokenized theme layer before building the full Vendor UI.
- Do not hardcode guessed final hex values throughout widgets.
- Use semantic token names such as `vendorPrimary`, `vendorSurface`, `vendorText` and `vendorStatusSuccess`.
- When the owner supplies the palette, update the theme mapping rather than rewriting screens.
- Until then, use a neutral, accessible temporary theme only for local implementation and mark it as provisional.

### 3.4 Admin and landing page palette — deferred reference

The Admin Dashboard must use the same palette as the existing VendorSaathi landing page. The exact tokens/reference are not included in the PRD and must be inspected in the existing project.

OpenCode must:
1. Inspect `development/landing/` before creating or changing Admin styles.
2. Identify the landing page's CSS variables, Tailwind theme, design tokens, component styles and logo usage.
3. Reuse those exact palette values for Admin.
4. Preserve the landing page's existing appearance and functionality.
5. Avoid inventing an independent Admin palette.
6. Record any token mapping in a design-token reference file.

### 3.5 Semantic colours

Use semantic names, not raw colour values inside components:

```text
color.primary
color.primary.subtle
color.background
color.surface
color.surface.elevated
color.text.primary
color.text.secondary
color.text.disabled
color.border
color.focus
color.success
color.warning
color.error
color.info
```

Role-specific themes map semantic names to the confirmed role palette.

Status colour never replaces the written status label and/or icon.

### 3.6 Colour accessibility

- Verify text contrast for normal and large text.
- Do not use orange text on white if contrast is insufficient.
- Do not use pale status fills as the only status cue.
- Provide text labels and icons for Available, Offline, Pending, Approved, Rejected, Suspended, Paid, Failed, Ready and Delivered.
- Ensure focus indicators remain visible.
- Test disabled, pressed and selected states in all three languages.

---

## 4. Typography and iconography

### 4.1 Typography goals

- Readable at typical Android viewing distance.
- Clear distinction between page title, section heading, body, metadata and numeric values.
- Stable line height for Kannada and Devanagari.
- Avoid overly condensed fonts for operational screens.
- Avoid excessive font-weight variation.

### 4.2 Script support

The interface must correctly render:
- English Latin script.
- Kannada script.
- Hindi Devanagari script.

Use fonts with proper glyph coverage and shaping. Do not assume the Latin font contains Kannada/Devanagari glyphs.

Recommended implementation approach:
- Define a typography family per script or a fallback stack with verified coverage.
- Use a consistent type scale across the app.
- Test font fallback on physical Android devices and common browsers.
- Verify punctuation, numerals, currency and mixed-script content.
- Do not clip vowel marks, conjuncts or diacritics.

### 4.3 Suggested type scale

These are starting design tokens, not owner-approved brand typography:

| Token | Suggested size | Typical use |
|---|---:|---|
| `display` | 32–36 sp/px | Rare hero/landing heading |
| `h1` | 28 | Main page title |
| `h2` | 24 | Major section heading |
| `h3` | 20 | Card/detail heading |
| `title` | 18 | List/card title |
| `body` | 16 | Main body and form labels |
| `bodySmall` | 14 | Supporting content |
| `caption` | 12 | Secondary metadata only |

Use platform-appropriate units: Flutter `sp`/logical text scaling and web `rem`/responsive typography. Do not force text to remain fixed when the user increases system font size.

### 4.4 Text hierarchy

- Page title: one clear title per screen.
- Section title: describes the content group.
- Body: plain, direct sentences.
- Metadata: visually secondary but readable.
- Critical state: text label plus icon.
- Financial amount: clear currency symbol and consistent decimal formatting.
- Do not use tiny text for essential delivery, payment or order information.

### 4.5 Icons

- Use one consistent icon family per platform.
- Icons must have accessible semantic labels.
- Icon-only controls are permitted only for universally understood actions with a clear accessible name and adequate touch target.
- Do not use decorative emoji as the primary interface icon system.
- Pair unfamiliar or critical icons with text.
- Do not use a lock, tick or colour alone to communicate a security or payment state.

---

## 5. Layout, spacing and surface system

### 5.1 Spacing scale

Use a consistent spacing scale. Suggested base unit: 4 logical pixels.

| Token | Value | Typical use |
|---|---:|---|
| `space-1` | 4 | Icon/text micro-gap |
| `space-2` | 8 | Compact internal gap |
| `space-3` | 12 | Dense list/card spacing |
| `space-4` | 16 | Standard padding |
| `space-5` | 20 | Form/card padding |
| `space-6` | 24 | Section spacing |
| `space-8` | 32 | Major separation |
| `space-10` | 40 | Large layout separation |
| `space-12` | 48 | Hero/major section spacing |

Avoid arbitrary values in individual widgets unless the design requires it.

### 5.2 Corners and elevation

Recommended starting tokens:
- Small control radius: 8 px.
- Standard card radius: 12 px.
- Large panel radius: 16 px.
- Modal radius: 16–20 px depending on platform.
- Use subtle elevation; do not stack heavy shadows on every card.
- Prefer border and surface contrast over excessive shadow.

These are recommendations and must be reconciled with the existing landing page's visual language for web.

### 5.3 Content width

- Mobile: use the available width with consistent horizontal padding.
- Tablet: constrain content width and use two-column layouts only where they improve scanning.
- Admin desktop: use a readable maximum content width; do not stretch tables and forms edge-to-edge unnecessarily.
- Avoid long full-width text lines.
- Keep primary actions reachable and visible.

### 5.4 Cards

Use cards for meaningful groups:
- Vendor summary.
- Product item.
- Order preview.
- Delivery request.
- Earnings summary.
- Dashboard metric.
- Review preview.

Do not put every single label inside its own card. Avoid nested card overload.

### 5.5 Lists and tables

- Mobile lists use clear row hierarchy, consistent alignment and adequate touch targets.
- Admin data tables use visible column labels, row actions and clear empty/loading states.
- Do not hide critical information behind hover-only interactions.
- On narrow screens, use a deliberate responsive table strategy: horizontal scrolling, stacked row cards or a compact detail view.
- Maintain row identity and avoid ambiguous action placement.

---

## 6. Navigation and information architecture

### 6.1 Customer app navigation — PRD-confirmed

Primary bottom navigation:

1. Home
2. Explore
3. Cart
4. Orders
5. Profile

Voice search may be available from the search bar in the Customer App. AI Voice Assistant is not a permanent bottom-navigation tab.

Suggested screen tree:

```text
Customer App
├── First Launch Language Selection
├── Authentication
│   ├── Sign In
│   ├── Register
│   ├── Email Verification
│   ├── Forgot Password
│   └── Reset Password
├── Home
│   ├── Vendor Discovery
│   ├── Product Search
│   ├── Weather
│   └── Vendor Detail
│       └── Product Detail
├── Explore
│   ├── Search Vendors
│   ├── Search Products
│   └── Vendor Catalogue
├── Cart
│   ├── Cart Review
│   └── Checkout
│       ├── Address
│       ├── Fulfilment
│       └── Payment Method
├── Orders
│   ├── Active Orders
│   ├── Past Orders
│   └── Order Detail / Status
├── Profile
│   ├── Personal Details
│   ├── Saved Address
│   ├── Udhaar Balance
│   ├── Reviews
│   ├── Settings
│   ├── Language
│   ├── Accessibility / Tap-to-Read
│   ├── Help / Support
└── Logout
```

This tree is a proposed navigation organization. Do not add features absent from the PRD.

### 6.2 Shared Vendor & Delivery Agent app navigation

One shared Flutter app, with separate role-based interfaces, navigation, dashboards and permissions.

After authentication, the app shows the experience for the authorized role; the authenticated role/profile determines the navigation mode. Do not show Vendor screens to an Agent-only account or Agent screens to a Vendor-only account. Permissions remain separate and are enforced by the backend.

Suggested Vendor navigation:

```text
Vendor Mode
├── Dashboard
├── Orders
│   ├── Incoming
│   ├── Active
│   └── Order Detail
├── Products
│   ├── Product List
│   ├── Add Product
│   ├── Edit Product
│   └── Stock
├── Customers / Udhaar
│   ├── Customer List
│   ├── Customer Credit Approval
│   └── Repayment
├── Reports
├── Weather
├── Profile / Settings
│   ├── Language
│   └── Tap-to-Read
└── Voice Assistant Entry Point
```

Suggested Agent navigation:

```text
Agent Mode
├── Agent Dashboard
├── Delivery Requests
├── Active Deliveries
│   ├── Delivery Detail
│   ├── Pickup
│   ├── Delivered
│   └── Failed / Return to Vendor
├── Earnings
├── Availability
├── Profile / Settings
│   ├── Language
│   └── Tap-to-Read
└── Help / Logout
```

If a user has both Vendor and Agent roles, provide a clear role-mode switcher. Switching modes must not alter the user's server permissions or bypass active workflow constraints.

### 6.3 Public landing page and Admin web

The existing public landing page is already developed and will be placed in `development/landing/`.

Required public/admin separation:

```text
Public Web
└── /
    ├── Existing Landing Page
    └── Admin Login entry

Admin Web
├── /admin/login
└── /admin
    ├── Overview
    ├── Customers
    ├── Vendors
    ├── Delivery Agents
    ├── Products & Categories
    ├── Orders
    ├── Deliveries
    ├── Reviews
    ├── Payments & Refunds
    ├── Pricing & Commissions
    ├── Agent Payouts
    ├── Reports
    ├── Service PIN Codes
    ├── Settings
    └── Audit Logs
```

Suggested route names are implementation proposals. Preserve any existing working route conventions if the project already has them.

The public landing page is not the Admin Dashboard. Successful Super Admin login routes to protected Admin Overview. Unauthenticated users cannot access Admin data routes.

---

## 7. Global UI requirements

Every major screen and workflow must provide:

1. Loading state.
2. Empty state.
3. Success feedback.
4. Validation state.
5. Error state.
6. Disabled state where action is unavailable.
7. Retry or recovery path where appropriate.
8. Accessible labels and focus behaviour.
9. Correct localized text.
10. Clear state after the backend confirms the operation.

### 7.1 Loading

- Use skeletons for content-heavy screens where layout is known.
- Use inline progress for localized operations.
- Disable duplicate submission while a request is in progress.
- Do not display a permanent spinner for a failed request.
- Preserve entered form values when a recoverable request fails.

### 7.2 Empty states

Every empty state should explain:
- What is empty.
- Why it may be empty, if known.
- What the user can do next.

Examples:
- No orders yet → browse vendors.
- No products → add a product (Vendor).
- No delivery requests → wait for an eligible request; do not imply a guaranteed assignment.
- No reviews → reviews appear after eligible completed orders.
- No payout records → explain that no weekly payout record exists yet.

Do not use fake records to make production screens appear populated. Demo content must come from the database-backed demo dataset.

### 7.3 Error states

- Use concise localized messages.
- Show field-level errors near the relevant field.
- Show a general error when a whole operation fails.
- Preserve state where retry is safe.
- Do not show raw stack traces, SQL errors or provider secrets.
- Explain when a state conflict means the user must refresh.
- Do not imply payment success until backend verification confirms it.

### 7.4 Confirmation dialogs

Use confirmation for destructive or consequential actions:
- Reject order.
- Delete/soft-delete product.
- Suspend account.
- Remove review.
- Cancel eligible order.
- Confirm sensitive assistant action.
- Record financial operation where appropriate.

Dialog must state the consequence in plain language. Do not overuse confirmations for harmless navigation.

### 7.5 Toasts and inline feedback

- Use short success messages for completed actions.
- Use persistent inline status for important order/payment/approval state.
- Do not use a toast as the only indication of a critical state change.
- Avoid overlapping snackbars/toasts.
- Ensure messages are localized and accessible.

---

## 8. Customer app screen specifications

### 8.1 First-launch language selection

PRD-confirmed:
- Display on first launch.
- English preselected.
- Kannada and Hindi available.
- User can continue in English or choose another language.
- Persist local choice before sign-in.
- After authentication, sync preference to profile.
- Do not prompt again on every launch.

UI requirements:
- Clear heading such as “Choose your language”.
- Show language names in their native script where possible.
- Use radio/selection control with visible selected state.
- Primary Continue button.
- Do not require account creation before language selection.
- Do not use flags to represent languages.
- If user changes language later, apply it immediately without logout or reinstall.

### 8.2 Authentication screens

Sign In:
- Email.
- Password.
- Show/hide password control.
- Sign In action.
- Continue with Google.
- Forgot password.
- Register entry.
- Localized validation and authentication error.

Register:
- Name.
- Email.
- Password.
- Confirm password if chosen by implementation.
- Continue with Google option.
- Terms/legal links only if owner provides approved content; do not invent legal copy.
- Do not ask for phone/address at initial Customer registration.

Email verification:
- Clear explanation that a verification link was sent.
- Resend action with cooldown/rate-limit feedback.
- Continue/check status action if supported.
- Do not display the verification token.

Forgot/reset:
- Email input.
- Generic success response to avoid account enumeration.
- Reset password form with safe validation.
- Do not expose whether the email exists.

### 8.3 Customer Home

Display:
- Brand/logo.
- Search field for vendor or product.
- Voice search affordance from search bar if implemented.
- Vendor discovery sorted by nearest OSRM road distance from saved PIN-code location.
- Vendor name and relevant shop information.
- Availability state.
- Weather information where available.

Rules:
- Do not require device GPS for discovery.
- Use saved delivery PIN-code location reference.
- Vendor Offline remains visible, but ordering is disabled.
- Do not show advanced filters, category filters or sort controls unless owner changes scope.
- Do not invent road distance when OSRM fails.
- If saved address/PIN is missing, prompt the Customer to add it for location-based discovery/checkout rather than silently using device GPS.

Vendor card should show:
- Vendor/business name.
- Concise relevant shop detail.
- Distance only when valid OSRM result exists.
- Online/Offline label.
- Delivery/Pickup availability as relevant.
- Clear tap affordance.

### 8.4 Explore and search

- Search by vendor name or product name.
- Keep search input visible.
- Provide clear loading/no-results/error states.
- Do not add unconfirmed advanced filters.
- Product results must identify their Vendor.
- Do not mix products from different Vendors into one cart.

### 8.5 Vendor detail and catalogue

Display:
- Vendor name and shop details.
- Availability state.
- Delivery/Pickup support.
- Product list.
- Product image, name, description, price and availability.
- Variants where configured.

Rules:
- Offline Vendor catalogue may remain browsable, but Add to Cart/checkout must be disabled with a clear explanation.
- Out-of-stock products may remain visible as unavailable.
- Manual Unavailable state must be respected even if stock is replenished.
- One image per product.
- No multi-image gallery.
- No Vendor-created category controls.

### 8.6 Product detail

Display:
- One product image.
- Name.
- Description.
- Category.
- Vendor association.
- Base/variant price.
- Variant selector if variants exist.
- Availability and stock-derived status where suitable.
- Quantity control.
- Add to Cart.

Rules:
- Variant selection updates price.
- Variants share product stock.
- Prevent adding unavailable/out-of-stock/deleted products.
- Revalidate price and stock at order creation.
- Do not promise that a cart item reserves stock.

### 8.7 Cart

Display:
- Selected Vendor identity.
- Product/variant, quantity and current displayed price.
- Subtotal.
- Remove/change quantity.
- Continue to checkout.

Single-Vendor rule:
- If user attempts to add an item from another Vendor, show a clear prompt to clear/replace the existing cart.
- Never silently mix Vendors.
- Do not silently discard the previous cart.
- Revalidate current product state and price before order creation.

### 8.8 Checkout

Checkout flow:
1. Confirm one saved address for Delivery.
2. Select Delivery or Pickup.
3. Select one payment method.
4. Review price breakdown.
5. Confirm order.

Delivery:
- Only supported PIN codes.
- Vendor must have Delivery enabled.
- Delivery fee uses OSRM road distance × Admin-configured Customer per-km rate.
- Show product subtotal, delivery fee and total.
- Do not show fabricated distance or ETA.

Pickup:
- Only when Vendor Pickup is enabled.
- Pickup fee is zero.
- Do not add a service fee.

Payment options:
- UPI through Razorpay.
- Cash.
- Udhaar only if Vendor approved Customer and available credit is sufficient.

Rules:
- Exactly one payment method.
- No split/hybrid tender.
- No GST line.
- Do not trust displayed client total; server quote is authoritative.
- Show a clear order review before submission.

### 8.9 Payment flow

UPI:
- Customer may initiate UPI only after Vendor acceptance.
- Display pending payment state and 10-minute window based on server deadline.
- Countdown, if shown, is a visual representation of the server deadline, not authoritative.
- Handle app return/provider callback as pending until backend verifies.
- Show Paid only after backend confirmation.
- Show timeout/failure clearly.

Cash:
- Show selected Cash method and order state.
- Do not display online-payment timer.

Udhaar:
- Show current available/outstanding balance summary and whether order is eligible.
- Do not show detailed ledger.
- Block order when insufficient available credit.
- Do not mark credit as posted until backend confirms.

### 8.10 Orders list and order detail

Orders screen:
- Active and past orders.
- Order reference.
- Vendor.
- Fulfilment mode.
- Amount.
- Current status.

Order detail:
- Product/variant/quantity snapshot.
- Vendor.
- Fulfilment mode.
- Payment method and safe payment status.
- Order amount.
- Current status and concise status explanation.
- Cancellation action only when permitted.

Status labels must distinguish:
- Placed/Awaiting Vendor.
- Accepted.
- Preparing.
- Ready.
- Delivery Requested/Assigned/Active as appropriate.
- Picked Up.
- Delivered.
- Rejected.
- Timed Out.
- Cancelled.
- Failed.

Do not show:
- Agent profile.
- Agent phone number.
- Live map.
- Live ETA.
- Delivery countdown.
- Detailed route.
- Internal delivery assignment data.

Cancellation:
- Before Vendor acceptance: Customer may cancel.
- After acceptance and before preparation starts: show cancellation request requiring Vendor approval.
- After preparation starts: disable Customer cancellation and explain why.
- After dispatch/active delivery: no Customer cancellation action.

### 8.11 Customer profile

Include:
- Name/account settings.
- One saved address.
- Current Udhaar balance only.
- Eligible reviews/ratings.
- Help/support.
- Language.
- Accessibility/Tap-to-Read.
- Logout.

Do not add:
- Multiple addresses.
- Loyalty/rewards.
- Coupons.
- Detailed Udhaar ledger.
- Notification channel preferences for excluded channels.

### 8.12 Reviews

- Only after successfully Delivered or Picked Up order.
- Show eligible product/vendor review entry.
- Publish immediately after submission.
- Show submitted reviews/ratings.
- Do not add loyalty reward for review.
- If ineligible, do not show an active review action.

### 8.13 Customer weather

Show:
- Current conditions.
- Hourly forecast.
- 7-day forecast where provider supports.
- Temperature.
- Rainfall.
- Humidity.
- Wind.
- Last-updated/freshness.

Rules:
- Weather is informational only.
- No weather-based product/vendor recommendation.
- If location context is missing, allow suitable manual location selection or show unavailable state.
- Never fabricate conditions or forecasts.

---

## 9. Vendor role screen specifications (shared Vendor & Delivery Agent app)

### 9.1 Vendor application and approval

Application form fields:
- Business name.
- Owner name.
- Phone number.
- Email address.
- Business address.
- Map selection for exact shop location/coordinates.

Do not request:
- Shop photograph.
- Aadhaar.
- PAN.
- Business registration/trade licence document.

Application states:
- Pending Review.
- Approved.
- Rejected.
- Suspended.

Pending/Rejected/Suspended states must explain what the Vendor can and cannot do. An unapproved Vendor cannot publish an active catalogue or accept orders.

### 9.2 Vendor dashboard

PRD-confirmed dashboard information:
- Business name/profile.
- Manually controlled Online/Offline status.
- Today's sales.
- Order summary.
- Pending orders.
- Active/completed order counts.
- Product count.
- Current stock overview.
- Current outstanding Udhaar summary.
- Quick actions for product management, orders, stock and Udhaar.
- Historical reports.
- Informational weather.
- Voice assistant entry point.

Design recommendations:
- Prioritize pending orders and Online/Offline status.
- Use a clear compact summary of sales and order counts.
- Provide direct shortcuts to Add Product, Orders, Stock and Udhaar.
- Keep weather secondary.
- Avoid adding a low-stock alert.
- Avoid decorative charts without real backend data.

### 9.3 Vendor availability

- Prominent Online/Offline control.
- Confirm state change with backend.
- Clearly explain that Offline Vendor remains visible to Customers but cannot receive new orders.
- Existing accepted orders continue even after switching Offline.
- No automatic opening-hours schedule.

### 9.4 Delivery/Pickup settings

Provide two independent controls:
- Delivery enabled/disabled.
- Pickup enabled/disabled.

Do not couple them into a single mutually exclusive setting. Explain that Customer checkout only shows enabled fulfilment methods. Pickup fee remains zero.

### 9.5 Product list

Show:
- Product image.
- Product name.
- Category.
- Price.
- Current stock quantity.
- Availability state.
- Edit action.

Support:
- Search within Vendor's products if useful.
- Add product.
- Edit product.
- Soft-delete.
- Manual Available/Unavailable toggle.
- Stock update.

Do not add:
- Multi-image upload.
- Per-variant stock.
- Vendor category creation.
- Low-stock alerts.
- Stock adjustment history screen.

### 9.6 Add/Edit product form

Fields:
- Product name.
- Description.
- Global category selection.
- Price.
- Optional variants.
- Product-level stock quantity.
- One image.
- Manual availability.

Variant fields:
- Variant label (e.g. size/weight/packaging).
- Variant-specific price.
- Active state where needed.

Rules:
- Variants share one product-level stock quantity.
- Replenishing stock does not override manual Unavailable.
- When stock reaches zero, system marks product Out of Stock and prevents ordering.
- Soft-delete hides product from active catalogue but historical order snapshots remain.
- Validate image selection/upload and show progress/error.

### 9.7 Inventory

Display latest stock quantity only.
- Provide a clear stock update control.
- Explain that accepted orders reserve stock.
- Do not allow stock reduction below reserved amount.
- No manual stock history screen.
- No low-stock threshold/alert.

### 9.8 Vendor orders

Incoming order row/card must show:
- Order reference.
- Customer name.
- Product/variant.
- Quantity.
- Payment method.
- Fulfilment method.
- Amount.
- Time remaining before 10-minute response deadline, based on server time.

Actions:
- Accept.
- Reject (reason required).

Order detail should show only the information necessary to fulfil the order. Do not expose broad Customer profile/address-book data.

After acceptance:
- UPI order: show payment-pending state and 10-minute payment window.
- Cash/Udhaar: no online payment timer.
- Start preparation.
- Mark Ready.
- Pickup: Mark Picked Up after handing order to Customer.
- Delivery: delivery request is created only after Ready.

Order lifecycle must be represented with clear status labels and disabled states for invalid actions.

### 9.9 Customer and Udhaar management

Customer list displays only:
- Customer name.
- Phone number.
- Current Udhaar balance.

Do not display:
- Customer order history.
- Customer email.
- Saved delivery address.
- Full credit/repayment transaction history.

Credit approval screen:
- Approve Customer for Udhaar.
- Set credit limit.
- Show current outstanding and available credit summary.
- Allow limit update under server rules.

### 9.10 Udhaar repayment

Support:
- Cash repayment recorded by Vendor.
- UPI repayment through Razorpay.
- Full repayment.
- Partial repayment.

UI requirements:
- Show current outstanding balance.
- Enter amount.
- Select repayment method.
- For Cash, Vendor confirms received amount.
- For UPI, show pending until server verifies payment.
- Update displayed balance only after backend confirms posting.
- Do not show the detailed ledger.
- Provide clear success/failure state.

### 9.11 Vendor payments and reports

Payment view:
- Payment records relevant to Vendor.
- Payment method/status.
- Sales/commission summaries where available.

Reports:
- Daily/weekly/monthly sales.
- Revenue.
- Available profit analysis where cost data exists.
- Product performance.
- Order/payment summaries.
- Udhaar outstanding.

Rules:
- Historical data only.
- In-app display only.
- No PDF/Excel export.
- No GST computation.
- Do not create a Vendor settlement payout workflow.
- Commission basis/rate comes from Super Admin configuration and is snapshotted per order.

### 9.12 Vendor weather and assistant

Weather is informational. Voice Assistant entry point should be contextual and not a permanent navigation tab.

Assistant may support product, inventory, report and order tasks only where:
- Tool is allowlisted.
- User is authorized.
- Backend validates current state.
- Sensitive action has explicit confirmation.

---

## 10. Delivery Agent role screen specifications (shared Vendor & Delivery Agent app)

### 10.1 Agent onboarding

Fields:
- Name.
- Email.
- Password or Google sign-in.
- Phone.
- Address.
- Driving licence number.
- Driving licence document (image or PDF).

Show upload progress, private-upload explanation and submission status. Do not claim automated licence verification.

Application states:
- Pending Review.
- Approved.
- Rejected.
- Suspended.

Only approved Agents can switch to Available or receive/accept requests.

### 10.2 Agent dashboard

Display:
- Availability toggle.
- Active delivery count versus configured limit.
- Eligible delivery requests.
- Active deliveries.
- Earnings summary.
- Relevant profile/application state.

Do not show new requests when Agent is not eligible. When at active-delivery limit, explain that new requests are paused until a delivery is completed/cancelled.

### 10.3 Availability

- Manual Available/Unavailable toggle.
- Clear server-confirmed state.
- Pending/rejected/suspended Agent cannot become Available.
- Do not imply availability is an automatic schedule.
- No new request eligibility while at active-delivery cap.

### 10.4 Delivery request list

Before accepting, show:
- Order reference.
- Pickup location.
- Customer destination.
- OSRM road distance.
- Estimated Agent earnings.
- Relevant order details.

Rules:
- Only eligible requests are shown.
- Display remaining request window if useful, based on server deadline.
- 10-minute acceptance window.
- Accept and decline actions.
- First successful acceptance wins; if another Agent wins, show a clear “already assigned” state.
- Do not show fabricated distance/earnings.
- If OSRM fails after retry, show routing error and manual-delivery handling rather than guessed numbers.

### 10.5 Active deliveries

Agents may have multiple active deliveries up to configured limit.

Each active delivery card shows:
- Order reference.
- Pickup and destination information.
- Current status.
- Required next action.
- Earnings calculation/summary if available.

Agent manually decides delivery sequence. Do not add automatic route optimization or route reordering.

### 10.6 Delivery detail and actions

Actions:
- Mark as Picked Up.
- Mark as Delivered.
- Mark as Failed.

Rules:
- Pickup is manually confirmed by Agent.
- No Vendor-side pickup confirmation or OTP.
- Delivered is manually confirmed by Agent.
- No Customer OTP or separate Customer confirmation.
- Failed requires reason and return-to-Vendor process.
- On failed delivery, reserved stock is restored.
- Udhaar debit, if already posted, is reversed.
- Super Admin handles online-payment refund decisions.
- Vendor handles cash settlement.

Do not add mandatory photo proof or OTP unless owner changes scope.

### 10.7 GPS behaviour

- During active delivery, send GPS every 30 seconds.
- Store only latest location.
- Do not collect background location when no active delivery exists.
- Stop updates when delivery ends.
- Do not display Customer-facing live tracking or ETA.
- Show a clear permission explanation when location is needed.
- If permission is denied, show the operational limitation and safe recovery path; do not repeatedly prompt without context.

### 10.8 Earnings

Show:
- Completed delivery earnings.
- Current weekly payable summary where available.
- Payout records/status.
- Calculation basis where relevant.

Formula:

```text
Agent Earnings = max(Minimum Pay, Road Distance × Per-km Agent Rate)
```

No automated bank/UPI payout flow. Payouts are manually reviewed, approved and recorded by Super Admin.

---

## 11. Admin web dashboard screen specifications

### 11.1 Preserve existing landing page

The existing landing page is already developed and will be placed in `development/landing/`.

This is a strict requirement:
- Inspect before editing.
- Do not rebuild it from scratch.
- Do not replace its visual identity.
- Do not remove existing sections, content, animations, responsive behaviour or interactions.
- Do not overwrite existing components merely to fit a new Admin template.
- Integrate Admin Login into the existing public entry point in a visually consistent way.
- Protect Admin routes and data through backend authorization.

Before coding, inspect:
- Framework and package versions.
- Existing route structure.
- Components and layouts.
- CSS/Tailwind/theme configuration.
- Fonts and colour tokens.
- Logo and images.
- Animations and interaction libraries.
- Responsive breakpoints.
- Build scripts and deployment settings.

Create a baseline screenshot/build check where possible so regressions can be detected.

### 11.2 Admin Login

- Accessible from the public landing page.
- Clear Admin Login entry.
- Email/password or supported Google identity flow according to the Admin account configuration.
- No public Admin registration.
- Clear invalid credentials and session-expired states.
- On successful Super Admin authentication, route to protected Admin Overview.
- Direct navigation to `/admin` without a valid Admin session must route to login.
- Do not leak Admin data in public page source or browser bundle.

### 11.3 Admin layout

Recommended structure:
- Persistent left navigation/sidebar on desktop.
- Top bar with page title, language selection, profile/session menu.
- Main content region.
- Responsive sidebar/drawer on narrower screens.
- Consistent breadcrumbs for nested detail pages.
- Clear global loading/error state.

Do not use the landing page hero layout as the Admin dashboard layout. Reuse palette, typography and brand identity, but design a distinct operational workspace.

### 11.4 Overview dashboard

PRD-confirmed metrics:
- Total Customers.
- Total Vendors.
- Total Agents.
- Total Orders.
- Order status counts.
- Sales/commission summaries.
- Pending Vendor approvals.
- Pending Agent approvals.
- Pending Agent payouts.
- Recent activity.

UI rules:
- Metrics must come from PostgreSQL-backed API data.
- Do not hardcode numbers or chart arrays.
- Every metric must have a clear label and relevant time scope.
- Recent activity should show meaningful events, not fabricated activity.
- Use charts only when they improve interpretation.
- Provide loading, no-data and error states.
- Avoid decorative graphs without a defined metric.

### 11.5 Customer management

Capabilities:
- View/search Customer accounts.
- View account status.
- View platform-related account records required for operations.
- Suspend/reactivate where permitted.

Data minimization:
- Do not show unnecessary private information.
- Admin may access records needed for platform operations, dispute handling, audit and finance.
- High-impact actions require confirmation and audit.

### 11.6 Vendor management

Capabilities:
- Review applications.
- Approve/reject/suspend Vendors.
- View business details.
- View shop address/map pin.
- View availability.
- Inspect catalogue.

Application detail should make decision-relevant fields clear. Rejection should capture a reason. Approval state must be explicit and timestamped.

### 11.7 Delivery Agent management

Capabilities:
- Review licence documents.
- Approve/reject/suspend Agents.
- View availability.
- View active deliveries.
- View earnings and payout records.

Licence documents:
- Private storage.
- Authorized short-lived access.
- No permanent public URLs.
- Access should be auditable.

### 11.8 Product and category management

Capabilities:
- Create/edit/archive global categories.
- Inspect catalogue.
- Remove inappropriate catalogue content where required.

Rules:
- Categories are global.
- Vendors cannot create categories.
- Do not add multi-image or per-variant stock management controls.
- Preserve historical order snapshots when catalogue entries are removed.

### 11.9 Order management

Capabilities:
- Search/view orders.
- Inspect order status.
- Inspect payment state.
- Inspect fulfilment state.
- Handle administrative cancellation and exception workflows.

UI:
- Filter by supported status and time range.
- Display order reference, Vendor, Customer, fulfilment, payment state and amount.
- Provide a detailed timeline only from real persisted events.
- Admin intervention actions must have confirmation and audit.
- Do not show Customer live tracking/ETA as a feature.

### 11.10 Delivery management

Capabilities:
- View pending/expired/assigned/active/failed deliveries.
- View Agent status.
- View latest operational location.
- Manually intervene/re-publish expired requests.

Rules:
- Latest location only; no route history.
- Location access only for authorized Super Admin operational use.
- Re-publish/intervention must be explicit and audited.
- Exact escalation interaction is deferred; do not invent automated reassignment logic.
- Show OSRM routing errors honestly.

### 11.11 Reviews

- Review list.
- Search/filter where useful.
- View review details.
- Remove inappropriate reviews.
- Confirm before removal.
- Preserve moderation audit record.

### 11.12 Payments and refunds

- View Razorpay Test Mode transactions.
- View Cash/Udhaar records.
- View payment state.
- Review refund decisions.
- Do not imply live production settlement.
- Refund actions require clear amount, order reference, reason and confirmation.
- Server verifies provider outcome.

### 11.13 Pricing and commissions

Super Admin can configure:
- Customer delivery per-kilometre rate.
- Minimum Agent pay.
- Agent per-kilometre rate.
- Global commission basis: product subtotal or total order amount including delivery fee.
- Commission percentage.

UI requirements:
- Show current value and units.
- Explain whether change affects future orders only.
- Require confirmation before saving.
- Display validation and save result.
- Preserve historical order commission snapshots.
- Do not add dynamic pricing recommendations.

### 11.14 Agent payouts

- View weekly payout batches.
- Review.
- Approve.
- Initiate/record manually processed payout.
- Record payout date, amount, transaction reference and status.
- No automated bank/UPI payout integration.
- Avoid duplicate payout records.
- Show reconciliation status.

### 11.15 Reports

- Platform operational and historical reports.
- Use real API/database values.
- Clear time range and metric definitions.
- No PDF/Excel export.
- No predictive analytics.
- Do not show fake charts when there is no data.

### 11.16 Settings and audit logs

Settings:
- Service PIN codes.
- Categories.
- Pricing/commission settings.
- Other approved operational settings.

Audit:
- Actor.
- Action.
- Target.
- Timestamp.
- Outcome.
- Reason where required.

Do not expose secrets or raw private documents in audit views.

---

## 12. Localization and translated content

### 12.1 Supported languages

- English (`en`) — default.
- Kannada (`kn`).
- Hindi (`hi`).

Applies to:
- Customer Android app.
- Shared Vendor & Delivery Agent Android app (Vendor and Agent role experiences).
- Admin dashboard.

### 12.2 Language selection and persistence

- First launch shows language selection.
- English is preselected.
- User can continue or choose Kannada/Hindi.
- Before authentication, retain local preference.
- After authentication, persist preference to user profile.
- Later launches use saved language without prompting again.
- Settings/Profile allows language change at any time.
- Apply change immediately without logout or reinstall.
- Keep preference consistent across authenticated devices.
- Use local fallback when signed out.

### 12.3 Externalized strings

All user-facing strings must live in localization resources. Do not hardcode copy in Flutter widgets or React components.

Include:
- Navigation labels.
- Buttons.
- Form labels.
- Validation.
- Empty states.
- Error messages.
- Dialogs.
- Order states.
- Payment descriptions.
- Accessibility labels.
- Tap-to-Read content labels.
- Settings.
- Help/support content.

Use Flutter ARB resources and an equivalent React/Vite localization resource system.

### 12.4 Translation completeness

- Maintain reviewed translations for all three languages.
- Do not expose raw localization keys.
- Do not silently fall back to English for missing production translations.
- Add CI checks for missing/unused translation keys.
- Keep interpolation variables consistent across languages.
- Preserve meaning, not literal word order.
- Use appropriate Kannada/Hindi terminology for commerce and payment workflows.
- Keep technical product/provider names unchanged where necessary.

### 12.5 Layout expansion

Test all three languages for:
- Button text wrapping.
- Navigation overflow.
- Card height changes.
- Form label wrapping.
- Table column width.
- Dialog sizing.
- Text scaling.
- Mixed Kannada-English text.
- Currency and date formatting.
- Validation message length.

Never truncate a critical order/payment/approval state merely to preserve a one-line layout.

### 12.6 API language behaviour

- API returns stable machine-readable codes.
- Domain state values remain language-neutral.
- Client localizes labels.
- If backend sends user-facing messages, it must support selected locale explicitly.
- Do not put English-only business messages into domain logic.

### 12.7 Language does not change assistant policy

UI language selection does not change the Voice Assistant's separately defined language capabilities, model-routing policy or supported intents. See `VOICE_ASSISTANT.md`.

---

## 13. Accessibility requirements

### 13.1 Platform accessibility

- Support Android TalkBack.
- Support keyboard navigation in Admin web.
- Provide semantic labels for controls.
- Ensure logical focus order.
- Provide visible focus indicators.
- Respect system text scaling.
- Maintain sufficient contrast.
- Avoid communicating meaning by colour alone.
- Avoid tiny tap targets.
- Use reduced-motion preferences where applicable.
- Provide clear form error associations.
- Do not trap keyboard focus except in correctly implemented modal dialogs.

### 13.2 Touch targets

Recommended minimum:
- Android primary interactive targets approximately 48×48 logical pixels.
- Web controls should have comfortable pointer and keyboard targets.
- Provide adequate spacing between destructive and primary actions.
- Do not place two high-impact actions too close together.

### 13.3 Tap-to-Read — PRD-confirmed

Tap-to-Read is an optional app-wide accessibility feature for:
- Customer Android App.
- Shared Vendor/Delivery Agent Android App.
- Admin Dashboard.

It is separate from the AI Voice Assistant and does not replace TalkBack.

Setting path:

```text
Settings/Profile
└── Accessibility
    └── Tap-to-Read
        ├── Enable / Disable
        ├── Stop Speech
        └── Speech Rate
```

Default: Off.

When enabled:
- Tapping supported interactive elements/content items speaks concise accessible label or relevant content.
- Examples: navigation, buttons, shop/vendor names, product names, displayed prices, fulfilment choices, key form labels, order statuses and relevant action feedback.
- Use selected UI language: English, Kannada or Hindi.
- Use corresponding installed Android TTS voice where available.
- Admin web uses supported browser speech capabilities.
- New speech replaces/stops prior speech to prevent overlap.
- Do not read entire screens or long lists automatically.
- Avoid duplicate speech from nested/touch-propagated widgets.
- Reading must not block, delay or change the normal action associated with the tap.
- Provide a stop control and speech-rate adjustment.
- If suitable TTS voice is unavailable, explain the limitation and retain readable on-screen content.
- Do not silently use an unrelated language.

Sensitive-data safeguards:
- Never automatically speak passwords, password fields, OTPs, authentication tokens or payment credentials.
- Do not automatically speak private licence data.
- Avoid announcing private Customer data in shared/public contexts.
- Apply normal role/resource authorization before speech.
- Tap-to-Read must not reveal information the user cannot otherwise access.

Implementation:
- Flutter: centralized `ReadAloudService`, Riverpod preference/state management and `flutter_tts` where appropriate.
- Keep it logically separate from speech recognition, Groq inference, assistant orchestration and tool execution.
- Web: equivalent centralized service using supported browser speech capabilities.
- Do not create a second microphone/assistant workflow for Tap-to-Read.

### 13.4 Accessibility testing

Test:
- TalkBack enabled/disabled.
- Tap-to-Read enabled/disabled.
- Both enabled together.
- Speech interruption and stop.
- Speech rate.
- Kannada/Hindi voice availability.
- Missing voice fallback.
- Large system text.
- Keyboard-only Admin use.
- Screen reader navigation.
- Sensitive field suppression.
- Nested button/list-item speech duplication.
- Tap-to-Read does not prevent normal tap action.

---

## 14. Voice Assistant visual integration

- Assistant is an entry point, not a permanent bottom-navigation tab.
- Customer App voice interaction is voice search from the customer search experience; vendor-scoped assistant tools are exposed only in the Vendor role experience of the shared Vendor & Delivery Agent App. The Agent role has no additional conversational business-action scope confirmed by the PRD. Tap-to-Read is a separate optional accessibility feature in supported apps.
- Show a clear microphone activation state.
- Request microphone permission only when user starts voice input.
- Provide typed input alternative.
- Show listening, processing, responding, unavailable and error states.
- Display recognized text for correction where appropriate.
- Show confirmation UI for sensitive actions.
- Do not imply a command completed until backend tool result confirms it.
- Do not start always-on/background listening.
- Do not merge Tap-to-Read controls into assistant settings in a way that confuses the two features.
- The assistant follows the Groq-only architecture in `VOICE_ASSISTANT.md`.

---

## 15. Motion and animation

### 15.1 General principles

- Motion should clarify state, hierarchy or navigation.
- Keep operational screens fast.
- Avoid animation that delays order acceptance, stock updates or delivery actions.
- Respect reduced-motion settings.
- Do not animate critical status changes without also updating text.
- Avoid continuous decorative animation on dashboards.
- Avoid heavy parallax or 3D effects in transactional mobile screens.

### 15.2 Recommended motion

- Short fade/slide for screen transitions.
- Subtle state transition when an order moves between statuses.
- Small feedback animation for successful action.
- Skeleton shimmer only while loading and with reduced-motion fallback.
- Expand/collapse for secondary details.
- Gentle hover/focus state on web.

These are recommendations; use the existing landing page's motion language for the public landing page and preserve its current animations.

### 15.3 Motion timing

Suggested starting values:
- Micro-interaction: 100–160 ms.
- Standard transition: 180–260 ms.
- Modal/panel: 200–300 ms.

Do not delay backend actions to wait for animation. Do not create a fake success animation before the server confirms success.

---

## 16. Responsive behaviour

### 16.1 Flutter Android

Support common Android phone sizes and screen densities. Test:
- Small phone.
- Typical phone.
- Large phone.
- Tablet-sized layout if supported.

Rules:
- Avoid fixed-height content that clips Kannada/Hindi text.
- Use scrollable forms where necessary.
- Keep primary action visible where practical.
- Avoid horizontal scrolling for primary workflows.
- Ensure bottom navigation does not cover content.
- Respect system insets and keyboard.
- Handle keyboard open/close on long forms.
- Preserve state during rotation/rebuild where relevant.

### 16.2 Admin web

Support:
- Desktop as primary operational environment.
- Laptop widths.
- Tablet/narrow viewport.
- Mobile narrow viewport for basic access and review, without compromising desktop data density.

Suggested responsive behaviour:
- Wide desktop: full sidebar and data tables.
- Medium: collapsible sidebar and reduced table columns.
- Narrow: drawer navigation and stacked detail cards.
- Forms become one column on narrow screens.
- Critical action buttons remain visible and accessible.

Do not hide required Admin functions merely because viewport is narrow.

### 16.3 Public landing page

Preserve existing breakpoints and responsive behaviour. Any Admin Login entry must fit the existing navigation and responsive menu without changing unrelated landing page sections.

---

## 17. Data visualization and charts

Use charts only for PRD-supported historical/reporting information.

Potential valid data:
- Daily/weekly/monthly sales.
- Order counts/status.
- Revenue/commission summaries.
- Product performance.
- Udhaar outstanding.
- Agent earnings/payout records.

Rules:
- Data must come from API/database.
- Include title, units, date range and legend.
- Provide accessible text/table summary where possible.
- Avoid 3D charts and misleading axes.
- Avoid predictive lines, forecasts or demand heatmaps.
- Show no-data state when no records exist.
- Never hardcode demo chart arrays in production components.
- Demo charts must use database-backed seed records.
- No PDF/Excel export.

---

## 18. Asset management and image guidelines

### 18.1 Supplied asset folders

- Existing landing page: `development/landing/`
- Supplied product/banner/other images: root `product_images/`

OpenCode must inspect both before implementing visual surfaces.

### 18.2 Asset inventory

Create an asset inventory containing:
- Original file name.
- File type/format.
- Dimensions.
- File size.
- Intended use.
- Screen/component mapping.
- Whether optimization is required.
- Supabase Storage object key after upload.

### 18.3 Logo rules

- Use supplied official logo.
- Do not redraw.
- Do not alter proportions.
- Do not invent new symbol or wordmark.
- Preserve aspect ratio.
- Use appropriate background/clear space based on supplied asset.
- Do not create unofficial colour variants unless supplied by owner.

### 18.4 Product images

- One image per product in the initial scope.
- Use relevant supplied assets.
- Crop consistently without distorting product.
- Preserve quality while optimizing file size.
- Provide appropriate placeholder only when no approved image exists; placeholder must be visually clear and not masquerade as a real product image.
- Do not add image gallery or multi-image support.

### 18.5 Storage and URLs

- Upload approved assets to Supabase Storage.
- Store object key/reference in PostgreSQL.
- Production UI must use backend-provided storage URL or approved public/signed URL.
- Never reference local filesystem path in production.
- Product image read access may be public as configured.
- Agent licence documents remain private and must not be rendered as public assets.
- Do not place Supabase service-role key in the client.

---

## 19. Forms and interaction patterns

### 19.1 Form structure

- Group related fields.
- Use clear labels above or beside fields.
- Do not rely only on placeholder text.
- Mark required fields.
- Explain format requirements near the field.
- Validate on submit and at appropriate blur/change points.
- Preserve user input after recoverable errors.
- Use correct keyboard type for email, phone, numbers and currency.
- Do not use numeric keyboard for PIN code if it would remove leading zeroes or otherwise alter string values.

### 19.2 Destructive actions

- Use explicit action label (e.g. “Reject Vendor”, not “Yes”).
- State what happens.
- Require reason where PRD/API requires it.
- Show final backend result.
- Avoid optimistic irreversible UI.

### 19.3 Financial forms

- Display currency.
- Use decimal-safe formatting.
- Do not allow negative amount where invalid.
- Clearly distinguish amount due, amount paid, outstanding and available credit.
- Confirm repayment/refund/payout operations as appropriate.
- Do not imply that entering an amount completes a payment.

### 19.4 Order actions

- Display only actions valid for current state.
- Disabled actions must explain why where useful.
- Refresh state after conflict.
- Prevent repeated submissions.
- Show server deadline where applicable.
- Client countdown is not authoritative.

---

## 20. Performance and perceived responsiveness

- Keep first meaningful screen responsive.
- Lazy-load non-critical images and Admin modules where appropriate.
- Use image caching with safe cache policies.
- Avoid rebuilding entire lists on small state changes.
- Paginate long Admin/customer/order lists.
- Debounce search requests without losing user intent.
- Cancel stale search requests where possible.
- Avoid loading all historical orders/reports at once.
- Keep animation lightweight on lower-end Android devices.
- Do not delay primary actions for visual effects.
- Show cached content only where its freshness is clear; do not present stale stock/payment status as current.
- Do not implement offline-first business operations or queued offline state changes.

---

## 21. UI state and backend consistency

The UI must reflect backend-confirmed state.

Examples:
- Vendor Online/Offline: update only after API success.
- Product stock: show latest server quantity after update.
- Order Accepted: only after backend transaction confirms.
- UPI Paid: only after server-side Razorpay verification.
- Udhaar balance: only after ledger posting.
- Delivery Assigned: only after atomic Agent acceptance.
- Delivered: only after backend records Agent action.
- Agent earnings: only after eligible completion and server calculation.
- Payout Paid: only after Admin records the manual payout.

If an API returns a conflict:
1. Do not force the local state.
2. Refresh the resource.
3. Explain the current state.
4. Offer only valid next actions.

---

## 22. Design system implementation guidance

### 22.1 Flutter structure

Recommended structure; adapt to each of the two independent Flutter projects — the Customer App includes customer features, and the shared Vendor & Delivery Agent App includes the separate Vendor and Agent role experiences:

```text
lib/
  app/
    app.dart
    router/
    theme/
      app_theme.dart
      customer_theme.dart
      vendor_theme.dart
      semantic_tokens.dart
    localization/
      l10n/
      locale_controller.dart
  core/
    widgets/
    accessibility/
      read_aloud_service.dart
      tap_to_read_controller.dart
    feedback/
    formatting/
  features/
    auth/
    customer/
      home/
      discovery/
      cart/
      checkout/
      orders/
      profile/
      reviews/
      weather/
    # Shared Vendor & Delivery Agent App roles only:
    vendor/
      dashboard/
      products/
      inventory/
      orders/
      udhaar/
      reports/
    agent/
      dashboard/
      requests/
      deliveries/
      earnings/
    assistant/ (Vendor-role tools only; no Agent conversational business-action scope)
```

Requirements:
- Use shared semantic components.
- Keep Customer and Vendor/Agent role themes distinct.
- Use Riverpod for shared state where project architecture requires it.
- Keep Tap-to-Read service separate from Assistant module.
- Centralize typography, spacing, radii and colour tokens.
- Do not duplicate order/payment status rendering logic.

### 22.2 React Admin structure

Recommended structure:

```text
src/
  app/
    router/
    providers/
    auth/
    localization/
    theme/
  components/
    layout/
    navigation/
    forms/
    tables/
    feedback/
    accessibility/
  features/
    landing/
    admin-auth/
    overview/
    customers/
    vendors/
    agents/
    catalogue/
    orders/
    deliveries/
    reviews/
    payments/
    pricing/
    payouts/
    reports/
    service-pincodes/
    settings/
    audit/
```

This is a target organization, not permission to destroy the existing landing page structure. Inspect and adapt the current repository first.

### 22.3 Shared design tokens

Maintain a single documented source for:
- Colour.
- Typography.
- Spacing.
- Radius.
- Elevation.
- Breakpoints.
- Focus ring.
- Motion timing.
- Status semantic mapping.

Use platform-specific token adapters if Flutter and web need different implementation syntax.

---

## 23. UI acceptance criteria

### Global and branding

- [ ] Official logo is preserved.
- [ ] Customer palette matches PRD tokens.
- [ ] Vendor palette is configurable and not based on invented final values.
- [ ] Admin palette matches existing landing page.
- [ ] Landing page is preserved.
- [ ] Product assets are inventoried and mapped.
- [ ] No local filesystem paths appear in production UI.

### Navigation and workflows

- [ ] Customer bottom navigation is Home, Explore, Cart, Orders, Profile.
- [ ] Assistant is not a permanent bottom-nav tab.
- [ ] Vendor and Agent share one Flutter app with separate role-based interfaces, navigation, dashboards and permissions selected from the authorized role after authentication.
- [ ] Public landing page and protected Admin Dashboard are separate surfaces.
- [ ] Admin Login is accessible from landing page.
- [ ] Successful Super Admin login routes to protected Admin Overview.

### Customer

- [ ] First launch language selection with English preselected.
- [ ] Vendor discovery uses saved PIN location and OSRM road distance.
- [ ] Offline Vendors remain visible but cannot accept new orders.
- [ ] Single saved address.
- [ ] Single-Vendor cart guard.
- [ ] Delivery/Pickup controls respect Vendor settings.
- [ ] Pickup fee is zero.
- [ ] Payment methods are UPI, Cash or Udhaar only.
- [ ] Customer Udhaar shows balance only.
- [ ] Customer sees order status only, no live map/ETA/route.
- [ ] Cancellation follows PRD stage rules.
- [ ] Reviews only after Delivered/Picked Up.
- [ ] Weather is informational and never fabricated.

### Vendor

- [ ] Dashboard includes required operational summaries.
- [ ] Online/Offline is manual.
- [ ] Delivery/Pickup toggles are independent.
- [ ] Product CRUD and soft delete work.
- [ ] One image per product.
- [ ] Variants share product stock.
- [ ] No Vendor-created categories.
- [ ] Stock reservation timing is represented correctly.
- [ ] 10-minute Vendor response state is clear.
- [ ] UPI 10-minute window starts only after acceptance.
- [ ] Mark Ready precedes delivery request.
- [ ] Customer list shows only permitted fields.
- [ ] Udhaar UI shows current balance, not transaction history.
- [ ] Reports are historical and have no export controls.

### Agent

- [ ] Agent application includes mandatory licence upload.
- [ ] Licence document is private.
- [ ] Only approved Agent can become Available.
- [ ] Active-delivery cap is visible.
- [ ] Delivery request includes pickup, destination, valid OSRM distance and earnings.
- [ ] First-acceptance-wins conflict is handled clearly.
- [ ] Agent manually sequences active deliveries.
- [ ] Pickup/Delivered/Failed actions are available at valid states.
- [ ] GPS updates only during active delivery and every 30 seconds.
- [ ] Only latest location is stored.
- [ ] No Customer live tracking.
- [ ] Earnings use required formula.
- [ ] Payouts are shown as manually processed records.

### Admin

- [ ] Overview shows database-backed metrics.
- [ ] Customer, Vendor and Agent management exists.
- [ ] Vendor/Agent approvals and rejections are supported.
- [ ] Licence document access is protected.
- [ ] Categories and service PIN codes are manageable.
- [ ] Orders and delivery exceptions are visible.
- [ ] Reviews can be moderated.
- [ ] Payment/refund records are visible.
- [ ] Pricing/commission settings are manageable.
- [ ] Weekly Agent payout records can be reviewed/approved/recorded.
- [ ] Audit logs are accessible.
- [ ] No automated bank payout UI.
- [ ] No PDF/Excel export.
- [ ] No predictive analytics.

### Localization and accessibility

- [ ] English, Kannada and Hindi available throughout all clients.
- [ ] Preference persists across authenticated devices.
- [ ] Language changes without logout/reinstall.
- [ ] No missing production translations or raw keys.
- [ ] Tap-to-Read is off by default.
- [ ] Tap-to-Read is separate from AI Assistant.
- [ ] Tap-to-Read does not interfere with TalkBack.
- [ ] Sensitive data is not automatically spoken.
- [ ] Stop and speech-rate controls work.
- [ ] Read-aloud does not block normal actions.
- [ ] Keyboard navigation and focus work in Admin web.

---

## 24. Visual QA and regression checklist

For each screen:
- [ ] Correct role theme.
- [ ] Correct locale.
- [ ] Correct typography and line height.
- [ ] No clipping or overflow.
- [ ] Correct loading state.
- [ ] Correct empty state.
- [ ] Correct error state.
- [ ] Correct disabled state.
- [ ] Correct backend-confirmed status.
- [ ] No hardcoded production mock data.
- [ ] No fabricated provider data.
- [ ] Accessible labels.
- [ ] Tap target size.
- [ ] Keyboard/focus support where applicable.
- [ ] Reduced-motion behaviour.
- [ ] Small-screen layout.
- [ ] Large-screen layout.
- [ ] Screenshot regression for critical flows.

Critical end-to-end UI flows:
1. First launch → language selection → Customer registration.
2. Customer sign-in → saved address → Home discovery.
3. Search Vendor/Product → product detail → single-Vendor cart.
4. Checkout → Delivery/Pickup → payment selection.
5. Order placed → Vendor response → Customer status.
6. Vendor application → Admin approval.
7. Vendor add product → update stock → accept order → Ready.
8. Udhaar approval → Udhaar order → repayment.
9. Agent application/licence upload → Admin approval.
10. Agent Available → request → accept → pickup → delivered.
11. Failed delivery → return to Vendor and financial state.
12. Admin review/refund/payout/pricing workflows.
13. English/Kannada/Hindi switching on each client.
14. Tap-to-Read and TalkBack interaction.
15. Landing page regression after Admin integration.

---

## 25. OpenCode implementation instructions

OpenCode must:

1. Read `PRD.md`, `ARCHITECTURE.md`, `API_SPECIFICATION.md` and `SECURITY.md` before implementing UI.
2. Inspect the existing repository and identify both Flutter projects' app structures, routing, design tokens and working screens.
3. Inspect `development/landing/` and preserve the existing landing page. Do not rebuild it from scratch.
4. Inspect root `product_images/` and create an asset inventory/mapping before placing images.
5. Preserve the official logo exactly.
6. Use the exact Customer palette from the PRD.
7. Use the existing landing page palette for Admin; do not invent new Admin hex values.
8. Keep Vendor palette configurable until owner supplies the reference.
9. Build localization resources for English, Kannada and Hindi before completing screen copy.
10. Ensure the first-launch language selection and cross-device preference work.
11. Implement Tap-to-Read as a separate accessibility subsystem, not as part of the AI Assistant.
12. Use semantic reusable components and role-specific themes.
13. Implement all loading/empty/error/success/disabled states.
14. Bind product, order, dashboard, report and chart content to backend data.
15. Do not hardcode business mock arrays in production UI.
16. Use database-backed demo seed records for judging.
17. Keep business actions disabled when server state disallows them.
18. Do not add excluded features or extra provider integrations.
19. Verify all three languages on physical Android devices and common browsers.
20. Run visual regression checks on the landing page after Admin integration.
21. Update this document if a confirmed design decision changes.

---

## 26. Deferred design decisions

The following are intentionally not finalized in the PRD:

- Final Vendor role palette for the shared Vendor & Delivery Agent app.
- Exact Admin/landing page palette token reference (must be read from supplied landing page during development).
- Exact typography family/brand font, provided script coverage and readability are met.
- Exact Admin hosting provider.
- Final layout density and chart presentation.
- Exact breakpoints beyond platform testing needs.
- Detailed UI for delivery request expiry escalation.
- Tap-to-Read cross-device persistence implementation details, while the preference itself must persist as required.
- Exact TTS fallback behaviour for devices without a suitable Kannada/Hindi voice.
- Final support/help content.

Do not invent owner decisions. Use configurable tokens and clearly mark provisional choices.

---

## 27. Related documents

- `PRD.md` — authoritative product requirements.
- `IMPLEMENTATION_PLAN.md` — implementation phases and milestones.
- `ARCHITECTURE.md` — system boundaries and technology.
- `DATABASE.md` — persistent data model.
- `API_SPECIFICATION.md` — backend endpoints and response contracts.
- `SECURITY.md` — privacy and access control.
- `INTEGRATIONS.md` — provider integration behaviour.
- `VOICE_ASSISTANT.md` — assistant-specific architecture and UI interactions.
- `TESTING.md` — test strategy and acceptance verification.
- `DEPLOYMENT.md` — environments and release process.
- `IMAGE.md` — asset inventory and image storage.
- `DEMO_DATA.md` — database-backed judging data.
- `AGENTS.md` — OpenCode instructions.

**Final rule:** Implement the PRD's product behaviour exactly, preserve the existing landing page and supplied brand assets, and make every screen usable in English, Kannada and Hindi. Visual polish must never obscure business state, bypass authorization, fabricate data or introduce excluded functionality.
