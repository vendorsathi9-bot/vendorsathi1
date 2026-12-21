import 'dart:async';

import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/features/voice_search/voice_search_controller.dart';
import 'package:customer_app/features/voice_search/voice_search_labels.dart';
import 'package:customer_app/features/voice_search/voice_search_state.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class VoiceSearchSheet extends ConsumerStatefulWidget {
  const VoiceSearchSheet({super.key, required this.languageCode});

  final String languageCode;

  @override
  ConsumerState<VoiceSearchSheet> createState() => _VoiceSearchSheetState();
}

class _VoiceSearchSheetState extends ConsumerState<VoiceSearchSheet> {
  final _textController = TextEditingController();
  final _focusNode = FocusNode();

  @override
  void initState() {
    super.initState();
    final controller = ref.read(voiceSearchControllerProvider.notifier);
    if (!controller.supportsLanguage(widget.languageCode)) {
      controller.noteUnsupportedLanguage();
    }
    WidgetsBinding.instance.addPostFrameCallback((_) {
      if (mounted) _focusNode.requestFocus();
    });
  }

  @override
  void dispose() {
    _textController.dispose();
    _focusNode.dispose();
    super.dispose();
  }

  void _submit() {
    final text = _textController.text.trim();
    if (text.isEmpty) return;
    _focusNode.unfocus();
    unawaited(
      ref.read(voiceSearchControllerProvider.notifier).submitText(text),
    );
  }

