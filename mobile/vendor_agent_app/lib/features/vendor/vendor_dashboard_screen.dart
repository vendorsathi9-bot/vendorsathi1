import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/theme/app_theme.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/app_components.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_controller.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_models.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_providers.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_detail_screen.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_models.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_status.dart';
import 'package:vendor_agent_app/features/udhaar/udhaar_controller.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_controller.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Vendor home. Every value shown here is read from the backend; no sample
/// metrics are ever displayed.
class VendorDashboardScreen extends ConsumerStatefulWidget {
  const VendorDashboardScreen({
    super.key,
    this.onOpenOrders,
    this.onOpenProducts,
    this.onOpenUdhaar,
  });

  final VoidCallback? onOpenOrders;
  final VoidCallback? onOpenProducts;
  final VoidCallback? onOpenUdhaar;

  @override
  ConsumerState<VendorDashboardScreen> createState() =>
      _VendorDashboardScreenState();
}

class _VendorDashboardScreenState extends ConsumerState<VendorDashboardScreen> {
  late Future<Map<String, dynamic>> _overview;
  late Future<List<VendorOrder>> _orders;

  @override
  void initState() {
    super.initState();
    _overview = _loadOverview();
    _orders = _loadOrders();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(vendorProfileControllerProvider.notifier).load();
      ref.read(catalogueControllerProvider.notifier).load();
      ref.read(udhaarControllerProvider.notifier).load();
    });
  }

  Future<Map<String, dynamic>> _loadOverview() async {
    final data =
        await ref
                .read(apiClientProvider)
                .get('/vendor/reports/overview?period=daily')
            as Map<String, dynamic>;
    return data;
  }

  Future<List<VendorOrder>> _loadOrders() async {
    final page = await ref.read(vendorOrderRepositoryProvider).listOrders();
    return page.orders;
  }

  Future<void> _refresh() async {
    final overview = _loadOverview();
    final orders = _loadOrders();
    setState(() {
      _overview = overview;
      _orders = orders;
    });
    await Future.wait<void>(<Future<void>>[
      overview.then<void>((_) {}),
      orders.then<void>((_) {}),
      ref.read(vendorProfileControllerProvider.notifier).load(),
      ref.read(catalogueControllerProvider.notifier).load(),
      ref.read(udhaarControllerProvider.notifier).load(),
    ]);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return RefreshIndicator(
      onRefresh: _refresh,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x4,
          AppSpacing.x4,
          AppSpacing.x4,
          AppSpacing.x8,
        ),
        children: <Widget>[
          _AvailabilityCard(),
          const SizedBox(height: AppSpacing.x5),
          AppSectionHeader(
            title: l10n.needsAttention,
            actionLabel: l10n.viewOrders,
            onAction: widget.onOpenOrders,
            icon: Icons.notifications_active_outlined,
          ),
          const SizedBox(height: AppSpacing.x2),
          _PendingOrders(
            orders: _orders,
            onRetry: _refresh,
            onOpenOrders: widget.onOpenOrders,
          ),
          const SizedBox(height: AppSpacing.x5),
          AppSectionHeader(
            title: l10n.todaysOverview,
            icon: Icons.insights_outlined,
          ),
          const SizedBox(height: AppSpacing.x2),
          _OverviewGrid(overview: _overview, onRetry: _refresh),
          const SizedBox(height: AppSpacing.x5),
          AppSectionHeader(
            title: l10n.inventoryTitle,
            actionLabel: l10n.manageProducts,
            onAction: widget.onOpenProducts,
            icon: Icons.inventory_2_outlined,
          ),
          const SizedBox(height: AppSpacing.x2),
          _InventoryCard(onOpenProducts: widget.onOpenProducts),
          const SizedBox(height: AppSpacing.x5),
          AppSectionHeader(
            title: l10n.udhaarSummaryTitle,
            actionLabel: l10n.viewUdhaar,
            onAction: widget.onOpenUdhaar,
            icon: Icons.account_balance_wallet_outlined,
          ),
          const SizedBox(height: AppSpacing.x2),
          _UdhaarCard(onOpenUdhaar: widget.onOpenUdhaar),
          const SizedBox(height: AppSpacing.x5),
          AppSectionHeader(
            title: l10n.recentActivity,
            actionLabel: l10n.viewOrders,
            onAction: widget.onOpenOrders,
            icon: Icons.history,
          ),
          const SizedBox(height: AppSpacing.x2),
          _RecentActivity(
            orders: _orders,
            onRetry: _refresh,
            onOpenOrders: widget.onOpenOrders,
          ),
        ],
      ),
    );
  }
}

