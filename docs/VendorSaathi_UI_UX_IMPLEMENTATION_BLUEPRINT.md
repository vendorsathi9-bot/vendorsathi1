# VendorSaathi --- A-to-Z UI/UX Design & Implementation Blueprint

**File:** `docs/UI_UX_IMPLEMENTATION_BLUEPRINT.md`\
**Document type:** Detailed screen-by-screen product UI specification\
**Status:** Master implementation blueprint\
**Platforms:** Customer Android app; Vendor & Delivery Agent Android
app; Super Admin web dashboard; existing public landing page\
**Mobile stack:** Flutter + Dart + Riverpod\
**Web stack:** React + Vite\
**Backend:** One shared Go backend\
**Data:** One shared PostgreSQL database on Supabase; Supabase Storage
for approved media

> **Implementation rule:** This document defines the intended experience
> and layout. Existing source code, approved product/API/database
> documents, and server contracts remain authoritative for capabilities
> and data. If a required field, endpoint, permission, state, or asset
> does not exist, do not invent it. Record the gap and render a truthful
> unavailable state.

------------------------------------------------------------------------

# PART A --- PRODUCT STRUCTURE AND NON-NEGOTIABLE RULES

## A1. Product surfaces

VendorSaathi has exactly two Android applications:

1.  **Customer Android app:** an independent Flutter project.
2.  **Vendor & Delivery Agent Android app:** a second independent
    Flutter project containing two role-based workspaces:
    -   Vendor workspace.
    -   Delivery Agent workspace.

The **Super Admin Dashboard** is a React + Vite web application.

The **Vendor Dashboard** is the primary home/operations screen inside
the Vendor workspace of the second Android app. It is not a third
application.

The existing public landing page is in `development/landing/`. Inspect
and preserve it. Do not replace it with a generic new landing page.

## A2. Shared architecture

-   Exactly one shared Go backend.
-   Exactly one shared PostgreSQL database.
-   Supabase platform for database/storage as already approved.
-   Flutter clients use the established repository/service/API
    architecture and Riverpod.
-   React Admin uses the existing web architecture and component system.
-   All roles use the same backend with server-enforced role
    permissions.
-   Never create separate Customer, Vendor, Agent, or Admin backends.
-   Never create a separate Delivery Agent Android app.
-   Never use client-side visibility as authorization.

## A3. Product rules the UI must preserve

-   Cart is single-vendor only.
-   Vendor response timeout is 10 minutes.
-   UPI payment starts only after Vendor acceptance.
-   UPI payment timeout is 10 minutes after the payment step starts.
-   Stock reservation happens at Vendor acceptance according to backend
    logic.
-   Payment success is based on server-side Razorpay verification.
-   Cash handover Agent-to-Vendor confirmation follows the backend
    workflow.
-   Customer Udhaar UI shows balance; do not expose ledger internals.
-   No customer live delivery map or live ETA.
-   Vendors marked Offline may remain discoverable but cannot accept new
    orders.
-   Delivery and Pickup availability toggles are independent.
-   Pickup fee is zero.
-   Delivery request is created only after Vendor marks order Ready.
-   Delivery Agent acceptance window is 10 minutes; first valid
    acceptance wins atomically.
-   Active-delivery cap is backend-enforced.
-   Agent GPS updates every 30 seconds during active delivery; only
    latest location is retained.
-   Agent earnings use backend-calculated
    `max(minimum pay, OSRM road distance × configured agent rate)`.
-   Customer delivery fee uses backend-calculated OSRM road distance ×
    configured customer rate.
-   Commission snapshot applies according to backend contract.
-   No GST in the demo project.
-   No AI forecasting/recommendations, dynamic pricing, split tender,
    loyalty/coupons, offline-first order operations, automatic agent
    bank payouts, marketplace split payouts, vendor-created categories,
    or other excluded capabilities.
-   No Google Maps; use approved OpenStreetMap/OSRM approach.
-   No unapproved push/SMS/general email channels.
-   Do not imply any excluded capability exists.

## A4. Truthful UI states

Every data-driven screen must distinguish: - Loading. - Loaded with
data. - Loaded with no data. - Partial data. - Error. -
Offline/unavailable. - Permission denied. - Action pending. - Action
succeeded (server confirmed). - Action failed. - Action outcome unknown
(for timeout/connection loss).

Never display zero, success, or completion merely because an API call
failed or returned no data. Do not fabricate metrics, reviews, ratings,
products, vendor availability, payments, order states, GPS, or provider
responses.

------------------------------------------------------------------------

# PART B --- DESIGN SYSTEM: EXACT RULES

## B1. Brand direction

The visual language should be: - Trustworthy, local, practical, modern,
approachable. - Clear rather than decorative. - Friendly for first-time
smartphone users. - Efficient for vendors and delivery agents. - Calm,
information-dense, and auditable for Admin.

Avoid: - Excessive gradients, glassmorphism, neon, oversized shadows. -
Decorative animations and unnecessary carousels. - Tiny text and
low-contrast labels. - Icon-only critical actions. - Fake graphs, fake
ratings, and arbitrary percentage changes. - Different visual languages
across related VendorSaathi surfaces.

## B2. Colour tokens

Use one centralized token file per client platform. The values below are
the proposed baseline; inspect the existing landing page first and
reconcile with its approved brand palette before implementation.

  ------------------------------------------------------------------------
  Token                    Hex                     Usage
  ------------------------ ----------------------- -----------------------
  `brand.primary`          `#176B52`               Main CTA, selected
                                                   navigation, key brand
                                                   action

  `brand.primaryPressed`   `#10513F`               Pressed/strong state

  `brand.primarySoft`      `#E7F3EE`               Soft selected
                                                   background

  `brand.accent`           `#F2B544`               Limited promotional
                                                   accent

  `text.primary`           `#18231F`               Main text

  `text.secondary`         `#59665F`               Supporting text

  `text.muted`             `#78837D`               Non-essential metadata

  `surface.canvas`         `#F7F9F7`               App/page background

  `surface.card`           `#FFFFFF`               Cards and dialogs

  `surface.subtle`         `#F0F4F1`               Secondary sections

  `border.default`         `#DCE5DF`               Borders/dividers

  `state.success`          `#247A4D`               Success

  `state.warning`          `#A96812`               Warning

  `state.danger`           `#B42318`               Error/destructive

  `state.info`             `#2563A6`               Informational

  `overlay.scrim`          `#18231F` at 48%        Modal background
                                                   overlay
  ------------------------------------------------------------------------

Rules: - Normal text and controls meet WCAG AA contrast. - Status uses
text plus colour, not colour alone. - Accent yellow is not an error
colour. - Red is reserved for actual error/destructive/urgent states. -
Keep the same semantic colour meaning across every app. - Do not assign
random colours to individual KPI cards.

## B3. Typography scale

Use a legible sans-serif font with full glyph coverage for supported
Indian languages. Inspect existing fonts and licensing before adding
one.

  Token             Mobile        Web Weight    Usage
  ------------- ---------- ---------- --------- ----------------------
  `display`           32sp       32px 700       Onboarding hero only
  `h1`                24sp       24px 700       Page/screen title
  `h2`                20sp       20px 600       Section heading
  `h3`                18sp       18px 600       Card heading
  `bodyLarge`         16sp       16px 400       Important body
  `body`              14sp       14px 400       Default body
  `label`             14sp       14px 600       Form/control label
  `caption`           12sp       12px 400/500   Metadata only
  `button`        14--16sp   14--16px 600       Button text

