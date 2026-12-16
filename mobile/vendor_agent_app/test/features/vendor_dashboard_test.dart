import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/features/vendor/vendor_dashboard_screen.dart';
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
      home: const Scaffold(body: VendorDashboardScreen()),
    ),
  );
}

void main() {
  testWidgets(
    'dashboard labels commission_paise as commission, not handovers',
    (tester) async {
      final client = MockClient((request) async {
        if (request.url.path == '/api/v1/vendor/reports/overview') {
          return jsonResponse(<String, dynamic>{
            'data': <String, dynamic>{
              'summary': <String, dynamic>{
                'orders': 2,
                'completed_orders': 1,
                'gross_sales_paise': 12500,
                'commission_paise': 350,
              },
            },
            'meta': <String, dynamic>{},
          }, 200);
        }
        if (request.url.path == '/api/v1/vendor/orders') {
          return jsonResponse(<String, dynamic>{
            'data': <String, dynamic>{'orders': <dynamic>[]},
            'meta': <String, dynamic>{},
          }, 200);
        }
        return jsonResponse(<String, dynamic>{}, 404);
      });

      await tester.pumpWidget(_screen(client, const Locale('en')));
      await tester.pumpAndSettle();

      expect(find.text('Commission'), findsOneWidget);
      expect(find.text('₹3.50'), findsOneWidget);
      expect(find.text('Today\'s sales'), findsOneWidget);
      expect(find.text('₹125.00'), findsOneWidget);
    },
  );
}