class _AvailabilityCard extends ConsumerWidget {
  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(vendorProfileControllerProvider);
    final notifier = ref.read(vendorProfileControllerProvider.notifier);
    final profile = state.profile;

    if (state.isLoading && profile == null) {
      return const AppSurfaceCard(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            AppSkeletonBox(width: 180),
            SizedBox(height: AppSpacing.x3),
            AppSkeletonBox(width: 240, height: 12),
            SizedBox(height: AppSpacing.x2),
            AppSkeletonBox(width: 120, height: 12),
          ],
        ),
      );
    }
    if (state.phase == VendorProfilePhase.loadFailed || profile == null) {
      return AppSurfaceCard(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            Text(
              l10n.storeAvailability,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: AppSpacing.x2),
            Text(
              l10n.vendorDashboardUnavailable,
              style: Theme.of(context).textTheme.bodySmall
                  ?.copyWith(color: VendorColors.errorStrong),
            ),
            const SizedBox(height: AppSpacing.x3),
            OutlinedButton.icon(
              onPressed: notifier.load,
              icon: const Icon(Icons.refresh),
              label: Text(l10n.retry),
            ),
          ],
        ),
      );
    }

    final canEdit = profile.isApproved && !state.isBusy;
    return AppSurfaceCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          Row(
            children: <Widget>[
              Expanded(
                child: Text(
                  profile.businessName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.titleMedium,
                ),
              ),
              const SizedBox(width: AppSpacing.x2),
              AppStatusPill(
                label: profile.isOnline
                    ? l10n.vendorOnlineSwitchLabel
                    : l10n.vendorOfflineLabel,
                tone: profile.isOnline
                    ? AppStatusTone.success
                    : AppStatusTone.neutral,
                icon: Icons.circle,
              ),
            ],
          ),
          const SizedBox(height: AppSpacing.x2),
          Text(
            l10n.storeAvailabilityHelp,
            style: Theme.of(context).textTheme.bodySmall
                ?.copyWith(color: VendorColors.brown),
          ),
          const SizedBox(height: AppSpacing.x1),
          if (!profile.isApproved)
            Padding(
              padding: const EdgeInsets.only(top: AppSpacing.x2),
              child: Text(
                l10n.vendorOperatingNotApprovedNotice,
                style: Theme.of(context).textTheme.bodySmall
                    ?.copyWith(color: VendorColors.errorStrong),
              ),
            ),
          const Divider(height: AppSpacing.x5),
          Row(
            children: <Widget>[
              const Icon(
                Icons.power_settings_new_outlined,
                color: VendorColors.primaryActionDeep,
              ),
              const SizedBox(width: AppSpacing.x2),
              Expanded(
                child: Text(
                  l10n.vendorOnlineSwitchLabel,
                  style: Theme.of(context).textTheme.titleSmall,
                ),
              ),
              if (state.isBusy)
                const SizedBox(
                  width: 20,
                  height: 20,
                  child: CircularProgressIndicator(strokeWidth: 2),
                )
              else
                Switch(
                  key: const Key('vendor-dashboard-availability-switch'),
                  value: profile.isOnline,
                  onChanged: canEdit
                      ? (value) {
                          announceLabel(
                            ref,
                            value
                                ? l10n.vendorOnlineSwitchLabel
                                : l10n.vendorOfflineLabel,
                          );
                          notifier.setAvailability(online: value);
                        }
                      : null,
                ),
            ],
          ),
        ],
      ),
    );
  }
}

