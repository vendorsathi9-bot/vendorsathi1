import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';

class VendorCashHandoversScreen extends ConsumerStatefulWidget {
  const VendorCashHandoversScreen({super.key});
  @override
  ConsumerState<VendorCashHandoversScreen> createState() =>
      _VendorCashHandoversScreenState();
}

class _VendorCashHandoversScreenState
    extends ConsumerState<VendorCashHandoversScreen> {
  late Future<List<dynamic>> future;
  String? error;
  String? busy;
  @override
  void initState() {
    super.initState();
    future = _load();
  }

  Future<List<dynamic>> _load() async =>
      (await ref.read(apiClientProvider).get('/vendor/cash-handovers')
              as Map<String, dynamic>)['handovers']
          as List<dynamic>;
  void _refresh() => setState(() => future = _load());
  Future<void> _confirm(String id) async {
    setState(() {
      busy = id;
      error = null;
    });
    try {
      await ref
          .read(apiClientProvider)
          .post('/vendor/cash-handovers/$id/confirm', body: const {});
      _refresh();
    } catch (e) {
      if (mounted) setState(() => error = e.toString());
    } finally {
      if (mounted) setState(() => busy = null);
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<List<dynamic>>(
    future: future,
    builder: (context, snapshot) {
      if (snapshot.connectionState != ConnectionState.done) {
        return const AppLoadingView();
      }
      if (snapshot.hasError) {
        return AppErrorView(
          message: snapshot.error.toString(),
          onRetry: _refresh,
        );
      }
      final items = snapshot.data!.cast<Map<String, dynamic>>();
      return RefreshIndicator(
        onRefresh: () async {
          _refresh();
          await future;
        },
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            if (error != null)
              Text(
                error!,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            if (items.isEmpty)
              const Padding(
                padding: EdgeInsets.all(24),
                child: Text('No cash handovers yet.'),
              ),
            for (final item in items)
              Card(
                child: ListTile(
                  title: Text(
                    '${item['order_number']} · ₹${((item['amount_paise'] as num) / 100).toStringAsFixed(2)}',
                  ),
                  subtitle: Text('${item['agent_name']} · ${item['status']}'),
                  onTap: () => announceLabel(
                    ref,
                    '${item['order_number']}, '
                    '₹${((item['amount_paise'] as num) / 100).toStringAsFixed(2)}, '
                    '${item['agent_name']}, ${item['status']}',
                  ),
                  trailing: item['status'] == 'recorded'
                      ? FilledButton(
                          onPressed: busy == null
                              ? () {
                                  announceLabel(ref, 'Confirm received');
                                  _confirm(item['id'] as String);
                                }
                              : null,
                          child: const Text('Confirm received'),
                        )
                      : null,
                ),
              ),
          ],
        ),
      );
    },
  );
}