-   Flutter must respect system font scaling.
-   Web uses rem-based sizing.
-   Never truncate critical labels without an accessible full label.
-   Allow multi-line text in translated UI.
-   Avoid all-caps paragraph text.

## B4. Spacing scale

Use 4-point increments only unless an existing design system has a
documented reason otherwise.

  Token          Value
  ------------ -------
  `space.1`          4
  `space.2`          8
  `space.3`         12
  `space.4`         16
  `space.5`         20
  `space.6`         24
  `space.8`         32
  `space.10`        40
  `space.12`        48
  `space.16`        64

Default page padding: - Mobile: 16dp left/right. - Tablet: 24dp. -
Desktop: 24--32px. - Card padding: 16dp mobile, 20--24px desktop. -
Section gap: 24px. - Related control gap: 8--12px.

## B5. Shape, borders, elevation

  Component                        Radius Border/elevation
  ---------------------- ---------------- --------------------
  Small chips                         999 No shadow
  Inputs                           10--12 1px border
  Buttons                          10--12 No default shadow
  Product/vendor cards             12--16 1px subtle border
  Metric cards                         12 1px subtle border
  Dialogs                          16--20 Moderate elevation
  Bottom sheets            20 top corners Modal scrim
  Image thumbnails                  8--12 No shadow
  Avatars                          Circle Neutral fallback

Prefer borders and surface contrast over heavy shadows.

## B6. Buttons

Variants: - Primary: filled brand green; one per major section/action
group. - Secondary: neutral/outlined. - Tertiary: text action. -
Destructive: danger colour, used only for destructive actions. - Icon
button: square hit area, accessible label and tooltip. - Disabled:
visibly disabled and not clickable. - Loading: preserve button width;
show progress and prevent duplicate submission.

Mobile button height: 48--52dp. Admin web button height: 40--44px.
Full-width primary buttons on narrow mobile forms.

## B7. Icon system and placement rules

Use one outline icon family consistently. If the existing project uses
Lucide, Material Symbols, or another established set, retain that family
rather than mixing packs. The following are semantic icon choices; map
them to exact installed library names.

  Meaning               Icon concept             Placement
  --------------------- ------------------------ -------------------------------------------------
  Home                  house                    First bottom-nav item
  Search                search                   Search field leading edge; Search tab
  Orders                receipt/list             Orders bottom-nav item
  Account               user-circle              Account tab/profile
  Cart                  shopping-bag/cart        Header action when cart has items
  Notifications         bell                     App bar right side
  Location              map-pin                  Location header and selector
  Voice search          mic                      Search field trailing edge, only if implemented
  Read aloud            volume-2                 Accessibility/Tap-to-Read control
  Store                 store                    Vendor identity/empty state
  Product               package                  Product/inventory
  Delivery              bike/truck               Delivery mode/task
  Pickup                shopping-bag             Pickup mode
  Clock                 clock                    Time/expiry metadata
  Success               check-circle             Confirmed successful state
  Warning               alert-triangle           Warning/action needed
  Error                 alert-circle             Failed/error state
  Close                 x                        Dialog/sheet close
  Back                  arrow-left               Leading app-bar control
  More                  ellipsis                 Secondary actions
  Filter                sliders-horizontal       Filter control
  Sort                  arrow-up-down            Sort control
  Edit                  pencil                   Editable records
  Delete                trash-2                  Destructive record action
  Upload                upload-cloud             Upload controls
  Camera                camera                   Capture image if supported
  Eye                   eye                      Show/hide non-secret value only
  Password visibility   eye/eye-off              Password field
  Logout                log-out                  Account menu
  Help                  circle-help              Help/support
  Settings              settings                 Settings page
  Menu                  menu                     Responsive web sidebar
  Chevron               chevron-right/down       Drill-down/expand
  Refresh               refresh-cw               Retry/refresh
  Calendar              calendar-days            Date filters
  User group            users                    Customer/agent counts
  Chart                 chart-no-axes-combined   Analytics
  Shield                shield-check             Security/verified state
  Wallet                wallet                   Payment/earnings
  Rupee                 Indian rupee             Money context where needed

Icon rules: - Standard mobile icon size: 24dp in navigation; 20--22dp in
compact rows; 16dp for metadata. - Standard web icon size: 20px; 16px in
compact controls. - Navigation icons are centred above/beside their
labels according to platform convention. - Icon-only buttons must have
48dp mobile hit targets and accessible names. - Never place a decorative
icon before every line of text. - Never use an icon without a label for
Pay, Accept, Reject, Cancel, Complete, Confirm, Approve, Suspend, or
Delete. - Status icons appear immediately before status text. - Leading
icons appear inside search/input controls; trailing icons are reserved
for clear, visibility, dropdown, or voice actions. - Do not use emoji as
functional icons.

## B8. Image and media standards

### Image placement and dimensions

  --------------------------------------------------------------------------
  Image type         Placement                        Ratio Recommended
                                                            display
  ------------------ ---------------- --------------------- ----------------
  Product thumbnail  Leading/left of                    1:1 64--80dp
  in list            product row                            

  Product image in   Top of product                     1:1 Width of card
  grid               card                                   

  Product detail     Top of detail                      1:1 Up to available
  image              page                                   width

  Vendor logo/avatar Vendor card                        1:1 48--64dp
                     leading area                           

  Vendor hero/cover  Top of vendor                     16:9 Full content
                     detail if asset                        width
                     exists                                 

  Home promotion     Home banner slot                  16:9 Full content
  banner                                                    width

  Category           Category tile                      1:1 40--56dp
  image/icon                                                

  Agent avatar       Profile/header                     1:1 40--56dp

  Admin user avatar  Table/detail                       1:1 32--40px

  Licence/document   Secure review                 Original Fit contain,
  preview            view                                   never crop
                                                            identity details
  --------------------------------------------------------------------------

Image rules: - Use assets in `product_images/` where they correspond to
the item. - Product images use square crop; do not stretch. - Use
`cover` for photographic cards when crop is safe; use `contain` for
products/documents that must remain fully visible. - Use neutral
placeholder image/skeleton when missing; never invent a real
product/vendor image. - Show image loading and failure states. - Do not
render broken-image icons. - Admin document previews must respect
permission and private storage access. - Upload to Supabase Storage
using the approved backend/client contract. Do not save production local
file paths. - Use stable storage object references returned by the
backend. - Avoid unnecessary full-resolution images in list rows. -
Provide meaningful alt text/semantics; decorative images are excluded
from screen-reader order.

## B9. Elevation and overlay layering

Use a consistent layer hierarchy: 1. Page background. 2. Cards/sections.
3. Sticky app bar/navigation. 4. Dropdown menus/popovers. 5. Bottom
sheets/dialogs. 6. Modal scrim.

Do not allow dropdowns to render behind cards or app bars. Modal dialogs
must trap focus on web and return focus to the trigger when closed.

## B10. Motion

-   Routine transitions: 150--250ms.
-   Avoid animations that delay an action.
-   Respect reduced-motion settings.
-   No flashing, pulsing, or looping decoration for ordinary statuses.
-   Loading indicators must not imply progress percentages without
    measurable progress.

------------------------------------------------------------------------

# PART C --- SHARED NAVIGATION AND APP SHELLS

## C1. Customer app shell

