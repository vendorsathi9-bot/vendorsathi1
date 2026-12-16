import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';

class VendorReviewsScreen extends ConsumerStatefulWidget {
  const VendorReviewsScreen({super.key});
  @override
  ConsumerState<VendorReviewsScreen> createState() =>
      _VendorReviewsScreenState();
}

class _VendorReviewsScreenState extends ConsumerState<VendorReviewsScreen> {
  late Future<Map<String, dynamic>> request;
  @override
  void initState() {
    super.initState();
    request = _load();
  }

  Future<Map<String, dynamic>> _load() async =>
      (await ref.read(apiClientProvider).get('/vendor/reviews'))
          as Map<String, dynamic>;
  void _refresh() => setState(() => request = _load());
  String _label(String english, String hindi, String kannada) {
    switch (Localizations.localeOf(context).languageCode) {
      case 'hi':
        return hindi;
      case 'kn':
        return kannada;
      default:
        return english;
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<Map<String, dynamic>>(
    future: request,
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
      final data = snapshot.data!;
      final reviews = data['reviews'] as List<dynamic>;
      final summary = data['summary'] as Map<String, dynamic>;
      return RefreshIndicator(
        onRefresh: () async {
          _refresh();
          await request;
        },
        child: ListView(
          padding: const EdgeInsets.all(12),
          children: [
            Text(
              _label(
                'Customer reviews',
                'ग्राहक समीक्षाएँ',
                'ಗ್ರಾಹಕರ ವಿಮರ್ಶೆಗಳು',
              ),
              style: Theme.of(context).textTheme.titleLarge,
            ),
            const SizedBox(height: 8),
            Text('${summary['review_count']} · ⭐ ${summary['average_rating']}'),
            if (reviews.isEmpty)
              Padding(
                padding: const EdgeInsets.all(24),
                child: Text(
                  _label(
                    'No reviews yet',
                    'अभी कोई समीक्षा नहीं',
                    'ಇನ್ನೂ ವಿಮರ್ಶೆಗಳಿಲ್ಲ',
                  ),
                ),
              ),
            for (final raw in reviews)
              Builder(
                builder: (context) {
                  final review = raw as Map<String, dynamic>;
                  return Card(
                    child: ListTile(
                      title: Text(
                        '${review['customer_name']} · ⭐ ${review['rating']}',
                      ),
                      subtitle: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          if (review['product_name'] != null &&
                              (review['product_name'] as String).isNotEmpty)
                            Text('${review['product_name']}'),
                          if (review['review_text'] != null &&
                              (review['review_text'] as String).isNotEmpty)
                            Text('${review['review_text']}'),
                        ],
                      ),
                      onTap: () => announceLabel(
                        ref,
                        '${review['customer_name']}, '
                        '${review['rating']} stars, '
                        '${review['product_name'] ?? ''}, '
                        '${review['review_text'] ?? ''}',
                      ),
                    ),
                  );
                },
              ),
          ],
        ),
      );
    },
  );
}