  void _onMicTap(VoiceSearchState state) {
    final controller = ref.read(voiceSearchControllerProvider.notifier);
    if (state.status == VoiceSearchStatus.listening) {
      unawaited(controller.stopListening());
      return;
    }
    unawaited(controller.startListening(languageCode: widget.languageCode));
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(voiceSearchControllerProvider);

    ref.listen<String?>(voiceSearchQueryProvider, (previous, next) {
      if (next != null && next != previous && mounted) {
        Navigator.of(context).pop();
      }
    });

    if (_textController.text != state.transcript &&
        state.status != VoiceSearchStatus.ready) {
      _textController.text = state.transcript;
    }

    final statusLabel = voiceSearchStatusLabel(state.status, l10n);
    final error = voiceSearchErrorLabel(state.error, l10n);
    final listening = state.status == VoiceSearchStatus.listening;
    final busy =
        listening ||
        state.status == VoiceSearchStatus.processing ||
        state.status == VoiceSearchStatus.speaking;
    final micEnabled = state.status == VoiceSearchStatus.ready || listening;
    final micLabel = listening
        ? l10n.voiceSearchStopLabel
        : l10n.voiceSearchMicLabel;

    return SafeArea(
      child: Padding(
        padding: EdgeInsets.fromLTRB(
          AppSpacing.x4,
          AppSpacing.x2,
          AppSpacing.x4,
          MediaQuery.viewInsetsOf(context).bottom + AppSpacing.x4,
        ),
        child: Column(
          mainAxisSize: MainAxisSize.min,
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Center(
              child: Container(
                width: 40,
                height: 4,
                decoration: BoxDecoration(
                  color: CustomerColors.outline,
                  borderRadius: BorderRadius.circular(AppRadius.chip),
                ),
              ),
            ),
            const SizedBox(height: AppSpacing.x3),
            Row(
              children: <Widget>[
                Expanded(
                  child: Text(
                    l10n.voiceSearchTitle,
                    style: Theme.of(context).textTheme.titleLarge,
                  ),
                ),
                IconButton(
                  tooltip: l10n.voiceSearchCancel,
                  onPressed: () {
                    unawaited(
                      ref.read(voiceSearchControllerProvider.notifier).cancel(),
                    );
                    Navigator.of(context).pop();
                  },
                  icon: const Icon(Icons.close),
                ),
              ],
            ),
            const SizedBox(height: AppSpacing.x2),
            Align(
              alignment: Alignment.centerLeft,
              child: AppStatusPill(
                label: statusLabel,
                tone: switch (state.status) {
                  VoiceSearchStatus.ready => AppStatusTone.brand,
                  VoiceSearchStatus.listening => AppStatusTone.danger,
                  VoiceSearchStatus.processing ||
                  VoiceSearchStatus.speaking => AppStatusTone.info,
                  VoiceSearchStatus.error => AppStatusTone.danger,
                  VoiceSearchStatus.unavailable => AppStatusTone.neutral,
                },
              ),
            ),
            if (error != null) ...<Widget>[
              const SizedBox(height: AppSpacing.x3),
              Container(
                padding: const EdgeInsets.all(AppSpacing.x3),
                decoration: BoxDecoration(
                  color: CustomerColors.error.withValues(alpha: 0.08),
                  borderRadius: BorderRadius.circular(AppRadius.input),
                  border: Border.all(
                    color: CustomerColors.error.withValues(alpha: 0.28),
                  ),
                ),
                child: Row(
                  children: <Widget>[
                    const Icon(
                      Icons.info_outline,
                      color: CustomerColors.errorStrong,
                    ),
                    const SizedBox(width: AppSpacing.x2),
                    Expanded(
                      child: Text(
                        error,
                        style: Theme.of(context).textTheme.bodySmall
                            ?.copyWith(color: CustomerColors.errorStrong),
                      ),
                    ),
                  ],
                ),
              ),
            ],
            const SizedBox(height: AppSpacing.x4),
            Semantics(
              button: true,
              enabled: micEnabled,
              label: micLabel,
              child: GestureDetector(
                key: const Key('customer-voice-mic'),
                behavior: HitTestBehavior.opaque,
                onTap: micEnabled ? () => _onMicTap(state) : null,
                child: Center(
                  child: AnimatedContainer(
                    duration: const Duration(milliseconds: 200),
                    width: listening ? 80 : 68,
                    height: listening ? 80 : 68,
                    decoration: BoxDecoration(
                      shape: BoxShape.circle,
                      color: !micEnabled
                          ? CustomerColors.outline
                          : listening
                          ? CustomerColors.error
                          : CustomerColors.primaryDeep,
                    ),
                    child: Icon(
                      listening ? Icons.stop : Icons.mic,
                      size: listening ? 34 : 28,
                      color: !micEnabled
                          ? CustomerColors.muted
                          : CustomerColors.white,
                    ),
                  ),
                ),
              ),
            ),
            const SizedBox(height: AppSpacing.x2),
            Text(
              listening
                  ? l10n.voiceSearchPrompt
                  : state.status == VoiceSearchStatus.processing
                  ? l10n.voiceSearchProcessing
                  : state.status == VoiceSearchStatus.speaking
                  ? l10n.voiceSearchSpeaking
                  : micLabel,
              textAlign: TextAlign.center,
              style: Theme.of(context).textTheme.bodySmall
                  ?.copyWith(color: CustomerColors.muted),
            ),
            if (busy) ...<Widget>[
              const SizedBox(height: AppSpacing.x1),
              Center(
                child: TextButton.icon(
                  key: const Key('customer-voice-cancel'),
                  onPressed: () => unawaited(
                    ref.read(voiceSearchControllerProvider.notifier).cancel(),
                  ),
                  icon: const Icon(Icons.close),
                  label: Text(l10n.voiceSearchCancel),
                ),
              ),
            ],
            const SizedBox(height: AppSpacing.x4),
            TextField(
              key: const Key('customer-voice-text'),
              controller: _textController,
              focusNode: _focusNode,
              minLines: 1,
              maxLines: 3,
              textInputAction: TextInputAction.search,
              onSubmitted: (_) => _submit(),
              decoration: InputDecoration(
                labelText: l10n.voiceSearchTranscriptLabel,
                hintText: l10n.voiceSearchHint,
              ),
            ),
            const SizedBox(height: AppSpacing.x3),
            Row(
              children: <Widget>[
                Expanded(
                  child: OutlinedButton(
                    onPressed: () => Navigator.of(context).pop(),
                    child: Text(l10n.voiceSearchCancel),
                  ),
                ),
                const SizedBox(width: AppSpacing.x3),
                Expanded(
                  child: FilledButton.icon(
                    key: const Key('customer-voice-submit'),
                    onPressed: _submit,
                    icon: const Icon(Icons.search),
                    label: Text(l10n.voiceSearchSearchLabel),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
