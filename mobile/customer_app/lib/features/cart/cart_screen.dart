import 'package:cached_network_image/cached_network_image.dart';
import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';
import 'package:customer_app/features/cart/cart_controller.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:customer_app/features/customer_profile/address_screen.dart';
import 'package:customer_app/features/customer_profile/customer_profile_controller.dart';
import 'package:customer_app/features/discovery/discovery_controller.dart';
import 'package:customer_app/features/discovery/discovery_models.dart';
import 'package:customer_app/features/orders/checkout_screen.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class CartScreen extends ConsumerStatefulWidget {
  const CartScreen({super.key});

  @override
  ConsumerState<CartScreen> createState() => _CartScreenState();
}

class _CartScreenState extends ConsumerState<CartScreen> {
  String _fulfilmentType = 'pickup';

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(customerProfileControllerProvider.notifier).loadAddress();
      _refreshQuote();
      _loadProductImages();
    });
  }

  /// Cart thumbnails use the same server-provided catalogue image URLs as
  /// discovery. No image is guessed from the local cart record.
  void _loadProductImages() {
    final vendorId = ref.read(localCartControllerProvider).vendorId;
    if (vendorId == null) return;
    ref
        .read(discoveryProductControllerProvider.notifier)
        .loadVendorProducts(vendorId, refresh: true);
  }

  @override
  Widget build(BuildContext context) {
    ref.listen(localCartControllerProvider, (previous, next) {
      if (previous?.items != next.items) _refreshQuote();
    });
    final l10n = AppLocalizations.of(context)!;
    final validateState = ref.watch(cartValidateControllerProvider);
    final quoteState = ref.watch(cartQuoteControllerProvider);

    return Scaffold(
      appBar: AppBar(title: Text(l10n.cartTitle)),
      body: _buildBody(l10n, validateState, quoteState),
      bottomNavigationBar: _buildCheckoutBar(l10n, quoteState),
    );
  }

  Widget _buildBody(
    AppLocalizations l10n,
    CartValidateState validateState,
    CartQuoteState quoteState,
  ) {
    final items = validateState.response?.items ?? [];
    final localCart = ref.watch(localCartControllerProvider);
    final vendorId =
        validateState.response?.vendorId ?? quoteState.response?.vendorId;
    final vendors = ref.watch(discoveryVendorControllerProvider).vendors;
    final products = ref.watch(discoveryProductControllerProvider).products;
    final imageUrls = <String, String?>{};
    for (final product in products) {
      imageUrls[product.id] = product.imageUrl;
    }
    DiscoveryVendor? vendor;
    for (final candidate in vendors) {
      if (candidate.id == vendorId) {
        vendor = candidate;
        break;
      }
    }
    final deliveryAvailable = vendor?.deliveryEnabled ?? true;
    final pickupAvailable = vendor?.pickupEnabled ?? true;

    if (validateState.status == CartStatus.error) {
      return AppErrorView(
        message: validateState.errorMessage ?? l10n.cartValidateError,
        onRetry: _refreshQuote,
      );
    }

    if (validateState.response?.valid == false) {
      return AppErrorView(
        message: validateState.response?.error ?? l10n.cartValidateError,
        onRetry: _refreshQuote,
      );
    }

    if (items.isEmpty) {
      return AppEmptyView(title: l10n.cartEmpty, body: l10n.cartEmptyBody);
    }

    return ListView(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.x4,
        AppSpacing.x4,
        AppSpacing.x4,
        AppSpacing.x8,
      ),
      children: <Widget>[
        if (vendor != null)
          Padding(
            padding: const EdgeInsets.only(bottom: AppSpacing.x3),
            child: Row(
              children: <Widget>[
                const Icon(
                  Icons.storefront_outlined,
                  color: CustomerColors.primaryDeep,
                ),
                const SizedBox(width: AppSpacing.x2),
                Expanded(
                  child: Text(
                    vendor.businessName,
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                ),
                AppStatusPill(
                  label: vendor.canAcceptNewOrders
                      ? l10n.exploreOpenNow
                      : l10n.exploreClosedNow,
                  tone: vendor.canAcceptNewOrders
                      ? AppStatusTone.success
                      : AppStatusTone.neutral,
                ),
              ],
            ),
          ),
        AppSectionHeader(title: l10n.cartFulfilmentLabel),
        const SizedBox(height: AppSpacing.x2),
        SegmentedButton<String>(
          segments: <ButtonSegment<String>>[
            ButtonSegment(
              value: 'delivery',
              enabled: deliveryAvailable,
              label: Text(l10n.cartFulfilmentDelivery),
              icon: const Icon(Icons.delivery_dining),
            ),
            ButtonSegment(
              value: 'pickup',
              enabled: pickupAvailable,
              label: Text(l10n.cartFulfilmentPickup),
              icon: const Icon(Icons.store),
            ),
          ],
          selected: <String>{
            if (_fulfilmentType == 'delivery' && !deliveryAvailable)
              'pickup'
            else if (_fulfilmentType == 'pickup' && !pickupAvailable)
              'delivery'
            else
              _fulfilmentType,
          },
          onSelectionChanged: (selection) {
            announceLabel(
              ref,
              selection.first == 'delivery'
                  ? l10n.cartFulfilmentDelivery
                  : l10n.cartFulfilmentPickup,
            );
            setState(() => _fulfilmentType = selection.first);
            _refreshQuote();
          },
        ),
        if (_fulfilmentType == 'delivery') ...<Widget>[
          const SizedBox(height: AppSpacing.x3),
          AppSurfaceCard(
            padding: const EdgeInsets.symmetric(
              horizontal: AppSpacing.x4,
              vertical: AppSpacing.x3,
            ),
            onTap: () async {
              announceLabel(ref, l10n.addressTitle);
              await Navigator.of(context).push(
                MaterialPageRoute<void>(builder: (_) => const AddressScreen()),
              );
              if (mounted) _refreshQuote();
            },
            semanticLabel: l10n.checkoutDeliveryAddress,
            child: Row(
              children: <Widget>[
                const Icon(Icons.location_on_outlined),
                const SizedBox(width: AppSpacing.x2),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        l10n.checkoutDeliveryAddress,
                        style: Theme.of(context).textTheme.labelSmall
                            ?.copyWith(color: CustomerColors.muted),
                      ),
                      Text(
                        ref
                                .watch(customerProfileControllerProvider)
                                .address
                                ?.shortAddress ??
                            l10n.addressSubtitle,
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: Theme.of(context).textTheme.bodyMedium,
                      ),
                    ],
                  ),
                ),
                const Icon(Icons.chevron_right),
              ],
            ),
          ),
        ],
        const SizedBox(height: AppSpacing.x4),
        AppSectionHeader(title: l10n.checkoutOrderSummary),
        const SizedBox(height: AppSpacing.x1),
        for (final item in items)
          _CartItemTile(
            item: item,
            localCart: localCart,
            imageUrl: imageUrls[item.productId],
          ),
        if (!items.every((item) => item.available)) ...<Widget>[
          const SizedBox(height: AppSpacing.x2),
          AppStatusPill(
            label: l10n.cartStockError,
            tone: AppStatusTone.danger,
            icon: Icons.error_outline,
          ),
        ],
        if (quoteState.status == CartStatus.error ||
            quoteState.response?.valid == false) ...<Widget>[
          const SizedBox(height: AppSpacing.x3),
          AppSurfaceCard(
            borderColor: CustomerColors.errorStrong,
            child: Text(
              quoteState.errorMessage ??
                  quoteState.response?.error ??
                  l10n.serverError,
              style: TextStyle(color: CustomerColors.errorStrong),
            ),
          ),
        ],
      ],
    );
  }

  Widget? _buildCheckoutBar(AppLocalizations l10n, CartQuoteState quoteState) {
    final quote = quoteState.response;
    if (quote == null || quote.valid != true) return null;
    return SafeArea(
      minimum: const EdgeInsets.fromLTRB(
        AppSpacing.x4,
        AppSpacing.x2,
        AppSpacing.x4,
        AppSpacing.x3,
      ),
      child: Column(
        mainAxisSize: MainAxisSize.min,
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          AppInfoRow(label: l10n.cartItemSubtotal, value: '₹${quote.subtotal}'),
          if (quote.deliveryFee != '0.00')
            AppInfoRow(
              label: l10n.cartDeliveryFee,
              value: '₹${quote.deliveryFee}',
            ),
          if (quote.pickupFee != '0.00')
            AppInfoRow(label: l10n.cartPickupFee, value: '₹${quote.pickupFee}'),
          const Divider(height: AppSpacing.x4),
          AppInfoRow(
            label: l10n.cartTotal,
            value: '₹${quote.total}',
            bold: true,
            valueColor: CustomerColors.primaryDeep,
          ),
          const SizedBox(height: AppSpacing.x2),
          FilledButton(
            onPressed: quote.items.isEmpty
                ? null
                : () {
                    announceLabel(ref, l10n.cartCheckoutButton);
                    _openCheckout(quote);
                  },
            child: Text(l10n.cartCheckoutButton),
          ),
        ],
      ),
    );
  }

  void _openCheckout(CartQuoteResponse quote) {
    Navigator.of(context).push(
      MaterialPageRoute<void>(
        builder: (_) => CheckoutScreen(
          items: quote.items,
          fulfilmentType: _fulfilmentType,
          quote: quote,
        ),
      ),
    );
  }

  void _refreshQuote() {
    final items = ref.read(localCartControllerProvider).items;
    if (items.isEmpty) {
      ref.read(cartValidateControllerProvider.notifier).clear();
      ref.read(cartQuoteControllerProvider.notifier).clear();
    } else {
      ref.read(cartValidateControllerProvider.notifier).validate(items);
      ref
          .read(cartQuoteControllerProvider.notifier)
          .getQuote(items, _fulfilmentType);
    }
  }
}

