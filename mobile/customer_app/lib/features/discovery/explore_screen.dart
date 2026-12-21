import 'package:cached_network_image/cached_network_image.dart';
import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';
import 'package:customer_app/features/cart/cart_controller.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:customer_app/features/customer_profile/customer_profile_controller.dart';
import 'package:customer_app/features/discovery/discovery_controller.dart';
import 'package:customer_app/features/discovery/discovery_models.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class ExploreScreen extends ConsumerStatefulWidget {
  const ExploreScreen({super.key, this.initialQuery, this.onQueryConsumed});

  /// Query supplied by Customer Home voice search. The Search tab remains the
  /// single owner of the real discovery request.
  final String? initialQuery;
  final VoidCallback? onQueryConsumed;

  @override
  ConsumerState<ExploreScreen> createState() => _ExploreScreenState();
}

class _ExploreScreenState extends ConsumerState<ExploreScreen>
    with TickerProviderStateMixin {
  late final TabController _tabController;
  final _focusNode = FocusNode();
  final _searchController = TextEditingController();
  String _selectedFulfilment = 'delivery';

  @override
  void initState() {
    super.initState();
    _tabController = TabController(length: 2, vsync: this);
    _tabController.addListener(() {
      if (!_tabController.indexIsChanging) _onSearch();
    });
    _searchController.addListener(() => setState(() {}));
    if (widget.initialQuery != null && widget.initialQuery!.isNotEmpty) {
      _searchController.text = widget.initialQuery!;
    }
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      await ref.read(customerProfileControllerProvider.notifier).loadAddress();
      if (mounted) _onSearch();
      if (mounted) widget.onQueryConsumed?.call();
    });
  }

  @override
  void dispose() {
    _tabController.dispose();
    _searchController.dispose();
    _focusNode.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;

    return Column(
      children: <Widget>[
        Padding(
          padding: const EdgeInsets.fromLTRB(
            AppSpacing.x4,
            AppSpacing.x3,
            AppSpacing.x4,
            AppSpacing.x2,
          ),
          child: TextField(
            controller: _searchController,
            focusNode: _focusNode,
            textInputAction: TextInputAction.search,
            onSubmitted: (_) => _onSearch(),
            decoration: InputDecoration(
              hintText: l10n.exploreSearchHint,
              prefixIcon: const Icon(Icons.search, color: CustomerColors.muted),
              suffixIcon: _searchController.text.isEmpty
                  ? null
                  : IconButton(
                      onPressed: () {
                        _searchController.clear();
                        setState(() {});
                      },
                      icon: const Icon(
                        Icons.close,
                        color: CustomerColors.error,
                      ),
                    ),
              border: OutlineInputBorder(
                borderRadius: BorderRadius.circular(AppRadius.input),
                borderSide: BorderSide(color: CustomerColors.outline),
              ),
              enabledBorder: OutlineInputBorder(
                borderRadius: BorderRadius.circular(AppRadius.input),
                borderSide: BorderSide(color: CustomerColors.outline),
              ),
              focusedBorder: OutlineInputBorder(
                borderRadius: BorderRadius.circular(AppRadius.input),
                borderSide: BorderSide(
                  color: CustomerColors.primaryDeep,
                  width: 1.5,
                ),
              ),
              fillColor: CustomerColors.white,
              filled: true,
              contentPadding: const EdgeInsets.symmetric(
                horizontal: AppSpacing.x4,
                vertical: AppSpacing.x3,
              ),
            ),
          ),
        ),
        Padding(
          padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x4),
          child: Row(
            children: <Widget>[
              Expanded(
                child: SegmentedButton<String>(
                  showSelectedIcon: false,
                  segments: <ButtonSegment<String>>[
                    ButtonSegment(
                      value: 'delivery',
                      label: Text(l10n.exploreDelivery),
                      icon: const Icon(Icons.delivery_dining),
                    ),
                    ButtonSegment(
                      value: 'pickup',
                      label: Text(l10n.explorePickup),
                      icon: const Icon(Icons.store),
                    ),
                  ],
                  selected: <String>{_selectedFulfilment},
                  onSelectionChanged: (selection) {
                    announceLabel(
                      ref,
                      selection.first == 'delivery'
                          ? l10n.exploreDelivery
                          : l10n.explorePickup,
                    );
                    setState(() => _selectedFulfilment = selection.first);
                    _onSearch();
                  },
                ),
              ),
            ],
          ),
        ),
        const SizedBox(height: AppSpacing.x2),
        TabBar(
          controller: _tabController,
          tabs: <Tab>[
            Tab(text: l10n.exploreTab),
            Tab(text: l10n.productsTab),
          ],
        ),
        Expanded(
          child: TabBarView(
            controller: _tabController,
            children: <Widget>[_buildVendorsTab(l10n), _buildProductsTab(l10n)],
          ),
        ),
      ],
    );
  }

  void _onSearch() {
    if (_tabController.index == 0) {
      ref
          .read(discoveryVendorControllerProvider.notifier)
          .loadVendors(
            DiscoveryVendorParams(
              query: _searchController.text,
              customerPincode: ref
                  .read(customerProfileControllerProvider)
                  .address
                  ?.pincode,
              fulfilmentType: _selectedFulfilment,
            ),
            refresh: true,
          );
    } else {
      ref
          .read(discoveryProductControllerProvider.notifier)
          .loadProducts(
            DiscoveryProductParams(
              query: _searchController.text,
              customerPincode:
                  ref
                      .read(customerProfileControllerProvider)
                      .address
                      ?.pincode ??
                  '',
            ),
            refresh: true,
          );
    }
  }

  Widget _buildVendorsTab(AppLocalizations l10n) {
    final state = ref.watch(discoveryVendorControllerProvider);

    return RefreshIndicator(
      onRefresh: () async => _onSearch(),
      child: switch (state.status) {
        DiscoveryStatus.loading =>
          state.vendors.isEmpty
              ? const AppListSkeleton()
              : _buildVendorsList(l10n, state),
        DiscoveryStatus.error => AppErrorView(
          message: state.errorMessage ?? l10n.serverError,
          onRetry: _onSearch,
        ),
        DiscoveryStatus.loaded =>
          state.vendors.isEmpty
              ? AppEmptyView(
                  title: l10n.exploreNoVendors,
                  body: l10n.homeNoVendorsBody,
                )
              : _buildVendorsList(l10n, state),
        _ => const AppListSkeleton(),
      },
    );
  }

  Widget _buildVendorsList(AppLocalizations l10n, DiscoveryVendorState state) {
    return ListView.builder(
      padding: const EdgeInsets.all(AppSpacing.x4),
      itemCount: state.vendors.length + (state.hasMore ? 1 : 0),
      itemBuilder: (context, index) {
        if (index >= state.vendors.length) {
          return Padding(
            padding: const EdgeInsets.all(AppSpacing.x4),
            child: Center(
              child: TextButton(
                onPressed: state.status == DiscoveryStatus.loading
                    ? null
                    : () => ref
                          .read(discoveryVendorControllerProvider.notifier)
                          .loadVendors(
                            DiscoveryVendorParams(
                              query: _searchController.text,
                              fulfilmentType: _selectedFulfilment,
                              customerPincode: ref
                                  .read(customerProfileControllerProvider)
                                  .address
                                  ?.pincode,
                              cursor: state.cursor,
                            ),
                          ),
                child: Text(l10n.exploreLoadMore),
              ),
            ),
          );
        }
        return _VendorCard(vendor: state.vendors[index]);
      },
    );
  }

  Widget _buildProductsTab(AppLocalizations l10n) {
    final state = ref.watch(discoveryProductControllerProvider);
    if (state.status == DiscoveryStatus.loading && state.products.isEmpty) {
      return const AppListSkeleton();
    }
    if (state.status == DiscoveryStatus.error) {
      return AppErrorView(
        message: state.errorMessage ?? l10n.serverError,
        onRetry: _onSearch,
      );
    }
    if (state.status == DiscoveryStatus.loaded && state.products.isEmpty) {
      return AppEmptyView(title: l10n.exploreNoProducts);
    }
    return ListView.builder(
      padding: const EdgeInsets.all(AppSpacing.x4),
      itemCount: state.products.length + (state.hasMore ? 1 : 0),
      itemBuilder: (context, index) {
        if (index == state.products.length) {
          return Center(
            child: TextButton(
              onPressed: state.status == DiscoveryStatus.loading
                  ? null
                  : () => ref
                        .read(discoveryProductControllerProvider.notifier)
                        .loadProducts(
                          DiscoveryProductParams(
                            query: _searchController.text,
                            customerPincode:
                                ref
                                    .read(customerProfileControllerProvider)
                                    .address
                                    ?.pincode ??
                                '',
                            cursor: state.cursor,
                          ),
                        ),
              child: Text(l10n.exploreLoadMore),
            ),
          );
        }
        return _ProductCard(product: state.products[index]);
      },
    );
  }
}

