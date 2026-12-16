import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/network/api_exception.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:customer_app/features/orders/idempotency.dart';
import 'package:customer_app/features/orders/order_models.dart';
import 'package:customer_app/features/orders/order_providers.dart';
import 'package:customer_app/features/orders/order_repository.dart';

enum OrdersStatus { initial, loading, loadingMore, loaded, error }

class OrderListState {
  final OrdersStatus status;
  final List<Order> orders;
  final String? cursor;
  final String? errorMessage;

  const OrderListState({
    this.status = OrdersStatus.initial,
    this.orders = const [],
    this.cursor,
    this.errorMessage,
  });

  bool get hasMore => cursor != null;
}

class OrderListController extends Notifier<OrderListState> {
  late final OrderRepository _repository;

  @override
  OrderListState build() {
    _repository = ref.read(orderRepositoryProvider);
    return const OrderListState();
  }

  Future<void> load() async {
    state = const OrderListState(status: OrdersStatus.loading);
    await _fetch();
  }

  Future<void> refresh() async {
    await load();
  }

  Future<void> loadMore() async {
    if (state.status == OrdersStatus.loadingMore || state.cursor == null) {
      return;
    }
    state = OrderListState(
      status: OrdersStatus.loadingMore,
      orders: state.orders,
      cursor: state.cursor,
    );
    await _fetch();
  }

  Future<void> _fetch() async {
    try {
      final page = await _repository.listOrders(cursor: state.cursor);
      state = OrderListState(
        status: OrdersStatus.loaded,
        orders: [...state.orders, ...page.orders],
        cursor: page.cursor,
      );
    } on ApiException catch (error) {
      state = OrderListState(
        status: OrdersStatus.error,
        orders: state.orders,
        errorMessage: error.message,
      );
    } catch (error) {
      state = OrderListState(
        status: OrdersStatus.error,
        orders: state.orders,
        errorMessage: error.toString(),
      );
    }
  }
}

final orderListControllerProvider =
    NotifierProvider<OrderListController, OrderListState>(
      OrderListController.new,
    );

class OrderDetailState {
  final OrdersStatus status;
  final OrderDetail? detail;
  final OrderPayment? payment;
  final String? errorMessage;
  final String? actionMessage;
  final bool busy;

  const OrderDetailState({
    this.status = OrdersStatus.initial,
    this.detail,
    this.payment,
    this.errorMessage,
    this.actionMessage,
    this.busy = false,
  });

  OrderDetailState copyWith({
    OrdersStatus? status,
    OrderDetail? detail,
    OrderPayment? payment,
    String? errorMessage,
    String? actionMessage,
    bool? busy,
    bool clearActionMessage = false,
  }) {
    return OrderDetailState(
      status: status ?? this.status,
      detail: detail ?? this.detail,
      payment: payment ?? this.payment,
      errorMessage: errorMessage,
      actionMessage: clearActionMessage
          ? null
          : (actionMessage ?? this.actionMessage),
      busy: busy ?? this.busy,
    );
  }
}

class OrderDetailController extends Notifier<OrderDetailState> {
  late final OrderRepository _repository;
  String? _orderID;

  @override
  OrderDetailState build() {
    _repository = ref.read(orderRepositoryProvider);
    return const OrderDetailState();
  }

  Future<void> load(String orderID) async {
    _orderID = orderID;
    state = state.copyWith(status: OrdersStatus.loading, errorMessage: null);
    try {
      final detail = await _repository.getOrder(orderID);
      state = state.copyWith(status: OrdersStatus.loaded, detail: detail);
    } on ApiException catch (error) {
      state = state.copyWith(
        status: OrdersStatus.error,
        errorMessage: error.message,
      );
    } catch (error) {
      state = state.copyWith(
        status: OrdersStatus.error,
        errorMessage: error.toString(),
      );
    }
  }

  Future<bool> cancel() async {
    final id = _orderID;
    if (id == null) return false;
    state = state.copyWith(busy: true, clearActionMessage: true);
    try {
      await _repository.cancelOrder(id);
      await load(id);
      state = state.copyWith(busy: false, actionMessage: 'Order cancelled.');
      return true;
    } on ApiException catch (error) {
      state = state.copyWith(busy: false, errorMessage: error.message);
      return false;
    } catch (error) {
      state = state.copyWith(busy: false, errorMessage: error.toString());
      return false;
    }
  }

  Future<RazorpayCheckout?> startUpiPayment() async {
    final id = _orderID;
    if (id == null) return null;
    state = state.copyWith(busy: true, clearActionMessage: true);
    try {
      final checkout = await _repository.createRazorpayPayment(id);
      state = state.copyWith(busy: false);
      return checkout;
    } on ApiException catch (error) {
      state = state.copyWith(busy: false, errorMessage: error.message);
      return null;
    } catch (error) {
      state = state.copyWith(busy: false, errorMessage: error.toString());
      return null;
    }
  }

  Future<void> refreshPayment() async {
    final id = _orderID;
    if (id == null) return;
    try {
      final payment = await _repository.getPayment(id);
      state = state.copyWith(payment: payment);
    } on ApiException catch (error) {
      if (error.statusCode != 404) {
        state = state.copyWith(errorMessage: error.message);
      }
    }
  }
}

final orderDetailControllerProvider =
    NotifierProvider<OrderDetailController, OrderDetailState>(
      OrderDetailController.new,
    );

class CheckoutState {
  final bool placing;
  final String? errorMessage;
  final Order? placedOrder;

  const CheckoutState({
    this.placing = false,
    this.errorMessage,
    this.placedOrder,
  });

  CheckoutState copyWith({
    bool? placing,
    String? errorMessage,
    Order? placedOrder,
  }) {
    return CheckoutState(
      placing: placing ?? this.placing,
      errorMessage: errorMessage,
      placedOrder: placedOrder ?? this.placedOrder,
    );
  }
}

class CheckoutController extends Notifier<CheckoutState> {
  late final OrderRepository _repository;

  @override
  CheckoutState build() {
    _repository = ref.read(orderRepositoryProvider);
    return const CheckoutState();
  }

  Future<Order?> placeOrder({
    required List<CartItem> items,
    required String fulfilmentType,
    required String paymentMethod,
  }) async {
    state = const CheckoutState(placing: true);
    try {
      final order = await _repository.createOrder(
        items: items,
        fulfilmentType: fulfilmentType,
        paymentMethod: paymentMethod,
        idempotencyKey: newIdempotencyKey('checkout'),
      );
      state = CheckoutState(placedOrder: order);
      return order;
    } on ApiException catch (error) {
      state = CheckoutState(errorMessage: error.message);
      return null;
    } catch (error) {
      state = CheckoutState(errorMessage: error.toString());
      return null;
    }
  }

  void reset() => state = const CheckoutState();
}

final checkoutControllerProvider =
    NotifierProvider<CheckoutController, CheckoutState>(CheckoutController.new);
