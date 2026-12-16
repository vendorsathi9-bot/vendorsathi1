import 'dart:typed_data';

import 'package:flutter_test/flutter_test.dart';
import 'package:image/image.dart' as img;
import 'package:vendor_agent_app/features/catalogue/product_image_validator.dart';

void main() {
  test('accepts a small decodable PNG', () {
    expect(
      ProductImageValidator.validate(
        img.encodePng(img.Image(width: 2, height: 2)),
      ),
      isNull,
    );
  });

  test('rejects unsupported bytes before any upload', () {
    expect(
      ProductImageValidator.validate(<int>[1, 2, 3]),
      ProductImageValidator.invalidType,
    );
  });

  test('rejects files above the documented 5 MiB cap', () {
    final bytes = Uint8List(ProductImageValidator.maxBytes + 1)
      ..setRange(0, 8, <int>[0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]);
    expect(
      ProductImageValidator.validate(bytes),
      ProductImageValidator.tooLarge,
    );
  });

  test('rejects images beyond the dimension and pixel limits', () {
    final large = img.Image(width: 5000, height: 10);
    expect(
      ProductImageValidator.validate(img.encodePng(large)),
      ProductImageValidator.invalidDimensions,
    );
  });
}