class _CartItemTile extends ConsumerWidget {
  const _CartItemTile({
    required this.item,
    required this.localCart,
    required this.imageUrl,
  });

  final CartItemSnapshot item;
  final LocalCartState localCart;
  final String? imageUrl;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x3),
      child: AppSurfaceCard(
        padding: const EdgeInsets.all(AppSpacing.x3),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            ClipRRect(
              borderRadius: BorderRadius.circular(AppRadius.thumbnail),
              child: imageUrl != null
                  ? CachedNetworkImage(
                      imageUrl: imageUrl!,
                      width: 64,
                      height: 64,
                      fit: BoxFit.cover,
                      placeholder: (_, _) => const AppSkeletonBox(
                        width: 64,
                        height: 64,
                        radius: AppRadius.thumbnail,
                      ),
                      errorWidget: (_, _, _) => const _CartImageFallback(),
                    )
                  : const _CartImageFallback(),
            ),
            const SizedBox(width: AppSpacing.x3),
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    item.displayLabel,
                    style: Theme.of(context).textTheme.titleSmall?.copyWith(
                      color: CustomerColors.charcoal,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                  const SizedBox(height: AppSpacing.x1),
                  Text(
                    '₹${item.unitPrice}',
                    style: Theme.of(context).textTheme.bodySmall
                        ?.copyWith(color: CustomerColors.muted),
                  ),
                  if (!item.available) ...<Widget>[
                    const SizedBox(height: AppSpacing.x1),
                    AppStatusPill(
                      label: l10n.cartStockError,
                      tone: AppStatusTone.danger,
                    ),
                  ],
                  const SizedBox(height: AppSpacing.x2),
                  Row(
                    children: <Widget>[
                      AppQuantityStepper(
                        quantity: item.quantity,
                        decreaseLabel: l10n.cartDecreaseQuantity,
                        increaseLabel: l10n.cartIncreaseQuantity,
                        onDecrease: () =>
                            _updateQuantity(ref, item.quantity - 1),
                        onIncrease: () =>
                            _updateQuantity(ref, item.quantity + 1),
                      ),
                      const Spacer(),
                      Text(
                        '₹${item.subtotal}',
                        style: Theme.of(context).textTheme.titleSmall
                            ?.copyWith(fontWeight: FontWeight.w700),
                      ),
                    ],
                  ),
                ],
              ),
            ),
            IconButton(
              tooltip: l10n.cartRemoveItem,
              onPressed: () {
                announceLabel(ref, item.displayLabel);
                _updateQuantity(ref, 0);
              },
              icon: const Icon(
                Icons.delete_outline,
                color: CustomerColors.errorStrong,
              ),
            ),
          ],
        ),
      ),
    );
  }

  void _updateQuantity(WidgetRef ref, int newQuantity) {
    ref
        .read(localCartControllerProvider.notifier)
        .update(
          CartItem(
            productId: item.productId,
            variantId: item.variantId,
            quantity: newQuantity,
          ),
        );
  }
}

class _CartImageFallback extends StatelessWidget {
  const _CartImageFallback();

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 64,
      height: 64,
      decoration: BoxDecoration(
        color: CustomerColors.surfaceSubtle,
        borderRadius: BorderRadius.circular(AppRadius.thumbnail),
        border: Border.all(color: CustomerColors.outline),
      ),
      child: const Icon(Icons.image_outlined, color: CustomerColors.muted),
    );
  }
}
