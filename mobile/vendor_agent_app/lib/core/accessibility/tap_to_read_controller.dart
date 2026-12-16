import 'dart:async';
import 'dart:ui';

import 'package:vendor_agent_app/core/accessibility/read_aloud_service.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/localization/locale_controller.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class TapToReadState {
  const TapToReadState({required this.enabled, required this.rate});

  final bool enabled;
  final double rate;

  TapToReadState copyWith({bool? enabled, double? rate}) {
    return TapToReadState(
      enabled: enabled ?? this.enabled,
      rate: rate ?? this.rate,
    );
  }
}

/// Optional, off-by-default accessibility preference. `speakSupportedLabel`
/// never runs inside a widget build, and never awaits speech, so it cannot
/// block the action associated with a tap or interfere with TalkBack.
class TapToReadController extends Notifier<TapToReadState> {
  @override
  TapToReadState build() => const TapToReadState(enabled: false, rate: 1.0);

  Future<void> initialize() async {
    final store = ref.read(preferencesStoreProvider);
    final enabled = await store.readTapToReadEnabled();
    final rate = await store.readSpeechRate();
    state = TapToReadState(enabled: enabled, rate: rate);
    await ref
        .read(readAloudServiceProvider)
        .initialize(ref.read(appLocaleProvider));
  }

  void onLocaleChanged(Locale locale) {
    unawaited(ref.read(readAloudServiceProvider).initialize(locale));
  }

  Future<void> setEnabled(bool enabled) async {
    state = state.copyWith(enabled: enabled);
    await ref.read(preferencesStoreProvider).writeTapToReadEnabled(enabled);
    if (!enabled) await stop();
  }

  Future<void> setRate(double rate) async {
    state = state.copyWith(rate: rate);
    await ref.read(preferencesStoreProvider).writeSpeechRate(rate);
  }

  Future<void> stop() => ref.read(readAloudServiceProvider).stop();

  void speakSupportedLabel(String label, {bool sensitive = false}) {
    if (sensitive || !state.enabled || label.trim().isEmpty) return;
    final service = ref.read(readAloudServiceProvider);
    if (!service.isAvailable) return;
    unawaited(service.speak(label, rate: state.rate));
  }
}

final tapToReadControllerProvider =
    NotifierProvider<TapToReadController, TapToReadState>(
      TapToReadController.new,
    );

/// Call from a tap handler alongside the real action; it never replaces it.
void announceLabel(WidgetRef ref, String label) {
  ref.read(tapToReadControllerProvider.notifier).speakSupportedLabel(label);
}
