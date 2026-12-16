import 'dart:ui';

import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

const supportedAppLocales = <Locale>[Locale('en'), Locale('kn'), Locale('hi')];

/// Locale state that distinguishes "not loaded yet" from "loaded but unset".
///
/// The previous [Locale?] state used `null` for both cases, which made the
/// first-run language picker flash on every cold start while the persisted
/// preference was still being read.
class LocaleState {
  const LocaleState({required this.initialized, this.locale});

  final bool initialized;
  final Locale? locale;
}

class LocaleController extends Notifier<LocaleState> {
  @override
  LocaleState build() => const LocaleState(initialized: false);

  Future<void> initialize() async {
    if (state.initialized) return;
    final locale = await ref.read(preferencesStoreProvider).readLocale();
    state = LocaleState(initialized: true, locale: locale);
  }

  Future<void> select(Locale locale) async {
    if (!supportedAppLocales.contains(locale)) return;
    state = LocaleState(initialized: true, locale: locale);
    await ref.read(preferencesStoreProvider).writeLocale(locale);
  }
}

final localeControllerProvider =
    NotifierProvider<LocaleController, LocaleState>(LocaleController.new);

final appLocaleProvider = Provider<Locale>((ref) {
  return ref.watch(localeControllerProvider).locale ?? const Locale('en');
});
