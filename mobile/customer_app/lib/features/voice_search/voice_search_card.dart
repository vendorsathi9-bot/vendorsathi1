import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/features/voice_search/voice_search_controller.dart';
import 'package:customer_app/features/voice_search/voice_search_labels.dart';
import 'package:customer_app/features/voice_search/voice_search_state.dart';
import 'package:customer_app/features/voice_search/voice_search_sheet.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

/// Home entry point for customer voice search.
///
/// The card opens a sheet but never starts the microphone itself; capture only
/// begins after the user taps the mic control inside that sheet.
class VoiceSearchCard extends ConsumerWidget {
  const VoiceSearchCard({super.key, required this.languageCode});

  final String languageCode;

  static Future<void> openSheet({
    required BuildContext context,
    required String languageCode,
  }) async {
    await showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      backgroundColor: CustomerColors.white,
      shape: const RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(
          top: Radius.circular(AppRadius.dialog),
        ),
      ),
      builder: (_) => VoiceSearchSheet(languageCode: languageCode),
    );
  }

  Future<void> _openSheet(BuildContext context) =>
      openSheet(context: context, languageCode: languageCode);

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(voiceSearchControllerProvider);
    final status = voiceSearchStatusLabel(state.status, l10n);
    final busy =
        state.status == VoiceSearchStatus.listening ||
        state.status == VoiceSearchStatus.processing ||
        state.status == VoiceSearchStatus.speaking;

    return AppSurfaceCard(
      semanticLabel: '${l10n.voiceSearchTitle}, $status',
      onTap: () => _openSheet(context),
      padding: const EdgeInsets.all(AppSpacing.x4),
      child: Row(
        children: <Widget>[
          Container(
            width: AppSpacing.x12,
            height: AppSpacing.x12,
            decoration: BoxDecoration(
              color: CustomerColors.primarySoft,
              borderRadius: BorderRadius.circular(AppRadius.card),
            ),
            child: Icon(
              busy ? Icons.graphic_eq : Icons.mic_none,
              color: CustomerColors.primaryDeep,
            ),
          ),
          const SizedBox(width: AppSpacing.x3),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  l10n.voiceSearchTitle,
                  style: Theme.of(context).textTheme.titleSmall,
                ),
                const SizedBox(height: AppSpacing.x1),
                Text(
                  l10n.voiceSearchSubtitle,
                  maxLines: 2,
                  style: Theme.of(context).textTheme.bodySmall
                      ?.copyWith(color: CustomerColors.muted),
                ),
                const SizedBox(height: AppSpacing.x2),
                AppStatusPill(
                  label: status,
                  tone: switch (state.status) {
                    VoiceSearchStatus.ready => AppStatusTone.brand,
                    VoiceSearchStatus.listening => AppStatusTone.danger,
                    VoiceSearchStatus.processing ||
                    VoiceSearchStatus.speaking => AppStatusTone.info,
                    VoiceSearchStatus.error => AppStatusTone.danger,
                    VoiceSearchStatus.unavailable => AppStatusTone.neutral,
                  },
                  icon: switch (state.status) {
                    VoiceSearchStatus.ready => Icons.check_circle_outline,
                    VoiceSearchStatus.listening => Icons.mic,
                    VoiceSearchStatus.processing => Icons.hourglass_top,
                    VoiceSearchStatus.speaking => Icons.volume_up,
                    VoiceSearchStatus.error => Icons.error_outline,
                    VoiceSearchStatus.unavailable => Icons.info_outline,
                  },
                ),
              ],
            ),
          ),
          const SizedBox(width: AppSpacing.x2),
          const Icon(Icons.chevron_right, color: CustomerColors.muted),
        ],
      ),
    );
  }
}
