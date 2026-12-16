import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/assistant/models/assistant_models.dart';
import 'package:vendor_agent_app/features/assistant/repository/assistant_repository.dart';

import '../helpers/fakes.dart';

void main() {
  late FakeTokenStore tokens;

  setUp(() {
    tokens = FakeTokenStore()..token = 'token';
  });

  AssistantRepository repository(MockClient client) =>
      AssistantRepository(ApiClient(client, tokens));

  test(
    'createSession posts the documented body and unwraps the envelope',
    () async {
      late String method;
      late String path;
      late String? authorization;
      late Map<String, dynamic> body;
      final client = MockClient((request) async {
        method = request.method;
        path = request.url.path;
        authorization = request.headers['Authorization'];
        body = jsonDecode(request.body) as Map<String, dynamic>;
        return jsonResponse(<String, dynamic>{
          'data': <String, dynamic>{
            'session_id': 's-1',
            'status': 'active',
            'language_hint': 'kn-en',
            'created_at': '2026-01-01T00:00:00Z',
          },
          'meta': <String, dynamic>{},
        }, 201);
      });

      final session = await repository(client)
          .createSession(languageHint: 'kn-en', appVersion: '1.0.0');

      expect(method, 'POST');
      expect(path, '/api/v1/assistant/sessions');
      expect(authorization, 'Bearer token');
      expect(body, <String, dynamic>{
        'language_hint': 'kn-en',
        'client': <String, dynamic>{
          'platform': 'android',
          'app_version': '1.0.0',
        },
      });
      expect(session.sessionId, 's-1');
      expect(session.languageHint, 'kn-en');
      expect(session.status, 'active');
    },
  );

  test('createSession still accepts the old nested session shape', () async {
    final client = MockClient((request) async {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'session': <String, dynamic>{
            'session_id': 's-2',
            'status': 'active',
            'language_hint': 'en',
            'created_at': '2026-01-01T00:00:00Z',
          },
        },
        'meta': <String, dynamic>{},
      }, 201);
    });

    final session = await repository(client)
        .createSession(languageHint: 'en', appVersion: '1.0.0');

    expect(session.sessionId, 's-2');
  });

  test('createSession fails closed when session_id is missing', () async {
    final client = MockClient((request) async {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{'status': 'active'},
        'meta': <String, dynamic>{},
      }, 201);
    });

    await expectLater(
      repository(client).createSession(languageHint: 'en', appVersion: '1.0.0'),
      throwsA(
        isA<ApiException>().having(
          (error) => error.message,
          'message',
          contains('session_id'),
        ),
      ),
    );
  });

  test('sendMessage posts text, input type, hint and screen context', () async {
    late String method;
    late String path;
    late Map<String, dynamic> body;
    final client = MockClient((request) async {
      method = request.method;
      path = request.url.path;
      body = jsonDecode(request.body) as Map<String, dynamic>;
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'message_id': 'm-1',
          'status': 'completed',
          'response': <String, dynamic>{'text': 'Updated', 'language': 'en'},
        },
        'meta': <String, dynamic>{},
      }, 200);
    });

    final message = await repository(client).sendMessage(
      sessionId: 's-1',
      messageId: 'm-1',
      inputType: InputType.speech,
      text: 'set stock to 5',
      languageHint: 'kn-en',
      activeScreen: 'voice_assistant',
    );

    expect(method, 'POST');
    expect(path, '/api/v1/assistant/sessions/s-1/messages');
    expect(body, <String, dynamic>{
      'message_id': 'm-1',
      'input_type': 'speech',
      'text': 'set stock to 5',
      'language_hint': 'kn-en',
      'context': <String, dynamic>{'active_screen': 'voice_assistant'},
    });
    expect(message.messageId, 'm-1');
    expect(message.response?.text, 'Updated');
  });

  test('confirmAction posts the decision to the action path', () async {
    late String method;
    late String path;
    late Map<String, dynamic> body;
    final client = MockClient((request) async {
      method = request.method;
      path = request.url.path;
      body = jsonDecode(request.body) as Map<String, dynamic>;
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'message_id': 'm-2',
          'status': 'completed',
          'response': <String, dynamic>{'text': 'Confirmed'},
        },
        'meta': <String, dynamic>{},
      }, 200);
    });

    final message = await repository(client)
        .confirmAction(actionId: 'a-1', decision: 'confirm');

    expect(method, 'POST');
    expect(path, '/api/v1/assistant/actions/a-1/confirm');
    expect(body, <String, dynamic>{'decision': 'confirm'});
    expect(message.status, 'completed');
  });

  test('getStatus parses availability and per-model readiness', () async {
    late String method;
    late String path;
    final client = MockClient((request) async {
      method = request.method;
      path = request.url.path;
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'assistant_available': true,
          'provider': 'groq',
          'primary': 'llama-primary',
          'fallback_available': false,
          'llama-primary': <String, dynamic>{'enabled': true, 'ready': true},
        },
        'meta': <String, dynamic>{},
      }, 200);
    });

    final status = await repository(client).getStatus();

    expect(method, 'GET');
    expect(path, '/api/v1/assistant/status');
    expect(status.assistantAvailable, isTrue);
    expect(status.provider, 'groq');
    expect(status.primaryModel, 'llama-primary');
    expect(status.models.single.ready, isTrue);
  });

  test('getStatus fails closed on an empty status payload', () async {
    final client = MockClient((request) async {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{},
        'meta': <String, dynamic>{},
      }, 200);
    });

    await expectLater(
      repository(client).getStatus(),
      throwsA(isA<ApiException>()),
    );
  });

  test('malformed message responses fail closed', () async {
    final client = MockClient((request) async {
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{'status': 'completed'},
        'meta': <String, dynamic>{},
      }, 200);
    });

    await expectLater(
      repository(client).sendMessage(
        sessionId: 's-1',
        messageId: 'm-1',
        inputType: InputType.text,
        text: 'hello',
        activeScreen: 'voice_assistant',
      ),
      throwsA(
        isA<ApiException>().having(
          (error) => error.message,
          'message',
          contains('malformed'),
        ),
      ),
    );
  });
}
