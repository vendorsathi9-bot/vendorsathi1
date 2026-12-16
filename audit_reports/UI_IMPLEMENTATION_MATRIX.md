# VendorSaathi — Screen / Feature Matrix

Baseline: repository inspection on 2026-12-16. Statuses follow `docs/UI_IMPLEMENTATION_DIRECTIVE.md` §0: `existing`, `partial`, `missing`, `blocked`, `verified`.
This is a working matrix for the current UI task; it will be updated as slices are implemented and tested.

## Shared / design foundation

| Area | Surface | Status | Notes |
|---|---|---|---|
| Central tokens — colour, spacing, radius, typography | Customer Flutter | existing | `mobile/customer_app/lib/app/theme/app_theme.dart` has confirmed PRD orange tokens and 4pt scale. |
| Central tokens — colour, spacing, radius, typography | Vendor/Agent Flutter | partial | `mobile/vendor_agent_app/lib/app/theme/app_theme.dart` is centralized but still uses the yellow/amber token set shared with Admin; directive §1.2 requires a distinct green identity. Exact owner green hex values not recoverable from approved assets — provisional green token set required, flagged for owner confirmation. |
| Central tokens — brand palette | Admin web | verified | `admin_web/tailwind.config.ts` matches `development/landing/tailwind.config.ts` (`#F4B400`, cream, espresso, brown). Directive §1.3 requires landing brand, not Customer orange or Vendor green. |
| Public landing page preservation | `development/landing/` | existing | Present with its own Vite/Tailwind config, public assets and Admin Login entry. Not modified in this task so far. |
| Asset inventory & mapping | All | existing | `assets-manifest.json`, `docs/ASSET_MAPPING.md`, `docs/design/ASSET_MAPPING.md` present; 40 supplied assets inventoried. Product images linked in Supabase by seeder. |
| Loading / empty / error / retry widgets | Customer & Vendor/Agent | existing | `core/widgets/state_widgets.dart` in both Flutter projects; no fabricated data in honest placeholders. |

## Customer Android app (orange)

| Screen / feature | Status | Notes |
|---|---|---|
| App shell — bottom nav Home / Search / Orders / Account with icon + label | existing | `features/home/home_shell.dart`; cart action with badge present. |
| Login / registration / session / sign-out | existing | `features/authentication/sign_in_screen.dart`, auth providers; Google OAuth only if API supports it (not verified in this UI task). |
| First-launch language selection (en/kn/hi), persisted | existing | `features/onboarding/language_selection_screen.dart`, localization infrastructure. |
| Home — location, search entry, categories, nearby vendors, featured content | existing | `features/home/customer_home_screen.dart`; uses real discovery API via controllers. |
| Search / explore with product thumbnails, empty/error states | existing | `features/discovery/explore_screen.dart` uses `image_url` (`discovery_models.dart`) with `CachedNetworkImage`, skeleton and fallback. |
| Product detail sheet with single image, price, variants, Add | existing | In `explore_screen.dart`; images from Supabase public URLs. |
| Cart — single vendor, quantities, line totals, remove | existing | `features/cart/*`. |
| Checkout — fulfilment, address, backend fee/total, duplicate prevention | existing | `features/orders/checkout_screen.dart`, `order_controller.dart` with idempotency helper. |
| Orders list / detail / payment state separation | existing | `features/orders/orders_screen.dart`, `order_detail_screen.dart`, `order_status.dart`. |
| Udhaar balance-only view | existing | `features/udhaar/customer_udhaar_screen.dart`. |
| Settings — language, accessibility, help, sign-out | existing | `features/settings/settings_screen.dart`. |
| Tap-to-Read (optional, off by default, speech-rate/stop) | existing | `core/accessibility/tap_to_read_controller.dart`; device-level TalkBack verification remains manual. |
| AI voice assistant UI (push-to-talk + typed, kn/en) | existing | Backend Groq integration present; live benchmark/model eligibility remains externally blocked. |
| Generated illustration assets in empty/error states | missing | Illustrations are inventoried and uploaded but not yet bundled/rendered in Flutter empty states; current states use icons/text. |
| Physical device visual verification | blocked | Emulator installed and launched; no representative screenshots reviewed in this UI task yet. |

## Vendor workspace (shared Vendor & Delivery Agent Flutter app)

