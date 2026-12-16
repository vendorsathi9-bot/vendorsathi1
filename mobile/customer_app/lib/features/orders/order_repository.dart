import 'package:customer_app/core/network/api_client.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:customer_app/features/orders/order_models.dart';

abstract class OrderRepository {
  Future<Order> createOrder({
    required List<CartItem> items,
    required String fulfilmentType,
    required String paymentMethod,
    required String idempotencyKey,
  });

  Future<OrderList> listOrders({String? cursor});
  Future<OrderDetail> getOrder(String id);
  Future<void> cancelOrder(String id);
  Future<OrderPayment> getPayment(String orderId);
  Future<RazorpayCheckout> createRazorpayPayment(String orderId);
  Future<OrderPayment> verifyRazorpayPayment({
    required String providerOrderId,
    required String providerPaymentId,
    required String signature,
  });
}

class OrderRepositoryImpl implements OrderRepository {
  final ApiClient _api;

  OrderRepositoryImpl(this._api);

  @override
  Future<Order> createOrder({
    required List<CartItem> items,
    required String fulfilmentType,
    required String paymentMethod,
    required String idempotencyKey,
  }) async {
    final response = await _api.post(
      '/orders',
      body: {
        'items': items.map((item) => item.toJson()).toList(),
        'fulfilment_type': fulfilmentType,
        'payment_method': paymentMethod,
      },
      headers: {'Idempotency-Key': idempotencyKey},
    );
    final data = response as Map<String, dynamic>;
    return Order.fromJson(data['order'] as Map<String, dynamic>);
  }

  @override
  Future<OrderList> listOrders({String? cursor}) async {
    final query = cursor == null || cursor.isEmpty
        ? ''
        : '?cursor=${Uri.encodeQueryComponent(cursor)}';
    final response = await _api.get('/orders$query');
    return OrderList.fromJson(response as Map<String, dynamic>);
  }

  @override
  Future<OrderDetail> getOrder(String id) async {
    final response = await _api.get('/orders/$id');
    return OrderDetail.fromJson(response as Map<String, dynamic>);
  }

  @override
  Future<void> cancelOrder(String id) async {
    await _api.post('/orders/$id/cancel', body: const {});
  }

  @override
  Future<OrderPayment> getPayment(String orderId) async {
    final response = await _api.get('/orders/$orderId/payment');
    final data = response as Map<String, dynamic>;
    return OrderPayment.fromJson(data['payment'] as Map<String, dynamic>);
  }

  @override
  Future<RazorpayCheckout> createRazorpayPayment(String orderId) async {
    final response = await _api.post(
      '/orders/$orderId/payments/razorpay',
      body: const {},
    );
    final data = response as Map<String, dynamic>;
    return RazorpayCheckout.fromJson(data['payment'] as Map<String, dynamic>);
  }

  @override
  Future<OrderPayment> verifyRazorpayPayment({
    required String providerOrderId,
    required String providerPaymentId,
    required String signature,
  }) async {
    final response = await _api.post(
      '/payments/razorpay/verify',
      body: {
        'provider_order_id': providerOrderId,
        'provider_payment_id': providerPaymentId,
        'signature': signature,
      },
    );
    final data = response as Map<String, dynamic>;
    return OrderPayment.fromJson(data['payment'] as Map<String, dynamic>);
  }
}
