import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/onboarding/application_models.dart';
import 'package:vendor_agent_app/features/onboarding/application_widgets.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_controller.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_model.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_shop_profile_form.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Real vendor operating controls backed by `/vendor/profile`,
/// `/vendor/availability`, `/vendor/fulfilment` and `PATCH /vendor/profile`.
class VendorOperatingStatusScreen extends ConsumerStatefulWidget {
  const VendorOperatingStatusScreen({super.key});

  @override
  ConsumerState<VendorOperatingStatusScreen> createState() =>
      _VendorOperatingStatusScreenState();
}

class _VendorOperatingStatusScreenState
    extends ConsumerState<VendorOperatingStatusScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(vendorProfileControllerProvider.notifier).load();
    });
  }

  String _approvalNotice(AppLocalizations l10n, VendorProfile profile) {
    switch (profile.status) {
      case ApprovalStatus.approved:
        return l10n.vendorApprovedNotice;
      case ApprovalStatus.pending:
        return l10n.vendorPendingNotice;
      case ApprovalStatus.rejected:
        return l10n.vendorRejectedNotice;
      case ApprovalStatus.suspended:
        return l10n.vendorSuspendedNotice;
      case ApprovalStatus.unknown:
        return l10n.applicationStatusUnknownNotice;
    }
  }

  String _acceptStatus(AppLocalizations l10n, VendorProfile profile) {
    if (!profile.isApproved) return l10n.vendorCannotAcceptNotApprovedStatus;
    if (profile.canAcceptNewOrders) return l10n.vendorCanAcceptOrdersStatus;
    if (!profile.isOnline) return l10n.vendorCannotAcceptOfflineStatus;
    if (!profile.deliveryEnabled && !profile.pickupEnabled) {
      return l10n.vendorCannotAcceptFulfilmentStatus;
    }
    return l10n.vendorCannotAcceptStatus;
  }

  String _acceptExplanation(AppLocalizations l10n, VendorProfile profile) {
    if (!profile.isOnline) return l10n.vendorOfflineExplanation;
    if (!profile.deliveryEnabled && !profile.pickupEnabled) {
      return l10n.vendorNoFulfilmentExplanation;
    }
    return '';
  }

  String _successMessage(AppLocalizations l10n, VendorOperationKind kind) {
    switch (kind) {
      case VendorOperationKind.availability:
        return l10n.availabilityUpdated;
      case VendorOperationKind.fulfilment:
        return l10n.fulfilmentUpdated;
      case VendorOperationKind.profile:
        return l10n.shopProfileSaved;
    }
  }

  Widget _feedback(AppLocalizations l10n, VendorProfileState state) {
    switch (state.operationPhase) {
      case VendorOperationPhase.updating:
        return Semantics(
          liveRegion: true,
          child: Row(
            children: <Widget>[
              const SizedBox(
                width: 18,
                height: 18,
                child: CircularProgressIndicator(strokeWidth: 2),
              ),
              const SizedBox(width: 12),
              Text(l10n.loading),
            ],
          ),
        );
      case VendorOperationPhase.failed:
        final error = state.operationError;
        final message = error?.kind == ApiFailureKind.forbidden
            ? l10n.vendorOperationForbidden
            : error?.localizedMessageWithRequestId(l10n) ?? l10n.serverError;
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Semantics(
              liveRegion: true,
              child: Text(
                message,
                key: const Key('vendor-operation-error'),
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
            const SizedBox(height: 8),
            OutlinedButton(
              key: const Key('vendor-operation-retry-button'),
              onPressed: ref
                  .read(vendorProfileControllerProvider.notifier)
                  .retryOperation,
              child: Text(l10n.retry),
            ),
          ],
        );
      case VendorOperationPhase.success:
        final kind = state.operationKind;
        if (kind == null) return const SizedBox.shrink();
        return Semantics(
          liveRegion: true,
          child: Text(
            _successMessage(l10n, kind),
            key: const Key('vendor-operation-success'),
          ),
        );
      case VendorOperationPhase.idle:
        return const SizedBox.shrink();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(vendorProfileControllerProvider);
    final notifier = ref.read(vendorProfileControllerProvider.notifier);

    if (state.isLoading) {
      return AppLoadingView(message: l10n.loadingVendorProfile);
    }
    if (state.phase == VendorProfilePhase.loadFailed) {
      return AppErrorView(
        message:
            state.loadError?.localizedMessageWithRequestId(l10n) ??
            l10n.serverError,
        onRetry: notifier.load,
      );
    }
    final profile = state.profile;
    if (profile == null) {
      return AppErrorView(message: l10n.serverError, onRetry: notifier.load);
    }

    final approved = profile.isApproved;
    final canEdit = approved && !state.isBusy;
    final explanation = _acceptExplanation(l10n, profile);

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(
            l10n.vendorOperatingStatusTitle,
            style: Theme.of(context).textTheme.headlineSmall,
          ),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: <Widget>[
                  Semantics(
                    liveRegion: true,
                    child: Text(
                      '${l10n.approvalStatusLabel}: '
                      '${localizedApprovalStatus(profile.status, l10n)}',
                      key: const Key('vendor-profile-approval-status'),
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                  ),
                  const SizedBox(height: 8),
                  Semantics(
                    liveRegion: true,
                    child: Text(
                      _approvalNotice(l10n, profile),
                      key: const Key('vendor-profile-approval-notice'),
                    ),
                  ),
                  if (!approved) ...<Widget>[
                    const SizedBox(height: 8),
                    Semantics(
                      liveRegion: true,
                      child: Text(
                        l10n.vendorOperatingNotApprovedNotice,
                        key: const Key('vendor-operating-disabled-notice'),
                        style: TextStyle(
                          color: Theme.of(context).colorScheme.error,
                        ),
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: <Widget>[
                  Semantics(
                    container: true,
                    label: l10n.vendorOnlineSwitchLabel,
                    hint: l10n.vendorOnlineSwitchHint,
                    value: profile.isOnline
                        ? l10n.vendorOnlineSwitchLabel
                        : l10n.vendorOfflineLabel,
                    enabled: canEdit,
                    child: SwitchListTile(
                      key: const Key('vendor-availability-switch'),
                      title: Text(l10n.vendorOnlineSwitchLabel),
                      subtitle: Text(l10n.vendorOnlineSwitchHint),
                      value: profile.isOnline,
                      onChanged: canEdit
                          ? (value) {
                              announceLabel(
                                ref,
                                value
                                    ? l10n.vendorOnlineSwitchLabel
                                    : l10n.vendorOfflineLabel,
                              );
                              notifier.setAvailability(online: value);
                            }
                          : null,
                    ),
                  ),
                  const Divider(),
                  Semantics(
                    container: true,
                    label: l10n.vendorDeliverySwitchLabel,
                    enabled: canEdit,
                    child: SwitchListTile(
                      key: const Key('vendor-delivery-switch'),
                      title: Text(l10n.vendorDeliverySwitchLabel),
                      value: profile.deliveryEnabled,
                      onChanged: canEdit
                          ? (value) {
                              announceLabel(
                                ref,
                                '${l10n.vendorDeliverySwitchLabel}: '
                                '${value ? l10n.vendorOnlineSwitchLabel : l10n.vendorOfflineLabel}',
                              );
                              notifier.setFulfilment(
                                deliveryEnabled: value,
                                pickupEnabled: profile.pickupEnabled,
                              );
                            }
                          : null,
                    ),
                  ),
                  Semantics(
                    container: true,
                    label: l10n.vendorPickupSwitchLabel,
                    enabled: canEdit,
                    child: SwitchListTile(
                      key: const Key('vendor-pickup-switch'),
                      title: Text(l10n.vendorPickupSwitchLabel),
                      value: profile.pickupEnabled,
                      onChanged: canEdit
                          ? (value) {
                              announceLabel(
                                ref,
                                '${l10n.vendorPickupSwitchLabel}: '
                                '${value ? l10n.vendorOnlineSwitchLabel : l10n.vendorOfflineLabel}',
                              );
                              notifier.setFulfilment(
                                deliveryEnabled: profile.deliveryEnabled,
                                pickupEnabled: value,
                              );
                            }
                          : null,
                    ),
                  ),
                  Text(l10n.vendorFulfilmentSwitchHint),
                  const Divider(),
                  Semantics(
                    container: true,
                    liveRegion: true,
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.stretch,
                      children: <Widget>[
                        Text(
                          _acceptStatus(l10n, profile),
                          key: const Key('vendor-accept-orders-status'),
                          style: Theme.of(context).textTheme.titleSmall,
                        ),
                        if (explanation.isNotEmpty) ...<Widget>[
                          const SizedBox(height: 8),
                          Text(
                            explanation,
                            key: const Key('vendor-accept-orders-explanation'),
                          ),
                        ],
                      ],
                    ),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 12),
          _feedback(l10n, state),
          const SizedBox(height: 16),
          const VendorShopProfileForm(),
        ],
      ),
    );
  }
}
