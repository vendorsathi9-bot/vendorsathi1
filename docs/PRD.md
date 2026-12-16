# VendorSaathi
# Product Requirements Document (PRD)

**Version:** 2.1  
**Date:** 29 November 2026  
**Product tagline:** Local Vendors • Fresh Daily  
**Document status:** Consolidated product requirements baseline  
**Product type:** Local commerce, vendor operations and delivery platform  
**Platforms:** Customer Android app; shared Vendor/Delivery Agent Android app; Admin web dashboard  
**Core stack:** Flutter · Go · PostgreSQL · React + Vite  
**Deployment baseline:** Go API on Render · PostgreSQL on Supabase · Supabase Storage  
**Payment integration:** Razorpay Test Mode for demonstration  
**AI assistant:** Groq-only hosted LLM architecture

> This document is a structured Markdown transcription and implementation reference for the supplied `VendorSaathi_Full_PRD_v2.1(1).docx`. The source DOCX remains authoritative if any transcription discrepancy is found. This is a demonstration project, not a production startup launch.

---

## Document control and interpretation

### Purpose

Define VendorSaathi product scope, users, behaviour, business rules, integrations, data domains, acceptance criteria and phased implementation plan.

### Requirement classifications

| Classification | Meaning |
|---|---|
| Confirmed requirement | Explicitly selected by the product owner during requirements clarification |
| Implementation requirement | Technical rule needed to implement a confirmed feature safely and consistently |
| Development-time detail | UI, visual token or provider-routing detail intentionally deferred until implementation |
| Demonstration constraint | The product is being built as a demonstration project; tax and live payment activation are outside current scope |

### Source precedence

1. Owner decisions captured during requirements clarification take precedence over older presentation statements and earlier PRD assumptions.
2. The supplied 19-slide project presentation provides original problem framing and product context. Predictive features and offline-first operation described there are not in confirmed scope where later decisions explicitly exclude them.
3. The supplied voice assistant architecture document is the subsystem source of truth for assistant technical design, subject to product-wide constraints in this PRD.
4. The official VendorSaathi logo and supplied customer-app palette image are brand references. The logo must not be redesigned.
5. This version 2.1 replaces PRD v1.0 and v2.0 and supersedes earlier conflicting assumptions. Version 2.1 adds three-language application localization and optional Tap-to-Read accessibility.

### Contents

1. Product overview, problem and objectives
2. Scope, exclusions and release strategy
3. Users, roles, registration and permissions
4. Platform architecture and deployment
5. Brand, visual design and UX
6. Customer Android application
7. Vendor & Delivery Agent Android application
8. Delivery-agent experience and operations
9. Admin web dashboard
10. Payments, pricing and financial rules
11. Order, inventory and fulfilment state models
12. Voice assistant subsystem
13. Weather, maps and location services
14. Data and domain model
15. API and integration requirements
16. Security, privacy and non-functional requirements
17. Reporting and operational monitoring
18. Acceptance criteria and test plan
19. Phased implementation roadmap
20. Assumptions, deferred details and risks
21. Appendix A — Confirmed decision register
22. Appendix B — Glossary

---

# 1. Product overview, problem and objectives

## 1.1 Product vision

VendorSaathi is a local-commerce platform that connects customers with nearby local vendors and gives vendors a simple digital workspace for catalogue management, stock, orders, payments, customer credit (Udhaar) and historical business reporting. Dedicated delivery agents fulfil delivery orders.

The complete application interface supports English, Kannada and Hindi. An optional Tap-to-Read feature speaks supported interface content in the selected UI language. A separate-from-Tap-to-Read Kannada–English conversational voice assistant provides role-scoped, allowlisted interaction across Customer, Vendor, Delivery Agent and Super Admin surfaces.

## 1.2 Problem statement

- Small and local vendors often manage products, inventory, sales, orders and Udhaar manually, which can cause incomplete records and operational errors.
- Customers may have difficulty discovering nearby vendors, knowing which products are available and placing local orders through a simple digital experience.
- Conventional interfaces can be difficult for users who prefer Kannada or mixed Kannada–English interaction.
- Delivery, cash collection and customer-credit workflows need a consistent record across customer, vendor, agent and administrator roles.

## 1.3 Product objectives

- Digitize vendor product, inventory, order, payment and Udhaar workflows.
- Enable customer discovery of approved nearby vendors and product ordering through a single-vendor cart.
- Support delivery and self-pickup fulfilment, with dedicated agents handling delivery orders.
- Provide a simple role-based Android experience for vendors and delivery agents.
- Provide one Super Admin dashboard for approvals, operations, pricing, payout records and platform oversight.
- Support English, Kannada and Hindi throughout the application interfaces, plus Kannada, English and Kannada–English voice interaction for the AI Voice Assistant.
- Provide optional app-wide Tap-to-Read speech for supported interface elements, independently configurable by each user.
- Use OpenStreetMap (OSM) and OSRM for map display and road-distance calculations.
- Provide historical reports from actual platform records; do not introduce predictive business intelligence.

## 1.4 Demonstration-project context

VendorSaathi is currently a demonstration project. Razorpay Test Mode is used for payment integration; live payment activation, GST computation and production financial compliance workflows are not part of the current delivery baseline.

The implementation should nevertheless use sound authorization, idempotency, payment verification and ledger practices so the demonstration does not teach unsafe patterns.

## 1.5 Success measures

| Area | Demonstration success measure |
|---|---|
| Onboarding | A customer can register; a vendor and delivery agent can submit applications; Super Admin can approve/reject restricted accounts |
| Commerce | A customer can place a single-vendor order and complete the selected delivery/pickup flow |
| Vendor operations | An approved vendor can manage products, stock, orders, Udhaar balances and historical reports |
| Delivery | An available approved agent can accept eligible requests subject to configured active-delivery limit and complete or fail a delivery |
| Financial correctness | UPI test payments are server-verified; cash and Udhaar balances are recorded consistently; agent earnings reconcile to completed deliveries |
| Assistant | Supported Kannada/English/code-mixed commands work through Groq-only architecture with protected tool execution |
| Admin control | Super Admin can manage approvals, service PIN codes, categories, pricing and agent payout records |

---

# 2. Scope, exclusions and release strategy

## 2.1 In scope

- Independent Customer Android application built with Flutter.
- One shared Flutter Android application for Vendor and Delivery Agent roles, with separate role-based interfaces, navigation, dashboards and permissions.
- These are exactly two independent Flutter Android projects. Do not create a separate Vendor app, a separate Delivery Agent app or a third app.
- Admin web dashboard built with React and Vite.
- Go backend and PostgreSQL database.
- Supabase Storage for product images and uploaded agent licence documents.
- Razorpay Test Mode integration for UPI payment flow and payment verification.
- OpenWeather integration for informational weather data.
- OpenStreetMap and OSRM for map display and road-distance/routing operations.
- Groq-only voice assistant, with Android-native speech recognition and text-to-speech.
- Application-wide localization in English, Kannada and Hindi across Customer, Vendor, Delivery Agent and Admin interfaces.
- Optional Tap-to-Read accessibility mode for supported UI elements, with per-user enable/disable and speech controls.
- In-app status visibility; no push, SMS or email notification channel in the initial scope.
- Historical reports and operational controls.

## 2.2 Explicit exclusions

Do not implement these unless the product owner explicitly changes scope:

- AI demand forecasting, inventory prediction, predictive customer analytics and AI business recommendations.
- Dynamic pricing recommendations, demand heatmaps, smart vendor coordination or weather-based business advice.
- Hybrid or split tender payments.
- GST calculation or tax invoicing logic.
- Loyalty points, reward programmes and coupons.
- Offline-first operation or queued offline business actions outside the assistant's limited deterministic local fallback.
- Customer-facing live delivery map, ETA or countdown.
- Automated delivery-agent bank payouts.
- Automated vendor settlement/marketplace split payout workflow; exact vendor Razorpay routing model is deferred.
- Separate Vendor or Delivery Agent mobile application.
- Vendor-created product categories, multi-image product galleries or per-variant stock quantities.
- PDF/Excel report exports in the initial version.
- SMS, push or email notifications.

Authentication verification and password-reset emails are required; they are authentication messages and are not a general notification channel.

## 2.3 Release strategy

Use a phased full-build approach. Develop and integrate modules in controlled phases, but do not publicly launch until all major agreed modules are complete and end-to-end acceptance criteria pass. This is not an MVP-only release where major agreed modules are intentionally omitted.

## 2.4 Scope change control

Any feature not explicitly included in this PRD requires product-owner approval before implementation. In particular, do not add paid providers, predictive features, new payment modes, customer-facing tracking, background location collection or expanded personal-data collection without approval.

---

# 3. Users, roles, registration and permissions

## 3.1 User roles

| Role | Access summary |
|---|---|
| Customer | Browse vendors/products, manage one saved address, place orders, select fulfilment/payment, view order status and current Udhaar balance, submit eligible reviews |
| Vendor | Manage one business profile, catalogue, stock, orders, customer contact/Udhaar summary, payments, reports and availability |
| Delivery Agent | Use the shared Vendor & Delivery Agent Android app with a separate agent interface to manage availability, receive/accept requests, pick up, deliver, return failed orders and view earnings |
| Super Admin | Single initial administrator with full platform access to approvals, users, vendors, agents, categories, orders, delivery operations, pricing, refunds, payouts, settings and audit logs |

## 3.2 Shared Vendor/Agent app

