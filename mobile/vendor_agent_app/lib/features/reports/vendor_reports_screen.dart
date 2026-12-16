import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

final _reportApiProvider = Provider<ApiClient>(
  (ref) => ref.watch(apiClientProvider),
);

class VendorReportsScreen extends ConsumerStatefulWidget {
  const VendorReportsScreen({super.key});
  @override
  ConsumerState<VendorReportsScreen> createState() =>
      _VendorReportsScreenState();
}

class _VendorReportsScreenState extends ConsumerState<VendorReportsScreen> {
  String period = 'monthly';
  late Future<List<Map<String, dynamic>>> report;

  @override
  void initState() {
    super.initState();
    report = _load();
  }

  Future<List<Map<String, dynamic>>> _load() async {
    final api = ref.read(_reportApiProvider);
    final results = await Future.wait([
      api.get('/vendor/reports/overview?period=$period'),
      api.get('/vendor/reports/products?period=$period'),
    ]);
    return results.map((value) => value as Map<String, dynamic>).toList();
  }

  void _refresh() => setState(() => report = _load());

  String _label(String key) {
    final language = Localizations.localeOf(context).languageCode;
    const labels = <String, Map<String, String>>{
      'daily': {'en': 'Today', 'hi': 'आज', 'kn': 'ಇಂದು'},
      'weekly': {'en': 'This week', 'hi': 'इस सप्ताह', 'kn': 'ಈ ವಾರ'},
      'monthly': {'en': 'This month', 'hi': 'इस महीने', 'kn': 'ಈ ತಿಂಗಳು'},
      'orders': {'en': 'Orders', 'hi': 'ऑर्डर', 'kn': 'ಆದೇಶಗಳು'},
      'completed': {'en': 'Completed', 'hi': 'पूर्ण', 'kn': 'ಪೂರ್ಣಗೊಂಡಿದೆ'},
      'sales': {'en': 'Sales', 'hi': 'बिक्री', 'kn': 'ಮಾರಾಟ'},
      'commission': {'en': 'Commission', 'hi': 'कमीशन', 'kn': 'ಕಮಿಷನ್'},
      'net': {
        'en': 'After commission',
        'hi': 'कमीशन के बाद',
        'kn': 'ಕಮಿಷನ್ ನಂತರ',
      },
      'products': {
        'en': 'Product performance',
        'hi': 'उत्पाद प्रदर्शन',
        'kn': 'ಉತ್ಪನ್ನ ಕಾರ್ಯಕ್ಷಮತೆ',
      },
      'empty': {
        'en': 'No completed sales in this period',
        'hi': 'इस अवधि में कोई पूर्ण बिक्री नहीं',
        'kn': 'ಈ ಅವಧಿಯಲ್ಲಿ ಪೂರ್ಣಗೊಂಡ ಮಾರಾಟವಿಲ್ಲ',
      },
      'timezone': {
        'en': 'Dates use India time',
        'hi': 'तारीखें भारतीय समय के अनुसार हैं',
        'kn': 'ದಿನಾಂಕಗಳು ಭಾರತೀಯ ಸಮಯವನ್ನು ಬಳಸುತ್ತವೆ',
      },
      'refresh': {'en': 'Refresh', 'hi': 'ताज़ा करें', 'kn': 'ರಿಫ್ರೆಶ್ ಮಾಡಿ'},
    };
    return labels[key]?[language] ?? labels[key]?['en'] ?? key;
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return Column(
      children: [
        Padding(
          padding: const EdgeInsets.all(12),
          child: Row(
            children: [
              Expanded(
                child: Text(
                  l10n.reportsTab,
                  style: Theme.of(context).textTheme.titleLarge,
                ),
              ),
              DropdownButton<String>(
                value: period,
                items: ['daily', 'weekly', 'monthly']
                    .map(
                      (value) => DropdownMenuItem(
                        value: value,
                        child: Text(_label(value)),
                      ),
                    )
                    .toList(),
                onChanged: (value) {
                  if (value != null) {
                    announceLabel(ref, _label(value));
                    period = value;
                    _refresh();
                  }
                },
              ),
              IconButton(
                onPressed: () {
                  announceLabel(ref, _label('refresh'));
                  _refresh();
                },
                icon: const Icon(Icons.refresh),
              ),
            ],
          ),
        ),
        Expanded(
          child: FutureBuilder<List<Map<String, dynamic>>>(
            future: report,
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
              final summary =
                  snapshot.data![0]['summary'] as Map<String, dynamic>;
              final products = snapshot.data![1]['products'] as List<dynamic>;
              String money(Object? paise) =>
                  '₹${((paise as num? ?? 0).toInt() / 100).toStringAsFixed(2)}';
              return RefreshIndicator(
                onRefresh: () async {
                  _refresh();
                  await report;
                },
                child: ListView(
                  padding: const EdgeInsets.all(12),
                  children: [
                    Text(
                      _label('timezone'),
                      style: Theme.of(context).textTheme.bodySmall,
                    ),
                    const SizedBox(height: 8),
                    Card(
                      child: Padding(
                        padding: const EdgeInsets.all(16),
                        child: Column(
                          children: [
                            _row(_label('orders'), '${summary['orders']}'),
                            _row(
                              _label('completed'),
                              '${summary['completed_orders']}',
                            ),
                            _row(
                              _label('sales'),
                              money(summary['gross_sales_paise']),
                            ),
                            _row(
                              _label('commission'),
                              money(summary['commission_paise']),
                            ),
                            _row(
                              _label('net'),
                              money(summary['net_sales_paise']),
                            ),
                          ],
                        ),
                      ),
                    ),
                    const SizedBox(height: 12),
                    Text(
                      _label('products'),
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                    if (products.isEmpty)
                      Padding(
                        padding: const EdgeInsets.all(24),
                        child: Text(_label('empty')),
                      ),
                    for (final raw in products)
                      Builder(
                        builder: (context) {
                          final product = raw as Map<String, dynamic>;
                          return ListTile(
                            title: Text('${product['name']}'),
                            subtitle: Text('${product['quantity']}'),
                            trailing: Text(money(product['sales_paise'])),
                            onTap: () => announceLabel(
                              ref,
                              '${product['name']}, ${product['quantity']}, '
                              '${money(product['sales_paise'])}',
                            ),
                          );
                        },
                      ),
                  ],
                ),
              );
            },
          ),
        ),
      ],
    );
  }

  Widget _row(String label, String value) => Padding(
    padding: const EdgeInsets.symmetric(vertical: 4),
    child: Row(
      children: [
        Expanded(child: Text(label)),
        Text(value),
      ],
    ),
  );
}