class _PendingOrders extends StatelessWidget {
  const _PendingOrders({
    required this.orders,
    required this.onRetry,
    required this.onOpenOrders,
  });

  final Future<List<VendorOrder>> orders;
  final Future<void> Function() onRetry;
  final VoidCallback? onOpenOrders;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return FutureBuilder<List<VendorOrder>>(
      future: orders,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const AppSurfaceCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                AppSkeletonBox(width: 160),
                SizedBox(height: AppSpacing.x2),
                AppSkeletonBox(width: 220, height: 12),
              ],
            ),
          );
        }
        if (snapshot.hasError) {
          return _InlineError(onRetry: onRetry);
        }
        final pending = (snapshot.data ?? const <VendorOrder>[])
            .where((order) => order.isPlaced)
            .take(3)
            .toList(growable: false);
        if (pending.isEmpty) {
          return AppSurfaceCard(
            child: Row(
              children: <Widget>[
                const Icon(
                  Icons.check_circle_outline,
                  color: VendorColors.success,
                ),
                const SizedBox(width: AppSpacing.x3),
                Expanded(
                  child: Text(
                    l10n.noPendingOrders,
                    style: Theme.of(context).textTheme.bodyMedium,
                  ),
                ),
              ],
            ),
          );
        }
        return Column(
          children: <Widget>[
            for (final order in pending) ...<Widget>[
              _VendorOrderRow(order: order, highlight: true),
              const SizedBox(height: AppSpacing.x2),
            ],
          ],
        );
      },
    );
  }
}

class _OverviewGrid extends StatelessWidget {
  const _OverviewGrid({required this.overview, required this.onRetry});

  final Future<Map<String, dynamic>> overview;
  final Future<void> Function() onRetry;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return FutureBuilder<Map<String, dynamic>>(
      future: overview,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return Row(
            children: const <Widget>[
              Expanded(child: _SkeletonMetric()),
              SizedBox(width: AppSpacing.x3),
              Expanded(child: _SkeletonMetric()),
            ],
          );
        }
        if (snapshot.hasError) {
          return _InlineError(onRetry: onRetry);
        }
        final data = snapshot.data ?? const <String, dynamic>{};
        final summary = data['summary'] is Map<String, dynamic>
            ? data['summary'] as Map<String, dynamic>
            : data;
        String money(Object? paise) =>
            '₹${((paise as num? ?? 0).toInt() / 100).toStringAsFixed(2)}';
        final items = <(String, String, IconData)>[
          (
            l10n.ordersToday,
            '${summary['orders'] ?? 0}',
            Icons.receipt_long_outlined,
          ),
          (
            l10n.completedOrders,
            '${summary['completed_orders'] ?? 0}',
            Icons.task_alt,
          ),
          (
            l10n.todaysSales,
            money(summary['gross_sales_paise']),
            Icons.currency_rupee,
          ),
          (
            l10n.vendorCommission,
            money(summary['commission_paise']),
            Icons.percent,
          ),
        ];
        return Column(
          children: <Widget>[
            for (var i = 0; i < items.length; i += 2) ...<Widget>[
              Row(
                children: <Widget>[
                  Expanded(
                    child: AppMetricCard(
                      label: items[i].$1,
                      value: items[i].$2,
                      icon: items[i].$3,
                    ),
                  ),
                  const SizedBox(width: AppSpacing.x3),
                  Expanded(
                    child: i + 1 < items.length
                        ? AppMetricCard(
                            label: items[i + 1].$1,
                            value: items[i + 1].$2,
                            icon: items[i + 1].$3,
                          )
                        : const SizedBox.shrink(),
                  ),
                ],
              ),
              if (i + 2 < items.length) const SizedBox(height: AppSpacing.x3),
            ],
          ],
        );
      },
    );
  }
}

class _InventoryCard extends ConsumerWidget {
  const _InventoryCard({required this.onOpenProducts});

