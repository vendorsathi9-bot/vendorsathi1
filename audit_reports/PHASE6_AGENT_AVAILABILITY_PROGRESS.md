# Phase 6 implementation and verification status

## Implemented in source

- Approved Agent availability and configurable active-delivery cap; Admin controls for cap, minimum pay and per-km pay.
- Delivery address and OSRM distance snapshots at order creation; Ready creates a 10-minute request and an earning estimate from snapshotted rates.
- Eligible request inbox, decline, atomic first-Agent acceptance, assignment history, active delivery list/detail, cancellation back to pool, and expiry escalation with Admin reoffer.
- Agent pickup, delivery and failure transitions. Delivery consumes reserved inventory and creates one earning. Failure releases reservations and reverses an existing Udhaar debit in the same transaction; an impossible credit reversal stops the transition for manual reconciliation.
- Foreground-only location polling every 30 seconds while the Agent has an active assignment. The backend accepts only owned active deliveries and newer device timestamps, stores the latest coordinates only, and clears them when the Agent's last active delivery ends. Android native location uses runtime permission and a one-shot reading; no background permission is requested.
- Cash handover recorded by the assigned Agent and confirmed by the owning Vendor. Only confirmation marks a delivery cash order paid. The older cash payment endpoint remains available for pickup orders.
- Completed-delivery earnings ledger, Agent earnings screen, weekly batch creation, Admin review/approval/manual payout recording/cancellation, and cash reconciliation view. A payout batch never initiates a bank transfer automatically.
- Vendor cash handover screen; Admin delivery escalation, payout and cash screens; Agent active deliveries and earnings screens.
- Migration 0016 adds lifecycle, assignment, latest-location, earnings, cash handover and payout tables/columns. Migrations 0013–0016 must be applied in order in the target environment.

## Validation completed

- Targeted Go dispatch, handler, router and payment tests pass. `go vet ./...` passes.
- Admin production build passes; 25 Vitest tests pass.
- Vendor & Delivery Agent Flutter static analysis passes.
- Full Go test suite and Flutter widget tests cannot run in this workspace because local server sockets are blocked. The full Go suite fails when existing `httptest.NewServer` tests bind to loopback; Flutter's test runner cannot bind 127.0.0.1. An isolated PostgreSQL instance also cannot start because Unix socket binding is blocked.
- Android APK compilation cannot run here because the Gradle user home is read-only and dependency installation requires network access. Native location code therefore still needs an Android build/device check.
- Database-backed acceptance concurrency, migration, inventory, credit, handover and payout integration tests still need a reachable isolated PostgreSQL service. No migrations have been applied to a shared database.

## Owner-provided configuration and deferred provider work

- Set the Admin Agent capacity and earning rates before marking a delivery order Ready; there are deliberately no invented defaults.
- Apply migrations 0013–0016 to the deployment database and run the integration/device checks in an environment with local sockets and Gradle access.
- Razorpay Test Mode checkout/webhook verification remains deferred at the owner's request. A public webhook URL and provider test credentials are needed when that work resumes.