-   Safe-area aware.
-   App bar appears on Home/Search/Orders/Account where appropriate.
-   Bottom navigation fixed above system navigation area.
-   Main content scrolls independently.
-   Cart badge appears on the cart action when item count \> 0.
-   Back navigation returns to the previous logical screen and preserves
    safe search/filter/cart state.

Customer bottom navigation: 1. Home --- house icon. 2. Search --- search
icon. 3. Orders --- receipt/list icon. 4. Account --- user-circle icon.

Each item has icon and text label. Selected state uses brand primary;
unselected state uses secondary text. Never use icon-only bottom
navigation.

## C2. Vendor/Agent app shell

Vendor role bottom navigation: 1. Dashboard --- layout-dashboard/home
icon. 2. Orders --- receipt icon. 3. Products --- package icon. 4.
Udhaar --- wallet/ledger icon. 5. More --- ellipsis icon.

Agent role bottom navigation: 1. Tasks --- clipboard-list icon. 2.
Earnings --- wallet icon. 3. Profile --- user-circle icon.

Role resolution must come from authenticated server/session data. Do not
show role switching unless explicitly authorized.

## C3. Admin web shell

Desktop: - Fixed/collapsible left sidebar, approximately 248px expanded
and 72px collapsed. - Top bar height approximately 64px. - Main content
max width appropriate to data density; use full width for tables. - Page
padding 24--32px. - Sidebar icons 20px, text 14px. - Active nav item
uses soft brand background and brand text. - Keep current page label
visible when sidebar is collapsed through tooltip/accessible label.

Tablet: - Sidebar collapses to drawer/rail. - Tables adapt to fewer
columns.

Mobile: - Sidebar becomes drawer. - Top bar shows menu, page title,
notification/profile controls as space allows. - Wide tables become
cards or controlled horizontal scroll with clear cue.

Admin sidebar order: 1. Overview 2. User Management 3. Vendor Management
4. Delivery Agents 5. Products & Categories 6. Order Management 7.
Delivery Management 8. Reviews & Disputes 9. Notifications 10. Payments
11. Commissions & Pricing 12. Settlements & Payouts 13. Platform
Settings 14. Roles & Permissions 15. Activity Logs

Only render links the current admin is authorized to see, but enforce
permissions again on backend.

------------------------------------------------------------------------

# PART D --- CUSTOMER APP: SCREEN-BY-SCREEN BLUEPRINT

## D1. Splash and startup

Layout: - Full-screen canvas. - VendorSaathi logo centred. - Small
progress indicator near lower centre only while startup work is
active. - No marketing copy or unnecessary buttons. - Resolve
auth/session, app config, and language before routing. - If startup
fails, show retry and a plain-language explanation. - Do not remain on
splash indefinitely.

## D2. First-launch language selection

Layout: 1. Back/close only if navigation allows. 2. Heading: "Choose
your language". 3. Supporting text explaining language can be changed
later. 4. Large language option rows/cards with language name in its own
script and English name. 5. Selected radio/check indicator at trailing
edge. 6. Full-width "Continue" button fixed near bottom, respecting safe
area.

Interaction: - Default English selected. - Save selection through
approved preference mechanism. - Apply translated UI immediately after
selection. - Do not use flags as the only language identifier.

## D3. Location permission explanation and selector

Pre-permission screen: - Location pin illustration/icon. - Heading
explaining nearby vendor discovery/delivery. - Short explanation. -
Primary "Use my location" action. - Secondary "Choose location
manually".

After denial: - Explain that manual selection remains available. -
Provide retry only after user action. - Do not repeatedly prompt.

Location selector: - Search/address field at top. - Current-location
action. - Saved/recent locations only if supported. - Search result list
with address/area. - Selected location confirmation button. - Do not
invent map pins or coordinates.

## D4. Authentication screens

Use approved authentication contract. Do not invent OTP or OAuth
mechanics.

Phone entry: - App bar/back. - Heading and short purpose text. - Country
code + phone input. - Clear label, numeric keyboard. - Primary Continue
button. - Privacy/help link if existing product policy supports it.

OTP: - Heading. - Phone destination confirmation (masked). - OTP input
with accessible digit grouping. - Resend state/timer only if backend
provides it. - Verify button. - Error inline. - Never read OTP aloud via
Tap-to-Read.

## D5. Customer Home

Top-to-bottom layout: 1. **Header row:** location label and dropdown/pin
at left; notification bell at right. 2. **Search bar:** full width below
header; search icon leading; placeholder "Search products or vendors";
clear icon when text exists; microphone trailing only if voice search is
implemented. 3. **Promotion banner slot:** full width, 16:9 ratio; image
background/cover; readable overlay or content panel; heading, concise
supporting line, CTA. Only active backend-provided campaigns. If no
campaign, collapse the slot rather than showing fake content. 4.
**Category section:** heading "Shop by category"; optional "See all";
horizontal list of square image/icon tiles, label below each. 5.
**Nearby vendors section:** heading "Nearby vendors"; optional "See
all"; vertically stacked or horizontally browsable cards according to
available width. Each card: 56--64dp logo at leading edge;
name/category; status and delivery/pickup labels; chevron trailing. Do
not show false ratings. 6. **Featured section:** only if API provides
it; use product/vendor cards consistent with the rest of app. 7.
**Bottom navigation:** Home, Search, Orders, Account.

Spacing: - 16dp horizontal page padding. - 20--24dp between major
sections. - 8--12dp between related labels. - Cards use 12--16dp
internal padding.

Home states: - Loading: skeleton for header, search, banner, categories,
vendor cards. - Empty: explain no nearby vendors; action to change
location. - Error: retry; preserve selected location. - Location denied:
manual selection prompt. - Offline: cached content only if existing
architecture explicitly supports it; otherwise truthful unavailable
state.

## D6. Search screen

Layout: 1. App bar/title and back where needed. 2. Search input at top,
leading search icon, trailing clear; mic only if implemented. 3.
Optional recent searches only if product stores them. 4. Optional
category shortcuts if API provides them. 5. Results list/grid. 6.
Filter/sort control only for implemented backend filters.

Search result product row: - 64dp square image at left. - Name and
vendor below/near title. - Price/unit. - Availability text. - Add action
at trailing edge.

Search result vendor row: - 56dp square logo. - Vendor name/category. -
Open/offline status. - Delivery/Pickup indicators. - Chevron.

Empty results: - Search icon illustration. - "No results found". -
Suggest checking spelling or changing search. - Clear search action.

Do not silently change location during search.

## D7. Category listing

-   App bar with category title.
-   Optional category image/banner only if available.
-   Product grid/list.
-   Sort/filter controls only if supported.
-   Product card: square image, name, price/unit, availability, add
    control.
-   Loading skeletons must match card geometry.
-   Empty category explains no available products.

## D8. Vendor detail

Top-to-bottom: 1. Back button and optional share only if implemented. 2.
Vendor cover image 16:9 only if an approved asset exists; otherwise
compact identity header. 3. Vendor logo 56--72dp, business name,
category. 4. Status row: Online/Offline/Closed with text. 5. Delivery
and Pickup availability as separate labelled chips. 6.
Location/address/area as permitted. 7. Product category tabs/list. 8.
Products list/grid. 9. Search within vendor only if supported.

Offline vendor: - Keep discoverable if backend returns it. - Show clear
"Not accepting orders right now". - Disable Add/checkout actions. - Do
not hide the vendor or imply availability.

## D9. Product detail

