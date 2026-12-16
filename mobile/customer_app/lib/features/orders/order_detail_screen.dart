import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';
import 'package:customer_app/features/orders/order_controller.dart';
import 'package:customer_app/features/orders/order_reviews.dart';
import 'package:customer_app/features/orders/order_status.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class OrderDetailScreen extends ConsumerStatefulWidget {
  const OrderDetailScreen({super.key, required this.orderId});

  final String orderId;

  @override
  ConsumerState<OrderDetailScreen> createState() => _OrderDetailScreenState();
}

class _OrderDetailScreenState extends ConsumerState<OrderDetailScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      final controller = ref.read(orderDetailControllerProvider.notifier);
      controller.load(widget.orderId);
      controller.refreshPayment();
    });
  }

  AppStatusTone _tone(String status) {
    switch (status) {
      case 'delivered':
      case 'accepted':
      case 'ready':
        return AppStatusTone.success;
      case 'cancelled':
      case 'rejected':
      case 'timed_out':
      case 'failed':
        return AppStatusTone.danger;
      case 'placed':
      case 'preparing':
      case 'out_for_delivery':
        return AppStatusTone.warning;
      default:
        return AppStatusTone.neutral;
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return Scaffold(
      appBar: AppBar(
        title: Text(l10n.ordersTitle),
        actions: <Widget>[
          IconButton(
            tooltip: l10n.retry,
            onPressed: () => ref
                .read(orderDetailControllerProvider.notifier)
                .load(widget.orderId),
            icon: const Icon(Icons.refresh),
          ),
        ],
      ),
      body: _buildBody(l10n),
    );
  }

  Widget _buildBody(AppLocalizations l10n) {
    final state = ref.watch(orderDetailControllerProvider);
    final detail = state.detail;
    if (state.status == OrdersStatus.loading && detail == null) {
      return const AppLoadingView();
    }
    if (state.status == OrdersStatus.error && detail == null) {
      return AppErrorView(
        message: state.errorMessage ?? l10n.orderLoadError,
        onRetry: () => ref
            .read(orderDetailControllerProvider.notifier)
            .load(widget.orderId),
      );
    }
    if (detail == null) {
      return AppErrorView(message: l10n.orderLoadError);
    }
    final order = detail.order;

    return SingleChildScrollView(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.x4,
        AppSpacing.x4,
        AppSpacing.x4,
        AppSpacing.x8,
      ),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                child: Text(
                  '${l10n.orderNumberLabel} ${order.orderNumber}',
                  style: Theme.of(context).textTheme.titleLarge,
                ),
              ),
              AppStatusPill(
                label: orderStatusLabel(l10n, order.orderStatus),
                tone: _tone(order.orderStatus),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.x3),
          AppSurfaceCard(
            child: _Timeline(
              status: order.orderStatus,
              fulfilmentType: order.fulfilmentType,
            ),
          ),
          if (state.errorMessage != null) ...<Widget>[
            const SizedBox(height: AppSpacing.x3),
            AppSurfaceCard(
              borderColor: CustomerColors.errorStrong,
              child: Text(
                state.errorMessage!,
                style: const TextStyle(color: CustomerColors.errorStrong),
              ),
            ),
          ],
          if (state.actionMessage != null) ...<Widget>[
            const SizedBox(height: AppSpacing.x3),
            AppStatusPill(
              label: state.actionMessage!,
              tone: AppStatusTone.brand,
              icon: Icons.check_circle_outline,
            ),
          ],
          const SizedBox(height: AppSpacing.x4),
          AppSectionHeader(title: l10n.orderItemsTitle),
          const SizedBox(height: AppSpacing.x2),
          AppSurfaceCard(
            child: Column(
              children: <Widget>[
                for (final item in detail.items)
                  Padding(
                    padding: const EdgeInsets.only(bottom: AppSpacing.x2),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: <Widget>[
                              Text(
                                item.displayLabel,
                                style: Theme.of(context).textTheme.bodyMedium,
                              ),
                              Text(
                                '₹${item.unitPrice} × ${item.quantity}',
                                style: Theme.of(context).textTheme.bodySmall
                                    ?.copyWith(color: CustomerColors.muted),
                              ),
                            ],
                          ),
                        ),
                        const SizedBox(width: AppSpacing.x2),
                        Text(
                          '₹${item.lineTotal}',
                          style: Theme.of(context).textTheme.bodyMedium
                              ?.copyWith(fontWeight: FontWeight.w600),
                        ),
                      ],
                    ),
                  ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.x3),
          AppSurfaceCard(
            child: Column(
              children: <Widget>[
                AppInfoRow(
                  label: l10n.cartItemSubtotal,
                  value: '₹${order.subtotal}',
                ),
                if (order.deliveryFee != '0.00')
                  AppInfoRow(
                    label: l10n.cartDeliveryFee,
                    value: '₹${order.deliveryFee}',
                  ),
                if (order.pickupFee != '0.00')
                  AppInfoRow(
                    label: l10n.cartPickupFee,
                    value: '₹${order.pickupFee}',
                  ),
                const Divider(height: AppSpacing.x5),
                AppInfoRow(
                  label: l10n.orderTotalLabel,
                  value: '₹${order.total}',
                  bold: true,
                  valueColor: CustomerColors.primaryDeep,
                ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.x3),
          AppSurfaceCard(
            child: Column(
              children: <Widget>[
                AppInfoRow(
                  label: l10n.orderFulfilmentLabel,
                  value: orderFulfilmentLabel(l10n, order.fulfilmentType),
                ),
                AppInfoRow(
                  label: l10n.checkoutPaymentSection,
                  value: order.paymentMethod == 'upi'
                      ? l10n.checkoutPaymentUpi
                      : l10n.checkoutPaymentCash,
                ),
                AppInfoRow(
                  label: l10n.orderPaymentLabel,
                  value: orderPaymentStatusLabel(l10n, order.paymentStatus),
                ),
                if (order.vendorResponseExpiresAt != null && !order.isTerminal)
                  AppInfoRow(
                    label: l10n.orderStatusPlaced,
                    value: l10n.orderPaymentPending,
                  ),
                if (order.cancellationReason != null)
                  AppInfoRow(
                    label: l10n.orderCancelButton,
                    value: order.cancellationReason!,
                  ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.x3),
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
                  l10n.orderPaymentNote,
                  style: Theme.of(context).textTheme.bodySmall
                      ?.copyWith(color: CustomerColors.muted),
                ),
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.x4),
          if (order.canPayUpi)
            FilledButton.icon(
              onPressed: state.busy ? null : _payUpi,
              icon: const Icon(Icons.payment),
              label: Text(l10n.orderPayUpi),
            ),
          if (order.canCancel) ...<Widget>[
            const SizedBox(height: AppSpacing.x2),
            OutlinedButton.icon(
              onPressed: state.busy ? null : _cancelOrder,
              icon: const Icon(Icons.cancel_outlined),
              label: Text(l10n.orderCancelButton),
              style: OutlinedButton.styleFrom(
                foregroundColor: CustomerColors.errorStrong,
                side: const BorderSide(color: CustomerColors.errorStrong),
              ),
            ),
          ],
          if (state.busy) ...<Widget>[
            const SizedBox(height: AppSpacing.x4),
            const Center(child: CircularProgressIndicator()),
          ],
          if (order.orderStatus == 'delivered') ...<Widget>[
            const SizedBox(height: AppSpacing.x5),
            AppSectionHeader(title: l10n.orderStatusDelivered),
            const SizedBox(height: AppSpacing.x2),
            OrderReviews(orderId: order.id, items: detail.items),
          ],
        ],
      ),
    );
  }

  Future<void> _cancelOrder() async {
    final l10n = AppLocalizations.of(context)!;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.orderCancelButton),
        content: Text(l10n.orderCancelConfirm),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.profileCancel),
          ),
          FilledButton(
            style: FilledButton.styleFrom(
              backgroundColor: CustomerColors.errorStrong,
            ),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.orderCancelButton),
          ),
        ],
      ),
    );
    if (confirmed != true) return;
    final ok = await ref.read(orderDetailControllerProvider.notifier).cancel();
    if (ok && mounted) {
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(l10n.orderCancelSuccess)));
    }
  }

  Future<void> _payUpi() async {
    final l10n = AppLocalizations.of(context)!;
    final checkout = await ref
        .read(orderDetailControllerProvider.notifier)
        .startUpiPayment();
    if (!mounted || checkout == null) return;
    await showDialog<void>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.orderPayUpi),
        content: Text(l10n.orderUpiUnavailable),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(),
            child: Text(l10n.profileCancel),
          ),
        ],
      ),
    );
  }
}