class _VendorCard extends ConsumerWidget {
  const _VendorCard({required this.vendor});

  final DiscoveryVendor vendor;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final isOpen = vendor.canAcceptNewOrders;

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x3),
      child: AppSurfaceCard(
        semanticLabel: vendor.businessName,
        onTap: () {
          announceLabel(ref, vendor.businessName);
          Navigator.push(
            context,
            MaterialPageRoute<void>(
              builder: (_) => VendorProductsScreen(
                vendorId: vendor.id,
                vendorName: vendor.businessName,
                vendor: vendor,
              ),
            ),
          );
        },
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            // Vendor header: name + status + key actions
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                // Icon prefix
                Container(
                  width: AppSpacing.x12,
                  height: AppSpacing.x12,
                  decoration: BoxDecoration(
                    color: CustomerColors.primarySoft,
                    borderRadius: BorderRadius.circular(AppRadius.thumbnail),
                  ),
                  child: const Icon(
                    Icons.storefront_outlined,
                    color: CustomerColors.primaryDeep,
                  ),
                ),
                const SizedBox(width: AppSpacing.x3),
                // Name + owner + status in a compact column
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        vendor.businessName,
                        style: Theme.of(context).textTheme.titleSmall,
                        overflow: TextOverflow.ellipsis,
                        maxLines: 1,
                      ),
                      const SizedBox(height: AppSpacing.x1),
                      Text(
                        vendor.ownerName,
                        style: Theme.of(context).textTheme.bodySmall
                            ?.copyWith(color: CustomerColors.muted),
                        overflow: TextOverflow.ellipsis,
                        maxLines: 1,
                      ),
                    ],
                  ),
                ),
                // Status pill on the right
                AppStatusPill(
                  label: isOpen ? l10n.exploreOpenNow : l10n.exploreClosedNow,
                  tone: isOpen ? AppStatusTone.success : AppStatusTone.neutral,
                ),
              ],
            ),
            const SizedBox(height: AppSpacing.x2),
            // Address + amenities line
            Text(
              vendor.businessAddress,
              maxLines: 1,
              overflow: TextOverflow.ellipsis,
              style: Theme.of(context).textTheme.bodySmall
                  ?.copyWith(color: CustomerColors.muted),
            ),
            const SizedBox(height: AppSpacing.x1),
            // Delivery / Pickup / Distance tags
            Wrap(
              spacing: AppSpacing.x1,
              runSpacing: AppSpacing.x1,
              children: <Widget>[
                if (vendor.distanceKm != null)
                  AppStatusPill(
                    label: '${vendor.distanceKm!.toStringAsFixed(1)} km',
                    icon: Icons.near_me_outlined,
                  ),
                if (vendor.deliveryEnabled)
                  AppStatusPill(
                    label: l10n.exploreDelivery,
                    icon: Icons.delivery_dining,
                  ),
                if (vendor.pickupEnabled)
                  AppStatusPill(label: l10n.explorePickup, icon: Icons.store),
              ],
            ),
          ],
        ),
      ),
    );
  }
}