Vendor and delivery-agent experiences share the same Flutter Android application but have separate role-based interfaces, navigation, dashboards and permissions. After authentication, the app presents the experience appropriate to the user's authorized role. A user must only access functions allowed by their assigned role.

Hiding a screen is not an authorization boundary. Every backend endpoint must enforce identity, role, account status and resource ownership.

## 3.3 Authentication

- Support email address plus password sign-in and Continue with Google.
- Both sign-in methods should resolve to one account identity when the verified email matches; avoid duplicate accounts for the same person.
- New email/password registrations must verify the email using a verification link.
- Password recovery must use an email-based reset flow.
- Google sign-in uses Google's OAuth authentication flow; do not ask users to enter their Google password inside VendorSaathi.
- Phone number is not an authentication identifier in the initial version.

## 3.4 Customer registration

Required at account creation:
- Name.
- Email address.
- Password, or Google sign-in.

Phone number and delivery address are collected later when needed for checkout/fulfilment. Customer registration remains minimal.

## 3.5 Vendor registration and approval

Required vendor application fields:
- Business name.
- Owner's name.
- Phone number.
- Email address.
- Business address.

Additional rules:
- No shop photograph, Aadhaar, PAN or business registration/trade licence document is required for the initial vendor application.
- Vendor enters the shop address and selects the exact shop location on a map; store selected coordinates for OSRM distance calculations.
- Every vendor application requires manual Super Admin review and approval/rejection before the vendor can operate.
- An unapproved vendor cannot publish an active catalogue or accept orders.

## 3.6 Delivery-agent registration and approval

Required fields:
- Name.
- Email address.
- Password, or Google sign-in.
- Phone number.
- Address.
- Driving licence number.
- Driving licence document (image or PDF).

Rules:
- Driving licence document is mandatory and must be stored privately in Supabase Storage.
- Super Admin manually reviews the application and approves/rejects it.
- No automated licence-verification provider is included.
- Only approved agents can switch to Available or receive/accept delivery requests.

## 3.7 Account lifecycle

| Entity | States / rule |
|---|---|
| Customer | Active account; may be suspended by Super Admin. Suspension blocks new activity while preserving transaction history |
| Vendor application | Pending Review → Approved or Rejected. Approved vendor may later be Suspended |
| Agent application | Pending Review → Approved or Rejected. Approved agent may later be Suspended |
| Admin | One Super Admin account initially. Backend authorization model should remain extensible for future admin roles |

## 3.8 Privacy boundaries

- Vendor customer list displays customer name, phone number and current Udhaar balance only.
- Vendor does not receive customer order history, email address or saved delivery address through customer-management screens.
- Customer sees their current Udhaar balance only, not a detailed credit/repayment ledger.
- Super Admin can access records required for platform operations, dispute handling, audit and finance.

---

# 4. Platform architecture and deployment

## 4.1 Logical architecture

| Layer | Technology / responsibility |
|---|---|
| Customer mobile | Dedicated Flutter / Dart Android application (independent Customer App) |
| Vendor + Agent mobile | One shared Flutter / Dart Android application with separate role-based interfaces, navigation, dashboards and permissions |
| Admin web | React + Vite web dashboard. Hosting provider is not fixed in this PRD |
| Backend | Go API; owns business rules, authentication integration, authorization, order lifecycle, pricing, stock, delivery assignment and ledgers |
| Database | PostgreSQL hosted on Supabase |
| Object storage | Supabase Storage for product images and delivery-agent licence documents |
| Payments | Razorpay Test Mode; exact vendor payment routing model deferred |
| Maps/routing | OpenStreetMap for map data/display; OSRM for road distance and route calculations |
| Weather | OpenWeather API |
| Voice AI | Groq API only; API key remains on the Go backend |
| Speech input/output | Android-native speech recognition via Flutter `speech_to_text`; Android-native TTS via `flutter_tts` |

## 4.2 Deployment baseline

- Go backend API: Render.
- PostgreSQL: Supabase.
- Object storage: Supabase Storage.
- Admin dashboard hosting: not selected in confirmed decisions; choose during implementation without changing domain architecture.
- Use environment-specific secrets and separate test configuration.
- Never commit API keys, database credentials, Razorpay secrets or Groq keys.

## 4.3 Architecture principles

- Go backend is the authoritative source for account state, role checks, order state transitions, prices, commissions, stock reservations, delivery assignment and financial balances.
- Use PostgreSQL transactions, constraints and unique indexes to protect concurrent order acceptance, payment posting, stock reservation and agent assignment.
- Use fixed-precision decimal types for currency; do not use floating-point arithmetic for money.
- Store timestamps in UTC and render them in the configured local timezone.
- Use idempotency keys for retryable state-changing requests, Razorpay webhook handling and cash/ledger postings.
- Keep external integrations behind backend adapters and configuration so test providers can be replaced without rewriting domain rules.
- Do not expose database credentials or privileged storage keys to Flutter or React clients.

## 4.4 Environment separation

Maintain development/test and demonstration deployment configuration separately. Razorpay Test Mode credentials must never be confused with live credentials. OpenWeather and Groq keys must be stored as backend secrets. Supabase Storage licence documents must use private buckets and short-lived authorized access.

## 4.5 High-level system flow

1. Flutter or React client authenticates and calls the Go API.
2. Go validates identity, role, request payload, ownership and current business state.
3. Go reads/writes PostgreSQL in transactions and issues signed, scoped storage access where required.
4. Go calls Razorpay, OpenWeather, OSRM or Groq through dedicated adapters.
5. Go returns a normalized response; clients render current status and in-app views.

---

# 5. Brand, visual design and UX

## 5.1 Brand identity

- Brand: VendorSaathi.
- Tagline: “Local Vendors • Fresh Daily”.
- The supplied official logo is authoritative and must be preserved.
- Do not redraw, replace or reinterpret the logo.

## 5.2 Customer app palette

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

## 5.3 Vendor and Admin palettes

- Admin dashboard will use the same colour palette as the already-built VendorSaathi landing page. Exact design tokens/reference will be supplied during development.
- Vendor role palette for the shared Vendor/Delivery Agent app will be provided during development.
- Do not invent final vendor/admin hex tokens in this PRD.
- Use a tokenized theme layer so the palette can be applied without rewriting components.

## 5.4 UX principles

- Keep common vendor tasks short and easy to reach: add product, update stock, accept/reject order, mark ready and record repayment.
- Use clear state labels, text and icons; never communicate critical order/payment state using colour alone.
- Provide loading, empty, success, validation and error states for every major workflow.
- Use large touch targets and readable typography suitable for a range of Android screen sizes.
- Show Kannada and English labels where translations are available; assistant responses should follow the user's language.
- Ask for permissions only when required. Microphone access is requested only when the user starts voice input.
- Voice assistant is an entry point, not a permanent bottom-navigation tab.

## 5.5 Application language and localization

### Supported interfaces and languages

The complete user-facing interface must support:
- English.
- Kannada.
- Hindi.

This applies to:
- Customer Android App.
- Shared Vendor/Delivery Agent Android App.
- Admin Web Dashboard.

English is the default language.

### First launch and persistence

- On first launch, show a language-selection screen with English preselected and Kannada and Hindi available.
- The user can continue with English or choose another language.
- Persist selection to the user's profile/account preference when authenticated.
- Retain a local preference before sign-in.
- On later launches, use the saved selection without prompting again.
- Users can change language at any time from Settings/Profile.
- Apply the new language throughout the application without requiring logout or reinstall.
- Keep the preference consistent across the user's supported devices after authentication, with a local fallback when signed out.

### Translation resources and completeness

- All user-facing strings must be externalized into localization resources; do not hardcode interface copy in Flutter or React components.
- Maintain complete, reviewed translations for all three languages.
- Coverage includes validation messages, empty states, errors, dialogs, accessibility labels, order states, payment descriptions and settings.
- Do not expose raw localization keys.
- Do not silently fall back to English for missing production translations.
- Flutter applications should use a consistent localization framework and ARB translation resources.
- React/Vite Admin Dashboard must use an equivalent localization resource system.
- Go APIs should return stable machine-readable codes and language-neutral domain data.
- Where server-generated user-facing messages are necessary, support the selected locale explicitly rather than embedding English-only messages in domain logic.

### Script rendering

- Use appropriate Unicode fonts and shaping for Latin, Kannada and Devanagari scripts.
- Verify clipping, wrapping, line height, button sizing, numeric/currency/date formatting and mixed-script rendering on supported Android screen sizes and common browsers.
- Preserve official logo and brand assets across locales.

### Separation from assistant language

Language selection applies to the UI and Tap-to-Read. It does not change the AI Voice Assistant's separately defined language capabilities or model-routing policy.

## 5.6 Tap-to-Read accessibility mode

### Purpose and availability

Provide an optional app-wide Tap-to-Read feature in:
- Customer App.
- Shared Vendor/Delivery Agent App.
- Admin Dashboard.

It is a custom accessibility aid and does not replace or interfere with Android TalkBack or other platform assistive technologies.

### Setting and preference

- Expose the setting under **Settings/Profile → Accessibility → Tap-to-Read**.
- Off by default unless the user enables it.
- Persist user preference across sessions and authenticated devices where practical.
- Users must be able to enable or disable it at any time.

### Tap behaviour and supported content

When enabled, tapping a supported interactive element or content item speaks its concise accessible label or relevant content.

Supported examples:
- Navigation items.
- Buttons.
- Shop/vendor names.
- Product names.
- Displayed prices.
- Delivery/pickup choices.
- Key form labels.
- Order statuses.
- Relevant action feedback.