Layout: 1. Back/navigation. 2. Large square product image at top; use
contain/cover according to image type. 3. Product name (H1/H2). 4. Price
and unit prominently beneath name. 5. Availability status. 6.
Description. 7. Quantity selector row: minus, quantity, plus. 8.
Full-width Add to cart button near bottom; sticky only if it does not
cover content. 9. Optional variant selector only if approved schema
supports variants.

When unavailable: - Disable Add. - Show reason if backend provides it. -
Do not allow stale client state to bypass validation.

## D10. Cart

Layout: 1. App bar "Your cart". 2. Vendor identity row; cart vendor is
singular. 3. Product rows: 64dp image, name, unit price, quantity
stepper, line total, remove action. 4. Subtotal. 5. Delivery/Pickup
selector if vendor supports both. 6. Delivery location summary if
delivery chosen. 7. Fee and total summary using backend values. 8.
Primary "Continue"/"Proceed to checkout" button. 9. Bottom navigation
hidden on checkout/cart flow if existing navigation pattern calls for
focused flow.

Cross-vendor add: - Modal/bottom sheet: "Your cart contains items from
another vendor." - Explain clearing cart removes existing items. -
Buttons: "Keep current cart" (secondary) and "Clear cart and add item"
(primary). - Never silently replace cart.

Stock/price changed: - Inline warning on affected line. - Show old/new
only if API returns both. - Require review before proceeding.

## D11. Checkout

Single scrollable page or short step flow; do not create unnecessary
steps.

Sections: 1. Order summary with vendor and item count. 2. Fulfilment
selector: - Delivery card with truck/bike icon and label. - Pickup card
with bag/store icon and label. - Disabled option explains unavailable.
3. Delivery address/location section only when Delivery selected. 4. Fee
breakdown. 5. Payment method choices supported by backend. 6. Total. 7.
Primary "Place order" button. 8. Terms/help text only if approved.

Rules: - Pickup fee = ₹0. - Delivery fee comes from backend-calculated
OSRM road distance and configured customer rate. - Do not calculate
authoritative total only in Flutter. - UPI payment begins only after
Vendor accepts. - Show a concise note that payment is requested after
acceptance. - Disable repeated submission while request is pending.

## D12. Order submitted / awaiting Vendor

-   Success/received icon only after server confirms order creation.
-   Heading "Order sent to vendor".
-   Vendor name.
-   Order reference.
-   Awaiting response status.
-   10-minute response window only if backend provides expiry.
-   Timeline with current step highlighted.
-   Button "View order".
-   Do not say accepted or paid yet.

If request outcome unknown: - Show "We're checking your order status". -
Provide safe refresh. - Do not submit a duplicate order automatically.

## D13. Payment pending/result

Payment pending: - Explain payment action is available only after Vendor
acceptance. - Show amount/order reference. - Show countdown only from
backend expiry timestamp. - Primary payment action only when backend
says payment can begin.

Payment result: - Show server-confirmed success/failure/pending. - Do
not trust client callback alone. - Provide retry only if backend says
retry is allowed. - Never display success on timeout.

## D14. Orders list

-   Heading "My orders".
-   Tabs/filters only for supported statuses.
-   Order cards: vendor name, order reference, date/time, amount,
    fulfilment mode, status chip.
-   Tap opens detail.
-   Empty state explains no orders yet.
-   No unsupported order-history features beyond approved API.

## D15. Order detail

-   App bar and order reference.
-   Vendor identity.
-   Current status banner.
-   Timeline matching backend state machine.
-   Items and totals.
-   Fulfilment mode and permitted address summary.
-   Payment state separate from order state.
-   Relevant next step or help action.
-   No live customer map/ETA.
-   Refresh action for pending state.

## D16. Customer Udhaar

-   Heading "Udhaar balance".
-   Large balance card with amount and "Outstanding balance".
-   Plain explanation.
-   Additional details only if approved API exposes them.
-   Do not expose ledger internals.
-   If unavailable, show retry rather than ₹0.
-   Tap-to-Read must exclude protected financial values per policy.

## D17. Notifications

-   App bar "Notifications".
-   List with icon/category, short title, timestamp, unread state.
-   Tapping opens relevant order/page only if valid.
-   Empty state.
-   Mark read only if backend supports it.
-   Do not add unsupported push/email/SMS settings.

## D18. Account and settings

Account screen sections: - Profile card: name and masked phone where
appropriate. - Profile edit only for fields supported by API. - Language
row. - Accessibility/Tap-to-Read row. - Notification preferences only if
supported. - Help/support. - Sign out.

Language settings: - List supported languages. - Selected indicator. -
Apply immediately. - Preserve layout with long translated labels.

Accessibility settings: - Tap-to-Read toggle off by default. - Speech
rate and voice/language only where supported. - Explain independent
operation from TalkBack/voice assistant. - Never intercept normal taps.

Sign out: - Confirmation dialog. - Clear local session only after
sign-out flow succeeds according to auth contract.

------------------------------------------------------------------------

# PART E --- VENDOR & DELIVERY AGENT APP

## E1. Authentication and role gate

-   App shell must not render role-specific data before role/session
    resolution.
-   Show loading while checking session.
-   If Vendor: enter Vendor workspace.
-   If approved Agent: enter Agent workspace.
-   If Agent pending approval: enter approval status screen.
-   If role not allowed: show access denied and sign-out/help.
-   Never trust a client-stored role alone.

## E2. Vendor workspace shell

Bottom navigation: - Dashboard (dashboard icon). - Orders (receipt
icon). - Products (package icon). - Udhaar (wallet icon). - More
(ellipsis icon).

Header is context-specific. Keep business name and notification access
consistent.

## E3. Vendor Dashboard --- exact hierarchy

The dashboard's order of importance is mandatory: availability and
pending work appear before analytics.

### E3.1 Header row

-   Leading: business logo/avatar, 40--48dp.
-   Next: business name (semibold) and small status label.
-   Trailing: notification bell with unread badge; profile/menu action
    if needed.
-   App bar height follows platform standard; no large decorative hero.

### E3.2 Availability card

Full-width card immediately below header. - Title: "Store
availability". - Primary Online/Offline switch with text label. -
Secondary row: Delivery toggle and Pickup toggle, each independently
labelled. - Delivery icon next to Delivery; pickup/store-bag icon next
to Pickup. - Show short explanatory helper text for Offline behaviour. -
Show server update state (Saving/Updated/Failed). - Do not combine all
three toggles into one control. - Never let toggles visually imply one
depends on the other.

### E3.3 Pending order queue

Place directly after availability card and before KPI cards. - Section
title "Needs your attention". - Count badge for pending items. - Order
cards sorted by urgency/creation time according to backend data. - Each
card: order reference, received time, item count, total, fulfilment
mode, countdown if reliable, status. - Primary row action "Review
order". - Do not put Accept and Reject on dashboard card if doing so
risks accidental action; open detail first unless existing UX explicitly
approves quick actions. - Expired orders must not look actionable.

### E3.4 Today's overview KPI grid

Place after pending queue. Two-column grid on normal phone width; one
column if accessibility/text scale requires. Cards: 1. Today's sales ---
rupee value. 2. Orders today --- count. 3. Completed orders --- count.
4. Outstanding Udhaar --- rupee value.

Each card: - Small label at top. - Large value below. - Optional subtle
icon at top-right only if consistent. - Tap opens the corresponding
detailed screen. - Do not use trend arrows/percentages unless correct
comparison data exists. - Use same surface/border; do not assign four
arbitrary colours.

### E3.5 Inventory card

