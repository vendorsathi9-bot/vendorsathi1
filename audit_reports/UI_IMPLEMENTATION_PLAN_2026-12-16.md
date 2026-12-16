# VendorSaathi UI Implementation Plan — 2026-12-16

Scope: Stage 1/2/3/4 slices from `docs/UI_IMPLEMENTATION_DIRECTIVE.md`, chosen from the verified screen matrix (`audit_reports/UI_IMPLEMENTATION_MATRIX.md`).

## Slices

1. **Centralized provisional Vendor/Agent green identity** (directive §1.2)
   - Replace the inherited yellow token values in `mobile/vendor_agent_app/lib/app/theme/app_theme.dart` with one centralized provisional green set.
   - Keep every semantic alias and component theme pointed at the tokens; do not scatter hex values.
   - Flag exact owner-approved hex values as still required.

2. **Customer cart product thumbnails** (directive §4 Cart and §8 asset placement)
   - Load the cart vendor's real catalogue through the existing discovery repository/controller.
   - Render 64dp square `CachedNetworkImage` thumbnails with skeleton/error fallback from server `image_url`.
   - Do not add a new endpoint and do not fabricate images.

3. **Vendor catalogue list thumbnails** (directive §5 Products and §8 asset placement)
   - Render the existing server-provided `image_url` as a 72dp square thumbnail in each product card.
   - Keep the existing editor preview and upload validation unchanged.

4. **Agent earnings localization and shared styling** (directive §9 and shared design system)
   - Replace inline English strings in `AgentEarningsScreen` with existing ARB keys (`agentEarningsTitle`, `agentTotalEarned`, `agentPayable`, `agentEarningsEmpty`).
   - Keep amounts derived only from server paise values.

## Validation

- `flutter gen-l10n` in `mobile/vendor_agent_app` after localization edits (generated files are already tracked).
- `dart format --set-exit-if-changed .` in both Flutter projects.
- `flutter analyze` and `flutter test` in both Flutter projects.
- Targeted widget/model tests added where practical.
- Admin and landing page are not modified in this slice; no regression risk from shared routing/styling.

## Explicitly deferred

- Exact Vendor/Agent green hex values require owner confirmation.
- Physical-device/TalkBack/text-scaling screenshots remain blocked on this emulator-only run.
- Agent licence upload remains unavailable in the current API contract; not invented.
- Real payment/provider flows remain excluded from demo verification.
