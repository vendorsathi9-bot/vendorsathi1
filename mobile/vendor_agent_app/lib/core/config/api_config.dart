/// Base URL for the VendorSaathi API.
///
/// Override at build/run time with:
///   --dart-define=API_BASE_URL=https://example.test/api/v1
const String apiBaseUrl = String.fromEnvironment(
  'API_BASE_URL',
  defaultValue: 'http://10.0.2.2:8080/api/v1',
);

String normalizeBaseUrl(String value) {
  final trimmed = value.trim();
  if (trimmed.isEmpty) return apiBaseUrl;
  return trimmed.replaceAll(RegExp(r'/+$'), '');
}
