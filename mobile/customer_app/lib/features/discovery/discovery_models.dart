class DiscoveryVendor {
  final String id;
  final String businessName;
  final String ownerName;
  final String businessAddress;
  final double latitude;
  final double longitude;
  final bool deliveryEnabled;
  final bool pickupEnabled;
  final String onlineStatus;
  final bool canAcceptNewOrders;
  final double? distanceKm;
  final DateTime createdAt;
  final DateTime updatedAt;

  DiscoveryVendor({
    required this.id,
    required this.businessName,
    required this.ownerName,
    required this.businessAddress,
    required this.latitude,
    required this.longitude,
    required this.deliveryEnabled,
    required this.pickupEnabled,
    required this.onlineStatus,
    required this.canAcceptNewOrders,
    this.distanceKm,
    required this.createdAt,
    required this.updatedAt,
  });

  factory DiscoveryVendor.fromJson(Map<String, dynamic> json) {
    return DiscoveryVendor(
      id: json['id'] as String,
      businessName: json['business_name'] as String,
      ownerName: json['owner_name'] as String,
      businessAddress: json['business_address'] as String,
      latitude: (json['latitude'] as num).toDouble(),
      longitude: (json['longitude'] as num).toDouble(),
      deliveryEnabled: json['delivery_enabled'] as bool,
      pickupEnabled: json['pickup_enabled'] as bool,
      onlineStatus: json['online_status'] as String,
      canAcceptNewOrders: json['can_accept_new_orders'] as bool,
      distanceKm: (json['distance_km'] as num?)?.toDouble(),
      createdAt: DateTime.parse(json['created_at'] as String),
      updatedAt: DateTime.parse(json['updated_at'] as String),
    );
  }

  String get statusLabel {
    if (!canAcceptNewOrders) return 'Offline';
    return onlineStatus == 'online' ? 'Online' : 'Offline';
  }

  bool get isOpenForOrders => canAcceptNewOrders;
}

class DiscoveryProduct {
  final String id;
  final String vendorId;
  final String vendorName;
  final String categoryId;
  final String categoryName;
  final String name;
  final String? description;
  final String basePrice;
  final int stockQuantity;
  final int availableQuantity;
  final bool manualAvailability;
  final String? imageKey;
  final String? imageUrl;
  final bool orderable;
  final List<VariantSnapshot> variants;
  final DateTime createdAt;
  final DateTime updatedAt;

  DiscoveryProduct({
    required this.id,
    required this.vendorId,
    required this.vendorName,
    required this.categoryId,
    required this.categoryName,
    required this.name,
    this.description,
    required this.basePrice,
    required this.stockQuantity,
    required this.availableQuantity,
    required this.manualAvailability,
    this.imageKey,
    this.imageUrl,
    required this.orderable,
    required this.variants,
    required this.createdAt,
    required this.updatedAt,
  });

  factory DiscoveryProduct.fromJson(Map<String, dynamic> json) {
    final variantsJson = json['variants'] as List<dynamic>? ?? [];
    return DiscoveryProduct(
      id: json['id'] as String,
      vendorId: json['vendor_id'] as String,
      vendorName: json['vendor_name'] as String,
      categoryId: json['category_id'] as String,
      categoryName: json['category_name'] as String,
      name: json['name'] as String,
      description: json['description'] as String?,
      basePrice: json['base_price'] as String,
      stockQuantity: json['stock_quantity'] as int,
      availableQuantity: json['available_quantity'] as int,
      manualAvailability: json['manual_availability'] as bool,
      imageKey: json['image_key'] as String?,
      imageUrl: json['image_url'] as String?,
      orderable: json['orderable'] as bool,
      variants: variantsJson
          .map((v) => VariantSnapshot.fromJson(v as Map<String, dynamic>))
          .toList(),
      createdAt: DateTime.parse(json['created_at'] as String),
      updatedAt: DateTime.parse(json['updated_at'] as String),
    );
  }

  String get displayPrice {
    if (variants.isNotEmpty) {
      final prices = variants
          .where((v) => v.active)
          .map((v) => double.parse(v.price))
          .toList();
      if (prices.isNotEmpty) {
        prices.sort();
        if (prices.first == prices.last) {
          return '₹${prices.first.toStringAsFixed(2)}';
        }
        return '₹${prices.first.toStringAsFixed(2)} - ₹${prices.last.toStringAsFixed(2)}';
      }
    }
    return '₹${double.parse(basePrice).toStringAsFixed(2)}';
  }
}

class VariantSnapshot {
  final String id;
  final String label;
  final String price;
  final bool active;
  final int sortOrder;

  VariantSnapshot({
    required this.id,
    required this.label,
    required this.price,
    required this.active,
    required this.sortOrder,
  });

  factory VariantSnapshot.fromJson(Map<String, dynamic> json) {
    return VariantSnapshot(
      id: json['id'] as String,
      label: json['label'] as String,
      price: json['price'] as String,
      active: json['active'] as bool,
      sortOrder: json['sort_order'] as int,
    );
  }
}

class DiscoveryVendorParams {
  final String query;
  final String? customerPincode;
  final String? categoryId;
  final String? fulfilmentType;
  final int limit;
  final String? cursor;

  DiscoveryVendorParams({
    this.query = '',
    this.customerPincode,
    this.categoryId,
    this.fulfilmentType,
    this.limit = 20,
    this.cursor,
  });

  Map<String, String> toQueryParams() {
    final params = <String, String>{};
    if (query.isNotEmpty) params['q'] = query;
    if (customerPincode != null) params['customer_pincode'] = customerPincode!;
    if (categoryId != null) params['category_id'] = categoryId!;
    if (fulfilmentType != null) params['fulfilment_type'] = fulfilmentType!;
    params['limit'] = limit.toString();
    if (cursor != null) params['cursor'] = cursor!;
    return params;
  }
}

class DiscoveryProductParams {
  final String query;
  final String? categoryId;
  final String? customerPincode;
  final int limit;
  final String? cursor;

  DiscoveryProductParams({
    this.query = '',
    this.categoryId,
    this.customerPincode,
    this.limit = 20,
    this.cursor,
  });

  Map<String, String> toQueryParams() {
    final params = <String, String>{};
    if (query.isNotEmpty) params['q'] = query;
    if (categoryId != null) params['category_id'] = categoryId!;
    if (customerPincode != null) params['customer_pincode'] = customerPincode!;
    params['limit'] = limit.toString();
    if (cursor != null) params['cursor'] = cursor!;
    return params;
  }
}