class _Timeline extends StatelessWidget {
  const _Timeline({required this.status, required this.fulfilmentType});

  final String status;
  final String fulfilmentType;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final steps = <(String, String)>[
      ('placed', l10n.orderStatusPlaced),
      ('accepted', l10n.orderStatusConfirmed),
      ('preparing', l10n.orderStatusPreparing),
      ('ready', l10n.orderStatusReady),
      if (fulfilmentType == 'delivery')
        ('out_for_delivery', l10n.orderStatusOutForDelivery),
      ('delivered', l10n.orderStatusDelivered),
    ];
    final currentIndex = steps.indexWhere((step) => step.$1 == status);
    final failed = const {
      'cancelled',
      'rejected',
      'timed_out',
      'failed',
    }.contains(status);

    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: <Widget>[
        AppSectionHeader(title: l10n.orderTimelineTitle),
        const SizedBox(height: AppSpacing.x2),
        if (failed)
          AppStatusPill(
            label: orderStatusLabel(l10n, status),
            tone: AppStatusTone.danger,
            icon: Icons.error_outline,
          )
        else
          for (var i = 0; i < steps.length; i++)
            Padding(
              padding: const EdgeInsets.only(bottom: AppSpacing.x2),
              child: Row(
                children: <Widget>[
                  Icon(
                    i <= currentIndex
                        ? Icons.check_circle
                        : Icons.radio_button_unchecked,
                    size: 20,
                    color: i <= currentIndex
                        ? CustomerColors.primaryDeep
                        : CustomerColors.outline,
                  ),
                  const SizedBox(width: AppSpacing.x2),
                  Text(
                    steps[i].$2,
                    style: Theme.of(context).textTheme.bodyMedium?.copyWith(
                      fontWeight: i == currentIndex
                          ? FontWeight.w700
                          : FontWeight.w400,
                      color: i <= currentIndex
                          ? CustomerColors.charcoal
                          : CustomerColors.muted,
                    ),
                  ),
                ],
              ),
            ),
      ],
    );
  }
}
