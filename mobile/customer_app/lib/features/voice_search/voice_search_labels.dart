import 'package:customer_app/l10n/app_localizations.dart';

import 'voice_search_state.dart';

String voiceSearchStatusLabel(VoiceSearchStatus status, AppLocalizations l10n) {
  return switch (status) {
    VoiceSearchStatus.ready => l10n.voiceSearchReady,
    VoiceSearchStatus.listening => l10n.voiceSearchListening,
    VoiceSearchStatus.processing => l10n.voiceSearchProcessing,
    VoiceSearchStatus.speaking => l10n.voiceSearchSpeaking,
    VoiceSearchStatus.error => l10n.voiceSearchError,
    VoiceSearchStatus.unavailable => l10n.voiceSearchUnavailable,
  };
}

String? voiceSearchErrorLabel(VoiceSearchError? error, AppLocalizations l10n) {
  return switch (error) {
    VoiceSearchError.permissionDenied => l10n.voiceSearchPermissionDenied,
    VoiceSearchError.unsupportedLanguage => l10n.voiceSearchNotSupported,
    VoiceSearchError.deviceUnavailable => l10n.voiceSearchDeviceUnavailable,
    VoiceSearchError.failed => l10n.voiceSearchFailed,
    null => null,
  };
}
