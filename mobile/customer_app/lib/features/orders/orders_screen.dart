import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';
import 'package:customer_app/features/orders/order_controller.dart';
import 'package:customer_app/features/orders/order_detail_screen.dart';
import 'package:customer_app/features/orders/order_models.dart';
import 'package:customer_app/features/orders/order_status.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:intl/intl.dart';

class OrdersScreen extends ConsumerStatefulWidget {
  const OrdersScreen({super.key});

  @override
  ConsumerState<OrdersScreen> createState() => _OrdersScreenState();
}

class _OrdersScreenState extends ConsumerState<OrdersScreen> {
  final ScrollController _controller = ScrollController();

  @override
  void initState() {
    super.initState();
    _controller.addListener(_onScroll);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(orderListControllerProvider.notifier).load();
    });
  }

  @override
  void dispose() {
    _controller
      ..removeListener(_onScroll)
      ..dispose();
    super.dispose();
  }

  void _onScroll() {
    if (!_controller.hasClients) return;
    if (_controller.position.pixels >=
        _controller.position.maxScrollExtent - 200) {
      ref.read(orderListControllerProvider.notifier).loadMore();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(orderListControllerProvider);

    if (state.status == OrdersStatus.loading && state.orders.isEmpty) {
      return const AppListSkeleton(rows: 5);
    }
    if (state.status == OrdersStatus.error && state.orders.isEmpty) {
      return AppErrorView(
        message: state.errorMessage ?? l10n.orderLoadError,
        onRetry: () => ref.read(orderListControllerProvider.notifier).load(),
      );
    }
    if (state.orders.isEmpty) {
      return AppEmptyView(title: l10n.ordersEmpty, body: l10n.ordersEmptyBody);
    }

    return RefreshIndicator(
      onRefresh: () => ref.read(orderListControllerProvider.notifier).refresh(),
      child: ListView.builder(
        controller: _controller,
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x4,
          AppSpacing.x4,
          AppSpacing.x4,
          AppSpacing.x8,
        ),
        itemCount: state.orders.length + (state.hasMore ? 1 : 0),
        itemBuilder: (context, index) {
          if (index >= state.orders.length) {
            return const Padding(
              padding: EdgeInsets.all(AppSpacing.x4),
              child: Center(child: CircularProgressIndicator()),
            );
          }
          return _OrderCard(order: state.orders[index]);
        },
      ),
    );
  }
}

class _OrderCard extends ConsumerWidget {
  const _OrderCard({required this.order});

  final Order order;

  AppStatusTone get _tone {
    switch (order.orderStatus) {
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
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final status = orderStatusLabel(l10n, order.orderStatus);
    final date = DateFormat.yMMMd(
      Localizations.localeOf(context).toLanguageTag(),
    ).format(order.createdAt.toLocal());

    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x3),
      child: AppSurfaceCard(
        onTap: () async {
          announceLabel(ref, '${order.orderNumber}, $status, ₹${order.total}');
          await Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => OrderDetailScreen(orderId: order.id),
            ),
          );
          if (context.mounted) {
            ref.read(orderListControllerProvider.notifier).refresh();
          }
        },
        semanticLabel: '${order.orderNumber}, $status, ₹${order.total}',
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Expanded(
                  child: Text(
                    '${l10n.orderNumberLabel} ${order.orderNumber}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                ),
                const SizedBox(width: AppSpacing.x2),
                AppStatusPill(label: status, tone: _tone),
              ],
            ),
            const SizedBox(height: AppSpacing.x2),
            Row(
              children: <Widget>[
                const Icon(
                  Icons.receipt_long_outlined,
                  size: 16,
                  color: CustomerColors.muted,
                ),
                const SizedBox(width: AppSpacing.x1),
                Expanded(
                  child: Text(
                    '${orderFulfilmentLabel(l10n, order.fulfilmentType)} · '
                    '${orderPaymentStatusLabel(l10n, order.paymentStatus)}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.bodySmall
                        ?.copyWith(color: CustomerColors.muted),
                  ),
                ),
              ],
            ),
            const SizedBox(height: AppSpacing.x1),
            Row(
              children: <Widget>[
                const Icon(
                  Icons.schedule,
                  size: 16,
                  color: CustomerColors.muted,
                ),
                const SizedBox(width: AppSpacing.x1),
                Expanded(
                  child: Text(
                    date,
                    style: Theme.of(context).textTheme.bodySmall
                        ?.copyWith(color: CustomerColors.muted),
                  ),
                ),
                Text(
                  moneyLabel(order.total),
                  style: Theme.of(context).textTheme.titleMedium?.copyWith(
                    fontWeight: FontWeight.w700,
                    color: CustomerColors.primaryDeep,
                  ),
                ),
                const SizedBox(width: AppSpacing.x1),
                const Icon(Icons.chevron_right, color: CustomerColors.muted),
              ],
            ),
          ],
        ),
      ),
    );
  }
}
