import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_models.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_validators.dart';

typedef CatalogueSnapshot = ({
  List<CatalogueCategory> categories,
  List<CatalogueProduct> products,
});

typedef CatalogueVariantResult = ({
  CatalogueVariant variant,
  CatalogueProduct product,
});

/// All catalogue reads and writes go through the authenticated [ApiClient].
/// Widgets never use this transport directly, and no record is cached here.
class CatalogueRepository {
  CatalogueRepository(this._api);

  final ApiClient _api;

  Future<CatalogueSnapshot> loadCatalogue() async {
    final categoryData = await _api.get('/categories');
    final productData = await _api.get('/vendor/products');
    return (
      categories: _categories(categoryData),
      products: _products(productData),
    );
  }

  Future<CatalogueProduct> createProduct({
    required String categoryId,
    required String name,
    required String description,
    required String basePrice,
    required int stockQuantity,
    required bool manualAvailability,
    String? imageKey,
  }) async {
    _validateProduct(
      categoryId: categoryId,
      name: name,
      description: description,
      basePrice: basePrice,
      stockQuantity: stockQuantity,
    );
    final body = _productBody(
      categoryId: categoryId,
      name: name,
      description: description,
      basePrice: basePrice,
      stockQuantity: stockQuantity,
      manualAvailability: manualAvailability,
      imageKey: imageKey,
    );
    final data = await _api.post('/vendor/products', body: body);
    return CatalogueProduct.fromJson(_record(data, 'product'));
  }

  Future<CatalogueProduct> updateProduct({
    required String productId,
    required String categoryId,
    required String name,
    required String description,
    required String basePrice,
    required int stockQuantity,
    required bool manualAvailability,
    String? imageKey,
  }) async {
    _validateProduct(
      categoryId: categoryId,
      name: name,
      description: description,
      basePrice: basePrice,
      stockQuantity: stockQuantity,
    );
    final body = _productBody(
      categoryId: categoryId,
      name: name,
      description: description,
      basePrice: basePrice,
      stockQuantity: stockQuantity,
      manualAvailability: manualAvailability,
      imageKey: imageKey,
    );
    final data = await _api.patch('/vendor/products/$productId', body: body);
    return CatalogueProduct.fromJson(_record(data, 'product'));
  }

  Future<CatalogueProduct> setAvailability({
    required String productId,
    required bool available,
  }) async {
    final data = await _api.patch(
      '/vendor/products/$productId/availability',
      body: <String, dynamic>{'available': available},
    );
    return CatalogueProduct.fromJson(_record(data, 'product'));
  }

  Future<CatalogueProduct> updateStock({
    required String productId,
    required int stockQuantity,
  }) async {
    final error = CatalogueValidators.stock(stockQuantity);
    if (error != null) {
      CatalogueValidators.throwIfInvalid(<String, String>{
        'stock_quantity': error,
      });
    }
    final data = await _api.patch(
      '/vendor/products/$productId/stock',
      body: <String, dynamic>{'stock_quantity': stockQuantity},
    );
    return CatalogueProduct.fromJson(_record(data, 'product'));
  }

  Future<CatalogueProduct> softDelete({required String productId}) async {
    final data = await _api.delete('/vendor/products/$productId');
    return CatalogueProduct.fromJson(_record(data, 'product'));
  }

  Future<CatalogueVariantResult> addVariant({
    required String productId,
    required String label,
    required String price,
    required bool active,
  }) async {
    _validateVariant(label: label, price: price);
    final data = await _api.post(
      '/vendor/products/$productId/variants',
      body: <String, dynamic>{
        'label': label.trim(),
        'price': price.trim(),
        'active': active,
      },
    );
    return _variantResult(data);
  }

  Future<CatalogueVariantResult> updateVariant({
    required String productId,
    required String variantId,
    required String label,
    required String price,
    required bool active,
  }) async {
    _validateVariant(label: label, price: price);
    final data = await _api.patch(
      '/vendor/products/$productId/variants/$variantId',
      body: <String, dynamic>{
        'label': label.trim(),
        'price': price.trim(),
        'active': active,
      },
    );
    return _variantResult(data);
  }

