import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_operating_status_screen.dart';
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
      home: Scaffold(body: VendorOperatingStatusScreen()),
    ),
  );
}

Map<String, dynamic> _profile({
  String approvalStatus = 'approved',
  String onlineStatus = 'offline',
  bool deliveryEnabled = true,
  bool pickupEnabled = true,
  bool? canAcceptNewOrders,
  String businessName = 'Test Shop',
}) {
  final computed =
      approvalStatus == 'approved' &&
      onlineStatus == 'online' &&
      (deliveryEnabled || pickupEnabled);
  return <String, dynamic>{
    'id': 'v-1',
    'owner_user_id': 'u-1',
    'business_name': businessName,
    'owner_name': 'Test Owner',
    'phone': '9876543210',
    'email': 'owner@example.com',
    'business_address': '12 Main Street',
    'latitude': 12.97,
    'longitude': 77.59,
    'approval_status': approvalStatus,
    'online_status': onlineStatus,
    'delivery_enabled': deliveryEnabled,
    'pickup_enabled': pickupEnabled,
    'can_accept_new_orders': canAcceptNewOrders ?? computed,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-02T00:00:00Z',
  };
}

http.Response _profileResponse(Map<String, dynamic> profile) {
  return jsonResponse(<String, dynamic>{
    'data': <String, dynamic>{'profile': profile},
    'meta': <String, dynamic>{},
  }, 200);
}

