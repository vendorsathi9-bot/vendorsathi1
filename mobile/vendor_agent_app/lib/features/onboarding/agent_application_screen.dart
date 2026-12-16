import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/onboarding/application_controller.dart';
import 'package:vendor_agent_app/features/onboarding/application_models.dart';
import 'package:vendor_agent_app/features/onboarding/application_validators.dart';
import 'package:vendor_agent_app/features/onboarding/application_widgets.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class AgentApplicationScreen extends ConsumerStatefulWidget {
  const AgentApplicationScreen({super.key});

  @override
  ConsumerState<AgentApplicationScreen> createState() =>
      _AgentApplicationScreenState();
}

class _AgentApplicationScreenState
    extends ConsumerState<AgentApplicationScreen> {
  final _formKey = GlobalKey<FormState>();
  final _name = TextEditingController();
  final _phone = TextEditingController();
  final _address = TextEditingController();
  final _licenceNumber = TextEditingController();

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(agentApplicationControllerProvider.notifier).load();
    });
  }

  @override
  void dispose() {
    _name.dispose();
    _phone.dispose();
    _address.dispose();
    _licenceNumber.dispose();
    super.dispose();
  }

  String _notice(AppLocalizations l10n, String rawStatus) {
    switch (parseApprovalStatus(rawStatus)) {
      case ApprovalStatus.pending:
        return l10n.agentPendingNotice;
      case ApprovalStatus.approved:
        return l10n.agentApprovedNotice;
      case ApprovalStatus.rejected:
        return l10n.agentRejectedNotice;
      case ApprovalStatus.suspended:
        return l10n.agentSuspendedNotice;
      case ApprovalStatus.unknown:
        return l10n.applicationStatusUnknownNotice;
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(agentApplicationControllerProvider);
    final notifier = ref.read(agentApplicationControllerProvider.notifier);

    if (state.isLoading) {
      return AppLoadingView(message: l10n.loadingApplication);
    }
    if (state.phase == ApplicationScreenPhase.loadFailed) {
      return AppErrorView(
        message: state.loadError?.localizedMessage(l10n) ?? l10n.serverError,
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
              l10n.agentApplicationTitle,
              style: Theme.of(context).textTheme.headlineSmall,
            ),
            const SizedBox(height: 16),
            ApplicationStatusCard(
              id: application.id,
              approvalStatus: application.approvalStatus,
              createdAt: application.createdAt,
              notice: _notice(l10n, application.approvalStatus),
            ),
            const SizedBox(height: 16),
            Text('${l10n.agentNameLabel}: ${application.name}'),
            const SizedBox(height: 8),
            Text('${l10n.phoneLabel}: ${application.phone}'),
            const SizedBox(height: 8),
            Text('${l10n.addressLabel}: ${application.address}'),
            const SizedBox(height: 8),
            Text('${l10n.licenceNumberLabel}: ${application.licenceNumber}'),
          ],
        ),
      );
    }

    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Form(
        key: _formKey,
        autovalidateMode: AutovalidateMode.onUserInteraction,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Text(
              l10n.agentApplicationTitle,
              style: Theme.of(context).textTheme.headlineSmall,
            ),
            const SizedBox(height: 8),
            Text(l10n.agentApplicationIntro),
            const SizedBox(height: 24),
            Text(
              l10n.agentDetailsSection,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('agent-name-field'),
              controller: _name,
              decoration: InputDecoration(labelText: l10n.agentNameLabel),
              validator: (value) => value == null || value.trim().isEmpty
                  ? l10n.agentNameRequired
                  : null,
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('agent-phone-field'),
              controller: _phone,
              keyboardType: TextInputType.phone,
              decoration: InputDecoration(labelText: l10n.phoneLabel),
              validator: (value) {
                if (value == null || value.trim().isEmpty) {
                  return l10n.phoneRequired;
                }
                if (!ApplicationValidators.isPhone(value)) {
                  return l10n.phoneInvalid;
                }
                return null;
              },
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('agent-address-field'),
              controller: _address,
              maxLines: 3,
              decoration: InputDecoration(labelText: l10n.addressLabel),
              validator: (value) => value == null || value.trim().isEmpty
                  ? l10n.addressRequired
                  : null,
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('agent-licence-number-field'),
              controller: _licenceNumber,
              decoration: InputDecoration(labelText: l10n.licenceNumberLabel),
              validator: (value) => value == null || value.trim().isEmpty
                  ? l10n.licenceNumberRequired
                  : null,
            ),
            const SizedBox(height: 24),
            Semantics(
              enabled: false,
              container: true,
              child: Card(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.stretch,
                    children: <Widget>[
                      Text(
                        l10n.licenceUploadUnavailableTitle,
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      const SizedBox(height: 8),
                      Text(
                        l10n.licenceUploadUnavailableBody,
                        key: const Key('agent-licence-upload-unavailable'),
                      ),
                      const SizedBox(height: 16),
                      OutlinedButton(
                        key: const Key('agent-licence-upload-disabled'),
                        onPressed: null,
                        child: Text(l10n.licenceUploadUnavailableAction),
                      ),
                    ],
                  ),
                ),
              ),
            ),
            const SizedBox(height: 20),
            FilledButton(
              key: const Key('agent-submit-button'),
              onPressed: null,
              child: Text(l10n.submitApplication),
            ),
            const SizedBox(height: 12),
            Semantics(
              liveRegion: true,
              child: Text(
                l10n.licenceKeyMissing,
                key: const Key('agent-submit-disabled-help'),
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
