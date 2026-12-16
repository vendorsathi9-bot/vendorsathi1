import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_models.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_repository.dart';

enum CatalogueLoadPhase { initial, loading, success, failure }

enum CatalogueOperationPhase { idle, running, success, failure }

enum CatalogueOperationKind {
  create,
  update,
  delete,
  availability,
  stock,
  variantAdd,
  variantUpdate,
  variantDisable,
  imageUpload,
}

class CatalogueState {
  const CatalogueState({
    this.loadPhase = CatalogueLoadPhase.initial,
    this.categories = const <CatalogueCategory>[],
    this.products = const <CatalogueProduct>[],
    this.loadError,
    this.operationPhase = CatalogueOperationPhase.idle,
    this.operationKind,
    this.operationError,
    this.uploadedImageKey,
  });

  final CatalogueLoadPhase loadPhase;
  final List<CatalogueCategory> categories;
  final List<CatalogueProduct> products;
  final ApiException? loadError;
  final CatalogueOperationPhase operationPhase;
  final CatalogueOperationKind? operationKind;
  final ApiException? operationError;

  /// Only ever set from a successful image-upload response. Cleared at the
  /// start of every operation so a previous key cannot be reused by mistake.
  final String? uploadedImageKey;

  bool get isLoading =>
      loadPhase == CatalogueLoadPhase.initial ||
      loadPhase == CatalogueLoadPhase.loading;

  bool get isBusy => operationPhase == CatalogueOperationPhase.running;

  CatalogueState copyWith({
    CatalogueLoadPhase? loadPhase,
    List<CatalogueCategory>? categories,
    List<CatalogueProduct>? products,
    ApiException? loadError,
    bool clearLoadError = false,
    CatalogueOperationPhase? operationPhase,
    CatalogueOperationKind? operationKind,
    bool clearOperationKind = false,
    ApiException? operationError,
    bool clearOperationError = false,
    String? uploadedImageKey,
    bool clearUploadedImageKey = false,
  }) {
    return CatalogueState(
      loadPhase: loadPhase ?? this.loadPhase,
      categories: categories ?? this.categories,
      products: products ?? this.products,
      loadError: clearLoadError ? null : loadError ?? this.loadError,
      operationPhase: operationPhase ?? this.operationPhase,
      operationKind: clearOperationKind
          ? null
          : operationKind ?? this.operationKind,
      operationError: clearOperationError
          ? null
          : operationError ?? this.operationError,
      uploadedImageKey: clearUploadedImageKey
          ? null
          : uploadedImageKey ?? this.uploadedImageKey,
    );
  }
}

/// Catalogue operations are explicit methods only; [build] performs no I/O.
/// A failed write keeps the last server-confirmed products and can be retried
/// with the exact same request.
class CatalogueController extends Notifier<CatalogueState> {
  @override
  CatalogueState build() => const CatalogueState();

  CatalogueRepository get _repository => ref.read(catalogueRepositoryProvider);

  Future<void> Function()? _retryOperation;

  Future<void> load() async {
    if (state.loadPhase == CatalogueLoadPhase.loading) return;
    state = state.copyWith(
      loadPhase: CatalogueLoadPhase.loading,
      clearLoadError: true,
    );
    try {
      final snapshot = await _repository.loadCatalogue();
      state = state.copyWith(
        loadPhase: CatalogueLoadPhase.success,
        categories: snapshot.categories,
        products: snapshot.products,
      );
    } on ApiException catch (error) {
      state = state.copyWith(
        loadPhase: CatalogueLoadPhase.failure,
        loadError: error,
      );
    }
  }

  Future<void> createProduct({
    required String categoryId,
    required String name,
    required String description,
    required String basePrice,
    required int stockQuantity,
    required bool manualAvailability,
    String? imageKey,
  }) {
    Future<void> retry() => createProduct(
      categoryId: categoryId,
      name: name,
      description: description,
      basePrice: basePrice,
      stockQuantity: stockQuantity,
      manualAvailability: manualAvailability,
      imageKey: imageKey,
    );
    return _execute(
      kind: CatalogueOperationKind.create,
      retry: retry,
      action: () async {
        final product = await _repository.createProduct(
          categoryId: categoryId,
          name: name,
          description: description,
          basePrice: basePrice,
          stockQuantity: stockQuantity,
          manualAvailability: manualAvailability,
          imageKey: imageKey,
        );
        state = state.copyWith(
          products: <CatalogueProduct>[...state.products, product],
        );
      },
    );
  }

  Future<void> updateProduct({
    required String productId,
    required String categoryId,
    required String name,
    required String description,
    required String basePrice,
    required int stockQuantity,
    required bool manualAvailability,
    String? imageKey,
  }) {
    Future<void> retry() => updateProduct(
      productId: productId,
      categoryId: categoryId,
      name: name,
      description: description,
      basePrice: basePrice,
      stockQuantity: stockQuantity,
      manualAvailability: manualAvailability,
      imageKey: imageKey,
    );
    return _execute(
      kind: CatalogueOperationKind.update,
      retry: retry,
      action: () async {
        final product = await _repository.updateProduct(
          productId: productId,
          categoryId: categoryId,
          name: name,
          description: description,
          basePrice: basePrice,
          stockQuantity: stockQuantity,
          manualAvailability: manualAvailability,
          imageKey: imageKey,
        );
        _replaceProduct(product);
      },
    );
  }

