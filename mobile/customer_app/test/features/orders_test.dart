import 'package:customer_app/core/network/api_client.dart';
import 'package:customer_app/core/network/api_exception.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:customer_app/features/orders/order_models.dart';
import 'package:customer_app/features/orders/order_providers.dart';
import 'package:customer_app/features/orders/order_repository.dart';
import 'package:customer_app/features/orders/orders_screen.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

Map<String, dynamic> _order({
  String id = 'order-1',
  String orderNumber = 'ORD-1001',
  String status = 'accepted',
}) {
  return <String, dynamic>{
    'id': id,
    'order_number': orderNumber,
    'customer_user_id': 'u-1',
    'vendor_id': 'v-1',
    'fulfilment_type': 'pickup',
    'order_status': status,
    'payment_method': 'cash',
    'payment_status': 'not_needed',
    'subtotal': '100.00',
    'delivery_fee': '0.00',
    'pickup_fee': '0.00',
    'commission_basis_snapshot': 'subtotal',
    'commission_rate_snapshot': 0.05,
    'commission_amount': '5.00',
    'total': '100.00',
    'currency': 'INR',
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
  };
}

Order _orderModel({String status = 'accepted'}) =>
    Order.fromJson(_order(status: status));

class _FakeOrderRepository implements OrderRepository {
  int listCalls = 0;
  int detailCalls = 0;

  @override
  Future<OrderList> listOrders({String? cursor}) async {
    listCalls++;
    return OrderList(orders: [_orderModel()]);
  }

  @override
  Future<OrderDetail> getOrder(String id) async {
    detailCalls++;
    return OrderDetail(
      order: _orderModel(),
      items: const [
        OrderItem(
          id: 'item-1',
          productId: 'p-1',
          productName: 'Rice',
          unitPrice: '50.00',
          quantity: 2,
          lineTotal: '100.00',
        ),
      ],
    );
  }

  @override
  Future<Order> createOrder({
    required List<CartItem> items,
    required String fulfilmentType,
    required String paymentMethod,
    required String idempotencyKey,
  }) async => _orderModel();

  @override
  Future<void> cancelOrder(String id) async {}

  @override
  Future<OrderPayment> getPayment(String orderId) async {
    throw const ApiException(kind: ApiFailureKind.server, message: 'none');
  }

  @override
  Future<RazorpayCheckout> createRazorpayPayment(String orderId) async {
    throw const ApiException(kind: ApiFailureKind.server, message: 'none');
  }

  @override
  Future<OrderPayment> verifyRazorpayPayment({
    required String providerOrderId,
    required String providerPaymentId,
    required String signature,
  }) async {
    throw const ApiException(kind: ApiFailureKind.server, message: 'none');
  }
}

Widget _screen(OrderRepository repository) {
  return ProviderScope(
    overrides: [
      ...testOverrides(
        client: MockClient((_) async => jsonResponse(<String, dynamic>{}, 500)),
        tokens: FakeTokenStore()..token = 'token',
        preferences: FakePreferencesStore()..locale = const Locale('en'),
      ),
      orderRepositoryProvider.overrideWithValue(repository),
    ],
    child: const MaterialApp(
      locale: Locale('en'),
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      home: Scaffold(body: OrdersScreen()),
    ),
  );
}

void main() {
  test('repository parses the order list envelope', () async {
    final client = MockClient((request) async {
      expect(request.headers['Authorization'], 'Bearer token');
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'orders': [_order()],
          'cursor': '',
        },
        'meta': <String, dynamic>{},
      }, 200);
    });
    final repository = OrderRepositoryImpl(
      ApiClient(client, FakeTokenStore()..token = 'token'),
    );
    final page = await repository.listOrders();
    expect(page.orders, hasLength(1));
    expect(page.orders.single.orderNumber, 'ORD-1001');
    expect(page.orders.single.orderStatus, 'accepted');
    expect(page.cursor, isNull);
  });

  testWidgets('lists real orders and opens order detail with items', (
    tester,
  ) async {
    final repository = _FakeOrderRepository();

    await tester.pumpWidget(_screen(repository));
    await tester.pumpAndSettle();

    expect(find.text('Order ORD-1001'), findsOneWidget);
    expect(find.text('Confirmed'), findsOneWidget);
    expect(repository.listCalls, 1);

    await tester.tap(find.text('Order ORD-1001'));
    await tester.pumpAndSettle();

    expect(find.text('Rice'), findsOneWidget);
    expect(find.text('₹100.00'), findsWidgets);
    expect(find.textContaining('Cash on delivery'), findsOneWidget);
    expect(repository.detailCalls, 1);
  });
}