-   Section title "Inventory".
-   Show Low stock and Out of stock counts only if backend provides
    defined values.
-   Optional list of attention-needed products only if API supplies
    them.
-   CTA "Manage products".
-   Package/box icon may appear beside title, not on every row.

### E3.6 Udhaar summary card

-   Section title "Outstanding Udhaar".
-   Total outstanding amount.
-   Customer count only if supplied.
-   CTA "View Udhaar".
-   Use subtle financial emphasis, no decorative chart.

### E3.7 Recent activity

-   Section title "Recent activity".
-   Compact list of recent orders/events.
-   Each row: small event/status icon, summary, timestamp, chevron.
-   CTA "View orders".
-   Empty state if no recent activity.

### E3.8 Vendor dashboard responsive rules

-   Phone: one column, KPI 2-column grid if labels remain readable.
-   Tablet: two-column content: attention queue may span full width;
    KPI/inventory/Udhaar can occupy columns.
-   Large text: switch KPI grid to one column when needed.
-   No horizontal scroll for main dashboard sections.
-   Bottom nav stays fixed; content includes enough bottom padding.

## E4. Vendor Orders list

Header: - Title "Orders". - Search/filter action only if implemented. -
Status tabs/chips: Pending, In progress, Ready, Completed/Other
according to backend states. - Pending count badge if supplied.

Order card: - Order reference. - Time. - Item count. - Total amount. -
Delivery/Pickup label and icon. - Status chip. - Chevron. - Avoid
unnecessary customer personal information.

States: - Loading skeleton matching card. - Empty message per filter. -
Error with retry. - Expired/pending state based on backend.

## E5. Vendor Order detail

Top-to-bottom: 1. Back + order reference. 2. Status banner. 3.
Expiry/response timer only if server supplies expiry. 4. Customer
details only as needed and authorized. 5. Fulfilment mode. 6. Item list
with quantities and prices. 7. Order total/fee breakdown as returned. 8.
Payment state. 9. Timeline. 10. Sticky action footer when an action is
allowed.

Pending actions: - Accept --- primary. - Reject ---
destructive/outlined, visually separated. - Confirmation sheet/dialog
must explain consequence. - Disable actions while request is pending. -
If order expired, remove action controls. - Server response determines
final state.

Preparation: - Show accepted/preparing state. - "Mark as Ready" only
when backend permits. - For Delivery, explain that agent request follows
Ready state. - For Pickup, show supported handover instructions. - Never
locally mark completed.

## E6. Vendor Products list

Header: - Title "Products". - Search input/action. - Filter/category
control only if supported. - Add product button if authorized.

Product row/card: - 64dp square image. - Product name. - Category. -
Price/unit. - Stock quantity if returned. - Availability label. - Edit
action. - Do not display unsupported variant or multi-image details.

Product editor: - Product image picker/upload preview. - Product name. -
Approved category selector. - Description. - Price. - Unit. - Stock
quantity if schema supports. - Availability switch. - Save and Cancel. -
Field validation. - Upload progress, retry, and error. - Use Supabase
Storage workflow; no local production path. - No vendor category
creation if excluded. - No per-variant stock/multiple images if
excluded.

## E7. Vendor Udhaar screen

-   Heading "Udhaar".
-   Total outstanding balance card.
-   Customer list only to extent approved by API.
-   Each customer row: name/identifier, balance, status if available,
    chevron.
-   Search only if supported.
-   Customer detail shows balance and allowed detail only.
-   No internal ledger schema.
-   No unsupported PDF/Excel export.
-   No false "paid" state.

## E8. Vendor More/settings

Menu sections: - Business profile. - Business availability. - Delivery
and Pickup settings. - Notifications. - Language. -
Accessibility/Tap-to-Read. - Help/support. - Account/sign out.

Keep Delivery and Pickup separate. Do not show configuration fields the
role is not authorized to edit.

------------------------------------------------------------------------

# PART F --- DELIVERY AGENT WORKSPACE

## F1. Agent navigation

Bottom navigation: 1. Tasks --- clipboard/list icon. 2. Earnings ---
wallet icon. 3. Profile --- user-circle icon.

## F2. Agent registration

-   Heading "Become a delivery partner" or approved product copy.
-   Short explanation of approval.
-   Personal/driver fields only as required by backend.
-   Driving licence upload control.
-   Document preview and replace action.
-   Consent and submit.
-   Do not expose uploaded document URL.
-   Show validation and upload progress.

## F3. Approval status

-   Large status icon.
-   Heading: "Application under review" or backend-approved status text.
-   Explain next step.
-   Retry/refresh status.
-   If rejected, show reason only if backend provides it.
-   Do not show tasks until approved.

## F4. Tasks list

-   Header "Tasks".
-   Segmented filters: Available / Active / Completed only if supported.
-   Task cards show order reference, vendor/pickup point, task status,
    created time.
-   Clear "View task" action.
-   Available request expires in 10 minutes according to server
    timestamp.
-   Do not show fake tasks.

## F5. Task detail

-   Order reference and status.
-   Vendor pickup details.
-   Customer destination details only after authorization and only when
    needed.
-   Approved OpenStreetMap/OSRM route/directions handoff if implemented.
-   Task details and permitted actions.
-   Accept/Decline actions for available task.
-   Confirmation if required by product contract.
-   If another Agent accepts first, show "This task is no longer
    available" and refresh list.
-   Active-delivery cap comes from backend.

## F6. Active delivery

-   Persistent active task banner.
-   Current stage and next required action.
-   Pickup confirmation action when allowed.
-   Delivery completion action when allowed.
-   Location sharing indicator while active.
-   Explain location is used for active delivery and updates every 30
    seconds.
-   Stop location updates outside active delivery.
-   Never simulate location.
-   Do not show customer-facing live map/ETA.
-   On permission denied, explain consequences and offer system settings
    route where supported.

## F7. Earnings

-   Heading "Earnings".
-   Summary period only if backend defines it.
-   Total amount from backend.
-   Task-level earnings list if API provides it.
-   Explain minimum pay/distance-based calculation only as approved.
-   No automatic bank payout claims.
-   No fabricated charts or estimates.

## F8. Agent Profile

-   Profile details.
-   Approval status.
-   Driving licence status.
-   Language.
-   Accessibility/Tap-to-Read.
-   Help.
-   Sign out.

------------------------------------------------------------------------

# PART G --- SUPER ADMIN WEB DASHBOARD

## G1. Admin authentication

-   Dedicated secure Admin login route.
-   Do not expose Admin entry as a public landing-page marketing CTA.
-   No secrets in frontend.
-   Show generic authentication errors; do not reveal whether a
    sensitive account exists.
-   Route to Overview only after authenticated role/permission
    resolution.
-   Session expiry must redirect safely and preserve no sensitive draft
    data.

## G2. Admin Overview layout

Page layout: 1. Breadcrumb/page title "Overview". 2. Date range selector
only if supported. 3. KPI row/grid. 4. Attention queue. 5. Analytics
charts. 6. Recent activity.

Suggested KPI cards: - Total customers. - Active vendors. - Active
delivery agents. - Orders today. - Revenue/payment totals only with
defined source/calculation. - Pending approvals.

Each KPI: - Label at top-left. - Value beneath. - Optional icon
top-right. - Optional comparison only when source and comparison period
are valid. - Click navigates to a filtered list. - No fake trend arrow.

Charts: - Use line for trend over time. - Bar for comparisons. - Table
for exact detail. - Every chart includes title, time range, units, and
accessible summary. - No 3D charts, decorative gauges, or unsupported
projections.

