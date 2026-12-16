import 'dart:async';

import 'package:customer_app/app/app.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';
import 'package:customer_app/features/home/home_shell.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

class _DelayedPreferencesStore extends FakePreferencesStore {
  _DelayedPreferencesStore(this.localeFuture);

  final Future<Locale?> localeFuture;

  @override
  Future<Locale?> readLocale() => localeFuture;
}

Widget _app({
  required FakePreferencesStore preferences,
  required MockClient client,
  FakeTokenStore? tokens,
}) {
  return ProviderScope(
    overrides: testOverrides(
      client: client,
      tokens: tokens ?? FakeTokenStore(),
      preferences: preferences,
    ),
    child: const VendorSaathiCustomerApp(),
  );
}

MockClient _successfulAuthClient() {
  return MockClient((request) async {
    if (request.url.path.endsWith('/auth/login')) {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'access_token': 'token',
          'token_type': 'Bearer',
          'expires_in': 3600,
          'user': customerUserPayload(),
        },
        'meta': <String, dynamic>{},
      }, 200);
    }
    if (request.url.path.endsWith('/auth/me')) {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{'user': customerUserPayload()},
        'meta': <String, dynamic>{},
      }, 200);
    }
    return jsonResponse(<String, dynamic>{
      'error': <String, dynamic>{
        'code': 'NOT_FOUND',
        'message': 'not found',
        'retryable': false,
      },
      'meta': <String, dynamic>{},
    }, 404);
  });
}

void main() {
  testWidgets('first launch preselects English and persists a new language', (
    tester,
  ) async {
    final preferences = FakePreferencesStore();
    final client = MockClient((request) async {
      fail('No API call should happen before onboarding');
    });

    await tester.pumpWidget(_app(preferences: preferences, client: client));
    await tester.pumpAndSettle();

    expect(find.text('Choose your language'), findsOneWidget);
    final group = tester.widget<RadioGroup<Locale>>(
      find.byWidgetPredicate((widget) => widget is RadioGroup<Locale>),
    );
    expect(group.groupValue, const Locale('en'));

    await tester.tap(find.byKey(const Key('language-option-hi')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('language-continue')));
    await tester.pumpAndSettle();

    expect(preferences.locale, const Locale('hi'));
    expect(find.text('Choose your language'), findsNothing);
    expect(find.text('साइन इन करें'), findsWidgets);
  });

  testWidgets(
    'does not flash the language picker while the saved locale loads',
    (tester) async {
      final completer = Completer<Locale?>();
      final preferences = _DelayedPreferencesStore(completer.future);
      final client = MockClient((request) async {
        fail('No API call expected while the locale is loading');
      });

      await tester.pumpWidget(_app(preferences: preferences, client: client));
      await tester.pump();

      // While persisted preferences are still loading the app must show a
      // neutral loading view, never the first-run language picker.
      expect(find.text('Choose your language'), findsNothing);
      expect(find.byType(AppLoadingView), findsOneWidget);

      completer.complete(const Locale('en'));
      await tester.pumpAndSettle();

      expect(find.text('Choose your language'), findsNothing);
      expect(find.byKey(const Key('sign-in-button')), findsOneWidget);
    },
  );

  testWidgets('saved language is used on a later launch without prompting', (
    tester,
  ) async {
    final preferences = FakePreferencesStore()..locale = const Locale('kn');
    final client = MockClient((request) async {
      fail('No API call expected without a stored token');
    });

    await tester.pumpWidget(_app(preferences: preferences, client: client));
    await tester.pumpAndSettle();

    expect(find.text('Choose your language'), findsNothing);
    expect(find.text('ಸೈನ್ ಇನ್'), findsWidgets);
  });

  testWidgets('language can be changed in settings without logging out', (
    tester,
  ) async {
    final preferences = FakePreferencesStore()..locale = const Locale('en');
    final client = _successfulAuthClient();

    await tester.pumpWidget(_app(preferences: preferences, client: client));
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('email-field')),
      'customer@example.com',
    );
    await tester.enterText(find.byKey(const Key('password-field')), 'secret');
    await tester.tap(find.byKey(const Key('sign-in-button')));
    await tester.pumpAndSettle();
    expect(find.byType(HomeShell), findsOneWidget);

    await tester.tap(find.text('Profile'));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('settings-language-kn')));
    await tester.pumpAndSettle();

    expect(preferences.locale, const Locale('kn'));
    expect(find.byType(HomeShell), findsOneWidget);
    expect(find.byKey(const Key('sign-in-button')), findsNothing);
  });
}
