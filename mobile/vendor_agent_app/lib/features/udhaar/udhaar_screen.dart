import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/udhaar/udhaar_controller.dart';
import 'package:vendor_agent_app/features/udhaar/udhaar_models.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class UdhaarScreen extends ConsumerStatefulWidget {
  const UdhaarScreen({super.key});

  @override
  ConsumerState<UdhaarScreen> createState() => _UdhaarScreenState();
}

class _UdhaarScreenState extends ConsumerState<UdhaarScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(udhaarControllerProvider.notifier).load();
    });
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(udhaarControllerProvider);

    if (state.loading && state.accounts.isEmpty) {
      return const AppLoadingView();
    }
    if (state.errorMessage != null && state.accounts.isEmpty) {
      return AppErrorView(
        message: state.errorMessage!,
        onRetry: () => ref.read(udhaarControllerProvider.notifier).load(),
      );
    }

    return RefreshIndicator(
      onRefresh: () => ref.read(udhaarControllerProvider.notifier).load(),
      child: ListView(
        padding: const EdgeInsets.all(12),
        children: [
          if (state.summary != null) _summaryCard(l10n, state.summary!),
          if (state.errorMessage != null)
            Padding(
              padding: const EdgeInsets.all(8),
              child: Text(
                state.errorMessage!,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
          if (state.accounts.isEmpty)
            Padding(
              padding: const EdgeInsets.only(top: 48),
              child: AppEmptyView(
                title: l10n.udhaarEmpty,
                body: l10n.udhaarEmptyBody,
              ),
            )
          else
            for (final account in state.accounts)
              _accountCard(l10n, account, state.busy),
        ],
      ),
    );
  }

  Widget _summaryCard(AppLocalizations l10n, CreditSummary summary) {
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: Padding(
        padding: const EdgeInsets.all(16),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Text(
              l10n.udhaarSummary,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 8),
            _row(l10n.udhaarTotalLimit, '₹${summary.totalCreditLimit}'),
            _row(l10n.udhaarTotalOutstanding, '₹${summary.totalOutstanding}'),
            _row(l10n.udhaarApprovedCustomers, '${summary.approvedCustomers}'),
            _row(l10n.udhaarPendingApprovals, '${summary.pendingApprovals}'),
          ],
        ),
      ),
    );
  }

  Widget _accountCard(AppLocalizations l10n, CreditAccount account, bool busy) {
    return Card(
      margin: const EdgeInsets.only(bottom: 12),
      child: InkWell(
        onTap: () => announceLabel(
          ref,
          '${l10n.udhaarCustomer} ${account.customerUserId}, '
          '${l10n.udhaarOutstanding} ₹${account.outstandingBalance}, '
          '${account.approved ? l10n.udhaarApproved : l10n.udhaarPending}',
        ),
        child: Padding(
          padding: const EdgeInsets.all(12),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                '${l10n.udhaarCustomer} ${account.customerUserId}',
                style: Theme.of(context).textTheme.titleSmall,
                maxLines: 1,
                overflow: TextOverflow.ellipsis,
              ),
              const SizedBox(height: 6),
              _row(l10n.udhaarCreditLimit, '₹${account.creditLimit}'),
              _row(l10n.udhaarOutstanding, '₹${account.outstandingBalance}'),
              const SizedBox(height: 4),
              Chip(
                label: Text(
                  account.approved ? l10n.udhaarApproved : l10n.udhaarPending,
                ),
              ),
              const SizedBox(height: 8),
              Wrap(
                spacing: 8,
                children: [
                  if (!account.approved)
                    FilledButton(
                      onPressed: busy
                          ? null
                          : () {
                              announceLabel(ref, l10n.udhaarApprove);
                              _approve(account);
                            },
                      child: Text(l10n.udhaarApprove),
                    ),
                  if (account.approved) ...[
                    OutlinedButton(
                      onPressed: busy
                          ? null
                          : () {
                              announceLabel(ref, l10n.udhaarUpdateLimit);
                              _updateLimit(account);
                            },
                      child: Text(l10n.udhaarUpdateLimit),
                    ),
                    FilledButton(
                      onPressed: busy
                          ? null
                          : () {
                              announceLabel(ref, l10n.udhaarRecordRepayment);
                              _repay(account);
                            },
                      child: Text(l10n.udhaarRecordRepayment),
                    ),
                  ],
                ],
              ),
            ],
          ),
        ),
      ),
    );
  }

  Widget _row(String label, String value) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 2),
      child: Row(
        children: [
          Expanded(child: Text(label)),
          Text(value),
        ],
      ),
    );
  }

  Future<String?> _promptAmount({
    required String title,
    required String hint,
    required String confirmLabel,
  }) async {
    final l10n = AppLocalizations.of(context)!;
    final controller = TextEditingController();
    final value = await showDialog<String>(
      context: context,
      builder: (context) => AlertDialog(
        title: Text(title),
        content: TextField(
          controller: controller,
          keyboardType: const TextInputType.numberWithOptions(decimal: true),
          decoration: InputDecoration(
            hintText: hint,
            border: const OutlineInputBorder(),
          ),
        ),
        actions: [
          TextButton(
            onPressed: () => Navigator.of(context).pop(),
            child: Text(l10n.cancel),
          ),
          FilledButton(
            onPressed: () {
              final text = controller.text.trim();
              if (!_isValidAmount(text)) {
                ScaffoldMessenger.of(context).showSnackBar(
                  SnackBar(content: Text(l10n.udhaarInvalidAmount)),
                );
                return;
              }
              Navigator.of(context).pop(text);
            },
            child: Text(confirmLabel),
          ),
        ],
      ),
    );
    controller.dispose();
    return value;
  }

  bool _isValidAmount(String value) {
    final match = RegExp(r'^\d+(\.\d{1,2})?$').hasMatch(value);
    return match && double.tryParse(value) != null;
  }

  Future<void> _approve(CreditAccount account) async {
    final l10n = AppLocalizations.of(context)!;
    final amount = await _promptAmount(
      title: l10n.udhaarApprove,
      hint: l10n.udhaarLimitHint,
      confirmLabel: l10n.udhaarApprove,
    );
    if (amount == null) return;
    final ok = await ref
        .read(udhaarControllerProvider.notifier)
        .approve(account.customerUserId, amount);
    if (ok && mounted) _toast(l10n.udhaarAccountUpdated);
  }

  Future<void> _updateLimit(CreditAccount account) async {
    final l10n = AppLocalizations.of(context)!;
    final amount = await _promptAmount(
      title: l10n.udhaarUpdateLimit,
      hint: l10n.udhaarLimitHint,
      confirmLabel: l10n.udhaarUpdateLimit,
    );
    if (amount == null) return;
    final ok = await ref
        .read(udhaarControllerProvider.notifier)
        .updateLimit(account.customerUserId, amount);
    if (ok && mounted) _toast(l10n.udhaarAccountUpdated);
  }

  Future<void> _repay(CreditAccount account) async {
    final l10n = AppLocalizations.of(context)!;
    final amount = await _promptAmount(
      title: l10n.udhaarRecordRepayment,
      hint: l10n.udhaarRepaymentAmount,
      confirmLabel: l10n.udhaarRecordRepayment,
    );
    if (amount == null) return;
    final ok = await ref
        .read(udhaarControllerProvider.notifier)
        .repay(account.customerUserId, amount);
    if (ok && mounted) _toast(l10n.udhaarRepaymentRecorded);
  }

  void _toast(String message) {
    ScaffoldMessenger.of(context)
        .showSnackBar(SnackBar(content: Text(message)));
  }
}