## G3. Admin list-page template

All management pages follow: 1. Breadcrumb. 2. Page title and concise
description. 3. Primary action on right if allowed. 4. Search/filter
row. 5. Active filter chips and clear-all. 6. Data table. 7. Pagination.
8. Detail drawer/page. 9. Confirmation dialog for destructive action.

Table rules: - Clear column labels. - Align text left, numeric values
right. - Use consistent date/currency formatting. - Status uses text +
chip. - Actions in final column or row menu. - Do not put destructive
action next to primary row navigation. - Show loading skeleton, empty,
error/retry, and no-filter-results separately. - Mobile: stacked record
cards or controlled horizontal scroll.

## G4. User Management

Columns where data exists: - User/name. - Phone/email masked
appropriately. - Role. - Status. - Created date. - Actions.

Filters: role/status/date only if supported. Detail: profile, role,
status, relevant activity. Actions: only permitted backend operations;
confirmation and audit trail.

## G5. Vendor Management

Columns: - Business name. - Owner/account. - Category. - Area. -
Approval/operational status. - Delivery/Pickup status. - Created date. -
Actions.

Detail tabs/sections: - Overview. - Business profile. - Approval
documents if authorized. - Products. - Orders/operations only if admin
permission allows. - Settings/configuration.

Actions: approve/reject/suspend/reactivate only if supported; require
reason where backend contract supports; confirm; audit.

## G6. Delivery Agent Management

Columns: - Agent name. - Phone masked. - Approval status. - Active task
status. - Registration date. - Actions.

Detail: - Agent profile. - Secure licence/document review. - Approval
state. - Active task/eligibility. - Audit history.

Never display public document URLs.

## G7. Products & Categories

Product list: - Image thumbnail 40--48px square. - Product name. -
Vendor. - Category. - Price. - Availability/moderation status. - Updated
time. - Actions.

Category list: - Name. - Status. - Product count only if supplied. -
Actions.

Do not allow vendor-created platform categories if excluded. Validate
platform-wide mutations server-side.

## G8. Order Management

Filters: - Status. - Date. - Vendor. - Fulfilment mode. - Payment state.
Only render filters supported by API.

Order detail: - Order reference. - Customer/vendor references. - Items
and amounts. - Fulfilment mode. - Order timeline. - Payment state
separate from order state. - Allowed admin intervention actions. - Audit
history.

Never provide arbitrary state transition controls.

## G9. Delivery Management

-   List delivery requests/assignments.
-   Agent and order reference.
-   Assignment status.
-   Created/updated time.
-   Latest location only if authorized and retained.
-   No historical location replay if only latest is stored.
-   Do not create a customer live tracking interface.

## G10. Reviews & Disputes

-   List and filter by status/date/vendor where supported.
-   Detail view shows original submission and linked record.
-   Moderation action with reason and confirmation.
-   No fake reviews or fake moderation state.

## G11. Notifications

-   Only approved notification channels.
-   Compose/preview.
-   Recipient scope.
-   Content preview.
-   Confirmation for bulk/high-impact sends.
-   Delivery outcome only if available.
-   Do not add unapproved push/SMS/general email.

## G12. Payments

Table fields as supported: - Payment reference. - Order reference. -
Amount. - Provider. - State. - Created/updated time.

Detail: - Server-verified payment status. - Provider reference. -
Relevant event history only if stored. - No raw secret payloads. - Never
infer success from frontend callback.

## G13. Commissions & Pricing

-   Show current rules and scope.
-   Show effective date.
-   Changes require permission and confirmation.
-   Preserve commission snapshot for existing orders.
-   No dynamic pricing.
-   Do not retroactively alter existing order values silently.

## G14. Settlements & Payouts

-   Approved manual/administrative workflows only.
-   Clear pending/reviewed/completed status where supported.
-   Audit history.
-   Do not imply automatic Agent bank payouts or marketplace split
    payouts.

## G15. Platform Settings

-   Group settings by domain.
-   Explain effect and scope.
-   Validate fields.
-   Save and show server-confirmed result.
-   Mask secret-like values; never expose environment secrets.
-   Require confirmation for high-impact changes.

## G16. Roles & Permissions

-   Display roles and explicit permission descriptions.
-   Group by domain.
-   Show inherited/direct permissions if backend supports.
-   Confirm privilege escalation.
-   Avoid broad grants by default.
-   Backend authorization remains final.

## G17. Activity Logs

Columns: - Timestamp. - Actor. - Action. - Resource/target. - Outcome.

Filters by actor/action/resource/date only if supported. Detail drawer
shows safe metadata, not secrets. UI is read-only.

------------------------------------------------------------------------

# PART H --- PUBLIC LANDING PAGE

The current landing page is at `development/landing/`.

-   Inspect current implementation, framework, routes, assets, and
    responsive behaviour before changing it.
-   Preserve existing structure, copy, working forms, and visual assets
    unless a specific approved improvement requires change.
-   Do not replace it with a generated generic landing page.
-   Align new components to the approved product palette and typography
    after inspecting current branding.
-   Keep public marketing separate from authenticated app/dashboard UI.
-   Provide customer app information and Vendor onboarding/login entry
    points as already supported.
-   Do not expose Admin login as a prominent public CTA.
-   Use semantic HTML, keyboard navigation, visible focus, responsive
    layout, accessible contrast.
-   Do not put secrets or private dashboard data in landing page code.

------------------------------------------------------------------------

# PART I --- SHARED COMPONENT SPECIFICATIONS

## I1. Mobile component inventory

Build/reuse: - `AppScaffold` - `AppTopBar` - `BottomNavigation` -
`PrimaryButton` - `SecondaryButton` - `TertiaryButton` -
`DestructiveButton` - `IconButton` - `AppTextField` - `SearchField` -
`PhoneField` - `OtpField` - `StatusChip` - `MetricCard` - `VendorCard` -
`ProductCard` - `OrderCard` - `OrderStatusTimeline` -
`QuantityStepper` - `FulfilmentSelector` - `PaymentMethodTile` -
`EmptyState` - `ErrorState` - `OfflineState` - `LoadingSkeleton` -
`ConfirmDialog` - `ConfirmBottomSheet` - `FilterSheet` -
`LanguageSelector` - `AccessibilitySettings` - `VoiceAssistantPanel` -
`ImageUploadField` - `LocationSelector`

Each component must define sizes, spacing, typography, icon placement,
interaction states, semantics, and loading/error behaviour. Reuse
existing components if equivalent ones already exist.

## I2. Web component inventory

Build/reuse: - `AdminLayout` - `AdminSidebar` - `AdminTopbar` -
`Breadcrumbs` - `PageHeader` - `KpiCard` - `DataTable` - `FilterBar` -
`FilterChip` - `SearchInput` - `StatusBadge` - `DateRangeFilter` -
`Pagination` - `ConfirmDialog` - `DetailDrawer` - `FormSection` -
`ChartPanel` - `EmptyState` - `ErrorState` - `TableSkeleton` -
`ToastRegion` - `PermissionGate` (presentation only)

## I3. Component state matrix

For every interactive component document and implement: - Default. -
Hover (web). - Focus-visible. - Pressed. - Selected. - Disabled. -
Loading. - Error. - Success/confirmed where relevant.

No interactive-looking control may be inert. If an action is not
implemented, do not present it as enabled.

------------------------------------------------------------------------

