import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:flutter_tts/flutter_tts.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/assistant/models/assistant_models.dart';
import 'package:vendor_agent_app/features/assistant/providers/assistant_providers.dart';
import 'package:vendor_agent_app/features/assistant/repository/assistant_repository.dart';

import '../helpers/fakes.dart';

class FakeFlutterTts extends FlutterTts {
  final List<String> spoken = <String>[];
  final List<String> languages = <String>[];
  int stopCalls = 0;
  void Function()? onCompletion;
  void Function(dynamic)? onError;

  @override
  Future<dynamic> setLanguage(String language) async {
    languages.add(language);
  }

  @override
  Future<dynamic> setSpeechRate(double rate) async {}

  @override
  Future<dynamic> setVolume(double volume) async {}

  @override
  Future<dynamic> setPitch(double pitch) async {}

  @override
  void setCompletionHandler(void Function() callback) {
    onCompletion = callback;
  }

  @override
  void setErrorHandler(void Function(dynamic) handler) {
    onError = handler;
  }

  @override
  Future<dynamic> speak(String text, {bool focus = false}) async {
    spoken.add(text);
  }

  @override
  Future<dynamic> stop() async {
    stopCalls++;
  }
}

class FakeAssistantRepository extends AssistantRepository {
  FakeAssistantRepository()
    : super(
        ApiClient(
          MockClient((request) async => http.Response('{}', 200)),
          FakeTokenStore(),
        ),
      );

  AssistantStatus status = AssistantStatus(
    assistantAvailable: true,
    provider: 'groq',
    fallbackAvailable: false,
    primaryModel: 'llama-primary',
    models: const <ModelStatus>[
      ModelStatus(model: 'llama-primary', enabled: true, ready: true),
    ],
  );
  AssistantSession session = const AssistantSession(
    sessionId: 's-1',
    status: 'active',
    languageHint: 'kn-en',
    createdAt: '2026-01-01T00:00:00Z',
  );

  Object? statusError;
  Object? createSessionError;
  Object? sendError;
  Object? confirmError;

  AssistantMessage message = const AssistantMessage(
    messageId: 'm-1',
    status: 'completed',
    response: AssistantResponseContent(text: 'Done'),
  );
  AssistantMessage confirmResponse = const AssistantMessage(
    messageId: 'm-2',
    status: 'completed',
    response: AssistantResponseContent(text: 'Confirmed'),
  );
  Completer<AssistantMessage>? pendingSend;

  int getStatusCalls = 0;
  int createSessionCalls = 0;
  int sendCalls = 0;
  int confirmCalls = 0;
  String? confirmedActionId;
  String? confirmedDecision;

  @override
  Future<AssistantStatus> getStatus() async {
    getStatusCalls++;
    if (statusError != null) throw statusError!;
    return status;
  }

  @override
  Future<AssistantSession> createSession({
    required String languageHint,
    required String appVersion,
  }) async {
    createSessionCalls++;
    if (createSessionError != null) throw createSessionError!;
    return session;
  }

  @override
  Future<AssistantMessage> sendMessage({
    required String sessionId,
    required String messageId,
    required InputType inputType,
    required String text,
    String? languageHint,
    required String activeScreen,
  }) async {
    sendCalls++;
    if (sendError != null) throw sendError!;
    final gate = pendingSend;
    if (gate != null) return gate.future;
    return message;
  }

  @override
  Future<AssistantMessage> confirmAction({
    required String actionId,
    required String decision,
  }) async {
    confirmCalls++;
    confirmedActionId = actionId;
    confirmedDecision = decision;
    if (confirmError != null) throw confirmError!;
    return confirmResponse;
  }
}

