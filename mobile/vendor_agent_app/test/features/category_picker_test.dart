import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/features/catalogue/vendor_products_screen.dart';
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
      home: Scaffold(body: VendorProductsScreen()),
    ),
  );
}

Map<String, dynamic> _profile() {
  return <String, dynamic>{
    'id': 'v-1',
    'owner_user_id': 'u-1',
    'business_name': 'Test Shop',
    'owner_name': 'Test Owner',
    'phone': '9876543210',
    'email': 'owner@example.com',
    'business_address': '12 Main Street',
    'approval_status': 'approved',
    'online_status': 'online',
    'delivery_enabled': true,
    'pickup_enabled': true,
    'can_accept_new_orders': true,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
  };
}

Map<String, dynamic> _data(Object data) {
  return jsonDecode(
    jsonEncode(<String, dynamic>{'data': data, 'meta': <String, dynamic>{}}),
  ) as Map<String, dynamic>;
}

http.Response _json(Object body) => http.Response(jsonEncode(body), 200);

void main() {
  testWidgets('category browser filters active categories and selects one', (
    tester,
  ) async {
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _json(_data(<String, dynamic>{'profile': _profile()}));
      }
      if (request.url.path == '/api/v1/categories') {
        return _json(
          _data(<String, dynamic>{
            'categories': <dynamic>[
              <String, dynamic>{
                'id': 'c-1',
                'name': 'Fruits',
                'slug': 'fruits',
                'description': 'Fresh produce',
                'active': true,
                'sort_order': 2,
              },
              <String, dynamic>{
                'id': 'c-2',
                'name': 'Hidden',
                'slug': 'hidden',
                'description': null,
                'active': false,
                'sort_order': 1,
              },
            ],
          }),
        );
      }
      return _json(_data(<String, dynamic>{'products': <dynamic>[]}));
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    await tester.ensureVisible(
      find.byKey(const Key('vendor-products-add-button')),
    );
    await tester.tap(find.byKey(const Key('vendor-products-add-button')));
    await tester.pumpAndSettle();
    await tester.ensureVisible(
      find.byKey(const Key('product-category-browse-button')),
    );
    await tester.tap(find.byKey(const Key('product-category-browse-button')));
    await tester.pumpAndSettle();

    expect(find.text('Browse categories'), findsWidgets);
    expect(find.text('Fresh produce'), findsOneWidget);
    expect(find.text('Hidden'), findsNothing);
    expect(find.text('No active categories match your search.'), findsNothing);

    await tester.enterText(
      find.byKey(const Key('category-search-field')),
      'nothing',
    );
    await tester.pumpAndSettle();
    expect(find.byKey(const Key('category-browser-empty')), findsOneWidget);

    await tester.enterText(
      find.byKey(const Key('category-search-field')),
      'fru',
    );
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('category-option-c-1')));
    await tester.pumpAndSettle();

    final dropdown = tester.widget<DropdownButtonFormField<String>>(
      find.byKey(const Key('product-category-field')),
    );
    expect(dropdown.initialValue, 'c-1');
  });
}
