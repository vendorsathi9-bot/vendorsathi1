import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_tts/flutter_tts.dart';
import 'package:permission_handler/permission_handler.dart';
import 'package:speech_to_text/speech_recognition_error.dart';
import 'package:speech_to_text/speech_recognition_result.dart';
import 'package:speech_to_text/speech_to_text.dart';

import 'voice_search_state.dart';

/// Isolated so tests can prove that permission is requested only after an
/// explicit user tap.
abstract class VoiceSearchPermission {
  Future<bool> requestMicrophone();
}

class VoiceSearchPermissionImpl implements VoiceSearchPermission {
  @override
  Future<bool> requestMicrophone() async {
    final status = await Permission.microphone.request();
    return status.isGranted;
  }
}

/// Push-to-talk search controller.
///
/// No background listening: [startListening] is the only path that opens the
/// microphone. Raw audio never leaves the device; only final recognised text is
/// sent to the Search tab and then to the Go discovery API.
class VoiceSearchController extends Notifier<VoiceSearchState> {
  Timer? _listeningTimeout;
  bool _sttInitialized = false;
  bool _listening = false;
  bool _disposed = false;
  int _epoch = 0;
  String _ttsLanguage = 'en-IN';

  @override
  VoiceSearchState build() {
    final speech = ref.read(voiceSearchSpeechProvider);
    final tts = ref.read(voiceSearchTtsProvider);
    ref.onDispose(() {
      _disposed = true;
      _epoch++;
      _listeningTimeout?.cancel();
      if (_listening) unawaited(speech.cancel());
      unawaited(tts.stop());
    });
    tts.setCompletionHandler(() {
      if (_disposed) return;
      if (state.status == VoiceSearchStatus.speaking) {
        state = state.copyWith(status: VoiceSearchStatus.ready);
      }
    });
    tts.setErrorHandler((_) {
      if (_disposed) return;
      if (state.status == VoiceSearchStatus.speaking) {
        state = state.copyWith(
          status: VoiceSearchStatus.error,
          error: VoiceSearchError.failed,
        );
      }
    });
    return const VoiceSearchState();
  }

  /// The documented customer voice scope is English and Kannada. Hindi UI is
  /// fully supported, but Hindi voice recognition is not claimed.
  bool supportsLanguage(String languageCode) =>
      languageCode == 'en' || languageCode == 'kn';

  /// Surfaces the honest unavailable state before a Hindi user taps the mic.
  void noteUnsupportedLanguage() {
    if (_disposed) return;
    state = state.copyWith(
      status: VoiceSearchStatus.unavailable,
      error: VoiceSearchError.unsupportedLanguage,
      clearSubmittedQuery: true,
    );
  }

  Future<void> startListening({required String languageCode}) async {
    if (_disposed) return;
    if (state.status == VoiceSearchStatus.listening ||
        state.status == VoiceSearchStatus.processing ||
        state.status == VoiceSearchStatus.speaking) {
      return;
    }
    if (!supportsLanguage(languageCode)) {
      state = state.copyWith(
        status: VoiceSearchStatus.unavailable,
        error: VoiceSearchError.unsupportedLanguage,
        clearSubmittedQuery: true,
      );
      return;
    }

    final epoch = ++_epoch;
    _ttsLanguage = _ttsLocale(languageCode);
    await _stopTts();

    final granted = await ref.read(voiceSearchPermissionProvider).requestMicrophone();
    if (_disposed || epoch != _epoch) return;
    if (!granted) {
      state = state.copyWith(
        status: VoiceSearchStatus.error,
        error: VoiceSearchError.permissionDenied,
        clearSubmittedQuery: true,
      );
      return;
    }

    final speech = ref.read(voiceSearchSpeechProvider);
    try {
      if (!_sttInitialized) {
        _sttInitialized = await speech.initialize(
          onError: _onSpeechError,
          onStatus: _onSpeechStatus,
          debugLogging: false,
        );
      }
    } catch (_) {
      _sttInitialized = false;
    }
    if (_disposed || epoch != _epoch) return;
    if (!_sttInitialized) {
      state = state.copyWith(
        status: VoiceSearchStatus.error,
        error: VoiceSearchError.deviceUnavailable,
        clearSubmittedQuery: true,
      );
      return;
    }

    state = state.copyWith(
      status: VoiceSearchStatus.listening,
      transcript: '',
      clearError: true,
      clearSubmittedQuery: true,
    );
    _listening = true;
    try {
      await speech.listen(
        onResult: (result) => _onSpeechResult(result, epoch),
        listenOptions: SpeechListenOptions(
          partialResults: true,
          cancelOnError: true,
          listenFor: const Duration(seconds: 30),
          pauseFor: const Duration(seconds: 3),
          localeId: _ttsLanguage,
        ),
      );
      if (_disposed || epoch != _epoch) return;
      _listeningTimeout?.cancel();
      _listeningTimeout = Timer(const Duration(seconds: 35), () {
        if (!_disposed && epoch == _epoch) unawaited(stopListening());
      });
    } catch (_) {
      _listening = false;
      state = state.copyWith(
        status: VoiceSearchStatus.error,
        error: VoiceSearchError.deviceUnavailable,
        clearSubmittedQuery: true,
      );
    }
  }