  Future<CatalogueVariantResult> disableVariant({
    required String productId,
    required String variantId,
  }) async {
    final data = await _api.delete(
      '/vendor/products/$productId/variants/$variantId',
    );
    return _variantResult(data);
  }

  /// The server alone issues an image key. A 503 (storage not configured) is
  /// surfaced to the caller; no placeholder key is ever produced.
  Future<CatalogueImage> uploadImage({
    required List<int> bytes,
    required String fileName,
  }) async {
    final data = await _api.uploadBytes(
      '/vendor/products/image-upload',
      field: 'image',
      bytes: bytes,
      fileName: fileName,
    );
    return CatalogueImage.fromJson(_record(data, 'image'));
  }

  Map<String, dynamic> _productBody({
    required String categoryId,
    required String name,
    required String description,
    required String basePrice,
    required int stockQuantity,
    required bool manualAvailability,
    required String? imageKey,
  }) {
    final key = imageKey?.trim();
    return <String, dynamic>{
      'category_id': categoryId.trim(),
      'name': name.trim(),
      'description': description.trim(),
      'base_price': basePrice.trim(),
      'stock_quantity': stockQuantity,
      'manual_availability': manualAvailability,
      if (key != null && key.isNotEmpty) 'image_key': key,
    };
  }

  void _validateProduct({
    required String categoryId,
    required String name,
    required String description,
    required String basePrice,
    required int stockQuantity,
  }) {
    final fieldErrors = <String, String>{};
    final categoryError = categoryId.trim().isEmpty ? 'required' : null;
    if (categoryError != null) fieldErrors['category_id'] = categoryError;
    final nameError = CatalogueValidators.name(name);
    if (nameError != null) fieldErrors['name'] = nameError;
    final descriptionError = CatalogueValidators.description(description);
    if (descriptionError != null) fieldErrors['description'] = descriptionError;
    final priceError = CatalogueValidators.price(basePrice);
    if (priceError != null) fieldErrors['base_price'] = priceError;
    final stockError = CatalogueValidators.stock(stockQuantity);
    if (stockError != null) fieldErrors['stock_quantity'] = stockError;
    CatalogueValidators.throwIfInvalid(fieldErrors);
  }

  void _validateVariant({required String label, required String price}) {
    final fieldErrors = <String, String>{};
    final labelError = CatalogueValidators.name(label);
    if (labelError != null) fieldErrors['label'] = labelError;
    final priceError = CatalogueValidators.price(price);
    if (priceError != null) fieldErrors['price'] = priceError;
    CatalogueValidators.throwIfInvalid(fieldErrors);
  }

  List<CatalogueCategory> _categories(Object? data) {
    final raw = data is Map ? data['categories'] : null;
    if (raw is! List) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'malformed category response',
      );
    }
    final categories = <CatalogueCategory>[];
    for (final entry in raw) {
      if (entry is Map) {
        categories.add(
          CatalogueCategory.fromJson(Map<String, dynamic>.from(entry)),
        );
      }
    }
    return List<CatalogueCategory>.unmodifiable(categories);
  }

  List<CatalogueProduct> _products(Object? data) {
    final raw = data is Map ? data['products'] : null;
    if (raw is! List) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'malformed product list response',
      );
    }
    final products = <CatalogueProduct>[];
    for (final entry in raw) {
      if (entry is Map) {
        products.add(
          CatalogueProduct.fromJson(Map<String, dynamic>.from(entry)),
        );
      }
    }
    return List<CatalogueProduct>.unmodifiable(products);
  }

  Map<String, dynamic> _record(Object? data, String key) {
    if (data is! Map || data[key] is! Map) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'malformed catalogue response',
      );
    }
    return Map<String, dynamic>.from(data[key] as Map);
  }

  CatalogueVariantResult _variantResult(Object? data) {
    return (
      variant: CatalogueVariant.fromJson(_record(data, 'variant')),
      product: CatalogueProduct.fromJson(_record(data, 'product')),
    );
  }
}

final catalogueRepositoryProvider = Provider<CatalogueRepository>((ref) {
  return CatalogueRepository(ref.watch(apiClientProvider));
});
