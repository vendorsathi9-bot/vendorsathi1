import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_controller.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_detail_screen.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_models.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_status.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class VendorOrdersScreen extends ConsumerStatefulWidget {
  const VendorOrdersScreen({super.key});

  @override
  ConsumerState<VendorOrdersScreen> createState() => _VendorOrdersScreenState();
}

class _VendorOrdersScreenState extends ConsumerState<VendorOrdersScreen> {
  final ScrollController _controller = ScrollController();

  @override
  void initState() {
    super.initState();
    _controller.addListener(_onScroll);
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(orderInboxControllerProvider.notifier).load();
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
      ref.read(orderInboxControllerProvider.notifier).loadMore();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(orderInboxControllerProvider);

    final filters = <String?>[null, 'placed', 'accepted', 'preparing', 'ready'];

    return Column(
      children: [
        SizedBox(
          height: 56,
          child: ListView(
            scrollDirection: Axis.horizontal,
            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 8),
            children: [
              for (final filter in filters)
                Padding(
                  padding: const EdgeInsets.only(right: 8),
                  child: FilterChip(
                    label: Text(_filterLabel(l10n, filter)),
                    selected: state.filter == filter,
                    onSelected: (_) {
                      announceLabel(ref, _filterLabel(l10n, filter));
                      ref
                          .read(orderInboxControllerProvider.notifier)
                          .setFilter(filter);
                    },
                  ),
                ),
            ],
          ),
        ),
        Expanded(child: _buildBody(l10n, state)),
      ],
    );
  }

  Widget _buildBody(AppLocalizations l10n, OrderInboxState state) {
    if (state.status == OrdersStatus.loading && state.orders.isEmpty) {
      return const AppLoadingView();
    }
    if (state.status == OrdersStatus.error && state.orders.isEmpty) {
      return AppErrorView(
        message: state.errorMessage ?? l10n.orderLoadError,
        onRetry: () => ref.read(orderInboxControllerProvider.notifier).load(),
      );
    }
    if (state.orders.isEmpty) {
      return AppEmptyView(title: l10n.ordersEmpty, body: l10n.ordersEmptyBody);
    }
    return RefreshIndicator(
      onRefresh: () =>
          ref.read(orderInboxControllerProvider.notifier).refresh(),
      child: ListView.builder(
        controller: _controller,
        padding: const EdgeInsets.all(12),
        itemCount: state.orders.length + (state.hasMore ? 1 : 0),
        itemBuilder: (context, index) {
          if (index >= state.orders.length) {
            return const Padding(
              padding: EdgeInsets.all(16),
              child: Center(child: CircularProgressIndicator()),
            );
          }
          return _OrderCard(order: state.orders[index]);
        },
      ),
    );
  }

  String _filterLabel(AppLocalizations l10n, String? filter) {
    switch (filter) {
      case 'placed':
        return l10n.orderFilterNew;
      case 'accepted':
        return l10n.orderFilterAccepted;
      case 'preparing':
        return l10n.orderFilterPreparing;
      case 'ready':
        return l10n.orderFilterReady;
      default:
        return l10n.orderFilterAll;
    }
  }
}

class _OrderCard extends ConsumerWidget {
  const _OrderCard({required this.order});

  final VendorOrder order;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: ListTile(
        title: Text('${l10n.orderNumberLabel} ${order.orderNumber}'),
        subtitle: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            const SizedBox(height: 4),
            Text(
              vendorOrderStatusLabel(l10n, order.orderStatus),
              style: TextStyle(
                color: Theme.of(context).colorScheme.primary,
                fontWeight: FontWeight.w600,
              ),
            ),
            Text(
              '${order.fulfilmentType} · '
              '${vendorPaymentLabel(l10n, order.paymentStatus)}',
            ),
          ],
        ),
        trailing: Text(
          '₹${order.total}',
          style: Theme.of(context).textTheme.titleMedium
              ?.copyWith(fontWeight: FontWeight.bold),
        ),
        onTap: () async {
          announceLabel(
            ref,
            '${order.orderNumber}, '
            '${vendorOrderStatusLabel(l10n, order.orderStatus)}, '
            '₹${order.total}',
          );
          await Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => VendorOrderDetailScreen(orderId: order.id),
            ),
          );
          if (context.mounted) {
            ref.read(orderInboxControllerProvider.notifier).refresh();
          }
        },
      ),
    );
  }
}
