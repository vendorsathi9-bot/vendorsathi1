import 'package:vendor_agent_app/core/network/api_exception.dart';

/// Client-side checks mirror the documented server limits. They fail closed
/// before a request is sent, and carry machine-readable field keys so the UI
/// can show a localized message for each rejected field.
class CatalogueValidators {
  static const int nameMaxLength = 180;
  static const int descriptionMaxLength = 2000;
  static final RegExp pricePattern = RegExp(r'^\d+(?:\.\d{1,2})?$');

  static String? name(String value) {
    final trimmed = value.trim();
    if (trimmed.isEmpty) return 'required';
    if (trimmed.length > nameMaxLength) return 'too_long';
    return null;
  }

  static String? description(String value) {
    if (value.trim().length > descriptionMaxLength) return 'too_long';
    return null;
  }

  static String? price(String value) {
    final trimmed = value.trim();
    if (trimmed.isEmpty) return 'required';
    if (!pricePattern.hasMatch(trimmed)) return 'invalid';
    if ((double.tryParse(trimmed) ?? -1) < 0) return 'invalid';
    return null;
  }

  static String? stock(int value) => value < 0 ? 'invalid' : null;

  static void throwIfInvalid(Map<String, String> fieldErrors) {
    if (fieldErrors.isEmpty) return;
    throw ApiException(
      kind: ApiFailureKind.validation,
      message: 'invalid product details',
      fieldErrors: Map<String, String>.unmodifiable(fieldErrors),
      retryable: false,
    );
  }
}
