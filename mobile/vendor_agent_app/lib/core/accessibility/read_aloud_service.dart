import 'dart:async';
import 'dart:ui';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_tts/flutter_tts.dart';

/// Central Tap-to-Read seam. It is intentionally separate from the AI voice
/// assistant and from speech recognition; disabling the assistant never
/// disables this preference and vice versa.
abstract class ReadAloudService {
  bool get isAvailable;
  Future<void> initialize(Locale locale);
  Future<void> speak(String label, {required double rate});
  Future<void> stop();
}

/// Device text-to-speech adapter used by Tap-to-Read.
///
/// Availability is reported as false until the platform engine accepts the
/// configuration, so the settings screen can tell the truth instead of
/// pretending labels are being spoken.
class TtsReadAloudService implements ReadAloudService {
  TtsReadAloudService({FlutterTts? tts}) : _tts = tts ?? FlutterTts();

  final FlutterTts _tts;
  bool _available = false;
  String _language = 'en-IN';

  @override
  bool get isAvailable => _available;

  @override
  Future<void> initialize(Locale locale) async {
    _language = switch (locale.languageCode) {
      'kn' => 'kn-IN',
      'hi' => 'hi-IN',
      _ => 'en-IN',
    };
    try {
      await _tts.stop();
      await _tts.setLanguage(_language);
      await _tts.setVolume(1.0);
      await _tts.setPitch(1.0);
      await _tts.setSpeechRate(0.5);
      _available = true;
    } catch (_) {
      _available = false;
    }
  }

  @override
  Future<void> speak(String label, {required double rate}) async {
    if (!_available || label.trim().isEmpty) return;
    try {
      await _tts.stop();
      await _tts.setLanguage(_language);
      // FlutterTts uses roughly 0.5 as a natural pace. The UI exposes
      // 0.5x–2.0x, so map that range onto 0.25–1.0 for the platform engine.
      await _tts.setSpeechRate((rate * 0.5).clamp(0.1, 1.0));
      await _tts.speak(label);
    } catch (_) {
      // A device may lose its TTS engine while running. Failing silently is
      // safe here because Tap-to-Read is additive and must never block taps.
      _available = false;
    }
  }

  @override
  Future<void> stop() async {
    try {
      await _tts.stop();
    } catch (_) {
      _available = false;
    }
  }
}

class NoOpReadAloudService implements ReadAloudService {
  const NoOpReadAloudService();

  @override
  bool get isAvailable => false;

  @override
  Future<void> initialize(Locale locale) async {}

  @override
  Future<void> speak(String label, {required double rate}) async {}

  @override
  Future<void> stop() async {}
}

final readAloudServiceProvider = Provider<ReadAloudService>((ref) {
  final service = TtsReadAloudService();
  ref.onDispose(() => unawaited(service.stop()));
  return service;
});
