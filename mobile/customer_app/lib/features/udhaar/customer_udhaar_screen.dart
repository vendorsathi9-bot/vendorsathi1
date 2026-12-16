import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/auth/providers.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';

class CustomerUdhaarScreen extends ConsumerStatefulWidget {
  const CustomerUdhaarScreen({super.key});
  @override
  ConsumerState<CustomerUdhaarScreen> createState() =>
      _CustomerUdhaarScreenState();
}

class _CustomerUdhaarScreenState extends ConsumerState<CustomerUdhaarScreen> {
  late Future<List<dynamic>> accounts;
  @override
  void initState() {
    super.initState();
    accounts = _load();
  }

  Future<List<dynamic>> _load() async =>
      (await ref.read(apiClientProvider).get('/customer/udhaar')
              as Map<String, dynamic>)['accounts']
          as List<dynamic>;
  void _refresh() => setState(() => accounts = _load());
  String _label(String en, String hi, String kn) =>
      switch (Localizations.localeOf(context).languageCode) {
        'hi' => hi,
        'kn' => kn,
        _ => en,
      };
  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(
      title: Text(_label('Udhaar balance', 'उधार शेष', 'ಉಧಾರ್ ಬಾಕಿ')),
    ),
    body: FutureBuilder<List<dynamic>>(
      future: accounts,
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
        final rows = snapshot.data!;
        return RefreshIndicator(
          onRefresh: () async {
            _refresh();
            await accounts;
          },
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              if (rows.isEmpty)
                Text(
                  _label(
                    'No Udhaar accounts yet',
                    'अभी कोई उधार खाता नहीं',
                    'ಇನ್ನೂ ಉಧಾರ್ ಖಾತೆಗಳಿಲ್ಲ',
                  ),
                ),
              for (final raw in rows)
                Builder(
                  builder: (context) {
                    final account = raw as Map<String, dynamic>;
                    return Card(
                      child: ListTile(
                        title: Text(
                          _label(
                            'Current balance',
                            'वर्तमान शेष',
                            'ಪ್ರಸ್ತುತ ಬಾಕಿ',
                          ),
                        ),
                        subtitle: Text(
                          account['approved'] == true
                              ? _label('Approved', 'स्वीकृत', 'ಅನುಮೋದಿತ')
                              : _label(
                                  'Pending approval',
                                  'स्वीकृति लंबित',
                                  'ಅನುಮೋದನೆ ಬಾಕಿ',
                                ),
                        ),
                        trailing: Text('₹${account['outstanding_balance']}'),
                        onTap: () => announceLabel(
                          ref,
                          '${_label('Current balance', 'वर्तमान शेष', 'ಪ್ರಸ್ತುತ ಬಾಕಿ')} ₹${account['outstanding_balance']}, ${account['approved'] == true ? _label('Approved', 'स्वीकृत', 'ಅನುಮೋದಿತ') : _label('Pending approval', 'स्वीकृति लंबित', 'ಅನುಮೋದನೆ ಬಾಕಿ')}',
                        ),
                      ),
                    );
                  },
                ),
              const SizedBox(height: 16),
              Text(
                _label(
                  'Cash repayments can be made directly to the vendor and are recorded after confirmation.',
                  'नकद भुगतान सीधे विक्रेता को करें; पुष्टि के बाद वह दर्ज होगा।',
                  'ನಗದು ಮರುಪಾವತಿಯನ್ನು ನೇರವಾಗಿ ಮಾರಾಟಗಾರರಿಗೆ ನೀಡಿ; ದೃಢೀಕರಣದ ನಂತರ ದಾಖಲಿಸಲಾಗುತ್ತದೆ.',
                ),
              ),
            ],
          ),
        );
      },
    ),
  );
}