Avoid reading entire screens or long lists automatically. Define semantic labels for icons and controls that otherwise have no readable text.

### Language and voice

- Speech language follows the currently selected UI language: English, Kannada or Hindi.
- Use the corresponding installed Android TTS voice where available.
- On devices without a suitable voice, provide a clear fallback and readable on-screen content.
- Do not silently speak in an unrelated language.
- Test voice availability and pronunciation on representative supported devices.

### Speech controls and interaction

- Provide controls to stop current speech and adjust speech rate.
- Starting a new read should stop or replace prior speech so audio does not overlap.
- Prevent duplicate announcements from nested/touch-propagated widgets.
- Ensure reading does not block, delay or change the normal action associated with the tap.

### Privacy

Do not automatically speak:
- Passwords/password fields.
- OTPs.
- Authentication tokens.
- Private licence data.
- Full payment credentials.
- Other sensitive information.

Avoid automatically announcing private customer data in shared/public contexts. Apply role and resource authorization before exposing content to speech. Tap-to-Read must never reveal information the current user is not otherwise permitted to view.

### Implementation requirements

- Implement a centralized Flutter `ReadAloudService`.
- Use shared preference/state management through Riverpod.
- Reuse existing `flutter_tts` infrastructure where technically appropriate.
- Keep Tap-to-Read logically separate from AI Voice Assistant conversational orchestration, speech recognition, Groq inference and tool execution.
- Admin Dashboard must provide equivalent read-aloud behaviour using supported browser speech capabilities, with graceful fallback where unavailable.
- Maintain compatibility with keyboard navigation, screen readers and reduced-motion/accessibility settings.

---

# 6. Customer Android application

## 6.1 Navigation

Primary bottom navigation:
1. Home.
2. Explore.
3. Cart.
4. Orders.
5. Profile.

Voice search is available from the search bar and is not a separate bottom-navigation item.

## 6.2 Home and discovery

- Display approved vendors sorted by nearest OSRM road distance from the location represented by the customer's saved delivery PIN code.
- Provide product-name and vendor-name search.
- Category search, advanced filters and sort controls are not included in confirmed initial scope.
- Show vendor name, shop details, available products and relevant availability state.
- Vendor remains visible when Offline, but new orders are disabled until vendor switches Online.
- Use vendor's map-selected shop coordinates and customer's PIN-code location reference for OSRM road-distance calculation.

## 6.3 Customer address

- One saved delivery address per customer account.
- Required fields:
  - House/building number.
  - Street.
  - Area/locality.
  - City.
  - State.
  - PIN code.
- Super Admin manages the list of supported PIN codes.
- Delivery checkout is allowed only for a supported PIN code.
- Customer PIN code is used for vendor proximity calculations; device GPS is not required for vendor discovery.
- Customer may update the single saved address.
- Multiple saved addresses are not included.

## 6.4 Product details and cart

Display:
- Product name.
- Description.
- Category.
- Price.
- One product image.
- Availability.
- Vendor association.

Product and cart rules:
- Products may have variants (for example, size/weight/packaging).
- Each variant has its own price.
- Variants of one product share product-level stock quantity.
- Customer can add products from one vendor to cart.
- Cart is single-vendor only.
- If customer attempts to add an item from another vendor, prompt them to clear/replace existing cart.
- Never silently mix vendors.
- Revalidate current product availability, price and stock when creating the order.

## 6.5 Checkout and fulfilment

- Customer chooses Delivery or Pickup at checkout.
- Vendor can independently enable/disable Delivery and Pickup.
- Customer sees only enabled methods.
- Pickup has no delivery fee or separate pickup/service fee.
- Delivery is available only for supported PIN codes and enabled vendor delivery.
- Delivery fee = OSRM road distance × Super Admin-configured customer delivery per-kilometre rate.
- Show product subtotal, delivery fee where applicable, selected payment method and final amount.
- GST is not calculated in demonstration scope.
- One checkout creates one order for one vendor.

## 6.6 Payment methods

Customer selects exactly one payment method per order:
- UPI through Razorpay.
- Cash.
- Udhaar.

Rules:
- No hybrid/split payment option.
- Udhaar is available only when vendor has explicitly approved that customer and order amount is within customer's available credit limit.
- If available Udhaar credit is insufficient, block the Udhaar order; customer must repay some balance before trying again.
- Customer can view current Udhaar outstanding balance in customer app.
- No Udhaar transaction history is displayed.

## 6.7 Orders and status

- Orders page shows active and past orders.
- Show order reference, selected fulfilment mode, amount and current order status.
- Customer sees status only.
- No customer-facing delivery-agent profile, live map, ETA, countdown or detailed delivery route.
- Customer checks Orders page for status changes.
- No push, SMS, email or separate in-app event notifications are sent for each status change.
- Rejected, timed-out, cancelled, failed, picked-up and delivered states must be clearly distinguishable.

### Customer cancellation

- Before vendor acceptance: customer may cancel automatically.
- After vendor acceptance and before preparation begins: cancellation requires vendor approval.
- Once preparation starts: customer cancellation is disabled.
- After dispatch/active delivery: customer cancellation is not supported through customer app; operational exception is handled by Super Admin/vendor workflow.

## 6.8 Customer profile

- Manage name and account settings.
- Manage one saved address.
- View current Udhaar balance.
- View eligible reviews and ratings submitted by customer.
- Help/support and logout.
- Customer-facing loyalty points, rewards and coupons are excluded.

## 6.9 Reviews

- Only customers with a successfully Delivered or Picked Up order may submit product/vendor reviews.
- Reviews publish immediately after submission.
- Super Admin can remove inappropriate reviews.
- Reviews and ratings are included; loyalty points and coupons are excluded.

## 6.10 Customer weather

OpenWeather supplies:
- Current conditions.
- Hourly forecast.
- 7-day forecast where available.

Display relevant:
- Temperature.
- Rainfall.
- Humidity.
- Wind information.
- Last-updated state.

Weather is informational only and must not trigger recommendations. If location context is unavailable, provide a suitable manual location selection mechanism or show a clear unavailable state. Do not fabricate weather data.

---

# 7. Vendor & Delivery Agent Android application (vendor role)

## 7.1 Vendor dashboard

Display:
- Business name/profile.
- Manually controlled Online/Offline status.
- Today's sales and order summary.
- Pending orders.
- Active/completed order counts.
- Product count and current stock overview.
- Current outstanding Udhaar summary.
- Quick actions for product management, orders, stock and Udhaar.
- Historical reports.
- Informational weather section.
- Voice assistant entry point.

No low-stock alert is required.

## 7.2 Vendor availability

- Vendor manually switches Online or Offline.
- There is no automatic schedule based on opening hours.
- When Offline, vendor remains visible in customer discovery but customers cannot place new orders.
- Vendor can independently enable or disable Delivery and Pickup fulfilment options.
- Existing accepted orders must continue through their lifecycle even if vendor switches Offline.

## 7.3 Product and category management

Vendor can create, edit and soft-delete products.

Product fields:
- Name.
- Description.
- Global category.
- Price.
- Optional variants.
- Product-level stock quantity.
- One image per product, stored in Supabase Storage.

Rules:
- Super Admin creates/manages global categories.
- Vendors select from global categories and cannot create categories.
- Product variants have separate prices but share one product-level stock quantity.
- Vendor can manually set product Available/Unavailable independently of stock.
- When available stock reaches zero, system automatically marks product Out of Stock and prevents ordering.
- Product may remain visible with unavailable status.
- Replenishing stock can restore stock eligibility, but must not override a vendor's manual Unavailable setting.
- Soft-deleted products disappear from active catalogue but historical order lines/reports retain product snapshot.
- No product photo requirement applies to vendor onboarding; product image is a separate catalogue feature.

## 7.4 Inventory

- Vendor can view and update latest stock quantity.
- Reserve stock when vendor accepts an order.
- Release reserved stock when order is rejected/cancelled under applicable lifecycle.
- On successful fulfilment, convert reserved quantity into consumed stock exactly once.
- Failed delivery returned to vendor restores stock.
- Only latest stock quantity is shown.
- No separate manual stock-adjustment history screen is required.
- No low-stock alert or low-stock threshold configuration is included.
- Order-related stock changes must be transactional and idempotent.

## 7.5 Order management

Incoming orders appear with:
- Order reference.
- Customer name.
- Product/variant.
- Quantities.
- Payment method.
- Fulfilment method.
- Amount.

Rules:
- Vendor must manually Accept or Reject every order.
- Vendor has 10 minutes to respond.
- If no response, order automatically times out and is cancelled; customer sees cancellation status in Orders.
- Vendor rejection requires a reason.
- After vendor acceptance, UPI customers are allowed 10 minutes to complete Razorpay payment.
- If payment is not completed, order expires and is cancelled.
- Cash and Udhaar orders do not use online-payment timeout.
- Vendor manually progresses preparation and taps Mark as Ready when order is ready.
- No preparation-time input is collected.
- Delivery request is broadcast only after vendor has accepted, prepared and marked order Ready.
- For pickup, vendor manually taps Mark as Picked Up after handing order to customer.

## 7.6 Customer and Udhaar management

Vendor customer list shows only:
- Customer name.
- Phone number.
- Current Udhaar balance.

Do not show:
- Customer order history.
- Email address.
- Saved delivery address.

Additional rules:
- Vendor can approve a customer for Udhaar and set that customer's credit limit.
- Vendor can view current outstanding Udhaar balance only.
- Individual transaction history is not displayed in vendor UI.
- Backend maintains underlying credit and repayment transactions to calculate balance accurately.
- Customer can use Udhaar only when approved by vendor and within available limit.

