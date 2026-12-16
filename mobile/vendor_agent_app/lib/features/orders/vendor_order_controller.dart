import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_models.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_providers.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_repository.dart';

enum OrdersStatus { initial, loading, loadingMore, loaded, error }

class OrderInboxState {
  final OrdersStatus status;
  final List<VendorOrder> orders;
  final String? filter;
  final String? cursor;
  final String? errorMessage;

  const OrderInboxState({
    this.status = OrdersStatus.initial,
    this.orders = const [],
    this.filter,
    this.cursor,
    this.errorMessage,
  });

  bool get hasMore => cursor != null;
}

class OrderInboxController extends Notifier<OrderInboxState> {
  late final VendorOrderRepository _repository;

  @override
  OrderInboxState build() {
    _repository = ref.read(vendorOrderRepositoryProvider);
    return const OrderInboxState();
  }

  Future<void> load() async {
    state = OrderInboxState(status: OrdersStatus.loading, filter: state.filter);
    await _fetch();
  }

  Future<void> setFilter(String? filter) async {
    state = OrderInboxState(status: OrdersStatus.loading, filter: filter);
    await _fetch();
  }

  Future<void> refresh() async {
    state = OrderInboxState(status: OrdersStatus.loading, filter: state.filter);
    await _fetch();
  }

  Future<void> loadMore() async {
    if (state.status == OrdersStatus.loadingMore || state.cursor == null) {
      return;
    }
    state = OrderInboxState(
      status: OrdersStatus.loadingMore,
      orders: state.orders,
      filter: state.filter,
      cursor: state.cursor,
    );
    await _fetch();
  }

  Future<void> _fetch() async {
    try {
      final page = await _repository.listOrders(
        status: state.filter,
        cursor: state.cursor,
      );
      state = OrderInboxState(
        status: OrdersStatus.loaded,
        orders: [...state.orders, ...page.orders],
        filter: state.filter,
        cursor: page.cursor,
      );
    } on ApiException catch (error) {
      state = OrderInboxState(
        status: OrdersStatus.error,
        orders: state.orders,
        filter: state.filter,
        errorMessage: error.message,
      );
    } catch (error) {
      state = OrderInboxState(
        status: OrdersStatus.error,
        orders: state.orders,
        filter: state.filter,
        errorMessage: error.toString(),
      );
    }
  }
}

final orderInboxControllerProvider =
    NotifierProvider<OrderInboxController, OrderInboxState>(
      OrderInboxController.new,
    );

class OrderDetailState {
  final OrdersStatus status;
  final VendorOrderDetail? detail;
  final String? errorMessage;
  final String? actionMessage;
  final bool busy;

  const OrderDetailState({
    this.status = OrdersStatus.initial,
    this.detail,
    this.errorMessage,
    this.actionMessage,
    this.busy = false,
  });

  OrderDetailState copyWith({
    OrdersStatus? status,
    VendorOrderDetail? detail,
    String? errorMessage,
    String? actionMessage,
    bool? busy,
    bool clearActionMessage = false,
  }) {
    return OrderDetailState(
      status: status ?? this.status,
      detail: detail ?? this.detail,
      errorMessage: errorMessage,
      actionMessage: clearActionMessage
          ? null
          : (actionMessage ?? this.actionMessage),
      busy: busy ?? this.busy,
    );
  }
}

class VendorOrderDetailController extends Notifier<OrderDetailState> {
  late final VendorOrderRepository _repository;
  String? _orderID;

  @override
  OrderDetailState build() {
    _repository = ref.read(vendorOrderRepositoryProvider);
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

  Future<bool> run(
    Future<void> Function(String id) action,
    String message,
  ) async {
    final id = _orderID;
    if (id == null) return false;
    state = state.copyWith(busy: true, clearActionMessage: true);
    try {
      await action(id);
      await load(id);
      state = state.copyWith(busy: false, actionMessage: message);
      return true;
    } on ApiException catch (error) {
      state = state.copyWith(busy: false, errorMessage: error.message);
      return false;
    } catch (error) {
      state = state.copyWith(busy: false, errorMessage: error.toString());
      return false;
    }
  }

  Future<bool> accept() => run(_repository.accept, 'Order accepted.');
  Future<bool> reject(String reason) =>
      run((id) => _repository.reject(id, reason), 'Order rejected.');
  Future<bool> startPreparation() =>
      run(_repository.startPreparation, 'Preparation started.');
  Future<bool> markReady() => run(_repository.markReady, 'Order marked ready.');
  Future<bool> markPickedUp() =>
      run(_repository.markPickedUp, 'Order handed over.');
  Future<bool> recordCash() =>
      run(_repository.recordCash, 'Cash payment recorded.');
}

final vendorOrderDetailControllerProvider =
    NotifierProvider<VendorOrderDetailController, OrderDetailState>(
      VendorOrderDetailController.new,
    );