  final VoidCallback? onOpenProducts;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(catalogueControllerProvider);

    if (state.isLoading) {
      return const AppSurfaceCard(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            AppSkeletonBox(width: 180),
            SizedBox(height: AppSpacing.x2),
            AppSkeletonBox(width: 120, height: 12),
          ],
        ),
      );
    }
    if (state.loadError != null) {
      return _InlineError(
        onRetry: () async =>
            ref.read(catalogueControllerProvider.notifier).load(),
      );
    }
    final products = state.products
        .where((product) => product.softDeletedAt == null)
        .toList(growable: false);
    final outOfStock = products
        .where((product) => product.availableQuantity <= 0)
        .length;
    final lowStock = products.where((product) => _isLowStock(product)).length;
    return AppSurfaceCard(
      child: Column(
        children: <Widget>[
          AppInfoRow(
            label: l10n.productsInCatalogue,
            value: '${products.length}',
          ),
          AppInfoRow(
            label: l10n.outOfStock,
            value: '$outOfStock',
            valueColor: outOfStock > 0 ? VendorColors.errorStrong : null,
          ),
          AppInfoRow(
            label: l10n.lowStock,
            value: '$lowStock',
            valueColor: lowStock > 0 ? VendorColors.warning : null,
          ),
          const SizedBox(height: AppSpacing.x2),
          Align(
            alignment: Alignment.centerLeft,
            child: Text(
              l10n.lowStockHelp,
              style: Theme.of(context).textTheme.bodySmall
                  ?.copyWith(color: VendorColors.brown),
            ),
          ),
        ],
      ),
    );
  }

  /// Low stock is derived from the real available quantity reported by the API.
  bool _isLowStock(CatalogueProduct product) =>
      product.availableQuantity > 0 && product.availableQuantity <= 5;
}

class _UdhaarCard extends ConsumerWidget {
  const _UdhaarCard({required this.onOpenUdhaar});

  final VoidCallback? onOpenUdhaar;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(udhaarControllerProvider);

    if (state.loading && state.summary == null) {
      return const AppSurfaceCard(
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            AppSkeletonBox(width: 120),
            SizedBox(height: AppSpacing.x2),
            AppSkeletonBox(width: 90, height: 12),
          ],
        ),
      );
    }
    if (state.errorMessage != null && state.summary == null) {
      return _InlineError(
        onRetry: () async => ref.read(udhaarControllerProvider.notifier).load(),
      );
    }
    final summary = state.summary;
    return AppSurfaceCard(
      onTap: onOpenUdhaar,
      semanticLabel: l10n.udhaarSummaryTitle,
      child: Row(
        children: <Widget>[
          Container(
            width: 44,
            height: 44,
            decoration: BoxDecoration(
              color: VendorColors.primarySoft,
              borderRadius: BorderRadius.circular(AppRadius.card),
            ),
            child: const Icon(
              Icons.account_balance_wallet_outlined,
              color: VendorColors.primaryActionDeep,
            ),
          ),
          const SizedBox(width: AppSpacing.x3),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  l10n.udhaarSummaryTitle,
                  style: Theme.of(context).textTheme.bodySmall
                      ?.copyWith(color: VendorColors.brown),
                ),
                const SizedBox(height: AppSpacing.x1),
                Text(
                  summary == null ? '—' : moneyLabel(summary.totalOutstanding),
                  style: Theme.of(context).textTheme.titleLarge
                      ?.copyWith(fontWeight: FontWeight.w700),
                ),
              ],
            ),
          ),
          if (summary != null)
            AppStatusPill(
              label: '${summary.pendingApprovals}',
              tone: summary.pendingApprovals > 0
                  ? AppStatusTone.warning
                  : AppStatusTone.neutral,
            ),
          const SizedBox(width: AppSpacing.x1),
          const Icon(Icons.chevron_right, color: VendorColors.brown),
        ],
      ),
    );
  }
}

