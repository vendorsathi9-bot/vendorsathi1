import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/features/cart/cart_controller.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:customer_app/features/customer_profile/address_screen.dart';
import 'package:customer_app/features/customer_profile/customer_profile_controller.dart';
import 'package:customer_app/features/discovery/discovery_controller.dart';
import 'package:customer_app/features/orders/order_controller.dart';
import 'package:customer_app/features/orders/order_detail_screen.dart';
import 'package:customer_app/features/orders/order_status.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class CheckoutScreen extends ConsumerStatefulWidget {
  const CheckoutScreen({
    super.key,
    required this.items,
    required this.fulfilmentType,
    this.quote,
  });

  final List<CartItemSnapshot> items;
  final String fulfilmentType;
  final CartQuoteResponse? quote;

  @override
  ConsumerState<CheckoutScreen> createState() => _CheckoutScreenState();
}

class _CheckoutScreenState extends ConsumerState<CheckoutScreen> {
  String _paymentMethod = 'cash';

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(checkoutControllerProvider.notifier).reset();
    });
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(checkoutControllerProvider);
    final quote = widget.quote;
    final profile = ref.watch(customerProfileControllerProvider);
    final vendors = ref.watch(discoveryVendorControllerProvider).vendors;
    String? vendorName;
    final vendorId = quote?.vendorId;
    for (final vendor in vendors) {
      if (vendor.id == vendorId) {
        vendorName = vendor.businessName;
        break;
      }
    }

    return Scaffold(
      appBar: AppBar(title: Text(l10n.checkoutTitle)),
      body: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x4,
          AppSpacing.x4,
          AppSpacing.x4,
          AppSpacing.x8,
        ),
        children: <Widget>[
          AppSectionHeader(title: l10n.checkoutOrderSummary),
          const SizedBox(height: AppSpacing.x2),
          AppSurfaceCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                if (vendorName != null)
                  AppInfoRow(
                    label: l10n.checkoutVendorLabel,
                    value: vendorName,
                  ),
                AppInfoRow(
                  label: l10n.orderItemsTitle,
                  value: l10n.checkoutItemsCount(widget.items.length),
                ),
                const Divider(height: AppSpacing.x6),
                for (final item in widget.items)
                  Padding(
                    padding: const EdgeInsets.only(bottom: AppSpacing.x2),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Expanded(
                          child: Text(
                            '${item.displayLabel} × ${item.quantity}',
                            style: Theme.of(context).textTheme.bodyMedium,
                          ),
                        ),
                        const SizedBox(width: AppSpacing.x2),
                        Text(
                          '₹${item.subtotal}',
                          style: Theme.of(context).textTheme.bodyMedium
                              ?.copyWith(fontWeight: FontWeight.w600),
                        ),
                      ],
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.x4),
          AppSectionHeader(title: l10n.orderFulfilmentLabel),
          const SizedBox(height: AppSpacing.x2),
          AppSurfaceCard(
            child: Row(
              children: <Widget>[
                Icon(
                  widget.fulfilmentType == 'delivery'
                      ? Icons.delivery_dining
                      : Icons.store,
                  color: CustomerColors.primaryDeep,
                ),
                const SizedBox(width: AppSpacing.x3),
                Expanded(
                  child: Text(
                    orderFulfilmentLabel(l10n, widget.fulfilmentType),
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                ),
                AppStatusPill(
                  label: widget.fulfilmentType == 'pickup'
                      ? l10n.checkoutPickupNote
                      : l10n.cartFulfilmentDelivery,
                  tone: AppStatusTone.brand,
                ),
              ],
            ),
          ),
          if (widget.fulfilmentType == 'delivery') ...<Widget>[
            const SizedBox(height: AppSpacing.x4),
            AppSectionHeader(title: l10n.checkoutDeliveryAddress),
            const SizedBox(height: AppSpacing.x2),
            AppSurfaceCard(
              onTap: () async {
                await Navigator.of(context).push(
                  MaterialPageRoute<void>(
                    builder: (_) => const AddressScreen(),
                  ),
                );
                if (mounted) {
                  await ref
                      .read(customerProfileControllerProvider.notifier)
                      .loadAddress();
                }
              },
              semanticLabel: l10n.checkoutDeliveryAddress,
              child: Row(
                children: <Widget>[
                  const Icon(Icons.location_on_outlined),
                  const SizedBox(width: AppSpacing.x2),
                  Expanded(
                    child: Text(
                      profile.address?.fullAddress ?? l10n.profileNoAddress,
                      style: Theme.of(context).textTheme.bodyMedium,
                    ),
                  ),
                  const Icon(Icons.chevron_right),
                ],
              ),
            ),
          ],
          const SizedBox(height: AppSpacing.x4),
          AppSectionHeader(title: l10n.checkoutFeeBreakdown),
          const SizedBox(height: AppSpacing.x2),
          AppSurfaceCard(
            child: Column(
              children: <Widget>[
                AppInfoRow(
                  label: l10n.cartItemSubtotal,
                  value: '₹${quote?.subtotal ?? _itemsSubtotal()}',
                ),
                if (quote != null && quote.deliveryFee != '0.00')
                  AppInfoRow(
                    label: l10n.cartDeliveryFee,
                    value: '₹${quote.deliveryFee}',
                  ),
                if (quote != null && quote.pickupFee != '0.00')
                  AppInfoRow(
                    label: l10n.cartPickupFee,
                    value: '₹${quote.pickupFee}',
                  ),
                const Divider(height: AppSpacing.x6),
                AppInfoRow(
                  label: l10n.cartTotal,
                  value: '₹${quote?.total ?? _itemsSubtotal()}',
                  bold: true,
                  valueColor: CustomerColors.primaryDeep,
                ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.x4),
          AppSectionHeader(title: l10n.checkoutPaymentSection),
          const SizedBox(height: AppSpacing.x2),
          SegmentedButton<String>(
            segments: <ButtonSegment<String>>[
              ButtonSegment(
                value: 'cash',
                label: Text(l10n.checkoutPaymentCash),
                icon: const Icon(Icons.money),
              ),
              ButtonSegment(
                value: 'upi',
                label: Text(l10n.checkoutPaymentUpi),
                icon: const Icon(Icons.qr_code),
              ),
            ],
            selected: <String>{_paymentMethod},
            onSelectionChanged: state.placing
                ? null
                : (selection) {
                    announceLabel(ref, selection.first);
                    setState(() => _paymentMethod = selection.first);
                  },
          ),
          const SizedBox(height: AppSpacing.x2),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: <Widget>[
              const Icon(
                Icons.info_outline,
                size: 18,
                color: CustomerColors.muted,
              ),
              const SizedBox(width: AppSpacing.x2),
              Expanded(
                child: Text(
                  l10n.checkoutPaymentNote,
                  style: Theme.of(context).textTheme.bodySmall
                      ?.copyWith(color: CustomerColors.muted),
                ),
              ),
            ],
          ),
          if (state.errorMessage != null) ...<Widget>[
            const SizedBox(height: AppSpacing.x3),
            AppSurfaceCard(
              borderColor: CustomerColors.errorStrong,
              child: Text(
                '${l10n.checkoutOrderFailed}: ${state.errorMessage}',
                style: const TextStyle(color: CustomerColors.errorStrong),
              ),
            ),
          ],
          const SizedBox(height: AppSpacing.x5),
          FilledButton(
            onPressed: state.placing
                ? null
                : () {
                    announceLabel(
                      ref,
                      state.placing
                          ? l10n.checkoutPlacingOrder
                          : l10n.checkoutPlaceOrder,
                    );
                    _placeOrder();
                  },
            child: state.placing
                ? Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: <Widget>[
                      const SizedBox(
                        width: 18,
                        height: 18,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      ),
                      const SizedBox(width: AppSpacing.x2),
                      Text(l10n.checkoutPlacingOrder),
                    ],
                  )
                : Text(l10n.checkoutPlaceOrder),
          ),
        ],
      ),
    );
  }

  String _itemsSubtotal() {
    final total = widget.items.fold<double>(
      0,
      (sum, item) => sum + (double.tryParse(item.subtotal) ?? 0),
    );
    return total.toStringAsFixed(2);
  }

  Future<void> _placeOrder() async {
    final l10n = AppLocalizations.of(context)!;
    final order = await ref
        .read(checkoutControllerProvider.notifier)
        .placeOrder(
          items: widget.items
              .map(
                (item) => CartItem(
                  productId: item.productId,
                  variantId: item.variantId,
                  quantity: item.quantity,
                ),
              )
              .toList(),
          fulfilmentType: widget.fulfilmentType,
          paymentMethod: _paymentMethod,
        );
    if (!mounted || order == null) return;

    ref.read(localCartControllerProvider.notifier).clear();
    ref.read(cartValidateControllerProvider.notifier).clear();
    ref.read(cartQuoteControllerProvider.notifier).clear();

    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(l10n.checkoutOrderPlaced)));
    await Navigator.of(context).pushReplacement(
      MaterialPageRoute<void>(
        builder: (_) => OrderDetailScreen(orderId: order.id),
      ),
    );
  }
}