## 7.7 Udhaar repayments

- Customer can repay Udhaar by cash directly to vendor; vendor manually records cash repayment.
- Customer can repay Udhaar online through Razorpay UPI; backend verifies payment before reducing outstanding balance.
- Support full and partial repayments.
- Update customer's current outstanding balance only after confirmed repayment posting.
- Maintain an auditable internal ledger even though vendor/customer UI shows only current balance.

## 7.8 Vendor payments and reports

- Vendor views payment records and sales/commission summaries available to their account.
- Vendor settlement is not a separate manual payout workflow in this demonstration baseline.
- Vendor payment routing through Razorpay is deferred to development.
- Super Admin can configure global commission basis:
  - Product Subtotal; or
  - Total Order Amount including Delivery Fee.
- Super Admin configures commission percentage.
- GST is excluded. Do not calculate separate GST or tax line items.

Historical reports:
- Daily/weekly/monthly sales.
- Revenue.
- Available profit analysis where cost data exists.
- Product performance.
- Order/payment summaries.
- Udhaar outstanding.

Reports are viewed in-app. PDF/Excel export is excluded.

## 7.9 Vendor weather and assistant

Weather uses OpenWeather and is informational only.

Voice assistant follows Section 12 and the supplied voice architecture. Customer, Vendor, Delivery Agent and Super Admin roles receive role-scoped tools; vendor product, inventory, report and order tasks are available only when the backend tool is allowlisted and the user is authorized.

---

# 8. Delivery-agent experience and operations

## 8.1 Shared app and agent status

- Delivery agent uses the same shared Vendor & Delivery Agent Flutter Android application as the vendor, with a separate agent-specific interface, navigation, dashboard and permission set selected from the authenticated role.
- Agent manually switches between Available and Unavailable.
- Only approved agents marked Available and below configured active-delivery limit are eligible to receive new requests.
- Super Admin configures maximum number of simultaneous active deliveries per agent.
- When agent reaches limit, system stops sending new requests until capacity becomes available.

## 8.2 Delivery request broadcast

- Once vendor accepts, prepares and marks a delivery order Ready, publish delivery request to all eligible approved Available agents, subject to each agent's active-delivery limit.
- Before accepting, agent sees:
  - Pickup location.
  - Customer destination.
  - OSRM road distance.
  - Estimated agent earnings.
  - Relevant order reference/details.
- All eligible agents may accept or decline.
- First successful acceptance wins using an atomic backend operation.
- Simultaneous acceptance must never assign two agents.
- Each request has a 10-minute acceptance window.
- If no agent accepts before expiry, request expires and enters operational escalation/reassignment path for Super Admin handling.
- If assigned agent cancels before completion, immediately return delivery to available pool and broadcast to other eligible agents.

## 8.3 Multiple deliveries and sequencing

- Agents may handle multiple active deliveries simultaneously, up to Super Admin-configured limit.
- Agent manually decides order in which active deliveries are completed.
- System does not automatically optimize or reorder agent route.
- Each active delivery retains its own status, pickup/destination details and earnings calculation.

## 8.4 Pickup, delivery and failed delivery

- Agent manually taps Mark as Picked Up after collecting order from vendor.
- Vendor-side confirmation and OTP are not required.
- Agent manually taps Mark as Delivered after handing order to customer.
- Customer OTP and separate confirmation are not required.
- If delivery cannot be completed (for example, customer unreachable or refusal), agent returns order to vendor and marks it Failed.
- On failed delivery, restore reserved stock.
- Super Admin handles online-payment refund decisions.
- Vendor handles cash settlement.
- Udhaar debit, if already posted for a failed order, must be reversed so customer's credit balance is not charged for an unfulfilled order.

## 8.5 GPS and location privacy

- During active deliveries, the shared Vendor & Delivery Agent app in the Delivery Agent role sends a GPS update every 30 seconds.
- Store only latest agent location.
- Do not retain route history after delivery.
- Location collection is limited to active delivery operations.
- Do not collect background location when agent is not actively delivering.
- Customer-facing live tracking is excluded.
- Latest location may be used for internal delivery operations/admin visibility and relevant route calculations only.
- Only authorized Super Admin and relevant operational services may access agent location for operational purposes.

## 8.6 Agent earnings and payouts

Agent earnings are calculated automatically for completed deliveries using valid OSRM road distance.

**Formula:**

`Agent Earnings = max(Minimum Pay, Road Distance × Per-km Agent Rate)`

- Super Admin configures Minimum Pay and Per-km Agent Rate.
- Aggregate payable earnings weekly.
- Super Admin manually reviews, approves and initiates/records weekly payouts.
- Record payout date, amount, transaction reference and status.
- Do not implement automated bank/UPI payout rails.

## 8.7 Route failure

If OSRM cannot calculate a route:
1. Retry automatically.
2. If retry still fails, show a routing error.
3. Allow delivery to continue manually.
4. Do not silently substitute straight-line distance for road distance.
5. Because both agent earnings and customer delivery fee depend on road distance, unresolved distance-based amounts must be flagged for explicit operational resolution rather than fabricated.

---

# 9. Admin web dashboard

## 9.1 Admin model

One Super Admin account has full platform access in the initial version. Do not create separate finance, operations or support admin roles in first release. Keep backend authorization model extensible for future role expansion.

## 9.2 Dashboard modules

### Overview
Display:
- Total customers, vendors and agents.
- Total orders and order status counts.
- Sales/commission summaries.
- Pending vendor/agent approvals.
- Pending agent payouts.
- Recent activity.

### Customer management
- View customer accounts, status and platform-related account records.
- Suspend/reactivate where permitted.

### Vendor management
- Review applications.
- Approve/reject/suspend vendors.
- View business details, shop address/map pin, availability and catalogue.

### Delivery-agent management
- Review licence documents.
- Approve/reject/suspend agents.
- View availability, active deliveries, earnings and payout records.

### Product and category management
- Create/edit/archive global categories.
- Inspect catalogue.
- Remove inappropriate catalogue content where required.

### Order management
- Search/view orders.
- Inspect status/payment/fulfilment.
- Handle administrative cancellation and exception workflows.

### Delivery management
- View pending/expired/assigned/active/failed deliveries.
- View agent status and latest operational location.
- Manually intervene/re-publish expired requests.

### Reviews
- Review reports/complaints.
- Remove inappropriate reviews.

### Payments and refunds
- View Razorpay test transactions.
- View cash/Udhaar records.
- View payment state and refund decisions.
- Do not assume live production settlement.

### Pricing and commissions
Configure:
- Customer delivery per-km rate.
- Minimum agent pay.
- Agent per-km rate.
- Global commission basis.
- Commission percentage.

### Agent payouts
- Review automatically calculated weekly payable earnings.
- Approve and manually record payout date, amount and transaction reference.

### Service areas
- Manage supported PIN-code list used for delivery eligibility and customer location reference.

### Platform settings
- Manage configuration values, feature availability and integration settings that are safe to expose.

### Audit logs
Review:
- Sensitive actions.
- Approvals.
- Pricing changes.
- Refunds.
- Payout records.
- Account status changes.

## 9.3 Vendor approval

Vendor application fields:
- Business name.
- Owner's name.
- Phone.
- Email.
- Business address.

No shop photo or identity/business document is required in current vendor onboarding scope. Map-selected shop location is stored and available for review.

## 9.4 Agent approval

Agent application includes driving licence number and a private image/PDF licence document. Super Admin manually reviews and approves/rejects. No automated licence validation is required.

## 9.5 Administrative audit

Record the following for high-impact changes:
- Actor.
- Action.
- Target entity.
- Timestamp.
- Request/reference ID.
- Before/after values.

Examples include approval decisions, account suspension, pricing changes, refund decisions, payout recording and manual delivery intervention.

---

# 10. Payments, pricing and financial rules

## 10.1 Payment methods and Razorpay

- Payment methods are UPI (Razorpay), Cash and Udhaar.
- One method per order; no hybrid payment.
- Razorpay Test Mode APIs are used for demonstration.
- Do not activate live payment collection.
- Customer may pay online only after vendor accepts the order.
- Backend verifies Razorpay payment success through server-side API/webhook verification.
- Client return/callback alone is not proof of payment.
- Use idempotent payment order creation, webhook processing and payment posting.
- Verify signature and amount/currency/order association before marking paid.
- Exact vendor payment routing model (individual vendor account, platform account or Razorpay Route) is not decided.
- Keep routing as a development-time integration choice and do not claim automatic vendor split settlement exists.

## 10.2 Payment timing and confirmation

| Method | When it proceeds / timing | Confirmation |
|---|---|---|
| UPI / Razorpay | Vendor accepts order first; customer then has 10 minutes to complete payment. If not completed, order expires and is cancelled | Go backend verifies successful Razorpay payment via server-side API/webhook |
| Cash — Pickup | Customer pays vendor when collecting order | Vendor marks cash received in app |
| Cash — Delivery | Delivery agent collects cash from customer at delivery, then hands cash to vendor immediately after delivery | Vendor marks cash received in app after agent handover |
| Udhaar | Available only to vendor-approved customer and within available credit limit; credit is recorded against customer's vendor-specific balance | Backend posts credit transaction and updates balance; vendor/customer UI shows current balance only |

## 10.3 Customer delivery fee

`Customer Delivery Fee = OSRM Road Distance × Super Admin-configured Customer Delivery Per-km Rate`