class _RecentActivity extends StatelessWidget {
  const _RecentActivity({
    required this.orders,
    required this.onRetry,
    required this.onOpenOrders,
  });

  final Future<List<VendorOrder>> orders;
  final Future<void> Function() onRetry;
  final VoidCallback? onOpenOrders;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return FutureBuilder<List<VendorOrder>>(
      future: orders,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const AppSurfaceCard(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                AppSkeletonBox(width: 160),
                SizedBox(height: AppSpacing.x2),
                AppSkeletonBox(width: 120, height: 12),
              ],
            ),
          );
        }
        if (snapshot.hasError) return _InlineError(onRetry: onRetry);
        final rows = [...(snapshot.data ?? const <VendorOrder>[])]
          ..sort((a, b) => b.createdAt.compareTo(a.createdAt));
        final recent = rows.take(3).toList(growable: false);
        if (recent.isEmpty) {
          return AppSurfaceCard(
            child: Text(
              l10n.noRecentActivity,
              style: Theme.of(context).textTheme.bodyMedium,
            ),
          );
        }
        return Column(
          children: <Widget>[
            for (final order in recent) _VendorOrderRow(order: order),
          ],
        );
      },
    );
  }
}

class _VendorOrderRow extends ConsumerWidget {
  const _VendorOrderRow({required this.order, this.highlight = false});

  final VendorOrder order;
  final bool highlight;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final status = vendorOrderStatusLabel(l10n, order.orderStatus);
    return Padding(
      padding: const EdgeInsets.only(bottom: AppSpacing.x2),
      child: AppSurfaceCard(
        padding: const EdgeInsets.symmetric(
          horizontal: AppSpacing.x4,
          vertical: AppSpacing.x3,
        ),
        borderColor: highlight ? VendorColors.warning : null,
        onTap: () {
          announceLabel(ref, '${order.orderNumber}, $status');
          Navigator.of(context).push(
            MaterialPageRoute<void>(
              builder: (_) => VendorOrderDetailScreen(orderId: order.id),
            ),
          );
        },
        semanticLabel: '${order.orderNumber}, $status, ${order.total}',
        child: Row(
          children: <Widget>[
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Text(
                    order.orderNumber,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.titleSmall,
                  ),
                  const SizedBox(height: AppSpacing.x1),
                  Text(
                    '${order.fulfilmentType == 'delivery' ? l10n.fulfilmentDelivery : l10n.fulfilmentPickup}'
                    ' · ${moneyLabel(order.total)}',
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.bodySmall
                        ?.copyWith(color: VendorColors.brown),
                  ),
                ],
              ),
            ),
            const SizedBox(width: AppSpacing.x2),
            AppStatusPill(label: status, tone: _tone(order.orderStatus)),
            const SizedBox(width: AppSpacing.x1),
            const Icon(Icons.chevron_right, color: VendorColors.brown),
          ],
        ),
      ),
    );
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
}

class _InlineError extends StatelessWidget {
  const _InlineError({required this.onRetry});

  final Future<void> Function() onRetry;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return AppSurfaceCard(
      borderColor: VendorColors.errorStrong,
      child: Row(
        children: <Widget>[
          const Icon(Icons.error_outline, color: VendorColors.errorStrong),
          const SizedBox(width: AppSpacing.x3),
          Expanded(
            child: Text(
              l10n.vendorDashboardUnavailable,
              style: Theme.of(context).textTheme.bodySmall
                  ?.copyWith(color: VendorColors.errorStrong),
            ),
          ),
          TextButton(onPressed: onRetry, child: Text(l10n.retry)),
        ],
      ),
    );
  }
}

class _SkeletonMetric extends StatelessWidget {
  const _SkeletonMetric();

  @override
  Widget build(BuildContext context) {
    return const AppSurfaceCard(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: <Widget>[
          AppSkeletonBox(width: 90, height: 12),
          SizedBox(height: AppSpacing.x2),
          AppSkeletonBox(width: 60, height: 20),
        ],
      ),
    );
  }
}
