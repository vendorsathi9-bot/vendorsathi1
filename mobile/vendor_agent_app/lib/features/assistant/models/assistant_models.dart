/// Wire and view models for the vendor voice assistant.
///
/// The backend emits snake_case JSON, while the app uses Dart-friendly
/// camelCase fields. Parsing is explicit (no code generation) so the client
/// stays easy to audit and cannot drift from the Go contract silently.
enum AssistantControllerStatus {
  idle,
  listening,
  processing,
  speaking,
  awaitingConfirmation,
  error,
  disabled,
}

enum InputType { speech, text }

String _string(Map<String, dynamic> json, String key, {String fallback = ''}) {
  final value = json[key];
  return value is String ? value : fallback;
}

bool _bool(Map<String, dynamic> json, String key, {bool fallback = false}) {
  final value = json[key];
  return value is bool ? value : fallback;
}

Map<String, dynamic> _map(Object? value) {
  if (value is Map<String, dynamic>) return value;
  if (value is Map) {
    return value.map((key, item) => MapEntry(key.toString(), item));
  }
  return const <String, dynamic>{};
}

class AssistantSession {
  const AssistantSession({
    required this.sessionId,
    required this.status,
    required this.languageHint,
    required this.createdAt,
  });

  final String sessionId;
  final String status;
  final String languageHint;
  final String createdAt;

  factory AssistantSession.fromJson(Map<String, dynamic> json) {
    return AssistantSession(
      sessionId: _string(
        json,
        'session_id',
        fallback: _string(json, 'sessionId'),
      ),
      status: _string(json, 'status'),
      languageHint: _string(
        json,
        'language_hint',
        fallback: _string(json, 'languageHint'),
      ),
      createdAt: _string(
        json,
        'created_at',
        fallback: _string(json, 'createdAt'),
      ),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'session_id': sessionId,
    'status': status,
    'language_hint': languageHint,
    'created_at': createdAt,
  };
}

class AssistantResponseContent {
  const AssistantResponseContent({required this.text, this.language});

  final String text;
  final String? language;

  factory AssistantResponseContent.fromJson(Map<String, dynamic> json) {
    final language = json['language'];
    return AssistantResponseContent(
      text: _string(json, 'text'),
      language: language is String && language.isNotEmpty ? language : null,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'text': text,
    if (language != null) 'language': language,
  };
}

class PendingActionInfo {
  const PendingActionInfo({
    required this.id,
    required this.summary,
    required this.expiresAt,
  });

  final String id;
  final String summary;
  final String expiresAt;

  factory PendingActionInfo.fromJson(Map<String, dynamic> json) {
    return PendingActionInfo(
      id: _string(json, 'id'),
      summary: _string(json, 'summary'),
      expiresAt: _string(
        json,
        'expires_at',
        fallback: _string(json, 'expiresAt'),
      ),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'id': id,
    'summary': summary,
    'expires_at': expiresAt,
  };
}

class AssistantMessage {
  const AssistantMessage({
    required this.messageId,
    required this.status,
    this.response,
    this.data,
    this.pendingAction,
  });

  final String messageId;
  final String status;
  final AssistantResponseContent? response;
  final Object? data;
  final PendingActionInfo? pendingAction;

  factory AssistantMessage.fromJson(Map<String, dynamic> json) {
    final rawResponse = json['response'];
    final rawPendingAction = json['pending_action'] ?? json['pendingAction'];
    return AssistantMessage(
      messageId: _string(
        json,
        'message_id',
        fallback: _string(json, 'messageId'),
      ),
      status: _string(json, 'status'),
      response: rawResponse is Map
          ? AssistantResponseContent.fromJson(_map(rawResponse))
          : null,
      data: json['data'],
      pendingAction: rawPendingAction is Map
          ? PendingActionInfo.fromJson(_map(rawPendingAction))
          : null,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'message_id': messageId,
    'status': status,
    if (response != null) 'response': response!.toJson(),
    if (data != null) 'data': data,
    if (pendingAction != null) 'pending_action': pendingAction!.toJson(),
  };
}

class ModelStatus {
  const ModelStatus({
    required this.model,
    required this.enabled,
    required this.ready,
  });

  final String model;
  final bool enabled;
  final bool ready;

  factory ModelStatus.fromJson(String model, Map<String, dynamic> json) {
    return ModelStatus(
      model: model,
      enabled: _bool(json, 'enabled'),
      ready: _bool(json, 'ready'),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'model': model,
    'enabled': enabled,
    'ready': ready,
  };
}

class AssistantStatus {
  const AssistantStatus({
    required this.assistantAvailable,
    required this.provider,
    required this.fallbackAvailable,
    this.primaryModel,
    this.models = const <ModelStatus>[],
    this.message,
  });

  final bool assistantAvailable;
  final String provider;
  final bool fallbackAvailable;
  final String? primaryModel;
  final List<ModelStatus> models;
  final String? message;

  bool get hasReadyModel => models.any((model) => model.enabled && model.ready);

  factory AssistantStatus.fromJson(Map<String, dynamic> json) {
    final models = <ModelStatus>[];
    for (final entry in json.entries) {
      const reserved = <String>{
        'assistant_available',
        'provider',
        'primary',
        'fallback_available',
        'message',
      };
      if (reserved.contains(entry.key)) continue;
      if (entry.value is! Map) continue;
      models.add(ModelStatus.fromJson(entry.key, _map(entry.value)));
    }
    models.sort((a, b) => a.model.compareTo(b.model));

    final primary = json['primary'];
    final message = json['message'];
    return AssistantStatus(
      assistantAvailable: _bool(json, 'assistant_available'),
      provider: _string(json, 'provider', fallback: 'groq'),
      fallbackAvailable: _bool(json, 'fallback_available'),
      primaryModel: primary is String && primary.isNotEmpty ? primary : null,
      models: models,
      message: message is String && message.isNotEmpty ? message : null,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'assistant_available': assistantAvailable,
    'provider': provider,
    'fallback_available': fallbackAvailable,
    if (primaryModel != null) 'primary': primaryModel,
    if (message != null) 'message': message,
    for (final model in models) model.model: model.toJson(),
  };
}

class ClientInfo {
  const ClientInfo({required this.platform, required this.appVersion});