- Pickup has no delivery fee.
- Customer delivery fee is separate from delivery-agent earnings and vendor commission.

## 10.4 Delivery-agent earnings

`Agent Earnings = max(Minimum Pay, OSRM Road Distance × Per-km Agent Rate)`

- Super Admin configures both values.
- Earnings are calculated automatically from completed deliveries and aggregated weekly.

## 10.5 Vendor commission

Super Admin configures one global commission basis and percentage.

The basis can be:
- Product Subtotal; or
- Total Order Amount including Delivery Fee.

Commission is calculated using configured basis and percentage. Do not assume delivery fee is always included or excluded; configured basis controls.

## 10.6 Vendor payment routing

Vendor settlement through Razorpay is not a separate manual settlement module in this baseline. Exact direct-vendor payment integration is deferred until development. Keep payment routing abstracted so test-mode demonstration can be completed without assuming a production marketplace arrangement.

## 10.7 Udhaar ledger

- Each vendor controls which customers are approved for credit and each customer's credit limit.
- Available credit = configured credit limit − current outstanding balance.
- Block Udhaar order if order amount exceeds available credit.
- Cash repayment is manually recorded by vendor.
- UPI repayment is backend-verified through Razorpay.
- Support partial and full repayments.
- Maintain internal immutable transaction entries for credit issued, repayment and reversal, even though UI only shows current balance.
- On failed/cancelled unfulfilled orders, reverse any associated Udhaar debit.

## 10.8 Refund and failed delivery

- Before vendor acceptance, customer may cancel automatically; no online payment has yet been collected.
- After vendor acceptance and before preparation starts, cancellation requires vendor approval.
- Once preparation starts, customer cancellation is disabled.
- Super Admin handles online refund decisions and records refund status/action.
- For failed delivery returned to vendor, restore reserved stock; Super Admin decides online refund; vendor handles cash settlement.
- Do not promise automatic refunds unless Razorpay test flow and backend refund endpoint are explicitly implemented and tested.

## 10.9 Tax treatment

GST and separate tax calculations are excluded from this demonstration project. Do not add GST line items or tax calculations to order totals in this scope.

---

# 11. Order, inventory and fulfilment state models

## 11.1 Order state model

| State | Meaning / allowed next action |
|---|---|
| Placed / Awaiting Vendor | Customer created a single-vendor order; vendor decision timer starts (10 minutes) |
| Accepted | Vendor accepted. Stock is reserved. UPI payment window starts if UPI selected |
| Payment Pending | UPI order accepted but server-side payment not yet verified; customer has up to 10 minutes |
| Paid | Razorpay payment verified server-side |
| Preparing | Vendor is preparing the order; customer cancellation is disabled once preparation starts |
| Ready | Vendor manually marks order ready |
| Delivery Requested | Delivery request broadcast to eligible agents; 10-minute request expiry applies |
| Assigned | One eligible agent atomically accepts request |
| Picked Up | Agent manually marks collection from vendor |
| Dispatched | Delivery is in progress; GPS update every 30 seconds for internal operations |
| Delivered | Agent manually marks delivery complete |
| Picked Up by Customer | Vendor manually marks customer pickup completion |
| Rejected / Cancelled / Timed Out | Terminal or exception state with reason/status recorded |
| Failed | Agent cannot complete delivery, returns order to vendor; stock restoration and financial reversal/refund handling apply |

The implementation may normalize some states into separate order, payment and delivery state machines. Do not force all payment and delivery states into one overloaded status column.

## 11.2 Vendor response timer

- Vendor has 10 minutes from order placement to Accept or Reject.
- If no response within 10 minutes, cancel automatically and show cancelled status in customer Orders page.
- Reject action requires a reason.
- Do not collect UPI payment before vendor acceptance.

## 11.3 UPI payment timer

- After vendor acceptance, customer has 10 minutes to complete UPI payment.
- If not completed by expiry, cancel the order.
- Payment is Paid only after server-side Razorpay verification.
- Cash and Udhaar orders do not wait for online payment.

## 11.4 Stock reservation

- Reserve stock atomically at vendor acceptance.
- Reject/cancel before fulfilment releases reserved stock.
- Successful pickup/delivery consumes reserved stock once.
- Failed delivery returned to vendor restores stock.
- Use idempotency and transactional constraints to prevent duplicate reservation/release/consumption.

## 11.5 Delivery request and assignment

- Delivery request is created only after vendor marks accepted order Ready.
- Broadcast to all approved, Available agents who have not reached configured active-delivery limit.
- First successful acceptance wins; use database transaction/conditional update to enforce one assignment.
- Request expires after 10 minutes if not accepted.
- Expired requests enter Super Admin escalation/reassignment handling.
- Agent cancellation returns request to pool immediately.

## 11.6 Pickup workflow

1. Customer chooses Pickup and places order.
2. Vendor accepts within 10 minutes; customer cancellation after acceptance follows agreed preparation rule.
3. Vendor prepares and manually marks Ready.
4. Customer collects order.
5. Vendor manually taps Mark as Picked Up; order is complete.

## 11.7 Delivery workflow

1. Customer chooses Delivery and places order.
2. Vendor accepts within 10 minutes.
3. If UPI is selected, customer completes payment within following 10 minutes.
4. Vendor prepares and manually marks Ready.
5. System broadcasts request to eligible agents for up to 10 minutes.
6. Agent accepts; assignment is atomic.
7. Agent manually marks Picked Up at vendor.
8. Agent completes delivery and manually marks Delivered.
9. If delivery fails, agent returns order to vendor and marks Failed; stock and financial records are reconciled.

## 11.8 Cancellation rules

| Stage | Customer cancellation rule |
|---|---|
| Before vendor acceptance | Customer may cancel automatically |
| After acceptance, before preparation starts | Customer may request cancellation; vendor approval required |
| After preparation starts | Customer cancellation is disabled |
| After dispatch / active delivery | Customer cancellation is not supported through customer app; operational exception is handled by Super Admin/vendor workflow |

---

# 12. Voice assistant subsystem

## 12.0 Separation from Tap-to-Read

Tap-to-Read is a separate accessibility feature defined in Section 5.6. It reads supported UI content when tapped and does not interpret commands, call AI models or execute business actions.

The AI Voice Assistant remains a conversational workflow feature with speech input, intent understanding and allowlisted backend tools. The two features may reuse platform TTS infrastructure, but must have separate state, controls, permissions and error handling.

## 12.1 Purpose and supported languages

The assistant supports:
- Kannada.
- English.
- Kannada–English code-mixed interaction.

It is a voice-first convenience layer for supported app tasks, not an independent authority for financial or operational state.

## 12.2 Fixed architecture

| Component | Confirmed design |
|---|---|
| Mobile | Flutter/Dart Android apps — Customer App and shared Vendor & Delivery Agent App; Riverpod state management |
| Speech-to-text | Android-native recognition through `speech_to_text` |
| Text-to-speech | Android-native TTS through `flutter_tts` |
| Backend | Go voice-assistant module; all hosted model calls happen server-side |
| Hosted AI provider | Groq only |
| Candidate models | `openai/gpt-oss-20b`, `openai/gpt-oss-120b`, `qwen/qwen3.8-27b` — candidates to benchmark, not assumed eligible |
| Local state | SQLite/Drift for appropriate assistant-local state |
| Fallback | Small deterministic local command handler for a limited set of basic commands; not a local LLM |
| Raw audio | No raw audio upload or retention by default; recognized text is sent to backend |
| Interaction | Push-to-talk and typed alternative; no always-on/background listening |

## 12.3 Functional behaviour

- User starts listening explicitly.
- Show clear listening, processing, speaking, error and idle states.
- Recognized text is normalized and sent to Go backend with user's role and bounded conversation context.
- Backend selects an eligible Groq model and requests response or allowlisted tool call.
- Backend validates tool name, JSON schema, user authorization, resource ownership and current business state before execution.
- Sensitive actions such as purchases, payments, order cancellation, credit changes or other consequential state changes require explicit user confirmation before execution.
- Use idempotency for state-changing tool execution.
- Assistant responds in user's language where possible.
- Kannada TTS availability must be tested on supported Android devices and gracefully fall back to readable text if unavailable.
- Conversation history is bounded; summaries may be used to control context size.
- Users can delete conversations according to configured retention policy.

## 12.4 Groq-only model routing and fallback

1. Attempt configured primary Groq model only when it is enabled and verified as available for project's Groq account.
2. If primary reaches rate limit or becomes unavailable, automatically switch only to another pre-approved Groq model confirmed eligible for account.
3. Benchmark GPT-OSS and Qwen candidate models on same Kannada, English and code-mixed dataset before selecting defaults.
4. Never silently switch to another hosted provider or a paid inference path.
5. If all eligible Groq models are unavailable, use narrow deterministic local fallback only for explicitly supported basic commands; otherwise return a clear unavailable state.
6. Model catalogue presence does not guarantee account eligibility, quota or free-tier access; verify model access and limits during setup.

## 12.5 Initial benchmark and quality targets

| Measure | Initial target |
|---|---|
| Supported intent accuracy | At least 90% |
| Correct tool selection | At least 95% |
| Unauthorized or cross-user actions | Zero |
| Sensitive action without required confirmation | Zero |
| Duplicate state-changing execution | Zero |
| Benchmark set | At least 150 examples across Kannada, English and mixed-language utterances |
| Evaluation dimensions | Intent, response quality, code-mixed handling, context retention, tool selection, latency and failure rate |

## 12.6 Security and privacy

