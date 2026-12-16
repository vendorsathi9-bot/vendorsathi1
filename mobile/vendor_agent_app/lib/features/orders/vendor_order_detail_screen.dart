import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_controller.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_models.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_status.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class VendorOrderDetailScreen extends ConsumerStatefulWidget {
  const VendorOrderDetailScreen({super.key, required this.orderId});

  final String orderId;

  @override
  ConsumerState<VendorOrderDetailScreen> createState() =>
      _VendorOrderDetailScreenState();
}

class _VendorOrderDetailScreenState
    extends ConsumerState<VendorOrderDetailScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref
          .read(vendorOrderDetailControllerProvider.notifier)
          .load(widget.orderId);
    });
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return Scaffold(
      appBar: AppBar(title: Text(l10n.ordersTitle)),
      body: _buildBody(l10n),
    );
  }

  Widget _buildBody(AppLocalizations l10n) {
    final state = ref.watch(vendorOrderDetailControllerProvider);
    final detail = state.detail;
    if (state.status == OrdersStatus.loading && detail == null) {
      return const AppLoadingView();
    }
    if (state.status == OrdersStatus.error && detail == null) {
      return AppErrorView(
        message: state.errorMessage ?? l10n.orderDetailError,
        onRetry: () => ref
            .read(vendorOrderDetailControllerProvider.notifier)
            .load(widget.orderId),
      );
    }
    if (detail == null) {
      return AppErrorView(message: l10n.orderDetailError);
    }
    final order = detail.order;

    return ListView(
      padding: const EdgeInsets.all(16),
      children: [
        Text(
          '${l10n.orderNumberLabel} ${order.orderNumber}',
          style: Theme.of(context).textTheme.titleLarge,
        ),
        const SizedBox(height: 8),
        Chip(label: Text(vendorOrderStatusLabel(l10n, order.orderStatus))),
        const SizedBox(height: 16),
        Text(
          l10n.orderItemsTitle,
          style: Theme.of(context).textTheme.titleMedium,
        ),
        for (final item in detail.items)
          ListTile(
            contentPadding: EdgeInsets.zero,
            title: Text(item.displayLabel),
            subtitle: Text('₹${item.unitPrice} × ${item.quantity}'),
            trailing: Text(
              '₹${item.lineTotal}',
              style: const TextStyle(fontWeight: FontWeight.w600),
            ),
            onTap: () => announceLabel(
              ref,
              '${item.displayLabel}, ${item.quantity}, ₹${item.lineTotal}',
            ),
          ),
        const Divider(),
        _row(l10n.orderTotalLabel, '₹${order.total}', bold: true),
        _row(
          l10n.orderPaymentLabel,
          '${order.paymentMethod.toUpperCase()} · '
          '${vendorPaymentLabel(l10n, order.paymentStatus)}',
        ),
        _row(l10n.orderFulfilmentLabel, order.fulfilmentType),
        if (order.cancellationReason != null)
          _row(l10n.orderRejectReason, order.cancellationReason!),
        if (state.errorMessage != null) ...[
          const SizedBox(height: 12),
          Text(
            state.errorMessage!,
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
        ],
        if (state.actionMessage != null) ...[
          const SizedBox(height: 12),
          Text(
            state.actionMessage!,
            style: TextStyle(color: Theme.of(context).colorScheme.primary),
          ),
        ],
        const SizedBox(height: 24),
        ..._actions(l10n, order.orderStatus, order.fulfilmentType, order),
        if (state.busy) ...[
          const SizedBox(height: 16),
          const Center(child: CircularProgressIndicator()),
        ],
      ],
    );
  }

  List<Widget> _actions(
    AppLocalizations l10n,
    String status,
    String fulfilmentType,
    VendorOrder order,
  ) {
    final controller = ref.read(vendorOrderDetailControllerProvider.notifier);
    final busy = ref.watch(vendorOrderDetailControllerProvider).busy;
    final widgets = <Widget>[];
    Widget button(IconData icon, String label, VoidCallback onPressed) {
      return Padding(
        padding: const EdgeInsets.only(bottom: 10),
        child: FilledButton.icon(
          onPressed: busy
              ? null
              : () {
                  announceLabel(ref, label);
                  onPressed();
                },
          icon: Icon(icon),
          label: Text(label),
        ),
      );
    }

    switch (status) {
      case 'placed':
        widgets.add(
          button(
            Icons.check,
            l10n.orderAccept,
            () => _run(controller.accept, l10n.orderAccepted),
          ),
        );
        widgets.add(
          OutlinedButton.icon(
            onPressed: busy
                ? null
                : () {
                    announceLabel(ref, l10n.orderReject);
                    _reject(controller, l10n);
                  },
            icon: const Icon(Icons.close),
            label: Text(l10n.orderReject),
          ),
        );
        break;
      case 'accepted':
        widgets.add(
          button(
            Icons.soup_kitchen,
            l10n.orderStartPreparation,
            () => _run(controller.startPreparation, l10n.orderPreparing),
          ),
        );
        break;
      case 'preparing':
        widgets.add(
          button(
            Icons.done_all,
            l10n.orderMarkReady,
            () => _run(controller.markReady, l10n.orderReady),
          ),
        );
        break;
      case 'ready':
        if (fulfilmentType == 'pickup') {
          widgets.add(
            button(
              Icons.local_shipping,
              l10n.orderHandOver,
              () => _run(controller.markPickedUp, l10n.orderHandedOver),
            ),
          );
        } else {
          widgets.add(Text(l10n.orderDeliveryWaitingAgent));
        }
        break;
      case 'delivered':
        final canCash =
            order.paymentMethod == 'cash' && order.paymentStatus != 'paid';
        if (canCash) {
          widgets.add(
            button(
              Icons.payments,
              l10n.orderRecordCash,
              () => _run(controller.recordCash, l10n.orderCashRecorded),
            ),
          );
        }
        break;
    }
    return widgets;
  }

  Future<void> _run(
    Future<bool> Function() action,
    String successMessage,
  ) async {
    final ok = await action();
    if (ok && mounted) {
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(successMessage)));
    }
  }

  Future<void> _reject(
    VendorOrderDetailController controller,
    AppLocalizations l10n,
  ) async {
    final reasonController = TextEditingController();
    final reason = await showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(l10n.orderReject),
        content: TextField(
          controller: reasonController,
          decoration: InputDecoration(
            labelText: l10n.orderRejectReason,
            border: const OutlineInputBorder(),
          ),
          maxLines: 3,
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: Text(l10n.cancel),
          ),
          FilledButton(
            onPressed: () {
              final value = reasonController.text.trim();
              if (value.isEmpty) {
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(content: Text(l10n.orderRejectReasonRequired)),
                );
                return;
              }
              Navigator.of(context).pop(value);
            },
            child: Text(l10n.orderReject),
          ),
        ],
      ),
    );
    reasonController.dispose();
    if (reason == null || reason.isEmpty) return;
    await _run(() => controller.reject(reason), l10n.orderRejected);
  }

  Widget _row(String label, String value, {bool bold = false}) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 4),
      child: Row(
        children: [
          Expanded(child: Text(label)),
          Text(
            value,
            style: bold ? const TextStyle(fontWeight: FontWeight.bold) : null,
          ),
        ],
      ),
    );
  }
}