  void _onSpeechResult(SpeechRecognitionResult result, int epoch) {
    if (_disposed || epoch != _epoch || !result.finalResult) return;
    if (state.status != VoiceSearchStatus.listening) return;
    final words = result.recognizedWords.trim();
    if (words.isEmpty) return;
    _listeningTimeout?.cancel();
    _listening = false;
    unawaited(_submit(words, speak: true, epoch: epoch, languageCode: _ttsLanguage));
  }

  void _onSpeechError(SpeechRecognitionError error) {
    if (_disposed || state.status != VoiceSearchStatus.listening) return;
    _listening = false;
    _listeningTimeout?.cancel();
    state = state.copyWith(
      status: VoiceSearchStatus.error,
      error: VoiceSearchError.deviceUnavailable,
      clearSubmittedQuery: true,
    );
  }

  void _onSpeechStatus(String status) {
    if (_disposed || state.status != VoiceSearchStatus.listening) return;
    if (status == 'done' || status == 'notListening') {
      _listening = false;
      _listeningTimeout?.cancel();
      state = state.copyWith(status: VoiceSearchStatus.ready);
    }
  }

  Future<void> stopListening() async {
    _listeningTimeout?.cancel();
    _listening = false;
    try {
      await ref.read(voiceSearchSpeechProvider).stop();
    } catch (_) {
      // The recognizer may already have stopped after a final result.
    }
    if (!_disposed && state.status == VoiceSearchStatus.listening) {
      state = state.copyWith(status: VoiceSearchStatus.ready);
    }
  }

  /// Explicit cancellation never searches and discards late speech results.
  Future<void> cancel() async {
    _epoch++;
    _listeningTimeout?.cancel();
    _listening = false;
    try {
      await ref.read(voiceSearchSpeechProvider).cancel();
    } catch (_) {}
    await _stopTts();
    if (!_disposed) {
      state = state.copyWith(
        status: VoiceSearchStatus.ready,
        transcript: '',
        clearError: true,
        clearSubmittedQuery: true,
      );
    }
  }

  Future<void> submitText(String text) async {
    final trimmed = text.trim();
    if (trimmed.isEmpty || _disposed) return;
    final epoch = ++_epoch;
    await _submit(trimmed, speak: false, epoch: epoch, languageCode: _ttsLanguage);
  }

  Future<void> _submit(
    String text, {
    required bool speak,
    required int epoch,
    required String languageCode,
  }) async {
    state = state.copyWith(
      status: VoiceSearchStatus.processing,
      transcript: text,
      clearError: true,
      clearSubmittedQuery: true,
    );

    if (speak) {
      try {
        final tts = ref.read(voiceSearchTtsProvider);
        await tts.setLanguage(languageCode);
        await tts.setSpeechRate(0.5);
        await tts.speak('Searching for $text');
        if (_disposed || epoch != _epoch) return;
        state = state.copyWith(status: VoiceSearchStatus.speaking);
      } catch (_) {
        if (_disposed || epoch != _epoch) return;
        state = state.copyWith(
          status: VoiceSearchStatus.error,
          error: VoiceSearchError.failed,
        );
      }
    }

    if (_disposed || epoch != _epoch) return;
    state = state.copyWith(submittedQuery: text);
  }

  Future<void> _stopTts() async {
    try {
      await ref.read(voiceSearchTtsProvider).stop();
    } catch (_) {}
  }

  void clearError() {
    if (_disposed) return;
    state = state.copyWith(status: VoiceSearchStatus.ready, clearError: true);
  }

  String _ttsLocale(String languageCode) {
    return switch (languageCode) {
      'kn' => 'kn-IN',
      'hi' => 'hi-IN',
      _ => 'en-IN',
    };
  }
}

/// Exposes the current voice search query so the app shell can navigate
/// to the Search tab with the recognised text.
///
/// Keeping this as a small Provider value avoids a second assistant backend:
/// the Search tab performs the real discovery request through its controller.
final voiceSearchQueryProvider = Provider<String?>((ref) => null);

final voiceSearchSpeechProvider = Provider<SpeechToText>((ref) {
  final speech = SpeechToText();
  ref.onDispose(() => unawaited(speech.cancel()));
  return speech;
});

final voiceSearchTtsProvider = Provider<FlutterTts>((ref) {
  final tts = FlutterTts();
  ref.onDispose(() => unawaited(tts.stop()));
  return tts;
});

final voiceSearchPermissionProvider = Provider<VoiceSearchPermission>((ref) {
  return VoiceSearchPermissionImpl();
});

/// Voice search controller provider.
final voiceSearchControllerProvider =
    NotifierProvider<VoiceSearchController, VoiceSearchState>(
      VoiceSearchController.new,
    );