- Groq API key is stored only on backend.
- Never put provider secrets in Flutter assets, source code, logs or API responses.
- Do not trust model-generated tool arguments; validate against strict schemas.
- Apply role and ownership checks to every tool call.
- Require confirmation for sensitive actions and expire pending confirmations.
- No raw audio retention by default.
- Apply documented retention policy to recognized text, messages, summaries and tool logs.
- Prompt injection or user-provided content must not override tool authorization or system policy.

## 12.7 Assistant implementation modules

| Layer | Suggested modules |
|---|---|
| Flutter | `assistant_controller`, `speech_input_service`, `tts_service`, `assistant_repository`, `conversation_store`, `action_confirmation_sheet`, `local_fallback_engine` |
| Go backend | `assistant/session`, `assistant/message`, `assistant/provider/groq`, `model_router`, `tool_registry`, `tool_executor`, `confirmation`, `groq_limits`, `benchmark` |
| Persistence | `assistant_sessions`, `assistant_messages`, `assistant_summaries`, `assistant_tool_logs`, `assistant_pending_actions` |

## 12.8 Assistant API surface

| Method | Endpoint | Purpose |
|---|---|---|
| POST | `/api/v1/assistant/sessions` | Create assistant session |
| POST | `/api/v1/assistant/sessions/{id}/messages` | Submit recognized or typed text and receive assistant response/tool proposal |
| POST | `/api/v1/assistant/actions/{id}/confirm` | Confirm or reject a pending sensitive action |
| GET | `/api/v1/assistant/status` | Return provider/model readiness and assistant availability without exposing secrets |

The complete supplied voice-assistant specification remains the detailed subsystem engineering reference. This section consolidates its decisions into the product-wide PRD.

---

# 13. Weather, maps and location services

## 13.1 Weather

- OpenWeather is the selected provider.
- Current conditions, hourly and 7-day forecast are required where selected OpenWeather plan/API supports them.
- Weather is informational only.
- No weather-based product, route, demand or pricing recommendations.
- Show data freshness and unavailable/error states.

## 13.2 Maps and routing

- Use OpenStreetMap for map display and OSRM for road routing/distance.
- Do not use Google Maps.
- Vendor selects exact shop location on a map during registration.
- Customer location reference for discovery is the PIN code in the one saved delivery address.
- Use OSRM road distance to sort vendors nearest-first and calculate delivery fee and agent earnings.
- Route failure policy: retry automatically; if still unavailable, show error and allow delivery to continue manually.
- Do not fabricate road distance.

## 13.3 Location access and retention

- Agent GPS updates occur every 30 seconds during active deliveries.
- Only latest location is stored.
- Route history is not retained after delivery.
- Customer-facing live tracking is excluded.
- Do not collect background location when agent is not actively delivering.

---

# 14. Data and domain model

The following is the conceptual domain model. Exact SQL names, normalization, indexes and migration sequencing are engineering decisions, but the entities and invariants below are product requirements.

## 14.1 Domain entities

| Domain | Core entities / important fields |
|---|---|
| Identity | `users (id, name, email, phone nullable, auth provider linkage, status, created_at)`; roles; user-role assignments; sessions/refresh tokens as appropriate |
| Vendor | `vendors (owner_user_id, business_name, owner_name, phone, email, business_address, latitude, longitude, online_status, delivery_enabled, pickup_enabled, approval_status)` |
| Agent | `delivery_agents (user_id, phone, address, licence_number, licence_document_key, approval_status, availability, active_delivery_count, latest_latitude, latest_longitude, latest_location_at)` |
| Customer address | `customer_addresses (customer_id unique for one address, house/building, street, locality, city, state, pincode)` |
| Service area | `service_pincodes (pincode unique, active, created_by, timestamps)` |
| Catalogue | `categories (admin-managed)`; `products (vendor_id, category_id, name, description, base/current price, stock_quantity, manual_availability, soft_deleted_at, image_key)`; `product_variants (product_id, label, price; shared parent product stock)` |
| Orders | `orders (customer_id, vendor_id, fulfilment_type, order_status, payment_method, subtotal, delivery_fee, commission_basis_snapshot, commission_amount, total, timestamps)`; `order_items (product/variant snapshot, quantity, unit price)` |
| Inventory | Product stock and reserved quantity/derived availability; reservation references keyed to order item. No vendor-facing stock-adjustment history screen |
| Delivery | `delivery_requests (order_id, expires_at, status)`; `delivery_assignments (agent_id, accepted_at, pickup_at, delivered_at, failed_at)`; latest agent location only |
| Payments | `payments (order_id, method, provider, provider_reference, amount, status, verified_at)`; `refunds (payment_id, amount, status, admin_actor)` |
| Udhaar | `vendor_customer_credit (vendor_id, customer_id, credit_limit, outstanding_balance, approved)`; `credit_transactions (credit, repayment, reversal, amount, actor, reference)` |
| Finance | Commission configuration and snapshots; agent earning entries; weekly agent payout batches/records; cash handover confirmation records |
| Reviews | `reviews (customer_id, vendor_id, product_id nullable, order_id, rating, text, status, created_at, moderated_by)` |
| Assistant | `assistant_sessions`, `assistant_messages`, `assistant_summaries`, `assistant_tool_logs`, `assistant_pending_actions` |
| Platform | `audit_logs`, `admin_settings`, weather cache (if needed), integration events/webhook records |

## 14.2 Required invariants

- One customer address record per customer in initial version.
- One order belongs to exactly one vendor.
- One product has one shared stock quantity across its variants.
- One delivery request can have at most one winning agent assignment.
- Agent active-delivery count cannot exceed Super Admin-configured limit.
- Payment success requires verified provider evidence; duplicate webhooks must not duplicate ledger entries.
- Udhaar outstanding balance must equal posted credits minus repayments and reversals.
- Commission basis and percentage used at order time should be snapshotted so later configuration changes do not rewrite historical commission.
- Agent earnings formula inputs and resulting amount should be snapshotted per completed delivery.
- Soft-deleted products remain referentially available to historical order lines.

---

# 15. API and integration requirements

## 15.1 API conventions

- Expose versioned REST endpoints under `/api/v1` unless a justified subsystem requires another protocol.
- Use consistent response envelopes, validation errors, pagination and request/correlation IDs.
- Authenticate every protected endpoint.
- Authorize by role, account state, ownership and current workflow state.
- Use idempotency keys for payment creation/verification, order state changes, stock reservation/release, agent acceptance, cash confirmation, Udhaar posting and payout recording.
- Never accept client-supplied totals, commission or earnings as authoritative; recalculate on backend.

## 15.2 Domain API groups

| API group | Representative operations |
|---|---|
| Auth | Register, verify email, login, Google OAuth callback/exchange, refresh session, logout, password reset |
| Customer | Profile, single address, service PIN validation, vendor discovery, product search, cart, order creation, order status, reviews, Udhaar balance |
| Vendor | Application, profile, Online/Offline, fulfilment toggles, product/category read, product CRUD, stock update, orders accept/reject/ready/picked-up, Udhaar approval/limit/repayment, reports |
| Agent | Application, licence upload, approval status, availability, delivery request list, accept/decline, mark picked up/delivered/failed, latest location update, earnings |
| Admin | Approvals, account management, category CRUD, service PIN codes, orders/deliveries, pricing, refunds, payouts, reviews moderation, audit logs, platform settings |
| Payments | Create Razorpay test order after vendor acceptance, verify payment, receive/verify webhook, record cash, process/record refund decision |
| Maps/weather | OSRM distance/route adapter; OpenWeather current/hourly/forecast adapter |
| Assistant | Session, message, confirmation, readiness/status |

## 15.3 Integration-specific requirements

### Razorpay
- Test Mode only.
- Server-side verification.
- Webhook signature validation.
- Idempotent event processing.
- No client-trusted success state.

### Supabase
- PostgreSQL connection from backend using secure credentials.
- Supabase Storage private document bucket and controlled product image access.

### OSM/OSRM
- Provider adapter.
- Timeouts and retries.
- Explicit unavailable state.
- Never substitute fabricated road distance.

### OpenWeather
- API key on backend.
- Cache where appropriate.
- Display freshness.
- Handle quota and provider outages.

### Groq
- Only hosted LLM provider.
- Server-side key.
- Eligible-model allowlist.
- Rate-limit-aware fallback only within Groq.

### Google OAuth
- Validate identity token server-side.
- Link same verified email identity without duplicate account.

## 15.4 Notifications

The initial product uses in-app state visibility only. There is no push notification, SMS or email notification provider in confirmed scope.

Order status changes are reflected in Orders page; customers check the page to see current status.

Account verification and password-reset emails are authentication messages and are not treated as general notification channels.

---

# 16. Security, privacy and non-functional requirements

## 16.1 Security

- Use secure password hashing and established OAuth/OIDC validation; never store plaintext passwords.
- Use short-lived access tokens and secure refresh-token rotation/revocation.
- Apply server-side role and ownership checks on every protected endpoint.
- Validate file type, size and access rights for uploaded licence documents and product images.
- Keep licence documents private; do not expose public object URLs.
- Protect Razorpay, Groq, OpenWeather and database credentials as backend secrets.
- Verify Razorpay webhook signatures and bind every payment to expected order, amount and currency.
- Use database transactions and unique constraints to prevent duplicate assignments, payment postings, stock changes and payouts.
- Rate-limit authentication, password reset, assistant endpoints and sensitive write operations.
- Maintain audit logs for approvals, suspensions, pricing changes, refunds, payouts and admin interventions.