  Future<void> setAvailability({
    required String productId,
    required bool available,
  }) {
    Future<void> retry() =>
        setAvailability(productId: productId, available: available);
    return _execute(
      kind: CatalogueOperationKind.availability,
      retry: retry,
      action: () async {
        _replaceProduct(
          await _repository.setAvailability(
            productId: productId,
            available: available,
          ),
        );
      },
    );
  }

  Future<void> updateStock({
    required String productId,
    required int stockQuantity,
  }) {
    Future<void> retry() =>
        updateStock(productId: productId, stockQuantity: stockQuantity);
    return _execute(
      kind: CatalogueOperationKind.stock,
      retry: retry,
      action: () async {
        _replaceProduct(
          await _repository.updateStock(
            productId: productId,
            stockQuantity: stockQuantity,
          ),
        );
      },
    );
  }

  Future<void> softDelete({required String productId}) {
    Future<void> retry() => softDelete(productId: productId);
    return _execute(
      kind: CatalogueOperationKind.delete,
      retry: retry,
      action: () async {
        // The server's soft-deleted product stays in the list, clearly marked.
        _replaceProduct(await _repository.softDelete(productId: productId));
      },
    );
  }

  Future<void> addVariant({
    required String productId,
    required String label,
    required String price,
    required bool active,
  }) {
    Future<void> retry() => addVariant(
      productId: productId,
      label: label,
      price: price,
      active: active,
    );
    return _execute(
      kind: CatalogueOperationKind.variantAdd,
      retry: retry,
      action: () async {
        final result = await _repository.addVariant(
          productId: productId,
          label: label,
          price: price,
          active: active,
        );
        _replaceProduct(result.product);
      },
    );
  }

  Future<void> updateVariant({
    required String productId,
    required String variantId,
    required String label,
    required String price,
    required bool active,
  }) {
    Future<void> retry() => updateVariant(
      productId: productId,
      variantId: variantId,
      label: label,
      price: price,
      active: active,
    );
    return _execute(
      kind: CatalogueOperationKind.variantUpdate,
      retry: retry,
      action: () async {
        final result = await _repository.updateVariant(
          productId: productId,
          variantId: variantId,
          label: label,
          price: price,
          active: active,
        );
        _replaceProduct(result.product);
      },
    );
  }

  Future<void> disableVariant({
    required String productId,
    required String variantId,
  }) {
    Future<void> retry() =>
        disableVariant(productId: productId, variantId: variantId);
    return _execute(
      kind: CatalogueOperationKind.variantDisable,
      retry: retry,
      action: () async {
        final result = await _repository.disableVariant(
          productId: productId,
          variantId: variantId,
        );
        _replaceProduct(result.product);
      },
    );
  }

  Future<void> uploadImage({
    required List<int> bytes,
    required String fileName,
  }) {
    Future<void> retry() => uploadImage(bytes: bytes, fileName: fileName);
    return _execute(
      kind: CatalogueOperationKind.imageUpload,
      retry: retry,
      action: () async {
        final image = await _repository.uploadImage(
          bytes: bytes,
          fileName: fileName,
        );
        state = state.copyWith(uploadedImageKey: image.objectKey);
      },
    );
  }

  /// Re-issues the last failed write with its exact arguments.
  Future<void> retryOperation() async {
    if (state.operationPhase != CatalogueOperationPhase.failure) return;
    final retry = _retryOperation;
    if (retry != null) await retry();
  }

  Future<void> _execute({
    required CatalogueOperationKind kind,
    required Future<void> Function() action,
    required Future<void> Function() retry,
  }) async {
    if (state.isBusy) return;
    _retryOperation = retry;
    state = state.copyWith(
      operationPhase: CatalogueOperationPhase.running,
      operationKind: kind,
      clearOperationError: true,
      clearUploadedImageKey: true,
    );
    try {
      await action();
      state = state.copyWith(operationPhase: CatalogueOperationPhase.success);
      _retryOperation = null;
    } on ApiException catch (error) {
      state = state.copyWith(
        operationPhase: CatalogueOperationPhase.failure,
        operationError: error,
      );
    }
  }

  void _replaceProduct(CatalogueProduct product) {
    final updated = <CatalogueProduct>[];
    var found = false;
    for (final existing in state.products) {
      if (existing.id == product.id) {
        updated.add(product);
        found = true;
      } else {
        updated.add(existing);
      }
    }
    if (!found) updated.add(product);
    state = state.copyWith(
      products: List<CatalogueProduct>.unmodifiable(updated),
    );
  }
}

final catalogueControllerProvider =
    NotifierProvider<CatalogueController, CatalogueState>(
      CatalogueController.new,
    );
