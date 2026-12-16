import 'dart:ui';

import 'package:shared_preferences/shared_preferences.dart';

abstract class PreferencesStore {
  Future<Locale?> readLocale();
  Future<void> writeLocale(Locale locale);
  Future<bool> readTapToReadEnabled();
  Future<void> writeTapToReadEnabled(bool enabled);
  Future<double> readSpeechRate();
  Future<void> writeSpeechRate(double rate);
}

class SharedPreferencesStore implements PreferencesStore {
  SharedPreferencesStore({Future<SharedPreferences>? instance})
    : _preferences = instance ?? SharedPreferences.getInstance();

  static const _localeKey = 'app.locale';
  static const _tapToReadKey = 'accessibility.tap_to_read.enabled';
  static const _speechRateKey = 'accessibility.tap_to_read.rate';

  final Future<SharedPreferences> _preferences;

  @override
  Future<Locale?> readLocale() async {
    final code = (await _preferences).getString(_localeKey);
    if (code == null) return null;
    return switch (code) {
      'kn' => const Locale('kn'),
      'hi' => const Locale('hi'),
      _ => const Locale('en'),
    };
  }

  @override
  Future<void> writeLocale(Locale locale) async {
    await (await _preferences).setString(_localeKey, locale.languageCode);
  }

  @override
  Future<bool> readTapToReadEnabled() async {
    return (await _preferences).getBool(_tapToReadKey) ?? false;
  }

  @override
  Future<void> writeTapToReadEnabled(bool enabled) async {
    await (await _preferences).setBool(_tapToReadKey, enabled);
  }

  @override
  Future<double> readSpeechRate() async {
    return (await _preferences).getDouble(_speechRateKey) ?? 1.0;
  }

  @override
  Future<void> writeSpeechRate(double rate) async {
    await (await _preferences).setDouble(_speechRateKey, rate);
  }
}