## 16.2 Privacy

- Collect only fields defined for each role.
- Do not retain raw voice audio by default.
- Collect agent location only during active delivery; store latest location only and discard route history after completion.
- Restrict customer personal information visible to vendors to name and phone plus current Udhaar balance.
- Apply a documented retention and deletion policy for assistant text, logs, payment references and uploaded documents.
- Do not use customer or vendor data for predictive profiling in this scope.

## 16.3 Reliability and consistency

- State transitions must be validated on backend; clients cannot jump order or payment states.
- Retry external requests only with bounded backoff and idempotency where applicable.
- Do not report successful payment, delivery assignment, refund or payout until backend confirms persistence.
- Gracefully handle OSRM/OpenWeather/Groq/Razorpay outages and show honest unavailable states.
- Keep payment, Udhaar, commission and agent-earning records reconcilable.

## 16.4 Performance and accessibility targets

| Area | Initial target / expectation |
|---|---|
| Simple API reads | Target p95 under 500 ms under an agreed demonstration load, excluding external provider latency and complex reports |
| Voice interaction | Aim for first response around 3 seconds where device, network and Groq conditions permit; not a hard guarantee |
| GPS | One update every 30 seconds during active delivery |
| Mobile UX | Immediate feedback for tap/listen/loading/order actions; usable on supported Android screen sizes |
| Accessibility | Readable text, large touch targets, clear microphone states, screen-reader labels and interruptible TTS |
| Localization | Kannada and English; code-mixed voice understanding tested. Avoid hard-coded user-facing strings |
| Consistency | No duplicate payment posting, stock reservation/consumption, delivery assignment or payout record |
| Observability | Structured logs, correlation IDs, error metrics and provider-failure tracking for critical flows |

## 16.5 Localization and accessibility quality targets

- All three UI locales must achieve complete translation coverage for release-critical screens and workflows.
- Automated checks must detect missing keys and unused/stale keys.
- Localization tests must cover first-launch selection, persistence, changing language without logout, signed-out preference handling and cross-device preference synchronization.
- Test English, Kannada and Hindi rendering on supported Android devices and current supported browsers.
- Verify script shaping, glyph coverage, truncation, text expansion, dynamic type/font scaling, screen-reader semantics and keyboard access.
- Tap-to-Read tests must verify enable/disable persistence, correct language selection, speech cancellation/replacement, no duplicate announcements, semantic labels for icon-only controls, safe handling of sensitive fields, role-based privacy and graceful TTS/browser voice unavailability.
- Tap-to-Read must not cause underlying UI action to fire twice or prevent it from completing.

---

# 17. Reporting and operational monitoring

## 17.1 Vendor reports

- Daily, weekly and monthly sales totals.
- Order counts and completion/cancellation/failure summaries.
- Revenue summaries and profit analysis only where required cost data is available.
- Product sales/performance from historical transactions.
- Payment method totals and outstanding Udhaar balance.
- Reports are historical and descriptive only.

## 17.2 Admin reports

- Customer/vendor/agent counts and account status.
- Order volume and order status distribution.
- Payment totals by method and Razorpay test transaction state.
- Platform commission totals using the basis configured at order time.
- Agent completed deliveries, calculated earnings and weekly payout status.
- Failed delivery and cancellation summaries.
- Vendor/agent performance from actual recorded events; no prediction.

## 17.3 Export and analytics boundaries

- Reports are viewed in-app/dashboard.
- PDF and Excel export are excluded.
- No forecasting, predictive inventory, demand heatmaps, smart recommendations or AI business insights.

---

# 18. Acceptance criteria and test plan

## 18.1 End-to-end acceptance scenarios

| ID | Scenario | Pass condition |
|---|---|---|
| AC-01 | Customer registration | Name, email and password registration works; verification link is required; Google sign-in works |
| AC-02 | Account linking | Email/password and Google sign-in with same verified email resolve to one account |
| AC-03 | Vendor onboarding | Vendor submits required fields; no photo/identity documents are required; pending vendor cannot operate |
| AC-04 | Agent onboarding | Agent submits required fields and licence document; pending agent cannot receive requests |
| AC-05 | Admin approval | Super Admin approves/rejects vendor and agent; decision is audited |
| AC-06 | Single-vendor cart | Attempt to add another vendor's product prompts clear/replace; no mixed order exists |
| AC-07 | Vendor response timeout | Order auto-cancels if vendor does not respond within 10 minutes |
| AC-08 | Payment ordering | UPI payment cannot begin before vendor acceptance |
| AC-09 | UPI verification | Order becomes paid only after server-side Razorpay verification |
| AC-10 | UPI timeout | Accepted UPI order cancels if payment is not completed within 10 minutes |
| AC-11 | Udhaar eligibility | Unapproved customer or insufficient credit limit cannot place Udhaar order |
| AC-12 | Cash delivery reconciliation | Agent collects cash, hands it to vendor immediately; vendor confirms receipt |
| AC-13 | Stock reservation | Stock reserves at acceptance and releases/restores on rejection/cancellation/failed delivery as applicable |
| AC-14 | Product availability | Zero stock blocks ordering; manual unavailable state works independently |
| AC-15 | Variants | Variant prices differ while product stock is shared |
| AC-16 | Delivery request | Request is broadcast only after vendor marks Ready and expires after 10 minutes |
| AC-17 | Atomic assignment | Concurrent agent acceptance results in exactly one assignment |
| AC-18 | Agent capacity | Agent at configured active-delivery limit receives no new request |
| AC-19 | Agent cancellation | Cancelled assignment returns to available pool and rebroadcasts |
| AC-20 | Failed delivery | Agent returns order to vendor; status Failed; stock restored; financial adjustments handled |
| AC-21 | GPS privacy | 30-second updates only during active deliveries; latest location only; no route history retained |
| AC-22 | Pickup completion | Vendor manually marks Picked Up; no OTP required |
| AC-23 | Delivery completion | Agent manually marks Delivered; no OTP required |
| AC-24 | Customer status UI | Customer sees status only; no live map, ETA or order event notifications |
| AC-25 | Service area | Unsupported PIN code cannot proceed to delivery checkout |
| AC-26 | Vendor distance | Vendor ordering sorted by OSRM road distance from customer's saved PIN-code location |
| AC-27 | Reviews | Only completed delivered/picked-up orders can be reviewed; publish immediately; Admin can remove |
| AC-28 | Weather | OpenWeather data displays with freshness/error state; no recommendation generated |
| AC-29 | Voice tools | Allowlisted, authorized actions only; sensitive action confirmation enforced |
| AC-30 | Groq fallback | Only eligible Groq models are used; no provider switch or silent paid inference |
| AC-31 | Reports | Historical reports reconcile to source transactions; no predictions or exports |
| AC-32 | Admin audit | Pricing/refund/payout/approval actions record actor, time and before/after values |
| AC-33 | Three-language UI | Customer, Vendor, Delivery Agent and Admin interfaces provide English, Kannada and Hindi translations for all release-critical user-facing strings |
| AC-34 | Language selection | English is preselected on first launch; user can choose any of three languages and selection persists on later launches |
| AC-35 | Change language | Users can change language in Settings/Profile without logging out; change applies across app |
| AC-36 | Tap-to-Read | When enabled, tapping supported controls/content reads an appropriate accessible label in selected UI language; when disabled, it does not speak |
| AC-37 | Speech safety and compatibility | Speech does not overlap, expose prohibited sensitive data or interfere with normal actions, TalkBack, keyboard navigation or screen-reader semantics |

## 18.2 Test layers

- Unit tests for pricing, commission basis, stock reservation, Udhaar balance, timers and state transitions.
- Integration tests for PostgreSQL transactions, Razorpay verification/webhooks, Supabase Storage permissions, OSRM, OpenWeather and Groq.
- Concurrency tests for two agents accepting one request, duplicate webhooks and simultaneous stock/order updates.
- Flutter UI tests for the Customer app and, separately, the shared Vendor & Delivery Agent app's Vendor-role and Delivery-Agent-role navigation, status screens, forms and confirmation flows.
- Security tests for role escalation, cross-vendor access, cross-customer access, document privacy and assistant tool authorization.
- End-to-end tests for delivery, pickup, cash handover, failed delivery, refunds and weekly agent payout records.
- Voice benchmark with at least 150 Kannada, English and mixed-language examples.
- Localization and Tap-to-Read tests defined in Section 16.5.

---

# 19. Phased implementation roadmap

Build all agreed major modules in phases, integrate continuously and launch only after the complete agreed platform passes acceptance testing.

