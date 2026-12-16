import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/features/assistant/models/assistant_models.dart';
import 'package:vendor_agent_app/features/assistant/providers/assistant_providers.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class VoiceInteractionTile extends ConsumerWidget {
  final VoiceInteraction interaction;

  const VoiceInteractionTile({super.key, required this.interaction});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final theme = Theme.of(context);

    return Container(
      margin: const EdgeInsets.symmetric(vertical: 4, horizontal: 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        mainAxisAlignment: interaction.isUser
            ? MainAxisAlignment.end
            : MainAxisAlignment.start,
        children: [
          if (!interaction.isUser) ...[
            CircleAvatar(
              radius: 16,
              backgroundColor: theme.colorScheme.primaryContainer,
              child: Icon(
                Icons.mic,
                size: 16,
                color: theme.colorScheme.onPrimaryContainer,
              ),
            ),
            const SizedBox(width: 8),
          ],
          Flexible(
            child: Container(
              constraints: BoxConstraints(
                maxWidth: MediaQuery.of(context).size.width * 0.75,
              ),
              padding: const EdgeInsets.symmetric(horizontal: 14, vertical: 10),
              decoration: BoxDecoration(
                color: interaction.isUser
                    ? theme.colorScheme.primary
                    : theme.colorScheme.surfaceContainerHighest,
                borderRadius: BorderRadius.circular(16).copyWith(
                  bottomLeft: interaction.isUser
                      ? const Radius.circular(16)
                      : const Radius.circular(4),
                  bottomRight: interaction.isUser
                      ? const Radius.circular(4)
                      : const Radius.circular(16),
                ),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    interaction.text,
                    style: theme.textTheme.bodyMedium?.copyWith(
                      color: interaction.isUser
                          ? theme.colorScheme.onPrimary
                          : theme.colorScheme.onSurface,
                    ),
                  ),
                  if (interaction.pendingAction != null) ...[
                    const SizedBox(height: 8),
                    _PendingActionBanner(
                      pendingAction: interaction.pendingAction!,
                      onConfirm: () {
                        announceLabel(
                          ref,
                          AppLocalizations.of(context)!.assistantConfirm,
                        );
                        ref
                            .read(assistantControllerProvider.notifier)
                            .confirmPendingAction('confirm');
                      },
                      onReject: () {
                        announceLabel(
                          ref,
                          AppLocalizations.of(context)!.assistantReject,
                        );
                        ref
                            .read(assistantControllerProvider.notifier)
                            .confirmPendingAction('reject');
                      },
                    ),
                  ],
                  if (interaction.toolResult != null) ...[
                    const SizedBox(height: 8),
                    Container(
                      padding: const EdgeInsets.all(8),
                      decoration: BoxDecoration(
                        color: theme.colorScheme.surfaceContainer,
                        borderRadius: BorderRadius.circular(8),
                      ),
                      child: Text(
                        'Result: ${interaction.toolResult}',
                        style: theme.textTheme.bodySmall?.copyWith(
                          color: theme.colorScheme.onSurfaceVariant,
                        ),
                      ),
                    ),
                  ],
                ],
              ),
            ),
          ),
          if (interaction.isUser) ...[
            const SizedBox(width: 8),
            CircleAvatar(
              radius: 16,
              backgroundColor: theme.colorScheme.secondaryContainer,
              child: Icon(
                interaction.inputType == InputType.speech
                    ? Icons.record_voice_over
                    : Icons.keyboard,
                size: 16,
                color: theme.colorScheme.onSecondaryContainer,
              ),
            ),
          ],
        ],
      ),
    );
  }
}

class _PendingActionBanner extends StatelessWidget {
  final PendingActionInfo pendingAction;
  final VoidCallback onConfirm;
  final VoidCallback onReject;

  const _PendingActionBanner({
    required this.pendingAction,
    required this.onConfirm,
    required this.onReject,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final l10n = AppLocalizations.of(context)!;

    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: theme.colorScheme.tertiaryContainer,
        borderRadius: BorderRadius.circular(12),
        border: Border.all(color: theme.colorScheme.tertiary),
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Row(
            children: [
              Icon(
                Icons.warning_amber_rounded,
                size: 20,
                color: theme.colorScheme.onTertiaryContainer,
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  l10n.assistantConfirmationRequired,
                  style: theme.textTheme.labelMedium?.copyWith(
                    color: theme.colorScheme.onTertiaryContainer,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 8),
          Text(
            pendingAction.summary,
            style: theme.textTheme.bodySmall?.copyWith(
              color: theme.colorScheme.onTertiaryContainer,
            ),
          ),
          const SizedBox(height: 12),
          Row(
            children: [
              Expanded(
                child: OutlinedButton(
                  onPressed: onReject,
                  child: Text(l10n.assistantReject),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: FilledButton(
                  onPressed: onConfirm,
                  child: Text(l10n.assistantConfirm),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }
}
