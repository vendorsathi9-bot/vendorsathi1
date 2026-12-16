import 'package:vendor_agent_app/l10n/app_localizations.dart';

enum ApiFailureKind { network, unauthorized, forbidden, validation, server }

extension ApiFailureMessage on ApiFailureKind {
  String localizedMessage(AppLocalizations l10n) =>
      ApiException(kind: this, message: '').localizedMessage(l10n);
}

class ApiException implements Exception {
  const ApiException({
    required this.kind,
    required this.message,
    this.fieldErrors = const <String, String>{},
    this.retryable = true,
    this.code,
    this.statusCode,
    this.requestId,
  });

  final ApiFailureKind kind;
  final String message;
  final Map<String, String> fieldErrors;
  final bool retryable;

  /// Machine-readable `error.code` from the API envelope, when present.
  final String? code;

  /// HTTP status that produced this exception, when known.
  final int? statusCode;

  /// Correlation ID echoed by the API envelope, when present.
  final String? requestId;

  bool get isNotFound => statusCode == 404 || code == 'NOT_FOUND';

  bool get isConflict =>
      statusCode == 409 ||
      code == 'CONFLICT' ||
      code == 'ALREADY_EXISTS' ||
      code == 'APPLICATION_EXISTS';

  String localizedMessage(AppLocalizations l10n) {
    switch (kind) {
      case ApiFailureKind.network:
        return l10n.networkError;
      case ApiFailureKind.unauthorized:
        return l10n.sessionExpired;
      case ApiFailureKind.forbidden:
        return l10n.forbiddenBody;
      case ApiFailureKind.validation:
      case ApiFailureKind.server:
        return l10n.serverError;
    }
  }

  /// User-facing message with the server request ID when the API supplied one.
  String localizedMessageWithRequestId(AppLocalizations l10n) {
    final base = localizedMessage(l10n);
    if (requestId == null || requestId!.isEmpty) return base;
    return '$base ${l10n.requestIdLabel}: ${requestId!}';
  }
}