class VendorProductsScreen extends ConsumerStatefulWidget {
  const VendorProductsScreen({
    super.key,
    required this.vendorId,
    required this.vendorName,
    this.vendor,
  });

  final String vendorId;
  final String vendorName;
  final DiscoveryVendor? vendor;

  @override
  ConsumerState<VendorProductsScreen> createState() =>
      _VendorProductsScreenState();
}

class _VendorProductsScreenState extends ConsumerState<VendorProductsScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref
          .read(discoveryProductControllerProvider.notifier)
          .loadVendorProducts(widget.vendorId, refresh: true);
    });
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(discoveryProductControllerProvider);

    return Scaffold(
      appBar: AppBar(title: Text(widget.vendorName)),
      body: ListView(
        padding: const EdgeInsets.all(AppSpacing.x4),
        children: <Widget>[
          if (widget.vendor != null)
            AppSurfaceCard(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  // Vendor name and header info
                  Row(
                    children: <Widget>[
                      Expanded(
                        child: Text(
                          widget.vendor!.businessName,
                          style: Theme.of(context).textTheme.titleSmall,
                          overflow: TextOverflow.ellipsis,
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: AppSpacing.x1),
                  // Address
                  Text(
                    widget.vendor!.businessAddress,
                    style: Theme.of(context).textTheme.bodySmall
                        ?.copyWith(color: CustomerColors.muted),
                  ),
                  const SizedBox(height: AppSpacing.x1),
                  // Status + delivery/pickup/distance tags
                  Wrap(
                    spacing: AppSpacing.x1,
                    runSpacing: AppSpacing.x1,
                    children: <Widget>[
                      AppStatusPill(
                        label: widget.vendor!.canAcceptNewOrders
                            ? l10n.exploreOpenNow
                            : l10n.exploreClosedNow,
                        tone: widget.vendor!.canAcceptNewOrders
                            ? AppStatusTone.success
                            : AppStatusTone.neutral,
                      ),
                      if (widget.vendor!.deliveryEnabled)
                        AppStatusPill(
                          label: l10n.exploreDelivery,
                          icon: Icons.delivery_dining,
                        ),
                      if (widget.vendor!.pickupEnabled)
                        AppStatusPill(
                          label: l10n.explorePickup,
                          icon: Icons.store,
                        ),
                      if (widget.vendor!.distanceKm != null)
                        AppStatusPill(
                          label:
                              '${widget.vendor!.distanceKm!.toStringAsFixed(1)} km',
                          icon: Icons.near_me_outlined,
                        ),
                    ],
                  ),
                  if (!widget.vendor!.canAcceptNewOrders) ...<Widget>[
                    const SizedBox(height: AppSpacing.x2),
                    Text(
                      l10n.exploreVendorClosed,
                      style: Theme.of(context).textTheme.bodySmall
                          ?.copyWith(color: CustomerColors.warning),
                    ),
                  ],
                ],
              ),
            ),
          const SizedBox(height: AppSpacing.x4),
          switch (state.status) {
            DiscoveryStatus.loading => const SizedBox(
              height: 320,
              child: AppListSkeleton(rows: 3),
            ),
            DiscoveryStatus.error => AppErrorView(
              message: state.errorMessage ?? l10n.serverError,
              onRetry: () => ref
                  .read(discoveryProductControllerProvider.notifier)
                  .loadVendorProducts(widget.vendorId, refresh: true),
            ),
            DiscoveryStatus.loaded =>
              state.products.isEmpty
                  ? AppEmptyView(title: l10n.exploreNoProducts)
                  : Column(
                      children: <Widget>[
                        for (final product in state.products)
                          _ProductCard(product: product),
                        if (state.hasMore)
                          TextButton(
                            onPressed: state.status == DiscoveryStatus.loading
                                ? null
                                : () => ref
                                      .read(
                                        discoveryProductControllerProvider
                                            .notifier,
                                      )
                                      .loadVendorProducts(
                                        widget.vendorId,
                                        cursor: state.cursor,
                                      ),
                            child: Text(l10n.exploreLoadMore),
                          ),
                      ],
                    ),
            _ => const AppListSkeleton(),
          },
        ],
      ),
    );
  }
}

