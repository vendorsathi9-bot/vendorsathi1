import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/network/api_exception.dart';
import 'package:customer_app/features/discovery/discovery_models.dart';
import 'package:customer_app/features/discovery/discovery_repository.dart';
import 'package:customer_app/features/discovery/discovery_providers.dart';

enum DiscoveryStatus { initial, loading, loaded, error }

class DiscoveryVendorState {
  final DiscoveryStatus status;
  final List<DiscoveryVendor> vendors;
  final String? cursor;
  final bool hasMore;
  final String? errorMessage;

  const DiscoveryVendorState({
    this.status = DiscoveryStatus.initial,
    this.vendors = const [],
    this.cursor,
    this.hasMore = false,
    this.errorMessage,
  });

  DiscoveryVendorState copyWith({
    DiscoveryStatus? status,
    List<DiscoveryVendor>? vendors,
    String? cursor,
    bool? hasMore,
    String? errorMessage,
  }) {
    return DiscoveryVendorState(
      status: status ?? this.status,
      vendors: vendors ?? this.vendors,
      cursor: cursor ?? this.cursor,
      hasMore: hasMore ?? this.hasMore,
      errorMessage: errorMessage ?? this.errorMessage,
    );
  }
}

class DiscoveryVendorController extends Notifier<DiscoveryVendorState> {
  late final DiscoveryRepository _repository;

  @override
  DiscoveryVendorState build() {
    _repository = ref.read(discoveryRepositoryProvider);
    return const DiscoveryVendorState();
  }

  Future<void> loadVendors(
    DiscoveryVendorParams params, {
    bool refresh = false,
  }) async {
    if (refresh) {
      state = state.copyWith(
        status: DiscoveryStatus.loading,
        errorMessage: null,
        vendors: [],
      );
    } else {
      state = state.copyWith(
        status: DiscoveryStatus.loading,
        errorMessage: null,
      );
    }
    try {
      final page = await _repository.discoverVendors(params);
      state = state.copyWith(
        status: DiscoveryStatus.loaded,
        vendors: refresh ? page.items : [...state.vendors, ...page.items],
        cursor: page.cursor,
        hasMore: page.cursor != null && page.cursor!.isNotEmpty,
      );
    } on ApiException catch (e) {
      state = state.copyWith(
        status: DiscoveryStatus.error,
        errorMessage: e.message,
      );
    } catch (e) {
      state = state.copyWith(
        status: DiscoveryStatus.error,
        errorMessage: e.toString(),
      );
    }
  }

  void clear() {
    state = const DiscoveryVendorState();
  }
}

final discoveryVendorControllerProvider =
    NotifierProvider<DiscoveryVendorController, DiscoveryVendorState>(
      DiscoveryVendorController.new,
    );

class DiscoveryProductState {
  final DiscoveryStatus status;
  final List<DiscoveryProduct> products;
  final String? cursor;
  final bool hasMore;
  final String? errorMessage;

  const DiscoveryProductState({
    this.status = DiscoveryStatus.initial,
    this.products = const [],
    this.cursor,
    this.hasMore = false,
    this.errorMessage,
  });

  DiscoveryProductState copyWith({
    DiscoveryStatus? status,
    List<DiscoveryProduct>? products,
    String? cursor,
    bool? hasMore,
    String? errorMessage,
  }) {
    return DiscoveryProductState(
      status: status ?? this.status,
      products: products ?? this.products,
      cursor: cursor ?? this.cursor,
      hasMore: hasMore ?? this.hasMore,
      errorMessage: errorMessage ?? this.errorMessage,
    );
  }
}

class DiscoveryProductController extends Notifier<DiscoveryProductState> {
  late final DiscoveryRepository _repository;

  @override
  DiscoveryProductState build() {
    _repository = ref.read(discoveryRepositoryProvider);
    return const DiscoveryProductState();
  }

  Future<void> loadProducts(
    DiscoveryProductParams params, {
    bool refresh = false,
  }) async {
    if (refresh) {
      state = state.copyWith(
        status: DiscoveryStatus.loading,
        errorMessage: null,
        products: [],
      );
    } else {
      state = state.copyWith(
        status: DiscoveryStatus.loading,
        errorMessage: null,
      );
    }
    try {
      final page = await _repository.discoverProducts(params);
      state = state.copyWith(
        status: DiscoveryStatus.loaded,
        products: refresh ? page.items : [...state.products, ...page.items],
        cursor: page.cursor,
        hasMore: page.cursor != null && page.cursor!.isNotEmpty,
      );
    } on ApiException catch (e) {
      state = state.copyWith(
        status: DiscoveryStatus.error,
        errorMessage: e.message,
      );
    } catch (e) {
      state = state.copyWith(
        status: DiscoveryStatus.error,
        errorMessage: e.toString(),
      );
    }
  }

  Future<void> loadVendorProducts(
    String vendorId, {
    String? categoryId,
    int limit = 20,
    String? cursor,
    bool refresh = false,
  }) async {
    if (refresh) {
      state = state.copyWith(
        status: DiscoveryStatus.loading,
        errorMessage: null,
        products: [],
      );
    } else {
      state = state.copyWith(
        status: DiscoveryStatus.loading,
        errorMessage: null,
      );
    }
    try {
      final page = await _repository.getVendorProducts(
        vendorId,
        categoryId: categoryId,
        limit: limit,
        cursor: cursor,
      );
      state = state.copyWith(
        status: DiscoveryStatus.loaded,
        products: refresh ? page.items : [...state.products, ...page.items],
        cursor: page.cursor,
        hasMore: page.cursor != null && page.cursor!.isNotEmpty,
      );
    } on ApiException catch (e) {
      state = state.copyWith(
        status: DiscoveryStatus.error,
        errorMessage: e.message,
      );
    } catch (e) {
      state = state.copyWith(
        status: DiscoveryStatus.error,
        errorMessage: e.toString(),
      );
    }
  }

  void clear() {
    state = const DiscoveryProductState();
  }
}

final discoveryProductControllerProvider =
    NotifierProvider<DiscoveryProductController, DiscoveryProductState>(
      DiscoveryProductController.new,
    );