  final String platform;
  final String appVersion;

  factory ClientInfo.fromJson(Map<String, dynamic> json) {
    return ClientInfo(
      platform: _string(json, 'platform'),
      appVersion: _string(
        json,
        'app_version',
        fallback: _string(json, 'appVersion'),
      ),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'platform': platform,
    'app_version': appVersion,
  };
}

class CreateSessionRequest {
  const CreateSessionRequest({this.languageHint, required this.client});

  final String? languageHint;
  final ClientInfo client;

  factory CreateSessionRequest.fromJson(Map<String, dynamic> json) {
    final languageHint = json['language_hint'] ?? json['languageHint'];
    return CreateSessionRequest(
      languageHint: languageHint is String ? languageHint : null,
      client: ClientInfo.fromJson(_map(json['client'])),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    if (languageHint != null) 'language_hint': languageHint,
    'client': client.toJson(),
  };
}

class MessageContext {
  const MessageContext({required this.activeScreen});

  final String activeScreen;

  factory MessageContext.fromJson(Map<String, dynamic> json) {
    return MessageContext(
      activeScreen: _string(
        json,
        'active_screen',
        fallback: _string(json, 'activeScreen'),
      ),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'active_screen': activeScreen,
  };
}

class SendMessageRequest {
  const SendMessageRequest({
    required this.messageId,
    required this.inputType,
    required this.text,
    this.languageHint,
    required this.context,
  });

  final String messageId;
  final String inputType;
  final String text;
  final String? languageHint;
  final MessageContext context;

  factory SendMessageRequest.fromJson(Map<String, dynamic> json) {
    final languageHint = json['language_hint'] ?? json['languageHint'];
    return SendMessageRequest(
      messageId: _string(
        json,
        'message_id',
        fallback: _string(json, 'messageId'),
      ),
      inputType: _string(
        json,
        'input_type',
        fallback: _string(json, 'inputType'),
      ),
      text: _string(json, 'text'),
      languageHint: languageHint is String ? languageHint : null,
      context: MessageContext.fromJson(_map(json['context'])),
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'message_id': messageId,
    'input_type': inputType,
    'text': text,
    if (languageHint != null) 'language_hint': languageHint,
    'context': context.toJson(),
  };
}

class ConfirmActionRequest {
  const ConfirmActionRequest({required this.decision});

  final String decision;

  factory ConfirmActionRequest.fromJson(Map<String, dynamic> json) {
    return ConfirmActionRequest(decision: _string(json, 'decision'));
  }

  Map<String, dynamic> toJson() => <String, dynamic>{'decision': decision};
}

class VoiceInteraction {
  const VoiceInteraction({
    required this.id,
    required this.text,
    required this.isUser,
    required this.inputType,
    required this.timestamp,
    this.toolName,
    this.toolResult,
    this.pendingAction,
  });

  final String id;
  final String text;
  final bool isUser;
  final InputType inputType;
  final DateTime timestamp;
  final String? toolName;
  final String? toolResult;
  final PendingActionInfo? pendingAction;

  VoiceInteraction copyWith({
    String? id,
    String? text,
    bool? isUser,
    InputType? inputType,
    DateTime? timestamp,
    String? toolName,
    String? toolResult,
    PendingActionInfo? pendingAction,
  }) {
    return VoiceInteraction(
      id: id ?? this.id,
      text: text ?? this.text,
      isUser: isUser ?? this.isUser,
      inputType: inputType ?? this.inputType,
      timestamp: timestamp ?? this.timestamp,
      toolName: toolName ?? this.toolName,
      toolResult: toolResult ?? this.toolResult,
      pendingAction: pendingAction ?? this.pendingAction,
    );
  }

  factory VoiceInteraction.fromJson(Map<String, dynamic> json) {
    final inputTypeValue = _string(
      json,
      'input_type',
      fallback: _string(json, 'inputType'),
    );
    final timestampValue = json['timestamp'];
    return VoiceInteraction(
      id: _string(json, 'id'),
      text: _string(json, 'text'),
      isUser: _bool(json, 'is_user', fallback: _bool(json, 'isUser')),
      inputType: InputType.values.firstWhere(
        (type) => type.name == inputTypeValue,
        orElse: () => InputType.text,
      ),
      timestamp: timestampValue is String
          ? (DateTime.tryParse(timestampValue) ?? DateTime.now())
          : DateTime.now(),
      toolName: json['tool_name'] is String
          ? json['tool_name'] as String
          : null,
      toolResult: json['tool_result'] is String
          ? json['tool_result'] as String
          : null,
      pendingAction: json['pending_action'] is Map
          ? PendingActionInfo.fromJson(_map(json['pending_action']))
          : null,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'id': id,
    'text': text,
    'is_user': isUser,
    'input_type': inputType.name,
    'timestamp': timestamp.toIso8601String(),
    if (toolName != null) 'tool_name': toolName,
    if (toolResult != null) 'tool_result': toolResult,
    if (pendingAction != null) 'pending_action': pendingAction!.toJson(),
  };
}