ProviderContainer _container(
  FakeAssistantRepository repository,
  FakeFlutterTts tts,
) {
  final container = ProviderContainer(
    overrides: [
      assistantRepositoryProvider.overrideWithValue(repository),
      flutterTtsProvider.overrideWithValue(tts),
    ],
  );
  addTearDown(container.dispose);
  return container;
}

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('initialize creates a session and marks the assistant ready', () async {
    final repository = FakeAssistantRepository();
    final tts = FakeFlutterTts();
    final container = _container(repository, tts);

    await container.read(assistantControllerProvider.notifier).initialize();

    final state = container.read(assistantControllerProvider);
    expect(repository.getStatusCalls, 1);
    expect(repository.createSessionCalls, 1);
    expect(state.status, AssistantControllerStatus.idle);
    expect(state.isInitialized, isTrue);
    expect(state.session?.sessionId, 's-1');
    expect(state.serviceStatus?.assistantAvailable, isTrue);
    expect(state.errorMessage, isNull);
  });

  test(
    'initialize reports a disabled assistant without creating a session',
    () async {
      final repository = FakeAssistantRepository()
        ..status = const AssistantStatus(
          assistantAvailable: false,
          provider: 'groq',
          fallbackAvailable: false,
          message: 'Assistant not configured',
        );
      final container = _container(repository, FakeFlutterTts());

      await container.read(assistantControllerProvider.notifier).initialize();

      final state = container.read(assistantControllerProvider);
      expect(repository.createSessionCalls, 0);
      expect(state.status, AssistantControllerStatus.disabled);
      expect(state.errorMessage, 'Assistant not configured');
      expect(state.isInitialized, isTrue);
    },
  );

  test('initialize surfaces network errors as an honest error state', () async {
    final repository = FakeAssistantRepository()
      ..statusError = const ApiException(
        kind: ApiFailureKind.network,
        message: 'offline',
      );
    final container = _container(repository, FakeFlutterTts());

    await container.read(assistantControllerProvider.notifier).initialize();

    final state = container.read(assistantControllerProvider);
    expect(state.status, AssistantControllerStatus.error);
    expect(state.errorMessage, contains('Failed to initialize'));
    expect(state.isInitialized, isTrue);
  });

  test('sendTextMessage appends both turns and speaks the response', () async {
    final repository = FakeAssistantRepository();
    final tts = FakeFlutterTts();
    final container = _container(repository, tts);
    final controller = container.read(assistantControllerProvider.notifier);
    await controller.initialize();

    await controller.sendTextMessage('  set stock to 5  ');

    final state = container.read(assistantControllerProvider);
    expect(repository.sendCalls, 1);
    expect(state.interactions.length, 2);
    expect(state.interactions.first.text, 'set stock to 5');
    expect(state.interactions.first.isUser, isTrue);
    expect(state.interactions.last.text, 'Done');
    expect(state.interactions.last.isUser, isFalse);
    expect(tts.spoken, <String>['Done']);
    expect(state.status, AssistantControllerStatus.speaking);
  });

  test('empty text is ignored without a network call', () async {
    final repository = FakeAssistantRepository();
    final container = _container(repository, FakeFlutterTts());
    final controller = container.read(assistantControllerProvider.notifier);
    await controller.initialize();

    await controller.sendTextMessage('   ');

    expect(repository.sendCalls, 0);
    expect(container.read(assistantControllerProvider).interactions, isEmpty);
  });

  test(
    'awaiting_confirmation keeps the pending action until confirmed',
    () async {
      final repository = FakeAssistantRepository()
        ..message = const AssistantMessage(
          messageId: 'm-1',
          status: 'awaiting_confirmation',
          response: AssistantResponseContent(text: 'Set stock to 5?'),
          pendingAction: PendingActionInfo(
            id: 'a-1',
            summary: 'Set stock to 5',
            expiresAt: '2026-01-01T00:05:00Z',
          ),
        );
      final container = _container(repository, FakeFlutterTts());
      final controller = container.read(assistantControllerProvider.notifier);
      await controller.initialize();

      await controller.sendTextMessage('set stock to 5');

      var state = container.read(assistantControllerProvider);
      expect(state.status, AssistantControllerStatus.awaitingConfirmation);
      expect(state.pendingConfirmation?.pendingAction?.id, 'a-1');

      await controller.confirmPendingAction('confirm');

      state = container.read(assistantControllerProvider);
      expect(repository.confirmCalls, 1);
      expect(repository.confirmedActionId, 'a-1');
      expect(repository.confirmedDecision, 'confirm');
      expect(state.pendingConfirmation, isNull);
      expect(state.status, AssistantControllerStatus.speaking);
    },
  );

  test(
    'an unavailable response becomes an error, not silent success',
    () async {
      final repository = FakeAssistantRepository()
        ..message = const AssistantMessage(
          messageId: 'm-1',
          status: 'unavailable',
          response: AssistantResponseContent(text: 'Assistant unavailable'),
        );
      final container = _container(repository, FakeFlutterTts());
      final controller = container.read(assistantControllerProvider.notifier);
      await controller.initialize();

      await controller.sendTextMessage('hello');

      final state = container.read(assistantControllerProvider);
      expect(state.status, AssistantControllerStatus.error);
      expect(state.errorMessage, 'Assistant unavailable');
    },
  );

  test('cancelling an in-flight request discards the late response', () async {
    final repository = FakeAssistantRepository();
    final pending = Completer<AssistantMessage>();
    repository.pendingSend = pending;
    final tts = FakeFlutterTts();
    final container = _container(repository, tts);
    final controller = container.read(assistantControllerProvider.notifier);
    await controller.initialize();

    final request = controller.sendTextMessage('set stock to 5');
    expect(repository.sendCalls, 1);

    await controller.cancelInteraction();

    pending.complete(
      const AssistantMessage(
        messageId: 'm-late',
        status: 'awaiting_confirmation',
        response: AssistantResponseContent(text: 'Confirm?'),
        pendingAction: PendingActionInfo(
          id: 'a-late',
          summary: 'late',
          expiresAt: '2026-01-01T00:05:00Z',
        ),
      ),
    );
    await request;

    final state = container.read(assistantControllerProvider);
    expect(state.interactions.length, 1);
    expect(state.interactions.single.isUser, isTrue);
    expect(state.pendingConfirmation, isNull);
    expect(state.status, AssistantControllerStatus.idle);
    expect(tts.stopCalls, greaterThanOrEqualTo(1));
  });

  test('an in-flight request that errors after cancel stays silent', () async {
    final repository = FakeAssistantRepository();
    final pending = Completer<AssistantMessage>();
    repository.pendingSend = pending;
    final container = _container(repository, FakeFlutterTts());
    final controller = container.read(assistantControllerProvider.notifier);
    await controller.initialize();

    final request = controller.sendTextMessage('hello');
    await controller.cancelInteraction();
    pending.completeError(
      const ApiException(kind: ApiFailureKind.network, message: 'offline'),
    );
    await request;

    final state = container.read(assistantControllerProvider);
    expect(state.status, AssistantControllerStatus.idle);
    expect(state.errorMessage, isNull);
  });
}
