import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';
import 'package:vendor_agent_app/app/app.dart';
import 'package:vendor_agent_app/app/role_mode/role_mode_controller.dart';
import 'package:vendor_agent_app/features/agent/agent_shell.dart';
import 'package:vendor_agent_app/features/shared/forbidden_screen.dart';
import 'package:vendor_agent_app/features/vendor/vendor_shell.dart';

import '../helpers/fakes.dart';

ProviderContainer _container({
  required List<String> roles,
  required FakeTokenStore tokens,
  required FakePreferencesStore preferences,
  int statusCode = 200,
}) {
  final client = MockClient((request) async {
    if (request.url.path.endsWith('/auth/me')) {
      if (statusCode != 200) {
        return jsonResponse(<String, dynamic>{
          'error': <String, dynamic>{
            'code': 'UNAUTHORIZED',
            'message': 'session expired',
            'retryable': false,
          },
          'meta': <String, dynamic>{},
        }, statusCode);
      }
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{'user': roleUserPayload(roles)},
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
  return ProviderContainer(
    overrides: testOverrides(
      client: client,
      tokens: tokens,
      preferences: preferences,
    ),
  );
}

Future<void> _pumpApp(WidgetTester tester, ProviderContainer container) async {
  await tester.pumpWidget(
    UncontrolledProviderScope(
      container: container,
      child: const VendorSaathiVendorAgentApp(),
    ),
  );
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('delivery_agent only account never sees the vendor shell', (
    tester,
  ) async {
    final container = _container(
      roles: const <String>['delivery_agent'],
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore()..locale = const Locale('en'),
    );
    addTearDown(container.dispose);

    await _pumpApp(tester, container);

    expect(find.byType(AgentShell), findsOneWidget);
    expect(find.byType(VendorShell), findsNothing);
    expect(find.text('Products'), findsNothing);
    expect(find.text('Tasks'), findsWidgets);
    expect(find.byKey(const Key('mode-switcher')), findsNothing);
  });

  testWidgets('vendor only account never sees the agent shell', (tester) async {
    final container = _container(
      roles: const <String>['vendor'],
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore()..locale = const Locale('en'),
    );
    addTearDown(container.dispose);

    await _pumpApp(tester, container);

    expect(find.byType(VendorShell), findsOneWidget);
    expect(find.byType(AgentShell), findsNothing);
    expect(find.text('Tasks'), findsNothing);
    expect(find.text('Products'), findsWidgets);
  });

  testWidgets(
    'vendor shell starts on dashboard and exposes the five primary tabs',
    (tester) async {
      final container = _container(
        roles: const <String>['vendor'],
        tokens: FakeTokenStore()..token = 'token',
        preferences: FakePreferencesStore()..locale = const Locale('en'),
      );
      addTearDown(container.dispose);

      await _pumpApp(tester, container);

      final labels = tester
          .widgetList<NavigationDestination>(find.byType(NavigationDestination))
          .map((destination) => destination.label)
          .toList();
      expect(labels, <String>[
        'Dashboard',
        'Orders',
        'Products',
        'More',
        'Profile',
      ]);
    },
  );

  testWidgets('local role mode cannot grant a missing server role', (
    tester,
  ) async {
    final container = _container(
      roles: const <String>['delivery_agent'],
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore()..locale = const Locale('en'),
    );
    addTearDown(container.dispose);

    await _pumpApp(tester, container);
    container.read(roleModeControllerProvider.notifier).choose(RoleMode.vendor);
    await tester.pumpAndSettle();

    expect(find.byType(AgentShell), findsOneWidget);
    expect(find.byType(VendorShell), findsNothing);
    expect(find.text('Products'), findsNothing);
  });

  testWidgets('both roles show a switcher that changes the shell', (
    tester,
  ) async {
    final container = _container(
      roles: const <String>['vendor', 'delivery_agent'],
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore()..locale = const Locale('en'),
    );
    addTearDown(container.dispose);

    await _pumpApp(tester, container);
    expect(find.byType(VendorShell), findsOneWidget);
    expect(find.byKey(const Key('mode-switcher')), findsOneWidget);

    await tester.tap(find.byKey(const Key('mode-switcher')));
    await tester.pumpAndSettle();
    await tester.tap(find.byKey(const Key('mode-agent')));
    await tester.pumpAndSettle();

    expect(find.byType(AgentShell), findsOneWidget);
    expect(find.byType(VendorShell), findsNothing);
    expect(find.text('Tasks'), findsWidgets);
  });

  testWidgets('super_admin only account is forbidden in this app', (
    tester,
  ) async {
    final container = _container(
      roles: const <String>['super_admin'],
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore()..locale = const Locale('en'),
    );
    addTearDown(container.dispose);

    await _pumpApp(tester, container);

    expect(find.byType(ForbiddenScreen), findsOneWidget);
    expect(find.byType(VendorShell), findsNothing);
    expect(find.byType(AgentShell), findsNothing);
  });

  testWidgets('401 from /auth/me clears the token and asks for re-login', (
    tester,
  ) async {
    final tokens = FakeTokenStore()..token = 'expired-token';
    final container = _container(
      roles: const <String>['vendor'],
      tokens: tokens,
      preferences: FakePreferencesStore()..locale = const Locale('en'),
      statusCode: 401,
    );
    addTearDown(container.dispose);

    await _pumpApp(tester, container);

    expect(tokens.token, isNull);
    expect(
      find.text('Your session has expired. Please sign in again.'),
      findsOneWidget,
    );
    expect(find.byType(VendorShell), findsNothing);
  });
}
