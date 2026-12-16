import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/onboarding/application_controller.dart';
import 'package:vendor_agent_app/features/onboarding/application_models.dart';
import 'package:vendor_agent_app/features/onboarding/application_validators.dart';
import 'package:vendor_agent_app/features/onboarding/application_widgets.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class VendorApplicationScreen extends ConsumerStatefulWidget {
  const VendorApplicationScreen({super.key});

  @override
  ConsumerState<VendorApplicationScreen> createState() =>
      _VendorApplicationScreenState();
}

class _VendorApplicationScreenState
    extends ConsumerState<VendorApplicationScreen> {
  final _formKey = GlobalKey<FormState>();
  final _businessName = TextEditingController();
  final _ownerName = TextEditingController();
  final _phone = TextEditingController();
  final _email = TextEditingController();
  final _address = TextEditingController();
  final _latitude = TextEditingController();
  final _longitude = TextEditingController();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(vendorApplicationControllerProvider.notifier).load();
    });
  }

  @override
  void dispose() {
    _businessName.dispose();
    _ownerName.dispose();
    _phone.dispose();
    _email.dispose();
    _address.dispose();
    _latitude.dispose();
    _longitude.dispose();
    super.dispose();
  }

  Future<void> _submit() async {
    if (!_formKey.currentState!.validate()) return;
    await ref
        .read(vendorApplicationControllerProvider.notifier)
        .submit(
          businessName: _businessName.text.trim(),
          ownerName: _ownerName.text.trim(),
          phone: _phone.text.trim(),
          email: _email.text.trim(),
          businessAddress: _address.text.trim(),
          latitude: _latitude.text.trim(),
          longitude: _longitude.text.trim(),
        );
  }

  String? _fieldError(String field, String? localError) {
    return serverFieldError(
      ref.read(vendorApplicationControllerProvider).submitError,
      field,
      localError,
    );
  }

  String _notice(AppLocalizations l10n, String rawStatus) {
    switch (parseApprovalStatus(rawStatus)) {
      case ApprovalStatus.pending:
        return l10n.vendorPendingNotice;
      case ApprovalStatus.approved:
        return l10n.vendorApprovedNotice;
      case ApprovalStatus.rejected:
        return l10n.vendorRejectedNotice;
      case ApprovalStatus.suspended:
        return l10n.vendorSuspendedNotice;
      case ApprovalStatus.unknown:
        return l10n.applicationStatusUnknownNotice;
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(vendorApplicationControllerProvider);
    final notifier = ref.read(vendorApplicationControllerProvider.notifier);

    if (state.isLoading) {
      return AppLoadingView(message: l10n.loadingApplication);
    }
    if (state.phase == ApplicationScreenPhase.loadFailed) {
      return AppErrorView(
        message:
            state.loadError?.localizedMessageWithRequestId(l10n) ??
            l10n.serverError,
        onRetry: notifier.load,
      );
    }

    final application = state.application;
    if (application != null) {
      return SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Text(
              l10n.vendorApplicationTitle,
              style: Theme.of(context).textTheme.headlineSmall,
            ),
            const SizedBox(height: 16),
            if (state.submitPhase ==
                ApplicationSubmitPhase.success) ...<Widget>[
              Semantics(
                liveRegion: true,
                child: Text(
                  l10n.applicationSubmitted,
                  key: const Key('vendor-submitted-message'),
                ),
              ),
              const SizedBox(height: 12),
            ],
            ApplicationStatusCard(
              id: application.id,
              approvalStatus: application.approvalStatus,
              createdAt: application.createdAt,
              notice: _notice(l10n, application.approvalStatus),
            ),
            const SizedBox(height: 16),
            Text('${l10n.businessNameLabel}: ${application.businessName}'),
            const SizedBox(height: 8),
            Text('${l10n.ownerNameLabel}: ${application.ownerName}'),
            const SizedBox(height: 8),
            Text(
              '${l10n.businessAddressLabel}: ${application.businessAddress}',
            ),
          ],
        ),
      );
    }

    final busy = state.submitPhase == ApplicationSubmitPhase.submitting;
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Form(
        key: _formKey,
        autovalidateMode: AutovalidateMode.onUserInteraction,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Text(
              l10n.vendorApplicationTitle,
              style: Theme.of(context).textTheme.headlineSmall,
            ),
            const SizedBox(height: 8),
            Text(l10n.vendorApplicationIntro),
            const SizedBox(height: 24),
            Text(
              l10n.businessDetailsSection,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-business-name-field'),
              controller: _businessName,
              enabled: !busy,
              decoration: InputDecoration(labelText: l10n.businessNameLabel),
              validator: (value) => _fieldError(
                'business_name',
                value == null || value.trim().isEmpty
                    ? l10n.businessNameRequired
                    : null,
              ),
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-owner-name-field'),
              controller: _ownerName,
              enabled: !busy,
              decoration: InputDecoration(labelText: l10n.ownerNameLabel),
              validator: (value) => _fieldError(
                'owner_name',
                value == null || value.trim().isEmpty
                    ? l10n.ownerNameRequired
                    : null,
              ),
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-phone-field'),
              controller: _phone,
              enabled: !busy,
              keyboardType: TextInputType.phone,
              decoration: InputDecoration(labelText: l10n.phoneLabel),
              validator: (value) {
                String? local;
                if (value == null || value.trim().isEmpty) {
                  local = l10n.phoneRequired;
                } else if (!ApplicationValidators.isPhone(value)) {
                  local = l10n.phoneInvalid;
                }
                return _fieldError('phone', local);
              },
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-email-field'),
              controller: _email,
              enabled: !busy,
              keyboardType: TextInputType.emailAddress,
              decoration: InputDecoration(labelText: l10n.emailLabel),
              validator: (value) {
                String? local;
                if (value == null || value.trim().isEmpty) {
                  local = l10n.emailRequired;
                } else if (!ApplicationValidators.isEmail(value)) {
                  local = l10n.emailInvalid;
                }
                return _fieldError('email', local);
              },
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-address-field'),
              controller: _address,
              enabled: !busy,
              maxLines: 3,
              decoration: InputDecoration(labelText: l10n.businessAddressLabel),
              validator: (value) => _fieldError(
                'business_address',
                value == null || value.trim().isEmpty
                    ? l10n.businessAddressRequired
                    : null,
              ),
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-latitude-field'),
              controller: _latitude,
              enabled: !busy,
              keyboardType: const TextInputType.numberWithOptions(
                signed: true,
                decimal: true,
              ),
              decoration: InputDecoration(labelText: l10n.latitudeLabel),
              validator: (value) {
                String? local;
                if (value == null || value.trim().isEmpty) {
                  local = l10n.latitudeRequired;
                } else if (!ApplicationValidators.isLatitude(value)) {
                  local = l10n.latitudeInvalid;
                }
                return _fieldError('latitude', local);
              },
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-longitude-field'),
              controller: _longitude,
              enabled: !busy,
              keyboardType: const TextInputType.numberWithOptions(
                signed: true,
                decimal: true,
              ),
              decoration: InputDecoration(labelText: l10n.longitudeLabel),
              validator: (value) {
                String? local;
                if (value == null || value.trim().isEmpty) {
                  local = l10n.longitudeRequired;
                } else if (!ApplicationValidators.isLongitude(value)) {
                  local = l10n.longitudeInvalid;
                }
                return _fieldError('longitude', local);
              },
            ),
            const SizedBox(height: 20),
            if (state.submitPhase ==
                ApplicationSubmitPhase.conflict) ...<Widget>[
              Semantics(
                liveRegion: true,
                child: Text(
                  l10n.conflictTitle,
                  key: const Key('vendor-conflict-title'),
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
              const SizedBox(height: 8),
              Semantics(
                liveRegion: true,
                child: Text(
                  l10n.conflictBody,
                  key: const Key('vendor-conflict-message'),
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ),
              const SizedBox(height: 12),
              OutlinedButton(
                key: const Key('vendor-view-status-button'),
                onPressed: notifier.load,
                child: Text(l10n.viewStatus),
              ),
              const SizedBox(height: 12),
            ] else if (state.submitPhase ==
                ApplicationSubmitPhase.failed) ...<Widget>[
              Semantics(
                liveRegion: true,
                child: Text(
                  state.submitError?.localizedMessageWithRequestId(l10n) ??
                      l10n.serverError,
                  key: const Key('vendor-submit-error'),
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ),
              const SizedBox(height: 12),
              OutlinedButton(
                key: const Key('vendor-submit-retry-button'),
                onPressed: _submit,
                child: Text(l10n.retry),
              ),
              const SizedBox(height: 12),
            ],
            FilledButton(
              key: const Key('vendor-submit-button'),
              onPressed: busy ? null : _submit,
              child: busy
                  ? Row(
                      mainAxisAlignment: MainAxisAlignment.center,
                      children: <Widget>[
                        const SizedBox(
                          width: 18,
                          height: 18,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        ),
                        const SizedBox(width: 12),
                        Text(l10n.submittingApplication),
                      ],
                    )
                  : Text(l10n.submitApplication),
            ),
          ],
        ),
      ),
    );
  }
}
