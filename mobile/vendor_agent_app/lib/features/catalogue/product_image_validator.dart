import 'dart:typed_data';

import 'package:vendor_agent_app/l10n/app_localizations.dart';
import 'package:image/image.dart' as img;

/// Client-side checks mirror the documented upload limits. They fail closed
/// before any bytes are sent, so storage/configuration errors stay meaningful.
class ProductImageValidator {
  static const int maxBytes = 5 * 1024 * 1024;
  static const int maxDimension = 4096;
  static const int maxPixels = 16 * 1000 * 1000;

  static const String invalidType = 'invalid_type';
  static const String tooLarge = 'too_large';
  static const String invalidDimensions = 'invalid_dimensions';

  /// Returns a machine-readable error code, or null for an acceptable image.
  static String? validate(List<int> bytes) {
    if (bytes.isEmpty) return invalidType;
    if (bytes.length > maxBytes) return tooLarge;
    final data = Uint8List.fromList(bytes);
    if (!_hasSupportedHeader(data)) return invalidType;
    final image = img.decodeImage(data);
    if (image == null) return invalidType;
    final pixels = image.width * image.height;
    if (image.width > maxDimension ||
        image.height > maxDimension ||
        pixels > maxPixels) {
      return invalidDimensions;
    }
    return null;
  }

  static String message(String code, AppLocalizations l10n) {
    switch (code) {
      case tooLarge:
        return l10n.productImageTooLarge;
      case invalidDimensions:
        return l10n.productImageInvalidDimensions;
      case invalidType:
      default:
        return l10n.productImageInvalidType;
    }
  }

  static bool _hasSupportedHeader(Uint8List bytes) {
    if (bytes.length < 12) return false;
    if (bytes[0] == 0xff && bytes[1] == 0xd8 && bytes[2] == 0xff) return true;
    const png = <int>[0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a];
    var matchesPng = true;
    for (var index = 0; index < png.length; index++) {
      if (bytes[index] != png[index]) {
        matchesPng = false;
        break;
      }
    }
    if (matchesPng) return true;
    final riff = String.fromCharCodes(bytes.sublist(0, 4));
    final webp = String.fromCharCodes(bytes.sublist(8, 12));
    return riff == 'RIFF' && webp == 'WEBP';
  }
}
