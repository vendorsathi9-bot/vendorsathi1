class OrderItem {
  final String id;
  final String productId;
  final String? variantId;
  final String productName;
  final String? variantLabel;
  final String unitPrice;
  final int quantity;
  final String lineTotal;

  const OrderItem({
    required this.id,
    required this.productId,
    this.variantId,
    required this.productName,
    this.variantLabel,
    required this.unitPrice,
    required this.quantity,
    required this.lineTotal,
  });

  factory OrderItem.fromJson(Map<String, dynamic> json) {
    return OrderItem(
      id: json['id'] as String,
      productId: json['product_id'] as String,
      variantId: json['variant_id'] as String?,
      productName: json['product_name_snapshot'] as String,
      variantLabel: json['variant_label_snapshot'] as String?,
      unitPrice: json['unit_price_snapshot'] as String,
      quantity: (json['quantity'] as num).toInt(),
      lineTotal: json['line_total'] as String,
    );
  }

  String get displayLabel {
    if (variantLabel != null && variantLabel!.isNotEmpty) {
      return '$productName ($variantLabel)';
    }
    return productName;
  }
}

class Order {
  final String id;
  final String orderNumber;
  final String vendorId;
  final String fulfilmentType;
  final String orderStatus;
  final String paymentMethod;
  final String paymentStatus;
  final String subtotal;
  final String deliveryFee;
  final String pickupFee;
  final String total;
  final String currency;
  final DateTime? vendorResponseExpiresAt;
  final DateTime? paymentExpiresAt;
  final String? cancellationReason;
  final DateTime createdAt;
  final DateTime updatedAt;

  const Order({
    required this.id,
    required this.orderNumber,
    required this.vendorId,
    required this.fulfilmentType,
    required this.orderStatus,
    required this.paymentMethod,
    required this.paymentStatus,
    required this.subtotal,
    required this.deliveryFee,
    required this.pickupFee,
    required this.total,
    required this.currency,
    this.vendorResponseExpiresAt,
    this.paymentExpiresAt,
    this.cancellationReason,
    required this.createdAt,
    required this.updatedAt,
  });

  factory Order.fromJson(Map<String, dynamic> json) {
    DateTime? parse(String? value) =>
        value == null ? null : DateTime.tryParse(value);
    return Order(
      id: json['id'] as String,
      orderNumber: json['order_number'] as String,
      vendorId: json['vendor_id'] as String,
      fulfilmentType: json['fulfilment_type'] as String,
      orderStatus: json['order_status'] as String,
      paymentMethod: json['payment_method'] as String,
      paymentStatus: json['payment_status'] as String,
      subtotal: json['subtotal'] as String,
      deliveryFee: json['delivery_fee'] as String,
      pickupFee: json['pickup_fee'] as String,
      total: json['total'] as String,
      currency: json['currency'] as String,
      vendorResponseExpiresAt: parse(
        json['vendor_response_expires_at'] as String?,
      ),
      paymentExpiresAt: parse(json['payment_expires_at'] as String?),
      cancellationReason: json['cancellation_reason'] as String?,
      createdAt: DateTime.parse(json['created_at'] as String),
      updatedAt: DateTime.parse(json['updated_at'] as String),
    );
  }

  bool get isTerminal => const {
    'delivered',
    'cancelled',
    'rejected',
    'timed_out',
    'failed',
  }.contains(orderStatus);

  bool get canCancel =>
      const {'placed', 'accepted', 'preparing'}.contains(orderStatus);

  bool get canPayUpi =>
      paymentMethod == 'upi' && paymentStatus == 'pending' && !isTerminal;

  String get paymentLabel {
    switch (paymentStatus) {
      case 'paid':
        return 'Paid';
      case 'failed':
        return 'Payment failed';
      case 'expired':
        return 'Payment expired';
      case 'pending':
        return 'Payment pending';
      default:
        return 'Cash on delivery';
    }
  }
}

class OrderDetail {
  final Order order;
  final List<OrderItem> items;

  const OrderDetail({required this.order, required this.items});

  factory OrderDetail.fromJson(Map<String, dynamic> json) {
    final rawItems = json['items'] as List<dynamic>? ?? const [];
    return OrderDetail(
      order: Order.fromJson(json['order'] as Map<String, dynamic>),
      items: rawItems
          .map((item) => OrderItem.fromJson(item as Map<String, dynamic>))
          .toList(),
    );
  }
}

class OrderList {
  final List<Order> orders;
  final String? cursor;

  const OrderList({required this.orders, this.cursor});

  factory OrderList.fromJson(Map<String, dynamic> json) {
    final raw = json['orders'] as List<dynamic>? ?? const [];
    final cursor = json['cursor'] as String?;
    return OrderList(
      orders: raw
          .map((o) => Order.fromJson(o as Map<String, dynamic>))
          .toList(),
      cursor: cursor != null && cursor.isNotEmpty ? cursor : null,
    );
  }
}

class OrderPayment {
  final String id;
  final String orderId;
  final String method;
  final String? provider;
  final String? providerOrderReference;
  final String? providerPaymentReference;
  final bool providerSignatureVerified;
  final String amount;
  final String currency;
  final String status;
  final DateTime? verifiedAt;
  final DateTime? expiresAt;

  const OrderPayment({
    required this.id,
    required this.orderId,
    required this.method,
    this.provider,
    this.providerOrderReference,
    this.providerPaymentReference,
    required this.providerSignatureVerified,
    required this.amount,
    required this.currency,
    required this.status,
    this.verifiedAt,
    this.expiresAt,
  });

  factory OrderPayment.fromJson(Map<String, dynamic> json) {
    return OrderPayment(
      id: json['id'] as String,
      orderId: json['order_id'] as String,
      method: json['method'] as String,
      provider: json['provider'] as String?,
      providerOrderReference: json['provider_order_reference'] as String?,
      providerPaymentReference: json['provider_payment_reference'] as String?,
      providerSignatureVerified:
          json['provider_signature_verified'] as bool? ?? false,
      amount: json['amount'] as String,
      currency: json['currency'] as String,
      status: json['status'] as String,
      verifiedAt: json['verified_at'] == null
          ? null
          : DateTime.tryParse(json['verified_at'] as String),
      expiresAt: json['expires_at'] == null
          ? null
          : DateTime.tryParse(json['expires_at'] as String),
    );
  }
}

class RazorpayCheckout {
  final String paymentId;
  final String provider;
  final String providerOrderId;
  final String amount;
  final String currency;
  final String status;
  final String expiresAt;
  final String checkoutKeyId;

  const RazorpayCheckout({
    required this.paymentId,
    required this.provider,
    required this.providerOrderId,
    required this.amount,
    required this.currency,
    required this.status,
    required this.expiresAt,
    required this.checkoutKeyId,
  });

  factory RazorpayCheckout.fromJson(Map<String, dynamic> json) {
    return RazorpayCheckout(
      paymentId: json['payment_id'] as String,
      provider: json['provider'] as String,
      providerOrderId: json['provider_order_id'] as String,
      amount: json['amount'] as String,
      currency: json['currency'] as String,
      status: json['status'] as String,
      expiresAt: json['expires_at'] as String,
      checkoutKeyId: json['checkout_key_id'] as String,
    );
  }
}
