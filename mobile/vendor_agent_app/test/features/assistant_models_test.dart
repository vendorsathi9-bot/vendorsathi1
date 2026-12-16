import 'package:flutter_test/flutter_test.dart';
import 'package:vendor_agent_app/features/assistant/models/assistant_models.dart';

void main() {
  test('AssistantSession parses flat snake_case payloads', () {
    final session = AssistantSession.fromJson(<String, dynamic>{
      'session_id': 's-1',
      'status': 'active',
      'language_hint': 'kn-en',
      'created_at': '2026-01-01T00:00:00Z',
    });

    expect(session.sessionId, 's-1');
    expect(session.status, 'active');
    expect(session.languageHint, 'kn-en');
    expect(session.createdAt, '2026-01-01T00:00:00Z');
    expect(session.toJson(), <String, dynamic>{
      'session_id': 's-1',
      'status': 'active',
      'language_hint': 'kn-en',
      'created_at': '2026-01-01T00:00:00Z',
    });
  });

  test(
    'AssistantSession accepts camelCase aliases but missing ids stay empty',
    () {
      final session = AssistantSession.fromJson(<String, dynamic>{
        'sessionId': 's-2',
        'languageHint': 'en',
      });

      expect(session.sessionId, 's-2');
      expect(session.languageHint, 'en');
      expect(session.status, '');
    },
  );

  test('AssistantMessage parses response, data and pending action', () {
    final message = AssistantMessage.fromJson(<String, dynamic>{
      'message_id': 'm-1',
      'status': 'awaiting_confirmation',
      'response': <String, dynamic>{'text': 'Update stock?', 'language': 'en'},
      'data': <String, dynamic>{'product_id': 'p-1'},
      'pending_action': <String, dynamic>{
        'id': 'a-1',
        'summary': 'Set stock to 5',
        'expires_at': '2026-01-01T00:05:00Z',
      },
    });

    expect(message.messageId, 'm-1');
    expect(message.status, 'awaiting_confirmation');
    expect(message.response?.text, 'Update stock?');
    expect(message.response?.language, 'en');
    expect(message.data, <String, dynamic>{'product_id': 'p-1'});
    expect(message.pendingAction?.id, 'a-1');
    expect(message.pendingAction?.summary, 'Set stock to 5');
    expect(message.pendingAction?.expiresAt, '2026-01-01T00:05:00Z');
  });

  test('AssistantMessage tolerates missing optional fields', () {
    final message = AssistantMessage.fromJson(<String, dynamic>{
      'message_id': 'm-2',
      'status': 'completed',
    });

    expect(message.response, isNull);
    expect(message.pendingAction, isNull);
    expect(message.data, isNull);
  });

  test('AssistantStatus discovers model keys and ignores reserved keys', () {
    final status = AssistantStatus.fromJson(<String, dynamic>{
      'assistant_available': true,
      'provider': 'groq',
      'primary': 'llama-primary',
      'fallback_available': false,
      'message': 'ready',
      'llama-primary': <String, dynamic>{'enabled': true, 'ready': true},
      'llama-backup': <String, dynamic>{'enabled': true, 'ready': false},
      'not-a-model': 'ignored',
    });

    expect(status.assistantAvailable, isTrue);
    expect(status.provider, 'groq');
    expect(status.primaryModel, 'llama-primary');
    expect(status.fallbackAvailable, isFalse);
    expect(status.message, 'ready');
    expect(status.models.map((model) => model.model), <String>[
      'llama-backup',
      'llama-primary',
    ]);
    expect(status.hasReadyModel, isTrue);
  });

  test('AssistantStatus defaults to unavailable with no ready model', () {
    final status = AssistantStatus.fromJson(<String, dynamic>{});

    expect(status.assistantAvailable, isFalse);
    expect(status.provider, 'groq');
    expect(status.fallbackAvailable, isFalse);
    expect(status.primaryModel, isNull);
    expect(status.models, isEmpty);
    expect(status.hasReadyModel, isFalse);
  });

  test('request models serialize the documented snake_case wire shape', () {
    const request = CreateSessionRequest(
      languageHint: 'kn',
      client: ClientInfo(platform: 'android', appVersion: '2.1.0'),
    );
    expect(request.toJson(), <String, dynamic>{
      'language_hint': 'kn',
      'client': <String, dynamic>{
        'platform': 'android',
        'app_version': '2.1.0',
      },
    });

    const message = SendMessageRequest(
      messageId: 'm-1',
      inputType: 'speech',
      text: 'add stock',
      languageHint: 'kn',
      context: MessageContext(activeScreen: 'voice_assistant'),
    );
    expect(message.toJson(), <String, dynamic>{
      'message_id': 'm-1',
      'input_type': 'speech',
      'text': 'add stock',
      'language_hint': 'kn',
      'context': <String, dynamic>{'active_screen': 'voice_assistant'},
    });

    expect(
      const ConfirmActionRequest(decision: 'confirm').toJson(),
      <String, dynamic>{'decision': 'confirm'},
    );
  });

  test('VoiceInteraction defaults unknown input types to text', () {
    final interaction = VoiceInteraction.fromJson(<String, dynamic>{
      'id': 'i-1',
      'text': 'hello',
      'is_user': true,
      'input_type': 'telepathy',
      'timestamp': '2026-01-01T00:00:00Z',
      'pending_action': <String, dynamic>{
        'id': 'a-1',
        'summary': 's',
        'expires_at': '2026-01-01T00:05:00Z',
      },
    });

    expect(interaction.inputType, InputType.text);
    expect(interaction.isUser, isTrue);
    expect(interaction.timestamp, DateTime.utc(2026, 1, 1));
    expect(interaction.pendingAction?.id, 'a-1');
  });
}