| Screen / feature | Status | Notes |
|---|---|---|
| Server-resolved role gate and role shell | existing | `app/role_mode/*`, `features/shared/role_shell.dart`, `features/vendor/vendor_shell.dart`, `features/agent/agent_shell.dart`. |
| Vendor navigation: Dashboard / Orders / Products / Udhaar / More | verified | `features/vendor/vendor_shell.dart` matches directive §5 with icon + label tabs. |
| Vendor dashboard hierarchy (availability → pending queue → KPIs → inventory → Udhaar → activity) | partial | Screen exists (`features/vendor/vendor_dashboard_screen.dart`); exact hierarchy to be checked against directive §5. |
| Availability + independent Delivery/Pickup toggles, server states | existing | `features/vendor_operations/vendor_operating_status_screen.dart`, `vendor_profile_repository.dart` calls `/vendor/profile`, `/vendor/availability`, `/vendor/fulfilment`. |
| Vendor orders list / detail / permitted actions | existing | `features/orders/vendor_orders_screen.dart`, `vendor_order_detail_screen.dart`. |
| Vendor catalogue list / editor / upload with server-issued keys | existing | `features/catalogue/vendor_products_screen.dart` renders `image_url`, uploads through Go backend; tests pass. |
| Udhaar summary | existing | `features/udhaar/udhaar_screen.dart`. |
| Cash handover confirmation | existing | `features/orders/vendor_cash_handovers_screen.dart`. |
| Vendor reports / reviews / weather | existing | Corresponding feature screens present and API-backed. |
| Generated illustration assets in empty/error states | missing | Same as Customer. |
| Physical device visual verification | blocked | Emulator installed and launched; screenshot review pending. |

## Delivery Agent workspace (same app)

| Screen / feature | Status | Notes |
|---|---|---|
| Agent navigation: Tasks / Earnings / Profile | existing | `features/agent/agent_shell.dart`, `agent_tasks_screen.dart`, `features/agent_operations/earnings_screen.dart`, `agent_profile_screen.dart`. |
| Registration / private licence upload / approval states | existing | `features/onboarding/agent_application_screen.dart`, `application_repository.dart`; private bucket rule enforced in backend. |
| Available / active / completed tasks, accept/decline, expiry | existing | `features/agent_operations/delivery_requests_screen.dart`, `active_deliveries_screen.dart`, `features/agent/agent_tasks_screen.dart`. |
| Active delivery stage, GPS 30s cadence, permitted actions | existing | Implemented through `agent_operations` screens/repositories; live device GPS verification pending. |
| Earnings detail | existing | `features/agent_operations/earnings_screen.dart`. |
| Profile / language / accessibility / help / sign-out | existing | `features/agent/agent_profile_screen.dart`, `features/settings/settings_screen.dart`. |
| Physical device visual verification | blocked | Emulator installed and launched; screenshot review pending. |

## Super Admin web (React + Vite)

| Screen / feature | Status | Notes |
|---|---|---|
| Admin login + protected routes | existing | `features/auth/LoginPage.tsx`, `app/router.tsx`, `AuthProvider.tsx`. |
| Shell — sidebar/topbar, active nav | existing | `components/layout/AdminLayout.tsx`; responsive audit pending. |
| Overview with real API KPIs | existing | `features/overview/OverviewPage.tsx`. |
| User / vendor / agent management & approvals | existing | `features/onboarding/ApplicationsPage.tsx`, `AgentOperations.tsx`, `features/customers/CustomersPage.tsx`. |
| Products / categories with real thumbnails | partial | `features/products/ProductsPage.tsx` now renders Supabase `image_url`; `features/catalogue/CategoriesPage.tsx` existing; category art rendering to be reviewed. |
| Orders / payments / refunds / finance / delivery operations | existing | `features/operations/OperationsPages.tsx`, `features/finance/FinancePage.tsx`, `features/deliveries/DeliveriesPage.tsx`. |
| Commission / delivery fee / agent earning rate / capacity settings | existing | `features/settings/*`. |
| Udhaar monitoring / reviews / audit logs | existing | `features/placeholder` routes where API-backed module absent; `features/reviews/ReviewsPage.tsx` real. |
| Honest placeholder for unsupported modules | verified | `features/placeholder/ModulePage.tsx` explicitly says unavailable; no fabricated data. |
| Responsive tablet/mobile layout + keyboard/dialog focus audit | partial | Build/tests pass; visual/responsive verification pending. |

## Known blockers / owner decisions

- Exact Vendor/Agent green palette hex values are not recoverable from approved repository assets. Directive §1.2 permits one centralized provisional green set and requires flagging it for owner confirmation.
- Live Razorpay/OWeather/Google OAuth/Groq provider checks remain external; no real charges or notifications in demo verification.
- Mobile visual verification on a physical device/emulator, including TalkBack and text scaling, is still required.
