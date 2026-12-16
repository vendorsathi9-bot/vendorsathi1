class VendorOrderItem {
  final String id;
  final String productName;
  final String? variantLabel;
  final String unitPrice;
  final int quantity;
  final String lineTotal;

  const VendorOrderItem({
    required this.id,
    required this.productName,
    this.variantLabel,
    required this.unitPrice,
    required this.quantity,
    required this.lineTotal,
  });

  factory VendorOrderItem.fromJson(Map<String, dynamic> json) {
    return VendorOrderItem(
      id: json['id'] as String,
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

class VendorOrder {
  final String id;
  final String orderNumber;
  final String customerUserId;
  final String fulfilmentType;
  final String orderStatus;
  final String paymentMethod;
  final String paymentStatus;
  final String subtotal;
  final String deliveryFee;
  final String pickupFee;
  final String total;
  final String currency;
  final String? cancellationReason;
  final DateTime createdAt;
  final DateTime updatedAt;

  const VendorOrder({
    required this.id,
    required this.orderNumber,
    required this.customerUserId,
    required this.fulfilmentType,
    required this.orderStatus,
    required this.paymentMethod,
    required this.paymentStatus,
    required this.subtotal,
    required this.deliveryFee,
    required this.pickupFee,
    required this.total,
    required this.currency,
    this.cancellationReason,
    required this.createdAt,
    required this.updatedAt,
  });

  factory VendorOrder.fromJson(Map<String, dynamic> json) {
    return VendorOrder(
      id: json['id'] as String,
      orderNumber: json['order_number'] as String,
      customerUserId: json['customer_user_id'] as String,
      fulfilmentType: json['fulfilment_type'] as String,
      orderStatus: json['order_status'] as String,
      paymentMethod: json['payment_method'] as String,
      paymentStatus: json['payment_status'] as String,
      subtotal: json['subtotal'] as String,
      deliveryFee: json['delivery_fee'] as String,
      pickupFee: json['pickup_fee'] as String,
      total: json['total'] as String,
      currency: json['currency'] as String,
      cancellationReason: json['cancellation_reason'] as String?,
      createdAt: DateTime.parse(json['created_at'] as String),
      updatedAt: DateTime.parse(json['updated_at'] as String),
    );
  }

  bool get isPlaced => orderStatus == 'placed';
  bool get isAccepted => orderStatus == 'accepted';
  bool get isPreparing => orderStatus == 'preparing';
  bool get isReady => orderStatus == 'ready';
  bool get isTerminal => const {
    'delivered',
    'cancelled',
    'rejected',
    'timed_out',
    'failed',
  }.contains(orderStatus);
  bool get isPickup => fulfilmentType == 'pickup';
  bool get cashCollectable =>
      paymentMethod == 'cash' &&
      paymentStatus != 'paid' &&
      orderStatus == 'delivered';
}

class VendorOrderDetail {
  final VendorOrder order;
  final List<VendorOrderItem> items;

  const VendorOrderDetail({required this.order, required this.items});

  factory VendorOrderDetail.fromJson(Map<String, dynamic> json) {
    final rawItems = json['items'] as List<dynamic>? ?? const [];
    return VendorOrderDetail(
      order: VendorOrder.fromJson(json['order'] as Map<String, dynamic>),
      items: rawItems
          .map((item) => VendorOrderItem.fromJson(item as Map<String, dynamic>))
          .toList(),
    );
  }
}

class VendorOrderList {
  final List<VendorOrder> orders;
  final String? cursor;

  const VendorOrderList({required this.orders, this.cursor});

  factory VendorOrderList.fromJson(Map<String, dynamic> json) {
    final raw = json['orders'] as List<dynamic>? ?? const [];
    final cursor = json['cursor'] as String?;
    return VendorOrderList(
      orders: raw
          .map((o) => VendorOrder.fromJson(o as Map<String, dynamic>))
          .toList(),
      cursor: cursor != null && cursor.isNotEmpty ? cursor : null,
    );
  }
}
