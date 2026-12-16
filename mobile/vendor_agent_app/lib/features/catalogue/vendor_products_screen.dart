import 'dart:io';

import 'package:vendor_agent_app/app/theme/app_theme.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:image_picker/image_picker.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_controller.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_models.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_validators.dart';
import 'package:vendor_agent_app/features/catalogue/category_picker_sheet.dart';
import 'package:vendor_agent_app/features/catalogue/product_image_validator.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_controller.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Real vendor catalogue screen. All data comes from the catalogue controller;
/// this widget never performs I/O itself.
class VendorProductsScreen extends ConsumerStatefulWidget {
  const VendorProductsScreen({super.key});

  @override
  ConsumerState<VendorProductsScreen> createState() =>
      _VendorProductsScreenState();
}

class _VendorProductsScreenState extends ConsumerState<VendorProductsScreen> {
  final _formKey = GlobalKey<FormState>();
  final _variantFormKey = GlobalKey<FormState>();
  final _name = TextEditingController();
  final _description = TextEditingController();
  final _basePrice = TextEditingController();
  final _stock = TextEditingController();
  final _imageKey = TextEditingController();
  final _imagePath = TextEditingController();
  final _variantLabel = TextEditingController();
  final _variantPrice = TextEditingController();
  final _stockControllers = <String, TextEditingController>{};
  final ImagePicker _imagePicker = ImagePicker();

