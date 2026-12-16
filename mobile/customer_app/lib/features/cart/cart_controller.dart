import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/network/api_exception.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:customer_app/features/cart/cart_repository.dart';
import 'package:customer_app/features/cart/cart_providers.dart';

enum CartStatus { initial, loading, loaded, error }

class LocalCartState {
  final String? vendorId;
  final List<CartItem> items;

  const LocalCartState({this.vendorId, this.items = const []});
}

class LocalCartController extends Notifier<LocalCartState> {
  @override
  LocalCartState build() => const LocalCartState();

  bool add(String vendorId, CartItem item, {bool replace = false}) {
    if (state.vendorId != null && state.vendorId != vendorId && !replace) {
      return false;
    }
    final current = state.vendorId == vendorId && !replace
        ? state.items
        : <CartItem>[];
    final index = current.indexWhere(
      (existing) =>
          existing.productId == item.productId &&
          existing.variantId == item.variantId,
    );
    final updated = [...current];
    if (index >= 0) {
      updated[index] = CartItem(
        productId: item.productId,
        variantId: item.variantId,
        quantity: updated[index].quantity + item.quantity,
      );
    } else {
      updated.add(item);
    }
    state = LocalCartState(vendorId: vendorId, items: updated);
    return true;
  }

  void update(CartItem item) {
    final updated = state.items
        .where(
          (existing) =>
              existing.productId != item.productId ||
              existing.variantId != item.variantId,
        )
        .toList();
    if (item.quantity > 0) updated.add(item);
    state = LocalCartState(
      vendorId: updated.isEmpty ? null : state.vendorId,
      items: updated,
    );
  }

  void clear() => state = const LocalCartState();
}

final localCartControllerProvider =
    NotifierProvider<LocalCartController, LocalCartState>(
      LocalCartController.new,
    );

class CartValidateState {
  final CartStatus status;
  final CartValidateResponse? response;
  final String? errorMessage;

  const CartValidateState({
    this.status = CartStatus.initial,
    this.response,
    this.errorMessage,
  });

  CartValidateState copyWith({
    CartStatus? status,
    CartValidateResponse? response,
    String? errorMessage,
  }) {
    return CartValidateState(
      status: status ?? this.status,
      response: response ?? this.response,
      errorMessage: errorMessage ?? this.errorMessage,
    );
  }
}

class CartValidateController extends Notifier<CartValidateState> {
  late final CartRepository _repository;

  @override
  CartValidateState build() {
    _repository = ref.read(cartRepositoryProvider);
    return const CartValidateState();
  }

  Future<void> validate(List<CartItem> items) async {
    state = state.copyWith(status: CartStatus.loading, errorMessage: null);
    try {
      final response = await _repository.validateCart(items);
      state = state.copyWith(status: CartStatus.loaded, response: response);
    } on ApiException catch (e) {
      state = state.copyWith(status: CartStatus.error, errorMessage: e.message);
    } catch (e) {
      state = state.copyWith(
        status: CartStatus.error,
        errorMessage: e.toString(),
      );
    }
  }

  void clear() {
    state = const CartValidateState();
  }
}

final cartValidateControllerProvider =
    NotifierProvider<CartValidateController, CartValidateState>(
      CartValidateController.new,
    );

class CartQuoteState {
  final CartStatus status;
  final CartQuoteResponse? response;
  final String? errorMessage;

  const CartQuoteState({
    this.status = CartStatus.initial,
    this.response,
    this.errorMessage,
  });

  CartQuoteState copyWith({
    CartStatus? status,
    CartQuoteResponse? response,
    String? errorMessage,
  }) {
    return CartQuoteState(
      status: status ?? this.status,
      response: response ?? this.response,
      errorMessage: errorMessage ?? this.errorMessage,
    );
  }
}

class CartQuoteController extends Notifier<CartQuoteState> {
  late final CartRepository _repository;

  @override
  CartQuoteState build() {
    _repository = ref.read(cartRepositoryProvider);
    return const CartQuoteState();
  }

  Future<void> getQuote(List<CartItem> items, String fulfilmentType) async {
    state = state.copyWith(status: CartStatus.loading, errorMessage: null);
    try {
      final response = await _repository.getQuote(items, fulfilmentType);
      state = state.copyWith(status: CartStatus.loaded, response: response);
    } on ApiException catch (e) {
      state = state.copyWith(status: CartStatus.error, errorMessage: e.message);
    } catch (e) {
      state = state.copyWith(
        status: CartStatus.error,
        errorMessage: e.toString(),
      );
    }
  }

  void clear() {
    state = const CartQuoteState();
  }
}

final cartQuoteControllerProvider =
    NotifierProvider<CartQuoteController, CartQuoteState>(
      CartQuoteController.new,
    );
