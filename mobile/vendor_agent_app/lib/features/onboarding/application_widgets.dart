import 'package:flutter/material.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/onboarding/application_models.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Server field errors use API field names; local validators stay in charge of
/// their own wording. A rejected field keeps the server message visible until
/// the user changes it, without replacing client-side validation.
String? serverFieldError(
  ApiException? error,
  String field,
  String? localError,
) {
  if (localError != null && localError.isNotEmpty) return localError;
  final serverError = error?.fieldErrors[field];
  if (serverError != null && serverError.isNotEmpty) return serverError;
  return null;
}

String localizedApprovalStatus(ApprovalStatus status, AppLocalizations l10n) {
  switch (status) {
    case ApprovalStatus.pending:
      return l10n.statusPending;
    case ApprovalStatus.approved:
      return l10n.statusApproved;
    case ApprovalStatus.rejected:
      return l10n.statusRejected;
    case ApprovalStatus.suspended:
      return l10n.statusSuspended;
    case ApprovalStatus.unknown:
      return l10n.statusUnknown;
  }
}

/// TalkBack-friendly read-only summary of a server-issued application.
class ApplicationStatusCard extends StatelessWidget {
  const ApplicationStatusCard({
    super.key,
    required this.id,
    required this.approvalStatus,
    required this.createdAt,
    required this.notice,
  });

  final String id;
  final String approvalStatus;
  final String createdAt;
  final String notice;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final status = localizedApprovalStatus(
      parseApprovalStatus(approvalStatus),
      l10n,
    );
    return Semantics(
      container: true,
      label: l10n.applicationStatusTitle,
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Text(
                l10n.applicationStatusTitle,
                style: Theme.of(context).textTheme.titleMedium,
              ),
              const SizedBox(height: 12),
              if (id.isNotEmpty) ...<Widget>[
                Text('${l10n.applicationIdLabel}: $id'),
                const SizedBox(height: 8),
              ],
              Semantics(
                liveRegion: true,
                child: Text(
                  '${l10n.approvalStatusLabel}: $status',
                  key: const Key('application-status-value'),
                  style: Theme.of(context).textTheme.titleSmall,
                ),
              ),
              if (createdAt.isNotEmpty) ...<Widget>[
                const SizedBox(height: 8),
                Text('${l10n.submittedOnLabel}: $createdAt'),
              ],
              const SizedBox(height: 16),
              Semantics(
                liveRegion: true,
                child: Container(
                  padding: const EdgeInsets.all(12),
                  decoration: BoxDecoration(
                    color: Theme.of(context)
                        .colorScheme
                        .surfaceContainerHighest,
                    borderRadius: BorderRadius.circular(8),
                  ),
                  child: Text(
                    notice,
                    key: const Key('application-operation-notice'),
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