  String? _categoryId;
  String? _pickedImagePath;
  String? _pickedFileName;
  bool _manualAvailability = true;
  bool _showEditor = false;
  String? _editingProductId;
  String? _variantProductId;
  String? _variantId;
  bool _variantActive = true;
  String? _imagePathError;
  String? _stockErrorId;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(vendorProfileControllerProvider.notifier).load();
      ref.read(catalogueControllerProvider.notifier).load();
    });
  }

  @override
  void dispose() {
    for (final controller in _stockControllers.values) {
      controller.dispose();
    }
    _name.dispose();
    _description.dispose();
    _basePrice.dispose();
    _stock.dispose();
    _imageKey.dispose();
    _imagePath.dispose();
    _variantLabel.dispose();
    _variantPrice.dispose();
    super.dispose();
  }

  TextEditingController _stockController(CatalogueProduct product) {
    return _stockControllers.putIfAbsent(
      product.id,
      () => TextEditingController(text: product.stockQuantity.toString()),
    );
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(catalogueControllerProvider);
    final profileState = ref.watch(vendorProfileControllerProvider);
    final notifier = ref.read(catalogueControllerProvider.notifier);

    ref.listen<CatalogueState>(catalogueControllerProvider, (previous, next) {
      final key = next.uploadedImageKey;
      if (key != null && key != previous?.uploadedImageKey) {
        setState(() => _imageKey.text = key);
      }
      final succeeded =
          next.operationPhase == CatalogueOperationPhase.success &&
          previous?.operationPhase != CatalogueOperationPhase.success;
      if (succeeded && next.operationKind == CatalogueOperationKind.create ||
          succeeded && next.operationKind == CatalogueOperationKind.update) {
        setState(_closeProductEditor);
      }
      if (succeeded &&
          (next.operationKind == CatalogueOperationKind.variantAdd ||
              next.operationKind == CatalogueOperationKind.variantUpdate ||
              next.operationKind == CatalogueOperationKind.variantDisable)) {
        setState(_closeVariantEditor);
      }
    });

    if (state.isLoading || profileState.isLoading) {
      return AppLoadingView(message: l10n.loadingProducts);
    }

    if (state.loadPhase == CatalogueLoadPhase.failure) {
      final error = state.loadError;
      if (error?.kind == ApiFailureKind.forbidden) {
        return _disabledView(l10n, l10n.vendorProductsForbidden);
      }
      return AppErrorView(
        message: error?.localizedMessageWithRequestId(l10n) ?? l10n.serverError,
        onRetry: notifier.load,
      );
    }

    if (profileState.phase == VendorProfilePhase.loadFailed ||
        profileState.profile == null) {
      return _disabledView(l10n, l10n.vendorProductsForbidden);
    }

    final approved = profileState.profile!.isApproved;
    if (!approved) {
      return _disabledView(l10n, l10n.vendorProductsNotApprovedNotice);
    }

    final canEdit = !state.isBusy;
    return SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Semantics(
            header: true,
            child: Text(
              l10n.vendorProductsTitle,
              style: Theme.of(context).textTheme.headlineSmall,
            ),
          ),
          const SizedBox(height: 16),
          _feedback(l10n, state),
          const SizedBox(height: 12),
          Semantics(
            enabled: canEdit,
            button: true,
            child: FilledButton.icon(
              key: const Key('vendor-products-add-button'),
              onPressed: canEdit
                  ? () {
                      announceLabel(ref, l10n.addProduct);
                      _openNewEditor();
                    }
                  : null,
              icon: const Icon(Icons.add),
              label: Text(l10n.addProduct),
            ),
          ),
          if (_showEditor) ...<Widget>[
            const SizedBox(height: 12),
            _productEditor(l10n, state, canEdit),
          ],
          const SizedBox(height: 16),
          if (state.products.isEmpty)
            AppEmptyView(
              title: l10n.vendorProductsEmptyTitle,
              body: l10n.vendorProductsEmptyBody,
            )
          else
            for (final product in state.products) ...<Widget>[
              _productCard(l10n, state, product, canEdit),
              const SizedBox(height: 12),
            ],
        ],
      ),
    );
  }

  Widget _disabledView(AppLocalizations l10n, String message) {
    return SingleChildScrollView(
      padding: const EdgeInsets.all(24),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Text(
            l10n.vendorProductsTitle,
            style: Theme.of(context).textTheme.headlineSmall,
          ),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Semantics(
                liveRegion: true,
                child: Text(
                  message,
                  key: const Key('vendor-products-disabled-notice'),
                  style: TextStyle(color: Theme.of(context).colorScheme.error),
                ),
              ),
            ),
          ),
        ],
      ),
    );
  }

  Widget _feedback(AppLocalizations l10n, CatalogueState state) {
    switch (state.operationPhase) {
      case CatalogueOperationPhase.running:
        return Semantics(
          liveRegion: true,
          child: Row(
            children: <Widget>[
              const SizedBox(
                width: 18,
                height: 18,
                child: CircularProgressIndicator(strokeWidth: 2),
              ),
              const SizedBox(width: 12),
              Text(
                l10n.productOperationInProgress,
                key: const Key('vendor-products-operation-progress'),
              ),
            ],
          ),
        );
      case CatalogueOperationPhase.failure:
        return Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Semantics(
              liveRegion: true,
              child: Text(
                _operationError(l10n, state),
                key: const Key('vendor-products-operation-error'),
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
            const SizedBox(height: 8),
            OutlinedButton(
              key: const Key('vendor-products-operation-retry'),
              onPressed: ref
                  .read(catalogueControllerProvider.notifier)
                  .retryOperation,
              child: Text(l10n.retry),
            ),
          ],
        );
      case CatalogueOperationPhase.success:
        return Semantics(
          liveRegion: true,
          child: Text(
            _successMessage(l10n, state.operationKind),
            key: const Key('vendor-products-operation-success'),
          ),
        );
      case CatalogueOperationPhase.idle:
        return const SizedBox.shrink();
    }
  }

  String _operationError(AppLocalizations l10n, CatalogueState state) {
    final error = state.operationError;
    if (error == null) return l10n.serverError;
    if (error.kind == ApiFailureKind.forbidden) {
      return l10n.vendorProductsForbidden;
    }
    if (state.operationKind == CatalogueOperationKind.imageUpload &&
        (error.statusCode == 503 || error.code == 'SERVICE_UNAVAILABLE')) {
      return l10n.productImageUploadUnavailable;
    }
    if (state.operationKind == CatalogueOperationKind.imageUpload &&
        error.fieldErrors.isEmpty) {
      return l10n.productImageUploadFailed;
    }
    if (error.fieldErrors.isNotEmpty) return l10n.productValidationFailed;
    return error.localizedMessageWithRequestId(l10n);
  }

  String _successMessage(AppLocalizations l10n, CatalogueOperationKind? kind) {
    switch (kind) {
      case CatalogueOperationKind.create:
        return l10n.productCreated;
      case CatalogueOperationKind.update:
        return l10n.productUpdated;
      case CatalogueOperationKind.delete:
        return l10n.productDeleted;
      case CatalogueOperationKind.availability:
        return l10n.productAvailabilityUpdated;
      case CatalogueOperationKind.stock:
        return l10n.productStockUpdated;
      case CatalogueOperationKind.variantAdd:
        return l10n.productVariantAdded;
      case CatalogueOperationKind.variantUpdate:
        return l10n.productVariantUpdated;
      case CatalogueOperationKind.variantDisable:
        return l10n.productVariantDisabled;
      case CatalogueOperationKind.imageUpload:
        return l10n.productImageUploaded;
      case null:
        return '';
    }
  }

  void _openNewEditor() {
    setState(() {
      _name.clear();
      _description.clear();
      _basePrice.clear();
      _stock.text = '0';
      _imageKey.clear();
      _imagePath.clear();
      _pickedImagePath = null;
      _pickedFileName = null;
      _categoryId = null;
      _manualAvailability = true;
      _editingProductId = null;
      _imagePathError = null;
      _showEditor = true;
      _closeVariantEditor();
    });
  }

  void _openEditor(CatalogueProduct product) {
    setState(() {
      _name.text = product.name;
      _description.text = product.description;
      _basePrice.text = product.basePrice;
      _stock.text = product.stockQuantity.toString();
      _imageKey.text = product.imageKey ?? '';
      _imagePath.clear();
      _pickedImagePath = null;
      _pickedFileName = null;
      _categoryId = product.categoryId;
      _manualAvailability = product.manualAvailability;
      _editingProductId = product.id;
      _imagePathError = null;
      _showEditor = true;
      _stockControllers.remove(product.id)?.dispose();
      _closeVariantEditor();
    });
  }

  void _closeProductEditor() {
    _showEditor = false;
    _editingProductId = null;
    _imagePathError = null;
    _imagePath.clear();
    _pickedImagePath = null;
    _pickedFileName = null;
  }

  void _closeVariantEditor() {
    _variantProductId = null;
    _variantId = null;
    _variantLabel.clear();
    _variantPrice.clear();
    _variantActive = true;
  }

  Future<void> _saveProduct() async {
    FocusManager.instance.primaryFocus?.unfocus();
    if (!_formKey.currentState!.validate()) return;
    final stock = int.tryParse(_stock.text.trim());
    if (stock == null || CatalogueValidators.stock(stock) != null) return;
    final notifier = ref.read(catalogueControllerProvider.notifier);
    final categoryId = _categoryId ?? '';
    final name = _name.text.trim();
    final description = _description.text.trim();
    final basePrice = _basePrice.text.trim();
    final imageKey = _imageKey.text.trim();
    if (_editingProductId == null) {
      await notifier.createProduct(
        categoryId: categoryId,
        name: name,
        description: description,
        basePrice: basePrice,
        stockQuantity: stock,
        manualAvailability: _manualAvailability,
        imageKey: imageKey.isEmpty ? null : imageKey,
      );
    } else {
      await notifier.updateProduct(
        productId: _editingProductId!,
        categoryId: categoryId,
        name: name,
        description: description,
        basePrice: basePrice,
        stockQuantity: stock,
        manualAvailability: _manualAvailability,
        imageKey: imageKey.isEmpty ? null : imageKey,
      );
    }
  }

  String? _fieldError(String field, String? localError) {
    final error = ref.read(catalogueControllerProvider).operationError;
    final serverError = error?.fieldErrors[field];
    if (localError != null && localError.isNotEmpty) return localError;
    if (serverError != null && serverError.isNotEmpty) return serverError;
    return null;
  }

  Future<void> _openCategoryPicker() async {
    final picked = await showModalBottomSheet<CatalogueCategory>(
      context: context,
      isScrollControlled: true,
      builder: (_) => CategoryPickerSheet(selectedId: _categoryId),
    );
    if (picked != null && mounted) {
      setState(() => _categoryId = picked.id);
    }
  }

  void _setImageError(String message) {
    if (mounted) setState(() => _imagePathError = message);
  }

  Future<void> _pickImage(ImageSource source) async {
    final l10n = AppLocalizations.of(context)!;
    try {
      final file = await _imagePicker.pickImage(
        source: source,
        imageQuality: 85,
        maxWidth: ProductImageValidator.maxDimension.toDouble(),
        maxHeight: ProductImageValidator.maxDimension.toDouble(),
      );
      if (file == null) return;
      final bytes = await file.readAsBytes();
      final validationError = ProductImageValidator.validate(bytes);
      if (validationError != null) {
        _setImageError(ProductImageValidator.message(validationError, l10n));
        return;
      }
      if (!mounted) return;
      setState(() {
        _imagePath.text = file.path;
        _pickedImagePath = file.path;
        _pickedFileName = file.name;
        _imagePathError = null;
      });
      await _uploadImage();
    } on PlatformException catch (error) {
      final code = error.code.toLowerCase();
      _setImageError(
        code.contains('denied') || code.contains('permission')
            ? l10n.productImagePermissionDenied
            : l10n.productImageUploadFailed,
      );
    } catch (_) {
      _setImageError(l10n.productImagePickerUnavailable);
    }
  }

  Future<void> _uploadImage() async {
    final l10n = AppLocalizations.of(context)!;
    final path = _imagePath.text.trim();
    if (path.isEmpty) {
      setState(() => _imagePathError = l10n.productImagePathRequired);
      return;
    }
    try {
      final file = File(path);
      final bytes = await file.readAsBytes();
      final validationError = ProductImageValidator.validate(bytes);
      if (validationError != null) {
        _setImageError(ProductImageValidator.message(validationError, l10n));
        return;
      }
      final segments = file.uri.pathSegments;
      final fileName =
          _pickedFileName ?? (segments.isNotEmpty ? segments.last : 'image');
      await ref
          .read(catalogueControllerProvider.notifier)
          .uploadImage(bytes: bytes, fileName: fileName);
    } on FileSystemException {
      if (mounted) {
        setState(() => _imagePathError = l10n.productImageUploadFailed);
      }
    }
  }

  Widget _productEditor(
    AppLocalizations l10n,
    CatalogueState state,
    bool canEdit,
  ) {
    return Semantics(
      container: true,
      label: _editingProductId == null ? l10n.addProduct : l10n.editProduct,
      child: Card(
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Form(
            key: _formKey,
            autovalidateMode: AutovalidateMode.onUserInteraction,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                Text(
                  _editingProductId == null
                      ? l10n.addProduct
                      : l10n.editProduct,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
                const SizedBox(height: 16),
                DropdownButtonFormField<String>(
                  key: const Key('product-category-field'),
                  initialValue: _categoryId,
                  decoration: InputDecoration(
                    labelText: l10n.productCategoryLabel,
                  ),
                  items: <DropdownMenuItem<String>>[
                    for (final category in state.categories.where(
                      (category) => category.active,
                    ))
                      DropdownMenuItem<String>(
                        value: category.id,
                        child: Text(category.name),
                      ),
                  ],
                  onChanged: canEdit
                      ? (value) => setState(() => _categoryId = value)
                      : null,
                  validator: (value) => _fieldError(
                    'category_id',
                    value == null || value.isEmpty
                        ? l10n.productCategoryRequired
                        : null,
                  ),
                ),
                const SizedBox(height: 8),
                Align(
                  alignment: Alignment.centerLeft,
                  child: TextButton.icon(
                    key: const Key('product-category-browse-button'),
                    onPressed: canEdit ? _openCategoryPicker : null,
                    icon: const Icon(Icons.category_outlined),
                    label: Text(l10n.vendorCategoriesBrowseButton),
                  ),
                ),
                const SizedBox(height: 12),
                TextFormField(
                  key: const Key('product-name-field'),
                  controller: _name,
                  enabled: canEdit,
                  decoration: InputDecoration(labelText: l10n.productNameLabel),
                  validator: (value) {
                    final error = CatalogueValidators.name(value ?? '');
                    String? local;
                    if (error == 'required') local = l10n.productNameRequired;
                    if (error == 'too_long') local = l10n.productNameTooLong;
                    return _fieldError('name', local);
                  },
                ),
                const SizedBox(height: 12),
                TextFormField(
                  key: const Key('product-description-field'),
                  controller: _description,
                  enabled: canEdit,
                  maxLines: 3,
                  decoration: InputDecoration(
                    labelText: l10n.productDescriptionLabel,
                  ),
                  validator: (value) => _fieldError(
                    'description',
                    CatalogueValidators.description(value ?? '') == 'too_long'
                        ? l10n.productDescriptionTooLong
                        : null,
                  ),
                ),
                const SizedBox(height: 12),
                TextFormField(
                  key: const Key('product-price-field'),
                  controller: _basePrice,
                  enabled: canEdit,
                  keyboardType: const TextInputType.numberWithOptions(
                    decimal: true,
                  ),
                  decoration: InputDecoration(
                    labelText: l10n.productBasePriceLabel,
                  ),
                  validator: (value) {
                    final error = CatalogueValidators.price(value ?? '');
                    String? local;
                    if (error == 'required') {
                      local = l10n.productPriceRequired;
                    } else if (error != null) {
                      local = l10n.productPriceInvalid;
                    }
                    return _fieldError('base_price', local);
                  },
                ),
                const SizedBox(height: 12),
                TextFormField(
                  key: const Key('product-stock-field'),
                  controller: _stock,
                  enabled: canEdit,
                  keyboardType: TextInputType.number,
                  decoration: InputDecoration(
                    labelText: l10n.productStockLabel,
                  ),
                  validator: (value) {
                    String? local;
                    if (value == null || value.trim().isEmpty) {
                      local = l10n.productStockRequired;
                    } else {
                      final parsed = int.tryParse(value.trim());
                      if (parsed == null ||
                          CatalogueValidators.stock(parsed) != null) {
                        local = l10n.productStockInvalid;
                      }
                    }
                    return _fieldError('stock_quantity', local);
                  },
                ),
                const SizedBox(height: 8),
                Semantics(
                  enabled: canEdit,
                  child: SwitchListTile(
                    key: const Key('product-manual-availability-field'),
                    title: Text(l10n.productManualAvailabilityLabel),
                    subtitle: Text(l10n.productManualAvailabilityHint),
                    value: _manualAvailability,
                    onChanged: canEdit
                        ? (value) => setState(() => _manualAvailability = value)
                        : null,
                  ),
                ),
                const Divider(),
                Text(
                  l10n.productImageSection,
                  style: Theme.of(context).textTheme.titleSmall,
                ),
                const SizedBox(height: 8),
                _editorImagePreview(l10n, state),
                const SizedBox(height: 12),
                TextFormField(
                  key: const Key('product-image-key-field'),
                  controller: _imageKey,
                  enabled: canEdit,
                  decoration: InputDecoration(
                    labelText: l10n.productImageKeyLabel,
                  ),
                ),
                const SizedBox(height: 8),
                Semantics(
                  liveRegion: true,
                  child: Text(
                    _imagePathError ?? l10n.productImagePathHint,
                    key: const Key('product-image-path-status'),
                    style: _imagePathError == null
                        ? null
                        : TextStyle(color: Theme.of(context).colorScheme.error),
                  ),
                ),
                const SizedBox(height: 8),
                TextFormField(
                  key: const Key('product-image-path-field'),
                  controller: _imagePath,
                  enabled: canEdit,
                  decoration: InputDecoration(
                    labelText: l10n.productImagePathLabel,
                  ),
                ),
                const SizedBox(height: 8),
                Semantics(
                  enabled: canEdit,
                  button: true,
                  child: OutlinedButton.icon(
                    key: const Key('product-image-upload-button'),
                    onPressed: canEdit ? _uploadImage : null,
                    icon: const Icon(Icons.cloud_upload_outlined),
                    label: Text(l10n.uploadImage),
                  ),
                ),
                const SizedBox(height: 8),
                Row(
                  children: <Widget>[
                    Expanded(
                      child: OutlinedButton.icon(
                        key: const Key('product-image-gallery-button'),
                        onPressed: canEdit
                            ? () => _pickImage(ImageSource.gallery)
                            : null,
                        icon: const Icon(Icons.photo_library_outlined),
                        label: Text(l10n.productImagePickGallery),
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: OutlinedButton.icon(
                        key: const Key('product-image-camera-button'),
                        onPressed: canEdit
                            ? () => _pickImage(ImageSource.camera)
                            : null,
                        icon: const Icon(Icons.photo_camera_outlined),
                        label: Text(l10n.productImagePickCamera),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 20),
                Row(
                  children: <Widget>[
                    Expanded(
                      child: OutlinedButton(
                        key: const Key('product-editor-cancel'),
                        onPressed: () => setState(_closeProductEditor),
                        child: Text(l10n.cancel),
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: Semantics(
                        enabled: canEdit,
                        button: true,
                        child: FilledButton(
                          key: const Key('product-editor-save'),
                          onPressed: canEdit ? _saveProduct : null,
                          child: Text(
                            state.isBusy
                                ? l10n.savingProduct
                                : l10n.saveProduct,
                          ),
                        ),
                      ),
                    ),
                  ],
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }

  Widget _noImagePreview(AppLocalizations l10n) {
    return Semantics(
      label: l10n.productImageNone,
      child: Container(
        height: 120,
        alignment: Alignment.center,
        decoration: BoxDecoration(
          color: Theme.of(context).colorScheme.surfaceContainerHighest,
          borderRadius: BorderRadius.circular(8),
        ),
        child: Column(
          mainAxisAlignment: MainAxisAlignment.center,
          children: <Widget>[
            const Icon(Icons.image_not_supported_outlined, size: 32),
            const SizedBox(height: 4),
            Text(l10n.productImageNone),
          ],
        ),
      ),
    );
  }

  /// Directive §5/§8: catalogue list rows use a 72dp square image from the
  /// server-provided URL. A missing or failed image stays visibly neutral.
  Widget _listThumbnail(
    AppLocalizations l10n, {
    required String productId,
    String? url,
  }) {
    const size = 72.0;
    final fallback = Container(
      width: size,
      height: size,
      decoration: BoxDecoration(
        color: VendorColors.surfaceSubtle,
        borderRadius: BorderRadius.circular(AppRadius.thumbnail),
        border: Border.all(color: VendorColors.outline),
      ),
      child: const Icon(
        Icons.image_not_supported_outlined,
        size: 28,
        color: VendorColors.brown,
      ),
    );
    if (url == null || url.isEmpty) {
      return Semantics(label: l10n.productImageNone, child: fallback);
    }
    return Semantics(
      label: l10n.productImageSection,
      child: ClipRRect(
        borderRadius: BorderRadius.circular(AppRadius.thumbnail),
        child: Image.network(
          url,
          key: ValueKey('product-list-thumbnail-$productId'),
          width: size,
          height: size,
          fit: BoxFit.cover,
          loadingBuilder: (_, child, progress) {
            if (progress == null) return child;
            return Container(
              width: size,
              height: size,
              color: VendorColors.surfaceSubtle,
              child: const Center(
                child: CircularProgressIndicator(strokeWidth: 2),
              ),
            );
          },
          errorBuilder: (_, _, _) => fallback,
        ),
      ),
    );
  }

  Widget _imagePreview(
    AppLocalizations l10n, {
    String? url,
    String? localPath,
  }) {
    final fallback = _noImagePreview(l10n);
    if (localPath != null && localPath.isNotEmpty) {
      final file = File(localPath);
      if (file.existsSync()) {
        return Semantics(
          label: l10n.productImageSection,
          child: ClipRRect(
            borderRadius: BorderRadius.circular(8),
            child: Image.file(
              file,
              key: const Key('product-image-preview-local'),
              height: 120,
              width: double.infinity,
              fit: BoxFit.cover,
              errorBuilder: (_, _, _) => fallback,
            ),
          ),
        );
      }
    }
    if (url != null && url.isNotEmpty) {
      return Semantics(
        label: l10n.productImageSection,
        child: ClipRRect(
          borderRadius: BorderRadius.circular(8),
          child: Image.network(
            url,
            key: const Key('product-image-preview-network'),
            height: 120,
            width: double.infinity,
            fit: BoxFit.cover,
            errorBuilder: (_, _, _) => fallback,
          ),
        ),
      );
    }
    return fallback;
  }

  Widget _editorImagePreview(AppLocalizations l10n, CatalogueState state) {
    String? url;
    if (_editingProductId != null) {
      for (final product in state.products) {
        if (product.id == _editingProductId) {
          url = product.imageUrl;
          break;
        }
      }
    }
    return _imagePreview(l10n, url: url, localPath: _pickedImagePath);
  }

  Widget _productCard(
    AppLocalizations l10n,
    CatalogueState state,
    CatalogueProduct product,
    bool canEdit,
  ) {
    final editable = canEdit && !product.isSoftDeleted;
    final categoryName = _categoryName(l10n, state, product.categoryId);
    return Semantics(
      container: true,
      child: Card(
        key: ValueKey('product-card-${product.id}'),
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Row(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  _listThumbnail(
                    l10n,
                    productId: product.id,
                    url: product.imageUrl,
                  ),
                  const SizedBox(width: 12),
                  Expanded(
                    child: Semantics(
                      header: true,
                      child: InkWell(
                        onTap: () => announceLabel(
                          ref,
                          '${product.name}, ${l10n.productStockLabel} '
                          '${product.stockQuantity}, ${l10n.productBasePriceLabel} '
                          '${product.basePrice}',
                        ),
                        child: Text(
                          product.name,
                          key: ValueKey('product-name-${product.id}'),
                          style: Theme.of(context).textTheme.titleMedium,
                        ),
                      ),
                    ),
                  ),
                  if (product.isSoftDeleted)
                    Chip(
                      key: ValueKey('product-deleted-badge-${product.id}'),
                      label: Text(l10n.productSoftDeletedBadge),
                    ),
                ],
              ),
              const SizedBox(height: 8),
              Text('${l10n.productCategoryLabel}: $categoryName'),
              const SizedBox(height: 4),
              Text('${l10n.productBasePriceLabel}: ${product.basePrice}'),
              const SizedBox(height: 4),
              Text(
                '${l10n.productStockLabel}: ${product.stockQuantity}'
                ' (${l10n.productAvailableQuantityLabel}: '
                '${product.availableQuantity})',
              ),
              Text(
                '${l10n.productReservedQuantityLabel}: '
                '${product.reservedQuantity}',
              ),
              const SizedBox(height: 8),
              Semantics(
                liveRegion: true,
                child: Text(
                  product.manualAvailability
                      ? l10n.productManualAvailabilityOn
                      : l10n.productManualAvailabilityOff,
                ),
              ),
              Semantics(
                liveRegion: true,
                child: Text(
                  product.orderable
                      ? l10n.productOrderableYes
                      : l10n.productOrderableNo,
                ),
              ),
              if (product.imageKey != null &&
                  product.imageKey!.isNotEmpty) ...<Widget>[
                const SizedBox(height: 4),
                Text(
                  '${l10n.productImageKeyLabel}: ${product.imageKey}',
                  key: ValueKey('product-image-key-${product.id}'),
                ),
              ],
              const Divider(),
              Text(
                l10n.productVariantsLabel,
                style: Theme.of(context).textTheme.titleSmall,
              ),
              const SizedBox(height: 4),
              Semantics(
                liveRegion: true,
                child: Text(
                  '${l10n.productVariantSharedStock} '
                  '${product.stockQuantity}',
                ),
              ),
              if (product.variants.isEmpty)
                Text(l10n.productNoVariants)
              else
                for (final variant in product.variants)
                  Padding(
                    padding: const EdgeInsets.symmetric(vertical: 4),
                    child: Row(
                      children: <Widget>[
                        Expanded(
                          child: Text(
                            '${variant.label} — ${variant.price}'
                            ' (${variant.active ? l10n.productVariantActiveLabel : l10n.disableVariant})',
                          ),
                        ),
                        if (editable) ...<Widget>[
                          TextButton(
                            key: ValueKey('product-variant-edit-${variant.id}'),
                            onPressed: () =>
                                _openVariantEditor(product, variant: variant),
                            child: Text(l10n.editVariant),
                          ),
                          TextButton(
                            key: ValueKey(
                              'product-variant-disable-${variant.id}',
                            ),
                            onPressed: variant.active
                                ? () => ref
                                      .read(
                                        catalogueControllerProvider.notifier,
                                      )
                                      .disableVariant(
                                        productId: product.id,
                                        variantId: variant.id,
                                      )
                                : null,
                            child: Text(l10n.disableVariant),
                          ),
                        ],
                      ],
                    ),
                  ),
              if (_variantProductId == product.id && editable) ...<Widget>[
                const SizedBox(height: 8),
                _variantEditor(l10n, product),
              ],
              if (editable) ...<Widget>[
                const Divider(),
                Semantics(
                  enabled: editable,
                  child: SwitchListTile(
                    key: ValueKey(
                      'product-manual-availability-switch-${product.id}',
                    ),
                    title: Text(l10n.productManualAvailabilityLabel),
                    subtitle: Text(l10n.productManualAvailabilityHint),
                    value: product.manualAvailability,
                    onChanged: (value) {
                      announceLabel(
                        ref,
                        value
                            ? l10n.productManualAvailabilityOn
                            : l10n.productManualAvailabilityOff,
                      );
                      ref
                          .read(catalogueControllerProvider.notifier)
                          .setAvailability(
                            productId: product.id,
                            available: value,
                          );
                    },
                  ),
                ),
                const SizedBox(height: 8),
                TextFormField(
                  key: ValueKey('product-stock-update-field-${product.id}'),
                  controller: _stockController(product),
                  enabled: canEdit,
                  keyboardType: TextInputType.number,
                  decoration: InputDecoration(
                    labelText: l10n.productStockLabel,
                  ),
                ),
                const SizedBox(height: 8),
                Semantics(
                  liveRegion: true,
                  child: Text(
                    _stockErrorId == product.id ? l10n.productStockInvalid : '',
                    key: ValueKey('product-stock-error-${product.id}'),
                    style: TextStyle(
                      color: Theme.of(context).colorScheme.error,
                    ),
                  ),
                ),
                Align(
                  alignment: AlignmentDirectional.centerStart,
                  child: Semantics(
                    enabled: canEdit,
                    button: true,
                    child: OutlinedButton.icon(
                      key: ValueKey('product-stock-save-${product.id}'),
                      onPressed: canEdit
                          ? () {
                              announceLabel(ref, l10n.saveStock);
                              _saveStock(product, l10n);
                            }
                          : null,
                      icon: const Icon(Icons.inventory_2_outlined),
                      label: Text(l10n.saveStock),
                    ),
                  ),
                ),
                const SizedBox(height: 8),
                Row(
                  children: <Widget>[
                    Expanded(
                      child: OutlinedButton.icon(
                        key: ValueKey('product-add-variant-${product.id}'),
                        onPressed: () => _openVariantEditor(product),
                        icon: const Icon(Icons.add),
                        label: Text(l10n.addVariant),
                      ),
                    ),
                    const SizedBox(width: 12),
                    Expanded(
                      child: OutlinedButton.icon(
                        key: ValueKey('product-edit-${product.id}'),
                        onPressed: () => _openEditor(product),
                        icon: const Icon(Icons.edit_outlined),
                        label: Text(l10n.editProduct),
                      ),
                    ),
                  ],
                ),
                const SizedBox(height: 8),
                Semantics(
                  enabled: editable,
                  button: true,
                  child: OutlinedButton.icon(
                    key: ValueKey('product-delete-${product.id}'),
                    onPressed: editable
                        ? () => _confirmDelete(product, l10n)
                        : null,
                    icon: const Icon(Icons.delete_outline),
                    label: Text(l10n.deleteProduct),
                  ),
                ),
              ],
            ],
          ),
        ),
      ),
    );
  }

  String _categoryName(
    AppLocalizations l10n,
    CatalogueState state,
    String categoryId,
  ) {
    for (final category in state.categories) {
      if (category.id == categoryId) return category.name;
    }
    return l10n.productCategoryUnavailable;
  }

  Future<void> _saveStock(
    CatalogueProduct product,
    AppLocalizations l10n,
  ) async {
    final value = int.tryParse(_stockController(product).text.trim());
    if (value == null || CatalogueValidators.stock(value) != null) {
      setState(() => _stockErrorId = product.id);
      return;
    }
    setState(() => _stockErrorId = null);
    await ref
        .read(catalogueControllerProvider.notifier)
        .updateStock(productId: product.id, stockQuantity: value);
  }

  void _openVariantEditor(
    CatalogueProduct product, {
    CatalogueVariant? variant,
  }) {
    setState(() {
      _variantProductId = product.id;
      _variantId = variant?.id;
      _variantLabel.text = variant?.label ?? '';
      _variantPrice.text = variant?.price ?? '';
      _variantActive = variant?.active ?? true;
    });
  }

  Future<void> _saveVariant() async {
    if (!_variantFormKey.currentState!.validate()) return;
    final productId = _variantProductId;
    if (productId == null) return;
    final notifier = ref.read(catalogueControllerProvider.notifier);
    if (_variantId == null) {
      await notifier.addVariant(
        productId: productId,
        label: _variantLabel.text.trim(),
        price: _variantPrice.text.trim(),
        active: _variantActive,
      );
    } else {
      await notifier.updateVariant(
        productId: productId,
        variantId: _variantId!,
        label: _variantLabel.text.trim(),
        price: _variantPrice.text.trim(),
        active: _variantActive,
      );
    }
  }

  Widget _variantEditor(AppLocalizations l10n, CatalogueProduct product) {
    return Semantics(
      container: true,
      label: _variantId == null ? l10n.addVariant : l10n.editVariant,
      child: Form(
        key: _variantFormKey,
        autovalidateMode: AutovalidateMode.onUserInteraction,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Text(
              _variantId == null ? l10n.addVariant : l10n.editVariant,
              style: Theme.of(context).textTheme.titleSmall,
            ),
            const SizedBox(height: 8),
            Text(l10n.productVariantEditHint),
            const SizedBox(height: 8),
            TextFormField(
              key: const Key('variant-label-field'),
              controller: _variantLabel,
              decoration: InputDecoration(labelText: l10n.productVariantLabel),
              validator: (value) {
                final error = CatalogueValidators.name(value ?? '');
                if (error == 'required') return l10n.variantLabelRequired;
                if (error == 'too_long') return l10n.productNameTooLong;
                return null;
              },
            ),
            const SizedBox(height: 8),
            TextFormField(
              key: const Key('variant-price-field'),
              controller: _variantPrice,
              keyboardType: const TextInputType.numberWithOptions(
                decimal: true,
              ),
              decoration: InputDecoration(
                labelText: l10n.productVariantPriceLabel,
              ),
              validator: (value) =>
                  CatalogueValidators.price(value ?? '') == null
                  ? null
                  : l10n.variantPriceInvalid,
            ),
            const SizedBox(height: 8),
            Semantics(
              enabled: true,
              child: SwitchListTile(
                key: const Key('variant-active-switch'),
                title: Text(l10n.productVariantActiveLabel),
                value: _variantActive,
                onChanged: (value) => setState(() => _variantActive = value),
              ),
            ),
            Semantics(
              liveRegion: true,
              child: Text(
                '${l10n.productVariantSharedStock} ${product.stockQuantity}',
              ),
            ),
            const SizedBox(height: 8),
            Row(
              children: <Widget>[
                Expanded(
                  child: OutlinedButton(
                    key: const Key('variant-editor-cancel'),
                    onPressed: () => setState(_closeVariantEditor),
                    child: Text(l10n.cancel),
                  ),
                ),
                const SizedBox(width: 12),
                Expanded(
                  child: FilledButton(
                    key: const Key('variant-editor-save'),
                    onPressed: _saveVariant,
                    child: Text(l10n.saveVariant),
                  ),
                ),
              ],
            ),
          ],
        ),
      ),
    );
  }

  Future<void> _confirmDelete(
    CatalogueProduct product,
    AppLocalizations l10n,
  ) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(l10n.productDeleteConfirmTitle),
        content: Text(l10n.productDeleteConfirmBody),
        actions: <Widget>[
          TextButton(
            key: const Key('product-delete-cancel'),
            onPressed: () => Navigator.of(context).pop(false),
            child: Text(l10n.cancel),
          ),
          FilledButton(
            key: const Key('product-delete-confirm'),
            onPressed: () => Navigator.of(context).pop(true),
            child: Text(l10n.confirmDelete),
          ),
        ],
      ),
    );
    if (confirmed == true && mounted) {
      await ref
          .read(catalogueControllerProvider.notifier)
          .softDelete(productId: product.id);
    }
  }
}
