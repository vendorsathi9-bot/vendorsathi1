import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/theme/app_theme.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/app_components.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class _EarningItem {
  const _EarningItem({
    required this.orderNumber,
    required this.payoutStatus,
    required this.amountPaise,
  });

  final String orderNumber;
  final String payoutStatus;
  final num amountPaise;
}

class _EarningsSnapshot {
  const _EarningsSnapshot({
    required this.totalPaise,
    required this.payablePaise,
    required this.items,
  });

  final num totalPaise;
  final num payablePaise;
  final List<_EarningItem> items;
}

class AgentEarningsScreen extends ConsumerStatefulWidget {
  const AgentEarningsScreen({super.key});

  @override
  ConsumerState<AgentEarningsScreen> createState() =>
      _AgentEarningsScreenState();
}

class _AgentEarningsScreenState extends ConsumerState<AgentEarningsScreen> {
  late Future<_EarningsSnapshot> future;

  @override
  void initState() {
    super.initState();
    future = _load();
  }

  Future<_EarningsSnapshot> _load() async {
    final data =
        await ref.read(apiClientProvider).get('/agent/earnings')
            as Map<String, dynamic>;

    num? paise(Object? value) => switch (value) {
      num() => value,
      String() => num.tryParse(value),
      _ => null,
    };

    final total = paise(data['total_paise']);
    final payable = paise(data['payable_paise']);
    if (total == null || payable == null) {
      throw const FormatException('Invalid earnings totals');
    }

    final rawItems = data['items'];
    if (rawItems != null && rawItems is! List) {
      throw const FormatException('Invalid earnings items');
    }
    final items = <_EarningItem>[];
    for (final entry in (rawItems as List<dynamic>? ?? const <dynamic>[])) {
      if (entry is! Map<String, dynamic>) {
        throw const FormatException('Invalid earnings item');
      }
      final amount = paise(entry['amount_paise']);
      if (amount == null) {
        throw const FormatException('Invalid earnings amount');
      }
      items.add(
        _EarningItem(
          orderNumber: entry['order_number']?.toString() ?? '',
          payoutStatus: entry['payout_status']?.toString() ?? '',
          amountPaise: amount,
        ),
      );
    }

    return _EarningsSnapshot(
      totalPaise: total,
      payablePaise: payable,
      items: List<_EarningItem>.unmodifiable(items),
    );
  }

  void _refresh() => setState(() => future = _load());

  String _rupees(num paise) => '₹${(paise / 100).toStringAsFixed(2)}';

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;

    return FutureBuilder<_EarningsSnapshot>(
      future: future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return AppLoadingView(message: l10n.loading);
        }
        if (snapshot.hasError) {
          return AppErrorView(
            message: snapshot.error.toString(),
            onRetry: _refresh,
          );
        }

        final earnings = snapshot.data!;
        final totalLabel =
            '${l10n.agentTotalEarned} ${_rupees(earnings.totalPaise)}';
        final payableLabel =
            '${l10n.agentPayable} ${_rupees(earnings.payablePaise)}';

        return RefreshIndicator(
          onRefresh: () async {
            final next = _load();
            setState(() => future = next);
            await next;
          },
          child: ListView(
            padding: const EdgeInsets.all(AppSpacing.x4),
            children: <Widget>[
              Semantics(
                header: true,
                child: Text(
                  l10n.agentEarningsTitle,
                  style: Theme.of(context).textTheme.headlineSmall,
                ),
              ),
              const SizedBox(height: AppSpacing.x3),
              AppSurfaceCard(
                onTap: () => announceLabel(ref, '$totalLabel, $payableLabel'),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(
                      totalLabel,
                      style: Theme.of(context).textTheme.titleLarge,
                    ),
                    const SizedBox(height: AppSpacing.x1),
                    Text(
                      payableLabel,
                      style: Theme.of(context).textTheme.bodyLarge,
                    ),
                  ],
                ),
              ),
              const SizedBox(height: AppSpacing.x5),
              AppSectionHeader(title: l10n.agentEarningsTitle),
              if (earnings.items.isEmpty)
                AppEmptyView(
                  title: l10n.agentEarningsEmpty,
                  body: l10n.agentEarningsEmpty,
                )
              else
                for (final item in earnings.items)
                  AppSurfaceCard(
                    onTap: () => announceLabel(
                      ref,
                      '${item.orderNumber}, ${item.payoutStatus}, '
                      '${_rupees(item.amountPaise)}',
                    ),
                    child: Row(
                      children: <Widget>[
                        Expanded(
                          child: Column(
                            crossAxisAlignment: CrossAxisAlignment.start,
                            children: <Widget>[
                              Text(item.orderNumber),
                              const SizedBox(height: AppSpacing.x1),
                              AppStatusPill(label: item.payoutStatus),
                            ],
                          ),
                        ),
                        Text(
                          _rupees(item.amountPaise),
                          style: Theme.of(context).textTheme.titleSmall
                              ?.copyWith(fontWeight: FontWeight.w700),
                        ),
                      ],
                    ),
                  ),
            ],
          ),
        );
      },
    );
  }
}
