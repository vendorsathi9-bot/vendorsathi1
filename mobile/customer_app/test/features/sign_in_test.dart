import 'package:customer_app/app/app.dart';
import 'package:customer_app/features/home/home_shell.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

Widget _app({
  required FakePreferencesStore preferences,
  required FakeTokenStore tokens,
  required http.Client client,
}) {
  return ProviderScope(
    overrides: testOverrides(
      client: client,
      tokens: tokens,
      preferences: preferences,
    ),
    child: const VendorSaathiCustomerApp(),
  );
}

void main() {
  testWidgets('validates email and password before calling the API', (
    tester,
  ) async {
    var calls = 0;
    final client = MockClient((request) async {
      calls++;
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'access_token': 'token',
          'user': customerUserPayload(),
        },
        'meta': <String, dynamic>{},
      }, 200);
    });

    await tester.pumpWidget(
      _app(
        preferences: FakePreferencesStore()..locale = const Locale('en'),
        tokens: FakeTokenStore(),
        client: client,
      ),
    );
    await tester.pumpAndSettle();

    await tester.tap(find.byKey(const Key('sign-in-button')));
    await tester.pumpAndSettle();

    expect(find.text('Enter your email address.'), findsOneWidget);
    expect(find.text('Enter your password.'), findsOneWidget);
    expect(calls, 0);

    await tester.enterText(
      find.byKey(const Key('email-field')),
      'not-an-email',
    );
    await tester.enterText(find.byKey(const Key('password-field')), 'secret');
    await tester.tap(find.byKey(const Key('sign-in-button')));
    await tester.pumpAndSettle();
    expect(find.text('Enter a valid email address.'), findsOneWidget);
    expect(calls, 0);
  });

  testWidgets('successful sign-in persists the token and opens the shell', (
    tester,
  ) async {
    final tokens = FakeTokenStore();
    final client = MockClient((request) async {
      if (request.url.path.endsWith('/auth/login')) {
        return jsonResponse(<String, dynamic>{
          'data': <String, dynamic>{
            'access_token': 'access-token',
            'token_type': 'Bearer',
            'expires_in': 3600,
            'user': customerUserPayload(),
          },
          'meta': <String, dynamic>{},
        }, 200);
      }
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{'user': customerUserPayload()},
        'meta': <String, dynamic>{},
      }, 200);
    });

    await tester.pumpWidget(
      _app(
        preferences: FakePreferencesStore()..locale = const Locale('en'),
        tokens: tokens,
        client: client,
      ),
    );
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('email-field')),
      'customer@example.com',
    );
    await tester.enterText(find.byKey(const Key('password-field')), 'secret');
    await tester.tap(find.byKey(const Key('sign-in-button')));
    await tester.pumpAndSettle();

    expect(tokens.token, 'access-token');
    expect(find.byType(HomeShell), findsOneWidget);
    // Home tab is selected by default - bottom navigation should be present
    expect(find.byType(NavigationBar), findsOneWidget);
  });

  testWidgets('failed sign-in shows a generic error and allows retry', (
    tester,
  ) async {
    var shouldFail = true;
    final client = MockClient((request) async {
      if (shouldFail) {
        return jsonResponse(<String, dynamic>{
          'error': <String, dynamic>{
            'code': 'INVALID_CREDENTIALS',
            'message': 'account enumeration must not be exposed',
            'retryable': false,
          },
          'meta': <String, dynamic>{},
        }, 401);
      }
      if (request.url.path.endsWith('/auth/login')) {
        return jsonResponse(<String, dynamic>{
          'data': <String, dynamic>{
            'access_token': 'retry-token',
            'user': customerUserPayload(),
          },
          'meta': <String, dynamic>{},
        }, 200);
      }
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{'user': customerUserPayload()},
        'meta': <String, dynamic>{},
      }, 200);
    });

    await tester.pumpWidget(
      _app(
        preferences: FakePreferencesStore()..locale = const Locale('en'),
        tokens: FakeTokenStore(),
        client: client,
      ),
    );
    await tester.pumpAndSettle();

    await tester.enterText(
      find.byKey(const Key('email-field')),
      'customer@example.com',
    );
    await tester.enterText(find.byKey(const Key('password-field')), 'wrong');
    await tester.tap(find.byKey(const Key('sign-in-button')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('sign-in-error')), findsOneWidget);
    expect(
      find.text('Unable to sign in. Check your details and try again.'),
      findsOneWidget,
    );
    expect(find.text('account enumeration must not be exposed'), findsNothing);
    expect(
      tester
          .widget<TextFormField>(find.byKey(const Key('email-field')))
          .controller!
          .text,
      'customer@example.com',
    );

    shouldFail = false;
    await tester.tap(find.byKey(const Key('sign-in-button')));
    await tester.pumpAndSettle();
    expect(find.byType(HomeShell), findsOneWidget);
  });
}
