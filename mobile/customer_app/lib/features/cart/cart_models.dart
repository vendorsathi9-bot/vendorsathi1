class CartItem {
  final String productId;
  final String? variantId;
  final int quantity;

  CartItem({required this.productId, this.variantId, required this.quantity});

  Map<String, dynamic> toJson() {
    return {
      'product_id': productId,
      'variant_id': variantId,
      'quantity': quantity,
    };
  }
}

class CartItemSnapshot {
  final String productId;
  final String? variantId;
  final String productName;
  final String? variantLabel;
  final int quantity;
  final String unitPrice;
  final String subtotal;
  final bool available;

  CartItemSnapshot({
    required this.productId,
    this.variantId,
    required this.productName,
    this.variantLabel,
    required this.quantity,
    required this.unitPrice,
    required this.subtotal,
    required this.available,
  });

  factory CartItemSnapshot.fromJson(Map<String, dynamic> json) {
    return CartItemSnapshot(
      productId: json['product_id'] as String,
      variantId: json['variant_id'] as String?,
      productName: json['product_name'] as String,
      variantLabel: json['variant_label'] as String?,
      quantity: json['quantity'] as int,
      unitPrice: json['unit_price'] as String,
      subtotal: json['subtotal'] as String,
      available: json['available'] as bool,
    );
  }

  String get displayLabel {
    if (variantLabel != null && variantLabel!.isNotEmpty) {
      return '$productName ($variantLabel)';
    }
    return productName;
  }
}

class CartValidateResponse {
  final bool valid;
  final String? vendorId;
  final List<CartItemSnapshot> items;
  final String? error;

  CartValidateResponse({
    required this.valid,
    this.vendorId,
    required this.items,
    this.error,
  });

  factory CartValidateResponse.fromJson(Map<String, dynamic> json) {
    final itemsJson = json['items'] as List<dynamic>? ?? [];
    return CartValidateResponse(
      valid: json['valid'] as bool,
      vendorId: json['vendor_id'] as String?,
      items: itemsJson
          .map((i) => CartItemSnapshot.fromJson(i as Map<String, dynamic>))
          .toList(),
      error: json['error'] as String?,
    );
  }

  bool get allAvailable => items.every((item) => item.available);
}

class CartQuoteResponse {
  final bool valid;
  final String? vendorId;
  final List<CartItemSnapshot> items;
  final String subtotal;
  final String deliveryFee;
  final String pickupFee;
  final String total;
  final String currency;
  final String quoteExpiry;
  final String? error;

  CartQuoteResponse({
    required this.valid,
    this.vendorId,
    required this.items,
    required this.subtotal,
    required this.deliveryFee,
    required this.pickupFee,
    required this.total,
    required this.currency,
    required this.quoteExpiry,
    this.error,
  });

  factory CartQuoteResponse.fromJson(Map<String, dynamic> json) {
    final itemsJson = json['items'] as List<dynamic>? ?? [];
    return CartQuoteResponse(
      valid: json['valid'] as bool,
      vendorId: json['vendor_id'] as String?,
      items: itemsJson
          .map((i) => CartItemSnapshot.fromJson(i as Map<String, dynamic>))
          .toList(),
      subtotal: json['subtotal'] as String,
      deliveryFee: json['delivery_fee'] as String,
      pickupFee: json['pickup_fee'] as String,
      total: json['total'] as String,
      currency: json['currency'] as String,
      quoteExpiry: json['quote_expiry'] as String,
      error: json['error'] as String?,
    );
  }

  DateTime? get expiryDateTime {
    try {
      return DateTime.parse(quoteExpiry);
    } catch (_) {
      return null;
    }
  }

  bool get isExpired {
    final expiry = expiryDateTime;
    if (expiry == null) return false;
    return DateTime.now().isAfter(expiry);
  }
}
