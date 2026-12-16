import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/assistant/models/assistant_models.dart';

/// Authenticated client for the vendor assistant API.
///
/// The Go handlers return flat snake_case payloads inside the standard
/// `{data, meta}` envelope, which [ApiClient] unwraps. Parsing here keeps the
/// screen free of transport details and makes malformed responses fail closed.
class AssistantRepository {
  const AssistantRepository(this._apiClient);

  final ApiClient _apiClient;

  static const String _sessionsPath = '/assistant/sessions';
  static const String _actionsPath = '/assistant/actions';
  static const String _statusPath = '/assistant/status';

  Future<AssistantSession> createSession({
    required String languageHint,
    required String appVersion,
  }) async {
    final request = CreateSessionRequest(
      languageHint: languageHint,
      client: ClientInfo(platform: 'android', appVersion: appVersion),
    );

    final response = await _apiClient.post(
      _sessionsPath,
      body: request.toJson(),
      authenticated: true,
    );

    final payload = _asMap(response);
    // Be tolerant of an older nested `{session: {...}}` shape while the flat
    // contract is authoritative.
    final sessionJson = payload['session'] is Map
        ? _asMap(payload['session'])
        : payload;
    final session = AssistantSession.fromJson(sessionJson);
    if (session.sessionId.isEmpty) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'Assistant session response was missing session_id',
      );
    }
    return session;
  }

  Future<AssistantMessage> sendMessage({
    required String sessionId,
    required String messageId,
    required InputType inputType,
    required String text,
    String? languageHint,
    required String activeScreen,
  }) async {
    final request = SendMessageRequest(
      messageId: messageId,
      inputType: inputType.name,
      text: text,
      languageHint: languageHint,
      context: MessageContext(activeScreen: activeScreen),
    );

    final response = await _apiClient.post(
      '$_sessionsPath/$sessionId/messages',
      body: request.toJson(),
      authenticated: true,
    );

    return _messageFrom(response);
  }

  Future<AssistantMessage> confirmAction({
    required String actionId,
    required String decision,
  }) async {
    final request = ConfirmActionRequest(decision: decision);

    final response = await _apiClient.post(
      '$_actionsPath/$actionId/confirm',
      body: request.toJson(),
      authenticated: true,
    );

    return _messageFrom(response);
  }

  Future<AssistantStatus> getStatus() async {
    final response = await _apiClient.get(_statusPath);
    final payload = _asMap(response);
    if (payload.isEmpty) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'Assistant status response was empty',
      );
    }
    return AssistantStatus.fromJson(payload);
  }

  AssistantMessage _messageFrom(Object? response) {
    final payload = _asMap(response);
    final message = AssistantMessage.fromJson(payload);
    if (message.messageId.isEmpty || message.status.isEmpty) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'Assistant message response was malformed',
      );
    }
    return message;
  }

  Map<String, dynamic> _asMap(Object? value) {
    if (value is Map<String, dynamic>) return value;
    if (value is Map) {
      return value.map((key, item) => MapEntry(key.toString(), item));
    }
    return const <String, dynamic>{};
  }
}

final assistantRepositoryProvider = Provider<AssistantRepository>((ref) {
  return AssistantRepository(ref.watch(apiClientProvider));
});
