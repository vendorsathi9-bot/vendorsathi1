import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';

class DeliveryRequestsScreen extends ConsumerStatefulWidget {
  const DeliveryRequestsScreen({super.key});
  @override
  ConsumerState<DeliveryRequestsScreen> createState() =>
      _DeliveryRequestsScreenState();
}

class _DeliveryRequestsScreenState
    extends ConsumerState<DeliveryRequestsScreen> {
  late Future<List<dynamic>> requests;
  String? busyId;
  String? error;
  @override
  void initState() {
    super.initState();
    requests = _load();
  }

  Future<List<dynamic>> _load() async =>
      (await ref.read(apiClientProvider).get('/agent/delivery-requests')
              as Map<String, dynamic>)['requests']
          as List<dynamic>;
  void _refresh() => setState(() => requests = _load());
  String _label(String en, String hi, String kn) =>
      switch (Localizations.localeOf(context).languageCode) {
        'hi' => hi,
        'kn' => kn,
        _ => en,
      };
  Future<void> _act(String id, String action) async {
    setState(() {
      busyId = id;
      error = null;
    });
    try {
      await ref
          .read(apiClientProvider)
          .post('/agent/delivery-requests/$id/$action', body: const {});
      _refresh();
    } catch (e) {
      if (mounted) {
        setState(() => error = e.toString());
        _refresh();
      }
    } finally {
      if (mounted) {
        setState(() => busyId = null);
      }
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<List<dynamic>>(
    future: requests,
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
          await requests;
        },
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            if (error != null)
              Text(
                error!,
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            if (rows.isEmpty)
              Padding(
                padding: const EdgeInsets.all(24),
                child: Text(
                  _label(
                    'No delivery requests available',
                    'कोई डिलीवरी अनुरोध उपलब्ध नहीं',
                    'ಯಾವುದೇ ವಿತರಣೆ ವಿನಂತಿಗಳು ಲಭ್ಯವಿಲ್ಲ',
                  ),
                ),
              ),
            for (final raw in rows)
              Builder(
                builder: (context) {
                  final request = raw as Map<String, dynamic>;
                  final id = request['id'] as String;
                  final destination =
                      request['destination'] as Map<String, dynamic>;
                  final deadline = DateTime.tryParse(
                    '${request['accept_expires_at']}',
                  )?.toLocal();
                  return Card(
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        crossAxisAlignment: CrossAxisAlignment.start,
                        children: [
                          Text(
                            '${request['order_number']}',
                            style: Theme.of(context).textTheme.titleMedium,
                          ),
                          const SizedBox(height: 8),
                          Text(
                            '${_label('Pickup', 'पिकअप', 'ಪಿಕಪ್')}: ${request['vendor_name']} · ${request['pickup_address']}',
                          ),
                          Text(
                            '${_label('Destination', 'गंतव्य', 'ಗಮ್ಯಸ್ಥಾನ')}: ${destination['house_building']}, ${destination['street']}, ${destination['locality']}, ${destination['city']} ${destination['pincode']}',
                          ),
                          Text(
                            '${_label('Road distance', 'सड़क दूरी', 'ರಸ್ತೆ ದೂರ')}: ${((request['distance_metres'] as num) / 1000).toStringAsFixed(1)} km',
                          ),
                          Text(
                            request['estimated_earning_paise'] == null
                                ? _label(
                                    'Earning estimate unavailable',
                                    'अनुमानित कमाई उपलब्ध नहीं',
                                    'ಅಂದಾಜು ಗಳಿಕೆ ಲಭ್ಯವಿಲ್ಲ',
                                  )
                                : '${_label('Estimated earnings', 'अनुमानित कमाई', 'ಅಂದಾಜು ಗಳಿಕೆ')}: ₹${((request['estimated_earning_paise'] as num) / 100).toStringAsFixed(2)}',
                          ),
                          if (deadline != null)
                            Text(
                              '${_label('Accept by', 'स्वीकार करने की समय सीमा', 'ಸ್ವೀಕರಿಸುವ ಕೊನೆಯ ಸಮಯ')}: $deadline',
                            ),
                          const SizedBox(height: 12),
                          Wrap(
                            spacing: 8,
                            children: [
                              FilledButton(
                                onPressed: busyId != null
                                    ? null
                                    : () {
                                        announceLabel(
                                          ref,
                                          _label(
                                            'Accept',
                                            'स्वीकार करें',
                                            'ಸ್ವೀಕರಿಸಿ',
                                          ),
                                        );
                                        _act(id, 'accept');
                                      },
                                child: Text(
                                  _label('Accept', 'स्वीकार करें', 'ಸ್ವೀಕರಿಸಿ'),
                                ),
                              ),
                              OutlinedButton(
                                onPressed: busyId != null
                                    ? null
                                    : () {
                                        announceLabel(
                                          ref,
                                          _label(
                                            'Decline',
                                            'अस्वीकार करें',
                                            'ನಿರಾಕರಿಸಿ',
                                          ),
                                        );
                                        _act(id, 'decline');
                                      },
                                child: Text(
                                  _label(
                                    'Decline',
                                    'अस्वीकार करें',
                                    'ನಿರಾಕರಿಸಿ',
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ],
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