Future<void> _tap(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pump();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

String _fieldText(WidgetTester tester, Key key) {
  return tester.widget<TextFormField>(find.byKey(key)).controller!.text;
}

void main() {
  testWidgets('loads the real profile and shows server-derived order state', (
    tester,
  ) async {
    final client = MockClient((request) async {
      expect(request.method, 'GET');
      expect(request.url.path, '/api/v1/vendor/profile');
      return _profileResponse(_profile(onlineStatus: 'online'));
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.text('Shop operating status'), findsOneWidget);
    expect(find.text('Approval status: Approved'), findsOneWidget);
    expect(find.text('This shop can accept new orders.'), findsOneWidget);
    expect(
      find.text('Approved. You can use the vendor tools.'),
      findsOneWidget,
    );
    expect(
      _fieldText(tester, const Key('vendor-profile-business-name-field')),
      'Test Shop',
    );
    expect(
      tester
          .widget<SwitchListTile>(
            find.byKey(const Key('vendor-availability-switch')),
          )
          .value,
      isTrue,
    );
  });

  testWidgets('load failure shows retry and retry loads the profile', (
    tester,
  ) async {
    var attempts = 0;
    final client = MockClient((request) async {
      attempts++;
      if (attempts == 1) {
        return jsonResponse(<String, dynamic>{
          'error': <String, dynamic>{
            'code': 'INTERNAL',
            'message': 'boom',
            'retryable': true,
          },
          'meta': <String, dynamic>{},
        }, 500);
      }
      return _profileResponse(_profile());
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('retry-button')), findsOneWidget);
    expect(find.text('Something went wrong. Please try again.'), findsWidgets);
    expect(attempts, 1);

    await _tap(tester, find.byKey(const Key('retry-button')));

    expect(attempts, 2);
    expect(find.byKey(const Key('vendor-availability-switch')), findsOneWidget);
  });

  testWidgets('availability PATCH updates can_accept_new_orders', (
    tester,
  ) async {
    Map<String, dynamic>? patchBody;
    final client = MockClient((request) async {
      if (request.method == 'GET') return _profileResponse(_profile());
      patchBody = jsonDecode(request.body) as Map<String, dynamic>;
      return _profileResponse(_profile(onlineStatus: 'online'));
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(
      find.text('This shop cannot accept new orders while offline.'),
      findsOneWidget,
    );
    expect(
      find.text(
        'Offline shops stay discoverable to customers, but cannot accept new '
        'orders. Orders already accepted continue as normal.',
      ),
      findsOneWidget,
    );

    await _tap(tester, find.byKey(const Key('vendor-availability-switch')));

    expect(patchBody, <String, dynamic>{'status': 'online'});
    expect(find.text('Availability updated.'), findsOneWidget);
    expect(find.text('This shop can accept new orders.'), findsOneWidget);
    expect(
      tester
          .widget<SwitchListTile>(
            find.byKey(const Key('vendor-availability-switch')),
          )
          .value,
      isTrue,
    );
  });

  testWidgets('delivery and pickup toggles are independent', (tester) async {
    final patchBodies = <Map<String, dynamic>>[];
    final client = MockClient((request) async {
      if (request.method == 'GET') {
        return _profileResponse(_profile(onlineStatus: 'online'));
      }
      final body = jsonDecode(request.body) as Map<String, dynamic>;
      patchBodies.add(body);
      return _profileResponse(
        _profile(
          onlineStatus: 'online',
          deliveryEnabled: body['delivery_enabled'] as bool,
          pickupEnabled: body['pickup_enabled'] as bool,
        ),
      );
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    await _tap(tester, find.byKey(const Key('vendor-delivery-switch')));
    expect(patchBodies.first, <String, dynamic>{
      'delivery_enabled': false,
      'pickup_enabled': true,
    });
    expect(
      tester
          .widget<SwitchListTile>(find.byKey(const Key('vendor-pickup-switch')))
          .value,
      isTrue,
    );
    expect(find.text('This shop can accept new orders.'), findsOneWidget);

    await _tap(tester, find.byKey(const Key('vendor-pickup-switch')));
    expect(patchBodies.last, <String, dynamic>{
      'delivery_enabled': false,
      'pickup_enabled': false,
    });
    expect(find.text('Fulfilment settings updated.'), findsOneWidget);
    expect(
      find.text(
        'This shop cannot accept new orders because delivery and pickup are '
        'both off.',
      ),
      findsOneWidget,
    );
    expect(
      find.text('Turn on delivery or pickup to accept new orders.'),
      findsOneWidget,
    );
  });

  testWidgets('pending vendor sees disabled controls and no PATCH calls', (
    tester,
  ) async {
    var patches = 0;
    final client = MockClient((request) async {
      if (request.method == 'GET') {
        return _profileResponse(_profile(approvalStatus: 'pending'));
      }
      patches++;
      return jsonResponse(<String, dynamic>{
        'error': <String, dynamic>{
          'code': 'FORBIDDEN',
          'message': 'forbidden',
          'retryable': false,
        },
        'meta': <String, dynamic>{},
      }, 403);
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.text('Approval status: Pending'), findsOneWidget);
    expect(
      find.byKey(const Key('vendor-operating-disabled-notice')),
      findsOneWidget,
    );
    expect(
      find.text('This shop cannot accept new orders until it is approved.'),
      findsOneWidget,
    );
    for (final key in <String>[
      'vendor-availability-switch',
      'vendor-delivery-switch',
      'vendor-pickup-switch',
    ]) {
      expect(
        tester.widget<SwitchListTile>(find.byKey(Key(key))).onChanged,
        isNull,
        reason: key,
      );
    }
    expect(
      tester
          .widget<FilledButton>(
            find.byKey(const Key('vendor-profile-save-button')),
          )
          .onPressed,
      isNull,
    );

    await _tap(tester, find.byKey(const Key('vendor-availability-switch')));
    expect(patches, 0);
  });

  testWidgets('suspended vendor is shown honestly with disabled controls', (
    tester,
  ) async {
    final client = MockClient((request) async {
      return _profileResponse(_profile(approvalStatus: 'suspended'));
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.text('Approval status: Suspended'), findsOneWidget);
    expect(
      find.text(
        'This shop is suspended. You cannot operate as a vendor. Contact your '
        'administrator.',
      ),
      findsOneWidget,
    );
    expect(
      tester
          .widget<SwitchListTile>(
            find.byKey(const Key('vendor-availability-switch')),
          )
          .onChanged,
      isNull,
    );
  });

  testWidgets(
    'profile editor validates before PATCH and sends allowed fields',
    (tester) async {
      Map<String, dynamic>? patchBody;
      final client = MockClient((request) async {
        if (request.method == 'GET') return _profileResponse(_profile());
        patchBody = jsonDecode(request.body) as Map<String, dynamic>;
        return _profileResponse(
          _profile(businessName: patchBody!['business_name'] as String),
        );
      });

      await tester.pumpWidget(_screen(client));
      await tester.pumpAndSettle();

      await tester.enterText(
        find.byKey(const Key('vendor-profile-phone-field')),
        '123',
      );
      await tester.enterText(
        find.byKey(const Key('vendor-profile-email-field')),
        'not-an-email',
      );
      await _tap(tester, find.byKey(const Key('vendor-profile-save-button')));

      expect(find.text('Enter a valid phone number.'), findsOneWidget);
      expect(find.text('Enter a valid email address.'), findsOneWidget);
      expect(patchBody, isNull);

      await tester.enterText(
        find.byKey(const Key('vendor-profile-business-name-field')),
        'Updated Shop',
      );
      await tester.enterText(
        find.byKey(const Key('vendor-profile-phone-field')),
        '9876543210',
      );
      await tester.enterText(
        find.byKey(const Key('vendor-profile-email-field')),
        'owner@example.com',
      );
      await _tap(tester, find.byKey(const Key('vendor-profile-save-button')));

      expect(patchBody, isNotNull);
      expect(patchBody!.keys, <String>{
        'business_name',
        'owner_name',
        'phone',
        'email',
        'business_address',
      });
      expect(patchBody!['business_name'], 'Updated Shop');
      expect(find.text('Shop profile saved.'), findsOneWidget);
    },
  );

  testWidgets('PATCH 403 shows an honest message and can be retried', (
    tester,
  ) async {
    var patches = 0;
    final client = MockClient((request) async {
      if (request.method == 'GET') return _profileResponse(_profile());
      patches++;
      if (patches == 1) {
        return jsonResponse(<String, dynamic>{
          'error': <String, dynamic>{
            'code': 'FORBIDDEN',
            'message': 'forbidden',
            'retryable': false,
          },
          'meta': <String, dynamic>{},
        }, 403);
      }
      return _profileResponse(_profile(onlineStatus: 'online'));
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    await _tap(tester, find.byKey(const Key('vendor-availability-switch')));

    expect(
      find.text(
        'Your shop profile must be approved before you can change these '
        'settings.',
      ),
      findsOneWidget,
    );
    expect(
      tester
          .widget<SwitchListTile>(
            find.byKey(const Key('vendor-availability-switch')),
          )
          .value,
      isFalse,
    );

    await _tap(tester, find.byKey(const Key('vendor-operation-retry-button')));

    expect(patches, 2);
    expect(find.text('Availability updated.'), findsOneWidget);
    expect(
      tester
          .widget<SwitchListTile>(
            find.byKey(const Key('vendor-availability-switch')),
          )
          .value,
      isTrue,
    );
  });
}