# PART J --- FORMS, DIALOGS, SHEETS, MENUS

## J1. Form standards

-   Persistent labels above inputs.
-   Helper text below only when useful.
-   Error text directly below affected field.
-   Required marker.
-   Correct keyboard type.
-   Inline validation.
-   Preserve values on recoverable error.
-   Disable submit while in flight.
-   Show server validation errors safely.
-   Do not expose stack traces or internal identifiers.

## J2. Confirmation dialogs

Use for destructive, financial, approval, permission, or irreversible
actions.

Structure: 1. Title names the action. 2. One or two sentences explain
consequence. 3. Optional reason field if backend requires it. 4. Cancel
secondary. 5. Confirm action with clear verb. 6. Loading state. 7.
Server-confirmed result.

Never use vague "Are you sure?" alone.

## J3. Bottom sheets

Use for short choices: - Delivery vs Pickup. - Sort/filter. - Cart
conflict. - Short confirmation. Use full-screen page for complex
multi-field forms or long content.

## J4. Dropdowns and menus

-   Anchor to triggering control.
-   Do not clip behind app bars/cards.
-   Keyboard and screen-reader accessible on web.
-   Close on selection/outside click/Escape where appropriate.
-   Keep menu item labels explicit.

## J5. Toast/snackbar

-   Short text.
-   Success/error/info semantic.
-   Do not be the only evidence of payment/order success.
-   Persistent operational state must remain visible in the relevant
    screen.

------------------------------------------------------------------------

# PART K --- RESPONSIVE AND DEVICE SPECIFICATION

## K1. Android

-   Design narrow phone first.
-   Support common small/large phone widths and portrait orientation.
-   Respect status/navigation bars, display cutouts, keyboard, and safe
    areas.
-   Avoid fixed-height content that clips.
-   Use scroll views for long content.
-   Keep primary actions reachable.
-   Test font scaling at 1.0, 1.3, and 1.5+ where platform permits.
-   Check landscape only where the product requires it.
-   No horizontal scroll for main vendor dashboard sections.

## K2. Web breakpoints

-   Small: `<640px`.
-   Medium: `640–1023px`.
-   Large: `1024–1439px`.
-   Wide: `>=1440px`.

Desktop: sidebar persistent. Tablet: collapsible sidebar/drawer. Mobile:
drawer, compact topbar, stacked cards. Tables may scroll horizontally
only when a card conversion is not suitable; show a visible affordance.

## K3. Layout behaviour

-   Do not stretch narrow forms across huge desktop widths; use a
    readable max width.
-   Data tables may use full width.
-   Main dashboard grids should reflow rather than shrink text.
-   Image dimensions preserve aspect ratio.
-   Dialogs fit viewport and scroll internally if necessary.
-   Sticky footers must not cover the last content/action.

------------------------------------------------------------------------

# PART L --- ACCESSIBILITY, LOCALIZATION, TAP-TO-READ

## L1. Accessibility

-   Semantic roles and labels.
-   Predictable focus order.
-   Keyboard access for all web controls.
-   Visible focus ring.
-   Sufficient contrast.
-   No colour-only statuses.
-   Screen-reader announcements for dynamic status changes.
-   Touch targets at least 48dp where practical.
-   Respect reduced motion.
-   Test TalkBack on Android and screen reader on web.

## L2. Localization

-   English default.
-   Language selection on first launch.
-   All user-facing strings use localization resources.
-   Support approved languages and scripts.
-   Test long translations and text expansion.
-   Locale-aware currency/date/time.
-   Do not concatenate translated fragments.
-   Keep backend IDs and product names intact.

## L3. Tap-to-Read

-   Optional and off by default.
-   Separate from voice assistant and TalkBack.
-   Must not block or steal taps.
-   Must not read passwords, OTPs, payment credentials, protected
    personal information, or excluded financial values.
-   Flutter adapter uses existing `flutter_tts` integration.
-   Admin web uses browser `speechSynthesis`.
-   Language/rate settings only when supported.
-   If speech unavailable, visual content remains accessible.

## L4. Voice assistant

-   Push-to-talk only.
-   No background listening.
-   Typed alternative.
-   Visible listening/processing/speaking/error states.
-   Sensitive actions need explicit confirmation.
-   UI displays action summary and backend result.
-   No raw provider payloads.
-   Never let assistant be the only route to a task.

------------------------------------------------------------------------

# PART M --- SECURITY, PRIVACY, AND ERROR DESIGN

## M1. Security

-   Backend role and ownership checks are authoritative.
-   Do not embed Groq, Razorpay, Supabase service-role, or other secrets
    in clients.
-   No sensitive provider payloads in UI.
-   Minimize personal information by role and task.
-   Protect licence documents and private images.
-   Admin actions are audited.
-   Sensitive actions require explicit confirmation.
-   Do not expose internal stack traces.

## M2. Network failure

-   For read: show retry and preserve context.
-   For mutation with known failure: show safe error.
-   For mutation with unknown outcome: show pending/unknown and refresh
    authoritative state.
-   Do not retry payment/order/mutation blindly.
-   Idempotency and duplicate prevention are backend responsibilities.

## M3. Permission failure

-   Explain what permission is needed and why.
-   Offer recovery path.
-   Do not repeatedly prompt.
-   Provide alternate path where possible.

## M4. Provider unavailable

-   Display unavailable/pending message.
-   Do not claim provider success.
-   Do not show fake map/weather/payment status.
-   Keep unrelated parts of app usable.

------------------------------------------------------------------------

# PART N --- EXPLICITLY OUT OF SCOPE

Do not implement or visually imply: - Customer live tracking map or live
ETA. - Separate Agent Android app. - AI forecasting/recommendations. -
Dynamic pricing. - Split tender. - GST for demo. - Loyalty/coupons. -
Offline-first order operations. - Automatic Agent bank payout. -
Marketplace split payout. - Vendor-created platform categories. -
Multiple product images/per-variant stock if schema excludes. -
PDF/Excel export unless separately approved. - Unapproved
push/SMS/general email. - Google Maps. - Fake provider integrations,
fake GPS, fake ratings, fake analytics. - Any feature excluded by the
approved PRD or implementation plan.

------------------------------------------------------------------------

# PART O --- SCREEN INVENTORY AND ACCEPTANCE CHECKLIST

## O1. Customer app

-   [ ] Splash/startup
-   [ ] Language selection
-   [ ] Location explanation
-   [ ] Location selector
-   [ ] Authentication
-   [ ] OTP verification if applicable
-   [ ] Home
-   [ ] Search
-   [ ] Search results
-   [ ] Category listing
-   [ ] Vendor detail
-   [ ] Product detail
-   [ ] Cart
-   [ ] Cross-vendor cart conflict
-   [ ] Checkout
-   [ ] Order submitted
-   [ ] Awaiting Vendor response
-   [ ] Payment pending/result
-   [ ] Orders list
-   [ ] Order detail/timeline
-   [ ] Udhaar balance
-   [ ] Notifications
-   [ ] Account/profile
-   [ ] Language settings
-   [ ] Accessibility/Tap-to-Read
-   [ ] Help/sign out
-   [ ] Loading/empty/error/offline/permission states

## O2. Vendor workspace

