import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';

Map<String, dynamic> _arb(String locale) {
  final path = 'lib/l10n/app_$locale.arb';
  return jsonDecode(File(path).readAsStringSync()) as Map<String, dynamic>;
}

void main() {
  test('all ARB locales have the same non-empty keys', () {
    final english = _arb('en');
    final hindi = _arb('hi');
    final kannada = _arb('kn');

    expect(hindi.keys.toSet(), english.keys.toSet());
    expect(kannada.keys.toSet(), english.keys.toSet());
    for (final MapEntry(:key, :value) in english.entries) {
      expect(value is String && value.isNotEmpty, isTrue, reason: key);
      expect(
        hindi[key] is String && (hindi[key] as String).isNotEmpty,
        isTrue,
        reason: 'hi/$key',
      );
      expect(
        kannada[key] is String && (kannada[key] as String).isNotEmpty,
        isTrue,
        reason: 'kn/$key',
      );
    }
  });

  test('generated localizations expose every ARB getter in all locales', () {
    final keys = _arb('en').keys.toList();
    for (final locale in <String>['', '_en', '_hi', '_kn']) {
      final source = File('lib/l10n/app_localizations$locale.dart')
          .readAsStringSync();
      for (final key in keys) {
        expect(
          source.contains('String get $key'),
          isTrue,
          reason: 'app_localizations$locale.dart is missing $key',
        );
      }
    }
  });
}
