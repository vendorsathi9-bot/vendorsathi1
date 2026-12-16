import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/theme/app_theme.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/widgets/app_components.dart';
import 'package:vendor_agent_app/features/onboarding/agent_application_screen.dart';
import 'package:vendor_agent_app/features/onboarding/application_controller.dart';
import 'package:vendor_agent_app/features/onboarding/application_models.dart';
import 'package:vendor_agent_app/features/onboarding/application_widgets.dart';
import 'package:vendor_agent_app/features/settings/settings_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Agent profile: application/approval summary followed by language,
/// accessibility, help and sign out. All data is server-issued.
class AgentProfileScreen extends ConsumerStatefulWidget {
  const AgentProfileScreen({super.key});

  @override
  ConsumerState<AgentProfileScreen> createState() => _AgentProfileScreenState();
}

class _AgentProfileScreenState extends ConsumerState<AgentProfileScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(agentApplicationControllerProvider.notifier).load();
    });
  }

  @override
  Widget build(BuildContext context) {
    return const SettingsScreen(header: _AgentApplicationSummary());
  }
}

class _AgentApplicationSummary extends ConsumerWidget {
  const _AgentApplicationSummary();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(agentApplicationControllerProvider);
    final notifier = ref.read(agentApplicationControllerProvider.notifier);

    if (state.isLoading) {
      return const AppSurfaceCard(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            AppSkeletonBox(width: 160),
            SizedBox(height: AppSpacing.x3),
            AppSkeletonBox(width: 110, height: 12),
          ],
        ),
      );
    }
    if (state.phase == ApplicationScreenPhase.loadFailed) {
      return AppSurfaceCard(
        borderColor: VendorColors.errorStrong,
        child: Row(
          children: <Widget>[
            const Icon(Icons.error_outline, color: VendorColors.errorStrong),
            const SizedBox(width: AppSpacing.x3),
            Expanded(
              child: Text(
                l10n.serverError,
                style: Theme.of(context).textTheme.bodySmall
                    ?.copyWith(color: VendorColors.errorStrong),
              ),
            ),
            TextButton(onPressed: notifier.load, child: Text(l10n.retry)),
          ],
        ),
      );
    }

    final application = state.application;
    if (application == null) {
      return AppSurfaceCard(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              l10n.agentApplicationStatus,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: AppSpacing.x2),
            Text(
              l10n.noAgentApplication,
              style: Theme.of(context).textTheme.bodySmall
                  ?.copyWith(color: VendorColors.brown),
            ),
            const SizedBox(height: AppSpacing.x3),
            OutlinedButton.icon(
              onPressed: () => _openApplication(context, ref, l10n),
              icon: const Icon(Icons.assignment_outlined),
              label: Text(l10n.viewApplication),
            ),
          ],
        ),
      );
    }

    final status = localizedApprovalStatus(application.status, l10n);
    return AppSurfaceCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                child: Text(
                  l10n.agentApplicationStatus,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
              const SizedBox(width: AppSpacing.x2),
              AppStatusPill(label: status, tone: _tone(application.status)),
            ],
          ),
          const SizedBox(height: AppSpacing.x2),
          if (application.name.isNotEmpty)
            AppInfoRow(label: l10n.agentNameLabel, value: application.name),
          if (application.phone.isNotEmpty)
            AppInfoRow(label: l10n.phoneLabel, value: application.phone),
          if (application.licenceNumber.isNotEmpty)
            AppInfoRow(
              label: l10n.licenceNumberLabel,
              value: application.licenceNumber,
            ),
          const SizedBox(height: AppSpacing.x2),
          Align(
            alignment: Alignment.centerLeft,
            child: TextButton.icon(
              onPressed: () => _openApplication(context, ref, l10n),
              icon: const Icon(Icons.open_in_new),
              label: Text(l10n.viewApplication),
            ),
          ),
        ],
      ),
    );
  }

  void _openApplication(
    BuildContext context,
    WidgetRef ref,
    AppLocalizations l10n,
  ) {
    announceLabel(ref, l10n.agentApplicationStatus);
    Navigator.of(context).push(
      MaterialPageRoute<void>(builder: (_) => const AgentApplicationScreen()),
    );
  }

  AppStatusTone _tone(ApprovalStatus status) {
    switch (status) {
      case ApprovalStatus.approved:
        return AppStatusTone.success;
      case ApprovalStatus.pending:
        return AppStatusTone.warning;
      case ApprovalStatus.rejected:
      case ApprovalStatus.suspended:
        return AppStatusTone.danger;
      case ApprovalStatus.unknown:
        return AppStatusTone.neutral;
    }
  }
}