class _ProductCard extends ConsumerWidget {
  const _ProductCard({required this.product});

  final DiscoveryProduct product;

  // Build a Supabase Storage public URL from the image_key.
  // Expected key formats: "supplied/product/{name}.webp" or "product_images/{name}.jpg"
  String? _imageUrlFromKey(String? key) {
    if (key == null) return null;
    final base =
        'https://qvvbtcilchxatrppssoo.storage.supabase.co/storage/v1/object/public/product-images';
    // Normalise: seed stores "product_images/tomato.jpg", API stores "supplied/product/dal.webp"
    final normalized = key.replaceFirst('product_images', 'supplied/product');
    return '$base/$normalized';
  }

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;

    // Prefer explicit imageUrl from API; fall back to constructing from image_key.
    final imageUrl = product.imageUrl ?? _imageUrlFromKey(product.imageKey);

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x3),
      child: AppSurfaceCard(
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            ClipRRect(
              borderRadius: BorderRadius.circular(AppRadius.thumbnail),
              child: imageUrl != null
                  ? CachedNetworkImage(
                      imageUrl: imageUrl,
                      width: 72,
                      height: 72,
                      fit: BoxFit.cover,
                      placeholder: (_, _) =>
                          const AppSkeletonBox(width: 72, height: 72),
                      errorWidget: (_, _, _) => const _ImageFallback(),
                    )
                  : const _ImageFallback(),
            ),
            const SizedBox(width: AppSpacing.x3),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    product.name,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                  const SizedBox(height: AppSpacing.x1),
                  Text(
                    '${product.vendorName} · ${product.categoryName}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.bodySmall
                        ?.copyWith(color: CustomerColors.muted),
                  ),
                  const SizedBox(height: AppSpacing.x2),
                  Row(
                    children: <Widget>[
                      Expanded(
                        child: Text(
                          product.displayPrice,
                          style: Theme.of(context).textTheme.titleSmall
                              ?.copyWith(
                                color: CustomerColors.primaryDeep,
                                fontWeight: FontWeight.w700,
                              ),
                        ),
                      ),
                      AppStatusPill(
                        label: product.orderable
                            ? l10n.exploreOpenNow
                            : l10n.productUnavailable,
                        tone: product.orderable
                            ? AppStatusTone.success
                            : AppStatusTone.neutral,
                      ),
                    ],
                  ),
                  const SizedBox(height: AppSpacing.x2),
                  // Stock / availability
                  if (product.stockQuantity > 0)
                    AppStatusPill(
                      label:
                          '${product.availableQuantity} available of ${product.stockQuantity}',
                      tone: AppStatusTone.success,
                    )
                  else
                    AppStatusPill(
                      label: l10n.productUnavailable,
                      tone: AppStatusTone.neutral,
                    ),
                  const SizedBox(height: AppSpacing.x2),
                  Row(
                    children: <Widget>[
                      Expanded(
                        child: OutlinedButton(
                          onPressed: () => _showDetails(context, ref),
                          child: Text(l10n.productDescription),
                        ),
                      ),
                      const SizedBox(width: AppSpacing.x2),
                      Expanded(
                        child: FilledButton(
                          onPressed: product.orderable
                              ? () => _addToCart(context, ref)
                              : null,
                          child: Text(
                            product.orderable
                                ? l10n.productAddToCart
                                : l10n.productUnavailable,
                          ),
                        ),
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }

  void _showDetails(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    announceLabel(ref, product.name);
    final imageUrl = product.imageUrl ?? _imageUrlFromKey(product.imageKey);
    showModalBottomSheet<void>(
      context: context,
      isScrollControlled: true,
      builder: (sheetContext) => SafeArea(
        child: SingleChildScrollView(
          padding: const EdgeInsets.all(AppSpacing.x6),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              if (imageUrl != null)
                ClipRRect(
                  borderRadius: BorderRadius.circular(AppRadius.card),
                  child: CachedNetworkImage(
                    imageUrl: imageUrl,
                    height: 180,
                    width: double.infinity,
                    fit: BoxFit.cover,
                    errorWidget: (_, _, _) => const _ImageFallback(
                      width: double.infinity,
                      height: 180,
                    ),
                  ),
                ),
              const SizedBox(height: AppSpacing.x4),
              Text(
                product.name,
                style: Theme.of(context).textTheme.headlineMedium,
              ),
              const SizedBox(height: AppSpacing.x1),
              Text(
                product.vendorName,
                style: Theme.of(context).textTheme.bodyMedium
                    ?.copyWith(color: CustomerColors.muted),
              ),
              const SizedBox(height: AppSpacing.x3),
              Text(
                product.displayPrice,
                style: Theme.of(context).textTheme.headlineMedium
                    ?.copyWith(color: CustomerColors.primaryDeep),
              ),
              const SizedBox(height: AppSpacing.x2),
              Text(
                '${l10n.productQuantity}: ${product.availableQuantity}',
                style: Theme.of(context).textTheme.bodySmall,
              ),
              if (product.description != null &&
                  product.description!.isNotEmpty) ...<Widget>[
                const SizedBox(height: AppSpacing.x3),
                Text(product.description!),
              ],
              const SizedBox(height: AppSpacing.x5),
              SizedBox(
                width: double.infinity,
                child: FilledButton(
                  onPressed: product.orderable
                      ? () {
                          Navigator.pop(sheetContext);
                          _addToCart(context, ref);
                        }
                      : null,
                  child: Text(
                    product.orderable
                        ? l10n.productAddToCart
                        : l10n.productUnavailable,
                  ),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }

  Future<void> _addToCart(BuildContext context, WidgetRef ref) async {
    final l10n = AppLocalizations.of(context)!;
    announceLabel(ref, product.name);
    String? variantId;
    if (product.variants.isNotEmpty) {
      variantId = await showModalBottomSheet<String>(
        context: context,
        builder: (sheetContext) => SafeArea(
          child: Column(
            mainAxisSize: MainAxisSize.min,
            children: <Widget>[
              Padding(
                padding: const EdgeInsets.all(AppSpacing.x4),
                child: Text(
                  l10n.productSelectVariant,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
              for (final variant in product.variants.where(
                (value) => value.active,
              ))
                ListTile(
                  title: Text(variant.label),
                  trailing: Text('₹${variant.price}'),
                  onTap: () => Navigator.pop(sheetContext, variant.id),
                ),
              const SizedBox(height: AppSpacing.x3),
            ],
          ),
        ),
      );
      if (variantId == null) return;
      if (!context.mounted) return;
    }
    final controller = ref.read(localCartControllerProvider.notifier);
    final item = CartItem(
      productId: product.id,
      variantId: variantId,
      quantity: 1,
    );
    if (!controller.add(product.vendorId, item)) {
      if (!context.mounted) return;
      final replace = await showModalBottomSheet<bool>(
        context: context,
        builder: (sheetContext) => SafeArea(
          child: Padding(
            padding: const EdgeInsets.all(AppSpacing.x5),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                Text(
                  l10n.cartMixedVendorError,
                  style: Theme.of(sheetContext).textTheme.titleMedium,
                ),
                const SizedBox(height: AppSpacing.x3),
                OutlinedButton(
                  onPressed: () => Navigator.pop(sheetContext, false),
                  child: Text(l10n.cartKeepCurrent),
                ),
                const SizedBox(height: AppSpacing.x2),
                FilledButton(
                  onPressed: () => Navigator.pop(sheetContext, true),
                  child: Text(l10n.cartReplace),
                ),
              ],
            ),
          ),
        ),
      );
      if (replace != true) return;
      controller.add(product.vendorId, item, replace: true);
    }
    await ref
        .read(cartValidateControllerProvider.notifier)
        .validate(ref.read(localCartControllerProvider).items);
    if (!context.mounted) return;
    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(l10n.productInCart)));
  }
}

class _ImageFallback extends StatelessWidget {
  const _ImageFallback({this.width = 72, this.height = 72});

  final double width;
  final double height;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: width,
      height: height,
      decoration: BoxDecoration(
        color: CustomerColors.surfaceSubtle,
        borderRadius: BorderRadius.circular(AppRadius.thumbnail),
        border: Border.all(color: CustomerColors.outline),
      ),
      child: const Icon(
        Icons.image_outlined,
        color: CustomerColors.muted,
        size: 28,
      ),
    );
  }
}

/// Category listing backed by the same vendor/product discovery endpoints.
class CategoryListingScreen extends ConsumerStatefulWidget {
  const CategoryListingScreen({
    super.key,
    required this.categoryId,
    required this.categoryName,
  });

  final String categoryId;
  final String categoryName;

  @override
  ConsumerState<CategoryListingScreen> createState() =>
      _CategoryListingScreenState();
}

class _CategoryListingScreenState extends ConsumerState<CategoryListingScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref
          .read(discoveryProductControllerProvider.notifier)
          .loadProducts(
            DiscoveryProductParams(
              categoryId: widget.categoryId,
              customerPincode:
                  ref
                      .read(customerProfileControllerProvider)
                      .address
                      ?.pincode ??
                  '',
            ),
            refresh: true,
          );
    });
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(discoveryProductControllerProvider);
    return Scaffold(
      appBar: AppBar(title: Text(widget.categoryName)),
      body: switch (state.status) {
        DiscoveryStatus.loading => const AppListSkeleton(),
        DiscoveryStatus.error => AppErrorView(
          message: state.errorMessage ?? l10n.serverError,
          onRetry: () => ref
              .read(discoveryProductControllerProvider.notifier)
              .loadProducts(
                DiscoveryProductParams(
                  categoryId: widget.categoryId,
                  customerPincode:
                      ref
                          .read(customerProfileControllerProvider)
                          .address
                          ?.pincode ??
                      '',
                ),
                refresh: true,
              ),
        ),
        DiscoveryStatus.loaded =>
          state.products.isEmpty
              ? AppEmptyView(title: l10n.exploreNoProducts)
              : ListView(
                  padding: const EdgeInsets.all(AppSpacing.x4),
                  children: <Widget>[
                    for (final product in state.products)
                      _ProductCard(product: product),
                  ],
                ),
        _ => const AppListSkeleton(),
      },
    );
  }
}
