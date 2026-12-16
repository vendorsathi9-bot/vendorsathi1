import 'package:customer_app/l10n/app_localizations.dart';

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
    this.statusCode,
  });

  final ApiFailureKind kind;
  final String message;
  final Map<String, String> fieldErrors;
  final bool retryable;
  final int? statusCode;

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
}
