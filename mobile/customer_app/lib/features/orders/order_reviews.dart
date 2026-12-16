import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/auth/providers.dart';
import 'package:customer_app/features/orders/order_models.dart';

class OrderReviews extends ConsumerStatefulWidget {
  const OrderReviews({super.key, required this.orderId, required this.items});
  final String orderId;
  final List<OrderItem> items;

  @override
  ConsumerState<OrderReviews> createState() => _OrderReviewsState();
}

class _OrderReviewsState extends ConsumerState<OrderReviews> {
  late Future<List<dynamic>> reviews;
  bool busy = false;
  String? error;
  @override
  void initState() {
    super.initState();
    reviews = _load();
  }

  Future<List<dynamic>> _load() async {
    final data =
        await ref
                .read(apiClientProvider)
                .get('/orders/${widget.orderId}/reviews')
            as Map<String, dynamic>;
    return data['reviews'] as List<dynamic>;
  }

  String _label(String en, String hi, String kn) =>
      switch (Localizations.localeOf(context).languageCode) {
        'hi' => hi,
        'kn' => kn,
        _ => en,
      };
  Future<void> _submit(List<dynamic> current) async {
    final targets = <String, String>{
      '': _label('Vendor', 'विक्रेता', 'ಮಾರಾಟಗಾರ'),
    };
    for (final item in widget.items) {
      targets[item.productId] = item.productName;
    }
    String target = '';
    int rating = 5;
    final text = TextEditingController();
    final submitted = await showDialog<bool>(
      context: context,
      builder: (context) => StatefulBuilder(
        builder: (context, setDialogState) => AlertDialog(
          title: Text(
            _label('Write a review', 'समीक्षा लिखें', 'ವಿಮರ್ಶೆ ಬರೆಯಿರಿ'),
          ),
          content: Column(
            mainAxisSize: MainAxisSize.min,
            children: [
              DropdownButtonFormField<String>(
                initialValue: target,
                items: targets.entries
                    .map(
                      (entry) => DropdownMenuItem(
                        value: entry.key,
                        child: Text(entry.value),
                      ),
                    )
                    .toList(),
                onChanged: (value) =>
                    setDialogState(() => target = value ?? ''),
              ),
              const SizedBox(height: 8),
              DropdownButtonFormField<int>(
                initialValue: rating,
                items: List.generate(
                  5,
                  (index) => DropdownMenuItem(
                    value: index + 1,
                    child: Text('★ ${index + 1}'),
                  ),
                ),
                onChanged: (value) => setDialogState(() => rating = value ?? 5),
              ),
              TextField(
                controller: text,
                maxLength: 1000,
                maxLines: 3,
                decoration: InputDecoration(
                  labelText: _label(
                    'Your review (optional)',
                    'आपकी समीक्षा (वैकल्पिक)',
                    'ನಿಮ್ಮ ವಿಮರ್ಶೆ (ಐಚ್ಛಿಕ)',
                  ),
                ),
              ),
            ],
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context, false),
              child: Text(_label('Cancel', 'रद्द करें', 'ರದ್ದುಮಾಡಿ')),
            ),
            FilledButton(
              onPressed:
                  current.any(
                    (raw) =>
                        (raw as Map<String, dynamic>)['product_id'] ==
                        (target.isEmpty ? null : target),
                  )
                  ? null
                  : () => Navigator.pop(context, true),
              child: Text(_label('Submit', 'जमा करें', 'ಸಲ್ಲಿಸಿ')),
            ),
          ],
        ),
      ),
    );
    if (submitted != true) {
      text.dispose();
      return;
    }
    setState(() {
      busy = true;
      error = null;
    });
    try {
      await ref
          .read(apiClientProvider)
          .post(
            '/orders/${widget.orderId}/reviews',
            body: {
              if (target.isNotEmpty) 'product_id': target,
              'rating': rating,
              'review_text': text.text.trim(),
            },
          );
      setState(() {
        reviews = _load();
        busy = false;
      });
    } catch (e) {
      setState(() {
        error = e.toString();
        busy = false;
      });
    }
    text.dispose();
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<List<dynamic>>(
    future: reviews,
    builder: (context, snapshot) {
      if (!snapshot.hasData) {
        return snapshot.hasError
            ? Text(snapshot.error.toString())
            : const CircularProgressIndicator();
      }
      final current = snapshot.data!;
      return Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            _label('Reviews', 'समीक्षाएँ', 'ವಿಮರ್ಶೆಗಳು'),
            style: Theme.of(context).textTheme.titleMedium,
          ),
          for (final raw in current)
            Builder(
              builder: (context) {
                final review = raw as Map<String, dynamic>;
                return ListTile(
                  title: Text(
                    '${review['product_id'] == null ? _label('Vendor', 'विक्रेता', 'ಮಾರಾಟಗಾರ') : review['product_name']} · ★ ${review['rating']}',
                  ),
                  subtitle: Text('${review['review_text'] ?? ''}'),
                );
              },
            ),
          if (error != null)
            Text(
              error!,
              style: TextStyle(color: Theme.of(context).colorScheme.error),
            ),
          OutlinedButton.icon(
            onPressed: busy ? null : () => _submit(current),
            icon: const Icon(Icons.rate_review_outlined),
            label: Text(
              _label('Write a review', 'समीक्षा लिखें', 'ವಿಮರ್ಶೆ ಬರೆಯಿರಿ'),
            ),
          ),
        ],
      );
    },
  );
}
