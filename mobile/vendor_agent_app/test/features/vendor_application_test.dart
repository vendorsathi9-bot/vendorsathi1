import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/features/onboarding/vendor_application_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

import '../helpers/fakes.dart';

Widget _screen(http.Client client) {
  return ProviderScope(
    overrides: testOverrides(
      client: client,
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore()..locale = const Locale('en'),
    ),
    child: const MaterialApp(
      locale: Locale('en'),
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      home: Scaffold(body: VendorApplicationScreen()),
    ),
  );
}

Map<String, dynamic> _application({String status = 'pending'}) {
  return <String, dynamic>{
    'id': 'app-1',
    'owner_user_id': 'u-1',
    'business_name': 'Test Shop',
    'owner_name': 'Test Owner',
    'phone': '9876543210',
    'email': 'owner@example.com',
    'business_address': '12 Main Street',
    'latitude': '12.97',
    'longitude': '77.59',
    'approval_status': status,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
  };
}

http.Response _notFound() {
  return jsonResponse(<String, dynamic>{
    'error': <String, dynamic>{
      'code': 'NOT_FOUND',
      'message': 'not found',
      'retryable': false,
    },
    'meta': <String, dynamic>{},
  }, 404);
}

Future<void> _tapSubmit(WidgetTester tester) async {
  FocusManager.instance.primaryFocus?.unfocus();
  await tester.pump();
  final button = find.byKey(const Key('vendor-submit-button'));
  await tester.ensureVisible(button);
  await tester.pump();
  await tester.tap(button);
  await tester.pumpAndSettle();
}

Future<void> _fillValidForm(WidgetTester tester) async {
  await tester.enterText(
    find.byKey(const Key('vendor-business-name-field')),
    'Test Shop',
  );
  await tester.enterText(
    find.byKey(const Key('vendor-owner-name-field')),
    'Test Owner',
  );
  await tester.enterText(
    find.byKey(const Key('vendor-phone-field')),
    '9876543210',
  );
  await tester.enterText(
    find.byKey(const Key('vendor-email-field')),
    'owner@example.com',
  );
  await tester.enterText(
    find.byKey(const Key('vendor-address-field')),
    '12 Main Street',
  );
  await tester.enterText(
    find.byKey(const Key('vendor-latitude-field')),
    '12.97',
  );
  await tester.enterText(
    find.byKey(const Key('vendor-longitude-field')),
    '77.59',
  );
  await tester.pump();
}

void main() {
  testWidgets('validation blocks submit and checks coordinate bounds', (
    tester,
  ) async {
    var posted = false;
    final client = MockClient((request) async {
      if (request.url.path.endsWith('/vendor/application')) return _notFound();
      posted = true;
      return jsonResponse(<String, dynamic>{}, 201);
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('vendor-business-name-field')), findsOneWidget);

    await _tapSubmit(tester);

    expect(find.text('Enter the business name.'), findsOneWidget);
    expect(find.text('Enter the latitude.'), findsOneWidget);
    expect(posted, isFalse);

    await _fillValidForm(tester);
    await tester.enterText(
      find.byKey(const Key('vendor-latitude-field')),
      '120',
    );
    await _tapSubmit(tester);

    expect(find.text('Enter a latitude between -90 and 90.'), findsOneWidget);
    expect(posted, isFalse);
  });

  testWidgets('GET 404 shows the empty form', (tester) async {
    final client = MockClient((request) async => _notFound());
    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('vendor-business-name-field')), findsOneWidget);
    expect(find.byKey(const Key('application-status-value')), findsNothing);
  });

  testWidgets('successful POST shows the returned approval status', (
    tester,
  ) async {
    Map<String, dynamic>? postedBody;
    final client = MockClient((request) async {
      if (request.method == 'GET') return _notFound();
      postedBody = jsonDecode(request.body) as Map<String, dynamic>;
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{'application': _application()},
        'meta': <String, dynamic>{},
      }, 201);
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    await _fillValidForm(tester);
    await _tapSubmit(tester);

    expect(postedBody, isNotNull);
    expect(postedBody!['business_name'], 'Test Shop');
    expect(postedBody!['latitude'], isA<num>());
    expect(postedBody!['latitude'], 12.97);
    expect(postedBody!['longitude'], isA<num>());
    expect(postedBody!.keys, <String>{
      'business_name',
      'owner_name',
      'phone',
      'email',
      'business_address',
      'latitude',
      'longitude',
    });
    expect(find.text('Approval status: Pending'), findsOneWidget);
    expect(
      find.text(
        'Pending approval. You cannot operate as a vendor until an '
        'administrator approves your application.',
      ),
      findsOneWidget,
    );
  });

  testWidgets('server field errors are shown inline', (tester) async {
    final client = MockClient((request) async {
      if (request.method == 'GET') return _notFound();
      return jsonResponse(<String, dynamic>{
        'error': <String, dynamic>{
          'code': 'VALIDATION_ERROR',
          'message': 'invalid application',
          'field_errors': <dynamic>[
            <String, dynamic>{
              'field': 'email',
              'code': 'INVALID',
              'message': 'Enter a business email address.',
            },
          ],
          'retryable': false,
        },
        'meta': <String, dynamic>{},
      }, 422);
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    await _fillValidForm(tester);
    await _tapSubmit(tester);

    expect(find.text('Enter a business email address.'), findsOneWidget);
  });

  testWidgets('409 conflict offers a route to view existing status', (
    tester,
  ) async {
    var serveApplication = false;
    final client = MockClient((request) async {
      if (request.method == 'GET') {
        if (!serveApplication) return _notFound();
        return jsonResponse(<String, dynamic>{
          'data': <String, dynamic>{
            'application': _application(status: 'approved'),
          },
          'meta': <String, dynamic>{},
        }, 200);
      }
      return jsonResponse(<String, dynamic>{
        'error': <String, dynamic>{
          'code': 'CONFLICT',
          'message': 'application already exists',
          'retryable': false,
        },
        'meta': <String, dynamic>{},
      }, 409);
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    await _fillValidForm(tester);
    await _tapSubmit(tester);

    expect(find.text('Application already exists'), findsOneWidget);
    expect(
      find.text(
        'You already submitted an application. View its status instead of '
        'submitting again.',
      ),
      findsOneWidget,
    );

    serveApplication = true;
    final viewStatus = find.byKey(const Key('vendor-view-status-button'));
    await tester.ensureVisible(viewStatus);
    await tester.pump();
    await tester.tap(viewStatus);
    await tester.pumpAndSettle();

    expect(find.text('Approval status: Approved'), findsOneWidget);
    expect(
      find.text('Approved. You can use the vendor tools.'),
      findsOneWidget,
    );
  });

  testWidgets('GET failure is retryable', (tester) async {
    var serveForm = false;
    final client = MockClient((request) async {
      if (!serveForm) {
        return jsonResponse(<String, dynamic>{
          'error': <String, dynamic>{
            'code': 'INTERNAL',
            'message': 'boom',
            'retryable': true,
          },
          'meta': <String, dynamic>{},
        }, 500);
      }
      return _notFound();
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('retry-button')), findsOneWidget);
    expect(find.text('Something went wrong. Please try again.'), findsWidgets);

    serveForm = true;
    await tester.tap(find.byKey(const Key('retry-button')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('vendor-business-name-field')), findsOneWidget);
  });
}