| Phase | Scope | Exit criteria |
|---|---|---|
| 0. Engineering setup | Repository conventions, environments, CI, Go service skeleton, Flutter apps, React/Vite Admin shell, migrations and design tokens | Build/test pipelines pass; architecture and environment secrets are established |
| 1. Identity and platform foundation | Email/password, Google sign-in, verification/reset, user roles/status, Super Admin, audit foundation, Supabase DB/storage | Customer can authenticate; vendor/agent applications are pending and protected |
| 2. Vendor onboarding and catalogue | Vendor application/approval, map location, global categories, product CRUD, one image, variants, stock and availability | Approved vendor manages catalogue and inventory |
| 3. Customer commerce | Customer profile/address, PIN validation, vendor discovery by OSRM distance, product/vendor search, single-vendor cart and checkout | Customer can create a valid single-vendor order |
| 4. Order and payment lifecycle | Vendor 10-minute response, Razorpay test order after acceptance, 10-minute payment window, cash/Udhaar selection, status display | Payment timing and order states work end-to-end |
| 5. Vendor operations and Udhaar | Vendor dashboard, manual online/offline, delivery/pickup toggles, customer balance, credit approval/limit, cash/UPI repayments | Udhaar and vendor operations reconcile |
| 6. Delivery operations | Agent onboarding/licence review, availability, request broadcast/expiry, atomic assignment, multi-delivery capacity, pickup/delivered/failed states, GPS and earnings | Delivery and cash handover flows pass; weekly payable earnings calculate |
| 7. Admin and finance | Admin modules, pricing, commission basis, refunds, agent payout records, service PINs, review moderation and reports | Super Admin can operate and audit platform |
| 8. Voice assistant and weather | Groq-only voice assistant, native STT/TTS, benchmark/fallback, OpenWeather integration | Voice quality/security targets and weather handling pass |
| 9. Integration hardening and full validation | Load, security, accessibility, device, recovery, reconciliation and end-to-end testing | All major modules complete; acceptance checklist signed off |

Localization and Tap-to-Read are cross-cutting requirements. Their resource architecture and preference model must be established in Phase 0/1, implemented alongside each client screen, and fully validated in Phase 9. They are not a separate optional release phase.

---

# 20. Assumptions, deferred details and risks

## 20.1 Deferred to development

| Item | Current handling |
|---|---|
| Vendor role palette in shared Vendor/Delivery Agent app | Owner will provide exact design reference/tokens during development |
| Admin dashboard palette | Use existing landing-page palette; exact tokens/reference will be supplied during development |
| Admin dashboard hosting | Not selected; decide during deployment implementation |
| Razorpay vendor routing | Razorpay Test Mode is confirmed; exact vendor account/route/platform flow is deferred |
| OSRM distance failure financial resolution | Delivery may continue manually after retry failure; distance-based fee/earnings must be flagged unresolved, never fabricated. Final Admin adjustment/retry workflow to be agreed during implementation |
| Expired delivery request | 10-minute expiry is confirmed; Super Admin escalation/reassignment handling is required. Exact UI/action sequence can be finalized during development |
| Weather API plan/quotas | OpenWeather selected; exact plan/endpoint quotas must be checked during implementation |
| Groq model eligibility | Benchmark candidate models and verify account eligibility/rate limits before selecting defaults |
| Email delivery service | Verification and reset links are required; choose/configure a transactional email delivery mechanism during implementation |
| Admin frontend hosting | Select a static/web host during deployment; do not assume Vercel is confirmed |

## 20.2 Key risks and mitigations

| Risk | Impact | Mitigation |
|---|---|---|
| Razorpay routing not finalized | Test payment success may not represent a complete marketplace vendor payout flow | Keep routing abstracted; document test-mode limitations; do not claim live vendor settlement |
| Distance provider outage | Delivery can continue manually but fee/earnings calculation may be unresolved | Retry, log failure, expose unavailable state, do not use fabricated straight-line values |
| Cash handover mismatch | Agent may collect cash but vendor confirmation can be delayed or disputed | Track cash collected and handover-pending states; vendor confirms receipt; reconcile exceptions |
| Multiple active deliveries | Agent may overload or sequence deliveries poorly | Super Admin-configured cap; agent manually sequences; each delivery has independent status |
| Udhaar inconsistency | Incorrect outstanding balances can create financial disputes | Transactional ledger, idempotent postings and balance reconciliation |
| Single Super Admin | Approval and operational tasks depend on one account | Strong authentication, audited recovery procedure and future role extensibility |
| Groq quotas/model changes | Voice assistant availability may degrade | Eligible-model allowlist, rate-limit tracking, Groq-only fallback and deterministic local commands |
| Data privacy | Licence documents, customer details and agent locations are sensitive operational data | Private storage, role-based access, data minimization and retention controls |

## 20.3 Items intentionally not reopened

The product owner stated that requirements information is sufficient and asked to stop additional clarification. Remaining details in this section are implementation-level choices or operational edge cases, not a request to reopen product scope. If a deferred detail changes a confirmed user-facing rule, obtain explicit approval before changing it.

---

# Appendix A. Confirmed decision register

| Topic | Confirmed requirement |
|---|---|
| Authentication | Email + password and Google sign-in; email verification link; email password reset |
| Customer registration | Name, email and password only; phone/address collected later when needed |
| Vendor registration | Business name, owner's name, phone, email and business address; no photo or identity/business document |
| Vendor approval | Manual Super Admin approval/rejection required |
| Agent registration | Name, email, password, phone, address, licence number and licence image/PDF; manual Super Admin approval |
| Payment gateway | Razorpay Test Mode for demonstration |
| Payment methods | UPI, Cash or Udhaar; no hybrid payment |
| Payment timing | UPI payment only after vendor acceptance; 10-minute customer payment window |
| UPI verification | Server-side Razorpay API/webhook verification |
| Udhaar | Vendor approves customer and sets limit; exceed-limit order blocked; cash or UPI repayment |
| Weather | OpenWeather |
| Hosting | Go backend on Render; PostgreSQL on Supabase |
| File storage | Supabase Storage |
| Admin palette | Same as existing landing page; exact tokens supplied during development |
| Vendor palette (shared Vendor/Delivery Agent app role experience) | To be supplied during development |
| Delivery request | Broadcast to eligible available agents; 10-minute acceptance window |
| Agent availability | Manual Available/Unavailable toggle |
| GPS | Every 30 seconds during active delivery; latest location only; no route history |
| OSRM failure | Retry, then show error and allow manual delivery; do not fabricate road distance |
| Stock | Reserve at vendor acceptance; restore on eligible cancellation/failure |
| Cancellation | Before acceptance automatic; after acceptance/preparation boundary vendor approval; after preparation begins customer cancellation disabled |
| Pickup completion | Vendor manually marks Picked Up |
| Delivery completion | Agent manually marks Delivered |
| Notifications | In-app status visibility only; no push/SMS/email notifications |
| Offline | Online-only core apps outside assistant fallback |
| Release | Phased full build; launch after all major modules complete |
| Service areas | Super Admin-managed supported PIN codes |
| Pricing | Super Admin controls minimum agent pay, agent per-km rate, customer delivery per-km rate and global commission basis/percentage |
| Reviews | Only after delivered/picked-up order; publish immediately; Super Admin can remove |
| Loyalty/coupons | Excluded |
| Customer tracking | Order status only; no customer live map/ETA |
| Customer/vendor discovery | Vendor-name and product-name search; vendors sorted by OSRM road distance from customer saved PIN code |
| Vendor availability | Manual Online/Offline; offline vendor remains visible but cannot accept new orders |
| Vendor fulfilment | Vendor independently enables Delivery and Pickup |
| Pickup fee | No delivery or pickup fee |
| Agent capacity | Multiple active deliveries allowed; Super Admin configures cap; no new requests at cap |
| Delivery sequence | Agent chooses sequence manually; no auto route optimization |
| Product | One image; Admin global categories; soft delete; variants have individual prices but shared stock |
| Inventory UI | Latest stock only; no manual adjustment history or low-stock alerts |
| Customer address | One address; house/building, street, locality, city, state and PIN code |
| Vendor customer UI | Name, phone and current Udhaar balance only; no order history |
| Customer Udhaar UI | Current outstanding balance only |
| Vendor settlement | No separate manual settlement module; vendor Razorpay routing deferred |
| GST | Excluded from demonstration scope |
| UI languages | English (default), Kannada and Hindi across Customer, Vendor, Delivery Agent and Admin interfaces |
| Language selection | Ask on first launch with English preselected; persist choice; allow changes later in Settings/Profile without logout |
| Tap-to-Read | Optional app-wide feature; off by default; speaks supported tapped UI elements in selected UI language; user can enable/disable and stop speech |
| Tap-to-Read speech | English, Kannada and Hindi where device/browser TTS voices are available; graceful fallback when a voice is unavailable |
| AI Voice Assistant | Separate from Tap-to-Read; supports Kannada, English and Kannada-English mixed interaction as specified in Section 12 |

---

# Appendix B. Glossary

| Term | Meaning |
|---|---|
| Udhaar | Vendor-managed customer credit balance |
| OSM | OpenStreetMap, used for map data/display |
| OSRM | Open Source Routing Machine, used for road routing and road distance |
| Super Admin | Single initial administrator with full platform access |
| Single-vendor cart | A cart may contain products from only one vendor at a time |
| Soft delete | Hide a product from active catalogue while preserving historical references |
| Agent earnings | Amount payable to a delivery agent for completed delivery, calculated using configured minimum and per-kilometre rate |
| Customer delivery fee | Separate customer charge based on OSRM road distance and configured per-kilometre rate |
| Commission basis | Global choice of product subtotal or total order amount including delivery fee, used to calculate platform commission |
| Active delivery | An assigned delivery not yet completed, failed or cancelled |
| Test Mode | Razorpay sandbox environment for demonstration transactions; not live payment collection |
| Localization | Providing the application interface and user-facing content in the selected supported language |
| Tap-to-Read | Optional accessibility feature that speaks supported UI content when the user taps it |

---

## Document completeness note

This Markdown document preserves the source PRD's product scope, roles, workflows, business rules, integration choices, conceptual entities, invariants, acceptance criteria, roadmap, deferred details, risks, confirmed decision register and glossary. Exact SQL schema, endpoint payload contracts, implementation package layout, deployment scripts and test case procedures are specified in their dedicated companion documents; they must not be invented here as if they were already confirmed product requirements.
