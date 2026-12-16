import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/features/agent_operations/earnings_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

import '../helpers/fakes.dart';

Widget _screen(http.Client client, Locale locale) {
  return ProviderScope(
    overrides: testOverrides(
      client: client,
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore()..locale = locale,
    ),
    child: MaterialApp(
      locale: locale,
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      home: const Scaffold(body: AgentEarningsScreen()),
    ),
  );
}

http.Response _data(Object data) => jsonResponse(<String, dynamic>{
  'data': data,
  'meta': <String, dynamic>{},
}, 200);

void main() {
  testWidgets('earnings use localized labels and server paise values', (
    tester,
  ) async {
    final client = MockClient(
      (_) async => _data(<String, dynamic>{
        'total_paise': 1234,
        'payable_paise': 800,
        'items': <dynamic>[
          <String, dynamic>{
            'order_number': 'ORD-1001',
            'payout_status': 'pending',
            'amount_paise': 800,
          },
        ],
      }),
    );

    await tester.pumpWidget(_screen(client, const Locale('en')));
    await tester.pumpAndSettle();

    expect(find.text('Total earned ₹12.34'), findsOneWidget);
    expect(find.text('Payable ₹8.00'), findsOneWidget);
    expect(find.text('ORD-1001'), findsOneWidget);
    expect(find.text('₹8.00'), findsWidgets);
  });

  testWidgets('earnings render the Hindi empty state', (tester) async {
    final client = MockClient(
      (_) async => _data(<String, dynamic>{
        'total_paise': 0,
        'payable_paise': 0,
        'items': <dynamic>[],
      }),
    );

    await tester.pumpWidget(_screen(client, const Locale('hi')));
    await tester.pumpAndSettle();

    expect(find.text('कुल कमाई ₹0.00'), findsOneWidget);
    expect(
      find.text('डिलीवरी पूरी होने के बाद कमाई दिखाई देती है।'),
      findsWidgets,
    );
  });

  testWidgets('malformed earnings do not become zero values', (tester) async {
    final client = MockClient(
      (_) async => _data(<String, dynamic>{
        'total_paise': 'not-a-number',
        'payable_paise': 0,
        'items': <dynamic>[],
      }),
    );

    await tester.pumpWidget(_screen(client, const Locale('en')));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('retry-button')), findsOneWidget);
    expect(find.text('Total earned ₹0.00'), findsNothing);
  });
}