-   [ ] Auth and role resolution
-   [ ] Vendor Dashboard
-   [ ] Availability panel
-   [ ] Pending order queue
-   [ ] Today's KPI grid
-   [ ] Inventory overview
-   [ ] Udhaar summary
-   [ ] Recent activity
-   [ ] Orders list
-   [ ] Order detail
-   [ ] Accept/reject confirmation
-   [ ] Preparation/Ready
-   [ ] Products list
-   [ ] Product create/edit
-   [ ] Image upload
-   [ ] Udhaar list/detail
-   [ ] Business profile
-   [ ] Delivery toggle
-   [ ] Pickup toggle
-   [ ] Notifications
-   [ ] Language/accessibility
-   [ ] Help/sign out
-   [ ] Loading/empty/error/unavailable states

## O3. Agent workspace

-   [ ] Auth and role resolution
-   [ ] Registration
-   [ ] Licence upload
-   [ ] Approval pending/rejected/approved
-   [ ] Tasks list
-   [ ] Task detail
-   [ ] Accept/decline
-   [ ] First-agent-wins conflict
-   [ ] Active delivery
-   [ ] Pickup confirmation
-   [ ] Delivery completion
-   [ ] Location permission/sharing state
-   [ ] Earnings
-   [ ] Profile
-   [ ] Language/accessibility
-   [ ] Help/sign out
-   [ ] Loading/empty/error/permission states

## O4. Admin web

-   [ ] Admin login
-   [ ] Responsive shell
-   [ ] Overview
-   [ ] User Management
-   [ ] Vendor Management
-   [ ] Delivery Agent Management
-   [ ] Products & Categories
-   [ ] Order Management
-   [ ] Delivery Management
-   [ ] Reviews & Disputes
-   [ ] Notifications
-   [ ] Payments
-   [ ] Commissions & Pricing
-   [ ] Settlements & Payouts (approved scope only)
-   [ ] Platform Settings
-   [ ] Roles & Permissions
-   [ ] Activity Logs
-   [ ] Table filters/sorting/pagination where supported
-   [ ] Detail drawer/page
-   [ ] Confirmation dialogs
-   [ ] Responsive mobile/tablet states
-   [ ] Loading/empty/error/permission states

## O5. Landing page

-   [ ] Existing implementation inspected
-   [ ] Existing content/assets preserved
-   [ ] Brand consistency
-   [ ] Responsive layout
-   [ ] Keyboard/accessibility
-   [ ] Customer/Vendor entry points
-   [ ] Admin login not promoted publicly
-   [ ] No secrets/private data

------------------------------------------------------------------------

# PART P --- DEVELOPER IMPLEMENTATION RULES

## P1. Before implementation

1.  Inspect the current repository and actual source directories.
2.  Read approved PRD, architecture, database, API, integrations, and
    implementation plan.
3.  Read this blueprint and existing `UI_UX_GUIDELINES.md`.
4.  Inspect existing landing page and assets.
5.  Inspect current design system/components before adding dependencies.
6.  Map each screen to real API contracts and permissions.
7.  Identify missing backend requirements before designing fake UI.

## P2. During implementation

-   Reuse tokens/components.
-   Keep state in the established state-management pattern.
-   Separate UI, state/controller, repository, and API layers.
-   Do not place business rules only in UI.
-   Do not hardcode production metrics/data.
-   Use typed models and safe loading/error states.
-   Preserve existing routes and behaviour unless approved to change.
-   Do not install new libraries without checking current dependencies
    and rationale.

## P3. After implementation

For each app/screen group: - Format. - Lint/analyze. -
Unit/widget/component tests. - Relevant integration tests. - Build
affected app. - Test responsive sizes. - Test accessibility. - Verify
role restrictions. - Verify API error and permission states. - Capture
screenshots for key screens where possible. - Compare actual
implementation with this blueprint. - Record remaining gaps honestly.

## P4. Audit report

Save substantial design/implementation reviews in `audit_reports/`.
Include: - Screens implemented. - Screens not implemented. -
Components/tokens added. - Image assets and placements. - Responsive
verification. - Accessibility checks. - Backend fields/endpoints used. -
Missing API dependencies. - Security/role checks. -
Formatting/lint/tests/build output. - Screenshots where available. -
Deviations and blockers.

------------------------------------------------------------------------

# PART Q --- REPOSITORY PRESERVATION

The project root is `vendor/`. Preserve these existing folders:

``` text
vendor/
├── audit_reports/
├── development/
│   └── landing/
├── docs/
└── product_images/
```

-   Save this file as `docs/UI_UX_IMPLEMENTATION_BLUEPRINT.md`.
-   Keep audit reports in `audit_reports/`.
-   Preserve `development/landing/`.
-   Preserve `product_images/`.
-   Do not rename/delete these folders.
-   Do not assume app source directories exist; inspect first.
-   Do not move source files to match an imagined structure.

------------------------------------------------------------------------

# PART R --- DEFINITION OF DONE

A screen is not complete merely because it renders.

A screen is complete only when: 1. Correct role and navigation are
implemented. 2. Exact content hierarchy and component order follow this
blueprint. 3. Icons are used consistently and have correct semantic
placement. 4. Images use correct asset, ratio, crop, fallback, and
loading behaviour. 5. Spacing, typography, colours, borders, and
component states use shared tokens. 6. All controls have real actions or
are not presented as enabled. 7. Backend-authoritative data and
permissions are respected. 8. Loading, empty, error, unavailable,
disabled, and permission states exist. 9. Sensitive actions require
confirmation. 10. Forms validate and prevent accidental duplicate
submission. 11. Accessibility and localization are usable. 12.
Small-screen and text-scaling behaviour is verified. 13. Excluded
features are not implied. 14. Formatting, lint, tests, and relevant
builds pass. 15. Evidence and remaining gaps are documented.

------------------------------------------------------------------------

# PART S --- INSTRUCTIONS FOR OPENCode / IMPLEMENTATION AGENT

When asked to implement the UI using this document:

1.  Read this entire file before editing.
2.  Read the approved PRD, architecture, database, API, integrations,
    and implementation plan.
3.  Inspect actual source code, existing routes, current components,
    current assets, and the existing landing page.
4.  Confirm the exact two-app architecture:
    -   Customer Flutter app.
    -   Vendor + Delivery Agent Flutter app with role-based workspaces.
    -   React + Vite Admin web dashboard.
    -   Existing landing page preserved.
5.  Implement screen-by-screen, not as one giant unverified rewrite.
6.  Follow each screen's component order, icon semantics, image
    ratios/placements, spacing, and states.
7.  Reuse the existing design system where possible; centralize missing
    tokens.
8.  Do not invent endpoints, data, roles, business rules, or unsupported
    features.
9.  Do not fake screenshots or report a screen as implemented when it is
    only a placeholder.
10. Validate each milestone with tests/builds and save an audit report.
11. If any detail conflicts with an approved newer PRD/API/database
    contract, follow the approved contract and document the conflict.
12. Preserve `audit_reports/`, `development/landing/`, `docs/`, and
    `product_images/`.

**Required output from the implementation agent:** a screen-by-screen
completion matrix, list of files changed, screenshots for implemented
key screens, test/build evidence, missing backend dependencies, and
remaining deviations. Do not claim A-to-Z completion until all
applicable checklist items are implemented and verified.

------------------------------------------------------------------------

# PART T --- FINAL DESIGN PRINCIPLE

VendorSaathi must feel like one coherent product across Customer,
Vendor, Delivery Agent, and Admin surfaces. However, each role must see
only the information and actions needed for its job. Every icon, image,
button, card, status, and layout must have a clear purpose. Consistency,
clarity, accessibility, and truthful server-backed behaviour take
priority over visual decoration.
