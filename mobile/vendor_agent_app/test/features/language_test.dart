import 'package:vendor_agent_app/app/app.dart';
import 'package:vendor_agent_app/features/vendor/vendor_shell.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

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
    child: const VendorSaathiVendorAgentApp(),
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
          'user': customerUserPayload(roles: const <String>['vendor']),
        },
        'meta': <String, dynamic>{},
      }, 200);
    }
    if (request.url.path.endsWith('/auth/me')) {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'user': customerUserPayload(roles: const <String>['vendor']),
        },
        'meta': <String, dynamic>{},
      }, 200);
    }
    if (request.url.path.endsWith('/vendor/profile')) {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'profile': <String, dynamic>{
            'id': 'vendor-1',
            'owner_user_id': 'user-1',
            'business_name': 'Test Shop',
            'owner_name': 'Test Owner',
            'phone': '9876543210',
            'email': 'vendor@example.com',
            'business_address': 'Test address',
            'approval_status': 'approved',
            'online_status': 'online',
            'delivery_enabled': true,
            'pickup_enabled': true,
            'can_accept_new_orders': true,
            'created_at': '2026-01-01T00:00:00Z',
            'updated_at': '2026-01-01T00:00:00Z',
          },
        },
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
    expect(find.byType(VendorShell), findsOneWidget);

    await tester.tap(find.text('Profile'));
    await tester.pumpAndSettle();
    await tester.scrollUntilVisible(
      find.byKey(const Key('vendor-app-settings-link')),
      300,
      scrollable: find.byType(Scrollable).last,
    );
    await tester.pump();
    await tester.tap(find.byKey(const Key('vendor-app-settings-link')));
    await tester.pumpAndSettle();
    await tester.ensureVisible(find.byKey(const Key('settings-language-kn')));
    await tester.pump();
    await tester.tap(find.byKey(const Key('settings-language-kn')));
    await tester.pumpAndSettle();

    expect(preferences.locale, const Locale('kn'));

    // Return from the language route to the signed-in vendor shell.
    Navigator.of(tester.element(find.byType(Navigator))).pop();
    await tester.pumpAndSettle();
    expect(find.byType(VendorShell), findsOneWidget);
    expect(find.byKey(const Key('sign-in-button')), findsNothing);
  });
}
