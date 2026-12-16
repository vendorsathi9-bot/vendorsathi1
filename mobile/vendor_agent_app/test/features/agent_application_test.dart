import 'dart:convert';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/features/onboarding/agent_application_screen.dart';
import 'package:vendor_agent_app/features/onboarding/application_controller.dart';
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
      home: Scaffold(body: AgentApplicationScreen()),
    ),
  );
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

Map<String, dynamic> _application({String status = 'pending'}) {
  return <String, dynamic>{
    'id': 'agent-app-1',
    'user_id': 'u-2',
    'name': 'Test Agent',
    'phone': '9876543210',
    'address': '12 Main Street',
    'licence_number': 'LIC-42',
    'licence_document_key': 'server/issued/key.png',
    'approval_status': status,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
  };
}

void main() {
  testWidgets('licence upload is honestly disabled and submit fails closed', (
    tester,
  ) async {
    final client = MockClient((request) async {
      if (request.method == 'GET') return _notFound();
      fail('No application must be submitted without a server document key');
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(
      find.text(
        'Document upload is only available when the server storage provider '
        'is configured. This build cannot select or upload a file.',
      ),
      findsOneWidget,
    );
    expect(
      find.byKey(const Key('agent-licence-upload-disabled')),
      findsOneWidget,
    );
    expect(
      tester
          .widget<OutlinedButton>(
            find.byKey(const Key('agent-licence-upload-disabled')),
          )
          .onPressed,
      isNull,
    );

    final submit = tester.widget<FilledButton>(
      find.byKey(const Key('agent-submit-button')),
    );
    expect(submit.onPressed, isNull);
    expect(
      find.text(
        'Submit is disabled until the server issues a licence document key. '
        'This app does not create a document key.',
      ),
      findsOneWidget,
    );
  });

  testWidgets('existing pending application explains delivery restriction', (
    tester,
  ) async {
    final client = MockClient((request) async {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{'application': _application()},
        'meta': <String, dynamic>{},
      }, 200);
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.text('Approval status: Pending'), findsOneWidget);
    expect(
      find.text(
        'Pending approval. You cannot receive deliveries until an '
        'administrator approves your application.',
      ),
      findsOneWidget,
    );
    expect(find.byKey(const Key('agent-submit-button')), findsNothing);
  });

  test('controller refuses an invented licence document key', () async {
    var posted = false;
    final client = MockClient((request) async {
      if (request.method == 'GET') return _notFound();
      posted = true;
      return jsonResponse(<String, dynamic>{}, 201);
    });
    final container = ProviderContainer(
      overrides: testOverrides(
        client: client,
        tokens: FakeTokenStore()..token = 'token',
        preferences: FakePreferencesStore(),
      ),
    );
    addTearDown(container.dispose);

    await container
        .read(agentApplicationControllerProvider.notifier)
        .submit(
          name: 'Test Agent',
          phone: '9876543210',
          address: '12 Main Street',
          licenceNumber: 'LIC-42',
          licenceDocumentKey: '',
        );

    expect(posted, isFalse);
    expect(
      container.read(agentApplicationControllerProvider).submitPhase,
      ApplicationSubmitPhase.failed,
    );
  });

  test('agent application payload uses documented field names', () async {
    Map<String, dynamic>? postedBody;
    final client = MockClient((request) async {
      if (request.method == 'GET') return _notFound();
      postedBody = jsonDecode(request.body) as Map<String, dynamic>;
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'application': _application(status: 'rejected'),
        },
        'meta': <String, dynamic>{},
      }, 201);
    });

    final container = ProviderContainer(
      overrides: testOverrides(
        client: client,
        tokens: FakeTokenStore()..token = 'token',
        preferences: FakePreferencesStore(),
      ),
    );
    addTearDown(container.dispose);

    // The repository is fail-closed: a server-issued key is mandatory.
    await container
        .read(agentApplicationControllerProvider.notifier)
        .submit(
          name: 'Test Agent',
          phone: '9876543210',
          address: '12 Main Street',
          licenceNumber: 'LIC-42',
          licenceDocumentKey: 'server/issued/key.png',
        );

    expect(postedBody, isNotNull);
    expect(postedBody!['licence_document_key'], 'server/issued/key.png');
    expect(postedBody!.keys.toSet(), <String>{
      'name',
      'phone',
      'address',
      'licence_number',
      'licence_document_key',
    });
    expect(
      container
          .read(agentApplicationControllerProvider)
          .application
          ?.status
          .name,
      'rejected',
    );
  });
}
