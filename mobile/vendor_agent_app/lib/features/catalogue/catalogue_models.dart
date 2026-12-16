// Server-issued catalogue records. Prices stay as the fixed-point INR strings
// supplied by the API; this app never reformats or fabricates money values.

class CatalogueCategory {
  const CatalogueCategory({
    required this.id,
    required this.name,
    required this.slug,
    required this.description,
    required this.active,
    required this.sortOrder,
  });

  factory CatalogueCategory.fromJson(Map<String, dynamic> json) {
    return CatalogueCategory(
      id: json['id']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      slug: json['slug']?.toString() ?? '',
      description: json['description']?.toString(),
      active: json['active'] == true,
      sortOrder: json['sort_order'] is int
          ? json['sort_order'] as int
          : int.tryParse(json['sort_order']?.toString() ?? '') ?? 0,
    );
  }

  final String id;
  final String name;
  final String slug;
  final String? description;
  final bool active;
  final int sortOrder;
}

class CatalogueVariant {
  const CatalogueVariant({
    required this.id,
    required this.productId,
    required this.label,
    required this.price,
    required this.active,
    required this.sortOrder,
    required this.createdAt,
    required this.updatedAt,
  });

  factory CatalogueVariant.fromJson(Map<String, dynamic> json) {
    return CatalogueVariant(
      id: json['id']?.toString() ?? '',
      productId: json['product_id']?.toString() ?? '',
      label: json['label']?.toString() ?? '',
      price: json['price']?.toString() ?? '',
      active: json['active'] == true,
      sortOrder: json['sort_order'] is int
          ? json['sort_order'] as int
          : int.tryParse(json['sort_order']?.toString() ?? '') ?? 0,
      createdAt: json['created_at']?.toString() ?? '',
      updatedAt: json['updated_at']?.toString() ?? '',
    );
  }

  final String id;
  final String productId;
  final String label;
  final String price;
  final bool active;
  final int sortOrder;
  final String createdAt;
  final String updatedAt;
}

class CatalogueProduct {
  const CatalogueProduct({
    required this.id,
    required this.vendorId,
    required this.categoryId,
    required this.name,
    required this.description,
    required this.basePrice,
    required this.stockQuantity,
    required this.reservedQuantity,
    required this.availableQuantity,
    required this.manualAvailability,
    required this.imageKey,
    required this.imageUrl,
    required this.softDeletedAt,
    required this.orderable,
    required this.createdAt,
    required this.updatedAt,
    required this.variants,
  });

  factory CatalogueProduct.fromJson(Map<String, dynamic> json) {
    final rawVariants = json['variants'];
    final variants = <CatalogueVariant>[];
    if (rawVariants is List) {
      for (final entry in rawVariants) {
        if (entry is Map) {
          variants.add(
            CatalogueVariant.fromJson(Map<String, dynamic>.from(entry)),
          );
        }
      }
    }
    return CatalogueProduct(
      id: json['id']?.toString() ?? '',
      vendorId: json['vendor_id']?.toString() ?? '',
      categoryId: json['category_id']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      description: json['description']?.toString() ?? '',
      basePrice: json['base_price']?.toString() ?? '',
      stockQuantity: _intValue(json['stock_quantity']),
      reservedQuantity: _intValue(json['reserved_quantity']),
      availableQuantity: _intValue(json['available_quantity']),
      manualAvailability: json['manual_availability'] == true,
      imageKey: json['image_key']?.toString(),
      imageUrl: json['image_url']?.toString(),
      softDeletedAt: json['soft_deleted_at']?.toString(),
      orderable: json['orderable'] == true,
      createdAt: json['created_at']?.toString() ?? '',
      updatedAt: json['updated_at']?.toString() ?? '',
      variants: List<CatalogueVariant>.unmodifiable(variants),
    );
  }

  static int _intValue(Object? value) =>
      value is int ? value : int.tryParse(value?.toString() ?? '') ?? 0;

  final String id;
  final String vendorId;
  final String categoryId;
  final String name;
  final String description;
  final String basePrice;
  final int stockQuantity;
  final int reservedQuantity;
  final int availableQuantity;
  final bool manualAvailability;
  final String? imageKey;

  /// Server-derived public delivery URL. Null when storage is unconfigured or
  /// the key is not a recognised public product object.
  final String? imageUrl;
  final String? softDeletedAt;
  final bool orderable;
  final String createdAt;
  final String updatedAt;
  final List<CatalogueVariant> variants;

  /// The server's soft-delete marker is authoritative; nothing is removed
  /// locally just because a delete request succeeded.
  bool get isSoftDeleted => softDeletedAt != null;
}

class CatalogueImage {
  const CatalogueImage({
    required this.objectKey,
    required this.contentType,
    required this.byteSize,
  });

  factory CatalogueImage.fromJson(Map<String, dynamic> json) {
    return CatalogueImage(
      objectKey: json['object_key']?.toString() ?? '',
      contentType: json['content_type']?.toString() ?? '',
      byteSize: json['byte_size'] is int
          ? json['byte_size'] as int
          : int.tryParse(json['byte_size']?.toString() ?? '') ?? 0,
    );
  }

  final String objectKey;
  final String contentType;
  final int byteSize;
}
