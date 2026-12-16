import 'package:flutter_test/flutter_test.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_models.dart';

void main() {
  test('product model consumes the server-derived public image URL', () {
    final product = CatalogueProduct.fromJson(<String, dynamic>{
      'id': 'p-1',
      'vendor_id': 'v-1',
      'category_id': 'c-1',
      'name': 'Apple',
      'description': 'Fresh fruit',
      'base_price': '120.00',
      'stock_quantity': 10,
      'reserved_quantity': 0,
      'available_quantity': 10,
      'manual_availability': true,
      'image_key': 'products/v-1/apple.webp',
      'image_url': 'https://example.invalid/public/products/v-1/apple.webp',
      'soft_deleted_at': null,
      'orderable': true,
      'created_at': '2026-01-01T00:00:00Z',
      'updated_at': '2026-01-01T00:00:00Z',
      'variants': <dynamic>[],
    });

    expect(product.imageKey, 'products/v-1/apple.webp');
    expect(
      product.imageUrl,
      'https://example.invalid/public/products/v-1/apple.webp',
    );
  });

  test('product model leaves image URL null when storage is unconfigured', () {
    final product = CatalogueProduct.fromJson(<String, dynamic>{
      'id': 'p-2',
      'image_key': 'products/v-1/missing.webp',
      'image_url': null,
    });
    expect(product.imageUrl, isNull);
  });
}
