import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/features/assistant/models/assistant_models.dart';
import 'package:vendor_agent_app/features/assistant/providers/assistant_providers.dart';
import 'package:vendor_agent_app/features/assistant/widgets/voice_interaction_tile.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class VoiceAssistantScreen extends ConsumerStatefulWidget {
  const VoiceAssistantScreen({super.key});

  @override
  ConsumerState<VoiceAssistantScreen> createState() =>
      _VoiceAssistantScreenState();
}

class _VoiceAssistantScreenState extends ConsumerState<VoiceAssistantScreen> {
  final TextEditingController _textController = TextEditingController();
  final ScrollController _scrollController = ScrollController();
  bool _showTextInput = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(assistantControllerProvider.notifier).initialize();
    });
  }

  @override
  void dispose() {
    _textController.dispose();
    _scrollController.dispose();
    super.dispose();
  }

  void _scrollToBottom() {
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (_scrollController.hasClients) {
        _scrollController.animateTo(
          _scrollController.position.maxScrollExtent,
          duration: const Duration(milliseconds: 300),
          curve: Curves.easeOut,
        );
      }
    });
  }

  @override
  Widget build(BuildContext context) {
    final assistantState = ref.watch(assistantControllerProvider);
    final l10n = AppLocalizations.of(context)!;
    final theme = Theme.of(context);

    _scrollToBottom();

    return Scaffold(
      appBar: AppBar(
        title: Text(l10n.voiceAssistantTitle),
        actions: [
          if (assistantState.session != null)
            IconButton(
              key: const Key('assistant-restart'),
              icon: const Icon(Icons.refresh),
              onPressed: () {
                announceLabel(ref, l10n.assistantRestart);
                ref.read(assistantControllerProvider.notifier).initialize();
              },
              tooltip: l10n.assistantRestart,
            ),
          IconButton(
            key: const Key('assistant-toggle-input'),
            icon: Icon(_showTextInput ? Icons.mic : Icons.keyboard),
            onPressed: () {
              final label = _showTextInput
                  ? l10n.assistantSwitchToVoice
                  : l10n.assistantSwitchToText;
              announceLabel(ref, label);
              setState(() => _showTextInput = !_showTextInput);
            },
            tooltip: _showTextInput
                ? l10n.assistantSwitchToVoice
                : l10n.assistantSwitchToText,
          ),
        ],
      ),
      body: Column(
        children: [
          if (assistantState.serviceStatus != null &&
              !assistantState.serviceStatus!.assistantAvailable)
            _buildUnavailableBanner(
              l10n,
              theme,
              assistantState.serviceStatus!.message,
            ),

          if (assistantState.errorMessage != null)
            _buildErrorBanner(assistantState.errorMessage!, theme),

          Expanded(
            child: ListView.builder(
              controller: _scrollController,
              padding: const EdgeInsets.only(top: 8, bottom: 8),
              itemCount: assistantState.interactions.length,
              itemBuilder: (context, index) {
                return VoiceInteractionTile(
                  interaction: assistantState.interactions[index],
                );
              },
            ),
          ),

          if (assistantState.status ==
              AssistantControllerStatus.awaitingConfirmation)
            _buildConfirmationBanner(assistantState, l10n, theme),

          if (_showTextInput)
            _buildTextInput(l10n, theme)
          else
            _buildVoiceInput(assistantState, l10n, theme),
        ],
      ),
    );
  }

  Widget _buildUnavailableBanner(
    AppLocalizations l10n,
    ThemeData theme,
    String? message,
  ) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(16),
      color: theme.colorScheme.errorContainer,
      child: Row(
        children: [
          Icon(Icons.warning, color: theme.colorScheme.onErrorContainer),
          const SizedBox(width: 12),
          Expanded(
            child: Text(
              message ?? l10n.assistantUnavailable,
              style: theme.textTheme.bodyMedium?.copyWith(
                color: theme.colorScheme.onErrorContainer,
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _buildErrorBanner(String error, ThemeData theme) {
    return Container(
      width: double.infinity,
      padding: const EdgeInsets.all(12),
      margin: const EdgeInsets.all(8),
      decoration: BoxDecoration(
        color: theme.colorScheme.errorContainer,
        borderRadius: BorderRadius.circular(8),
      ),
      child: Row(
        children: [
          Expanded(
            child: Text(
              error,
              style: theme.textTheme.bodySmall?.copyWith(
                color: theme.colorScheme.onErrorContainer,
              ),
            ),
          ),
          TextButton(
            onPressed: () =>
                ref.read(assistantControllerProvider.notifier).clearError(),
            child: Text(AppLocalizations.of(context)!.dismiss),
          ),
        ],
      ),
    );
  }

  Widget _buildConfirmationBanner(
    AssistantState assistantState,
    AppLocalizations l10n,
    ThemeData theme,
  ) {
    final pending = assistantState.pendingConfirmation;
    if (pending?.pendingAction == null) return const SizedBox.shrink();

    return Container(
      padding: const EdgeInsets.all(16),
      margin: const EdgeInsets.all(8),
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
                color: theme.colorScheme.onTertiaryContainer,
              ),
              const SizedBox(width: 8),
              Expanded(
                child: Text(
                  l10n.assistantConfirmationRequired,
                  style: theme.textTheme.titleSmall?.copyWith(
                    color: theme.colorScheme.onTertiaryContainer,
                  ),
                ),
              ),
            ],
          ),
          const SizedBox(height: 8),
          Text(
            pending!.pendingAction!.summary,
            style: theme.textTheme.bodyMedium?.copyWith(
              color: theme.colorScheme.onTertiaryContainer,
            ),
          ),
          const SizedBox(height: 12),
          Row(
            children: [
              Expanded(
                child: OutlinedButton(
                  key: const Key('assistant-reject'),
                  onPressed: () {
                    announceLabel(ref, l10n.assistantReject);
                    ref
                        .read(assistantControllerProvider.notifier)
                        .confirmPendingAction('reject');
                  },
                  child: Text(l10n.assistantReject),
                ),
              ),
              const SizedBox(width: 12),
              Expanded(
                child: FilledButton(
                  key: const Key('assistant-confirm'),
                  onPressed: () {
                    announceLabel(ref, l10n.assistantConfirm);
                    ref
                        .read(assistantControllerProvider.notifier)
                        .confirmPendingAction('confirm');
                  },
                  child: Text(l10n.assistantConfirm),
                ),
              ),
            ],
          ),
        ],
      ),
    );
  }

  Widget _buildTextInput(AppLocalizations l10n, ThemeData theme) {
    return Container(
      padding: const EdgeInsets.all(12),
      decoration: BoxDecoration(
        color: theme.colorScheme.surface,
        border: Border(
          top: BorderSide(color: theme.colorScheme.outlineVariant),
        ),
      ),
      child: SafeArea(
        top: false,
        child: Row(
          children: [
            Expanded(
              child: TextField(
                controller: _textController,
                decoration: InputDecoration(
                  hintText: l10n.assistantTypeMessage,
                  border: OutlineInputBorder(
                    borderRadius: BorderRadius.circular(24),
                    borderSide: BorderSide.none,
                  ),
                  filled: true,
                  fillColor: theme.colorScheme.surfaceContainerHighest,
                  contentPadding: const EdgeInsets.symmetric(
                    horizontal: 16,
                    vertical: 12,
                  ),
                ),
                onSubmitted: (_) => _sendTextMessage(),
                textInputAction: TextInputAction.send,
              ),
            ),
            const SizedBox(width: 8),
            FloatingActionButton.small(
              onPressed: _sendTextMessage,
              child: const Icon(Icons.send),
            ),
          ],
        ),
      ),
    );
  }

  void _sendTextMessage() {
    final text = _textController.text.trim();
    if (text.isNotEmpty) {
      _textController.clear();
      ref.read(assistantControllerProvider.notifier).sendTextMessage(text);
    }
  }

  Widget _buildVoiceInput(
    AssistantState state,
    AppLocalizations l10n,
    ThemeData theme,
  ) {
    final isListening = state.status == AssistantControllerStatus.listening;
    final isBusy =
        state.status == AssistantControllerStatus.processing ||
        state.status == AssistantControllerStatus.speaking ||
        state.status == AssistantControllerStatus.awaitingConfirmation;
    final available =
        state.session != null &&
        state.status != AssistantControllerStatus.disabled;
    final canTapMic = available && (isListening || !isBusy);
    final micLabel = isListening
        ? l10n.assistantTapToStop
        : l10n.assistantTapToSpeak;

    return Container(
      padding: const EdgeInsets.all(24),
      decoration: BoxDecoration(
        color: theme.colorScheme.surface,
        border: Border(
          top: BorderSide(color: theme.colorScheme.outlineVariant),
        ),
      ),
      child: SafeArea(
        top: false,
        child: Column(
          mainAxisSize: MainAxisSize.min,
          children: [
            if (state.status == AssistantControllerStatus.idle ||
                state.status == AssistantControllerStatus.processing ||
                state.status == AssistantControllerStatus.speaking)
              _buildStatusIndicator(state, l10n, theme),

            const SizedBox(height: 24),

            Semantics(
              button: true,
              enabled: canTapMic,
              label: micLabel,
              child: GestureDetector(
                key: const Key('assistant-mic'),
                behavior: HitTestBehavior.opaque,
                onTap: canTapMic
                    ? () {
                        announceLabel(ref, micLabel);
                        final controller = ref.read(
                          assistantControllerProvider.notifier,
                        );
                        if (isListening) {
                          controller.stopListening();
                        } else {
                          controller.startListening();
                        }
                      }
                    : null,
                child: AnimatedContainer(
                  duration: const Duration(milliseconds: 200),
                  width: isListening ? 100 : 72,
                  height: isListening ? 100 : 72,
                  decoration: BoxDecoration(
                    shape: BoxShape.circle,
                    color: !available
                        ? theme.colorScheme.surfaceContainerHighest
                        : isListening
                        ? theme.colorScheme.error
                        : theme.colorScheme.primary,
                    boxShadow: isListening
                        ? [
                            BoxShadow(
                              color: theme.colorScheme.error.withValues(
                                alpha: 0.4,
                              ),
                              blurRadius: 20,
                              spreadRadius: 5,
                            ),
                          ]
                        : [],
                  ),
                  child: Icon(
                    isListening ? Icons.stop : Icons.mic,
                    size: isListening ? 40 : 28,
                    color: !available
                        ? theme.colorScheme.onSurfaceVariant
                        : isListening
                        ? theme.colorScheme.onError
                        : theme.colorScheme.onPrimary,
                  ),
                ),
              ),
            ),

            const SizedBox(height: 16),

            Text(
              isListening
                  ? l10n.assistantListening
                  : state.status == AssistantControllerStatus.processing
                  ? l10n.assistantProcessing
                  : state.status == AssistantControllerStatus.speaking
                  ? l10n.assistantSpeaking
                  : state.status == AssistantControllerStatus.disabled
                  ? l10n.assistantUnavailable
                  : l10n.assistantTapToSpeak,
              textAlign: TextAlign.center,
              style: theme.textTheme.bodyMedium?.copyWith(
                color: theme.colorScheme.onSurfaceVariant,
              ),
            ),

            if (isListening) ...[
              const SizedBox(height: 8),
              Text(
                l10n.assistantTapToStop,
                style: theme.textTheme.bodySmall?.copyWith(
                  color: theme.colorScheme.onSurfaceVariant,
                ),
              ),
            ],

            if (isListening ||
                state.status == AssistantControllerStatus.processing ||
                state.status == AssistantControllerStatus.speaking) ...[
              const SizedBox(height: 8),
              TextButton.icon(
                key: const Key('assistant-cancel'),
                onPressed: () {
                  announceLabel(ref, l10n.assistantCancel);
                  ref
                      .read(assistantControllerProvider.notifier)
                      .cancelInteraction();
                },
                icon: const Icon(Icons.close),
                label: Text(l10n.assistantCancel),
              ),
            ],
          ],
        ),
      ),
    );
  }

  Widget _buildStatusIndicator(
    AssistantState state,
    AppLocalizations l10n,
    ThemeData theme,
  ) {
    Color indicatorColor;
    String label;

    switch (state.status) {
      case AssistantControllerStatus.processing:
        indicatorColor = theme.colorScheme.primary;
        label = l10n.assistantProcessing;
        break;
      case AssistantControllerStatus.speaking:
        indicatorColor = theme.colorScheme.secondary;
        label = l10n.assistantSpeaking;
        break;
      default:
        indicatorColor = theme.colorScheme.outline;
        label = l10n.assistantIdle;
    }

    return Row(
      mainAxisAlignment: MainAxisAlignment.center,
      children: [
        Container(
          width: 8,
          height: 8,
          decoration: BoxDecoration(
            shape: BoxShape.circle,
            color: indicatorColor,
          ),
        ),
        const SizedBox(width: 8),
        Text(
          label,
          style: theme.textTheme.bodySmall?.copyWith(
            color: indicatorColor,
            fontWeight: FontWeight.w500,
          ),
        ),
      ],
    );
  }
}
