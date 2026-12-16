import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/features/orders/vendor_orders_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

import '../helpers/fakes.dart';

Map<String, dynamic> _order(String status) {
  return <String, dynamic>{
    'id': 'order-1',
    'order_number': 'ORD-2001',
    'customer_user_id': 'u-1',
    'vendor_id': 'v-1',
    'fulfilment_type': 'pickup',
    'order_status': status,
    'payment_method': 'cash',
    'payment_status': 'not_needed',
    'subtotal': '80.00',
    'delivery_fee': '0.00',
    'pickup_fee': '0.00',
    'commission_basis_snapshot': 'subtotal',
    'commission_rate_snapshot': 0.05,
    'commission_amount': '4.00',
    'total': '80.00',
    'currency': 'INR',
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
  };
}

Map<String, dynamic> _detail(String status) {
  return <String, dynamic>{
    'order': _order(status),
    'items': [
      <String, dynamic>{
        'id': 'item-1',
        'order_id': 'order-1',
        'product_id': 'p-1',
        'product_name_snapshot': 'Milk',
        'unit_price_snapshot': '40.00',
        'quantity': 2,
        'line_total': '80.00',
        'created_at': '2026-01-01T00:00:00Z',
      },
    ],
  };
}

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
      home: Scaffold(body: VendorOrdersScreen()),
    ),
  );
}

void main() {
  testWidgets('accepts a placed order through the real API path', (
    tester,
  ) async {
    var status = 'placed';
    var acceptCalls = 0;
    final client = MockClient((request) async {
      if (request.method == 'GET' &&
          request.url.path.endsWith('/vendor/orders')) {
        return jsonResponse(<String, dynamic>{
          'data': <String, dynamic>{
            'orders': [_order(status)],
            'cursor': '',
          },
          'meta': <String, dynamic>{},
        }, 200);
      }
      if (request.method == 'GET' &&
          request.url.path.endsWith('/vendor/orders/order-1')) {
        return jsonResponse(<String, dynamic>{
          'data': _detail(status),
          'meta': <String, dynamic>{},
        }, 200);
      }
      if (request.method == 'POST' &&
          request.url.path.endsWith('/vendor/orders/order-1/accept')) {
        acceptCalls++;
        status = 'accepted';
        return jsonResponse(<String, dynamic>{
          'data': <String, dynamic>{'status': 'accepted'},
          'meta': <String, dynamic>{},
        }, 200);
      }
      return jsonResponse(<String, dynamic>{}, 404);
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.text('Order ORD-2001'), findsOneWidget);
    expect(find.text('Awaiting response'), findsOneWidget);

    await tester.tap(find.text('Order ORD-2001'));
    await tester.pumpAndSettle();

    expect(find.text('Milk'), findsOneWidget);
    await tester.tap(find.widgetWithText(FilledButton, 'Accept'));
    await tester.pumpAndSettle();

    expect(acceptCalls, 1);
    expect(find.text('Accepted'), findsWidgets);
    expect(find.text('Order accepted.'), findsWidgets);
  });
}
