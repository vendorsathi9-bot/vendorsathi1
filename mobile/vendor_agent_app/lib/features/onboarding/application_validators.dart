class ApplicationValidators {
  static final RegExp emailPattern = RegExp(r'^[^\s@]+@[^\s@]+\.[^\s@]+$');

  static bool isEmail(String value) => emailPattern.hasMatch(value.trim());

  static bool isPhone(String value) =>
      value.trim().replaceAll(RegExp(r'\D'), '').length >= 7;

  /// Returns null unless the text is a finite decimal coordinate.
  static double? coordinate(String value) {
    final parsed = double.tryParse(value.trim());
    if (parsed == null || !parsed.isFinite) return null;
    return parsed;
  }

  static bool isLatitude(String value) {
    final coordinate = ApplicationValidators.coordinate(value);
    return coordinate != null && coordinate >= -90 && coordinate <= 90;
  }

  static bool isLongitude(String value) {
    final coordinate = ApplicationValidators.coordinate(value);
    return coordinate != null && coordinate >= -180 && coordinate <= 180;
  }
}
