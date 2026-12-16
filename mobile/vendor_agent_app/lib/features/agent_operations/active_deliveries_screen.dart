import 'dart:async';

import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';

class ActiveDeliveriesScreen extends ConsumerStatefulWidget {
  const ActiveDeliveriesScreen({super.key});
  @override
  ConsumerState<ActiveDeliveriesScreen> createState() =>
      _ActiveDeliveriesScreenState();
}

class _ActiveDeliveriesScreenState extends ConsumerState<ActiveDeliveriesScreen>
    with WidgetsBindingObserver {
  static const location = MethodChannel('vendorsaathi/foreground_location');
  Future<List<dynamic>>? deliveries;
  Timer? locationTimer;
  String? busyId;
  String? error;
  bool foreground = true;
  String _label(String en, String hi, String kn) =>
      switch (Localizations.localeOf(context).languageCode) {
        'hi' => hi,
        'kn' => kn,
        _ => en,
      };

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addObserver(this);
    _refresh();
    locationTimer = Timer.periodic(
      const Duration(seconds: 30),
      (_) => _sendLocation(),
    );
  }

  @override
  void dispose() {
    locationTimer?.cancel();
    WidgetsBinding.instance.removeObserver(this);
    super.dispose();
  }

  @override
  void didChangeAppLifecycleState(AppLifecycleState state) {
    foreground = state == AppLifecycleState.resumed;
  }

  void _refresh() => setState(() {
    deliveries = _load();
  });
  Future<List<dynamic>> _load() async =>
      (await ref.read(apiClientProvider).get('/agent/deliveries')
              as Map<String, dynamic>)['deliveries']
          as List<dynamic>;

  Future<void> _sendLocation() async {
    if (!mounted || !foreground || deliveries == null) return;
    final rows = await deliveries!;
    final active = rows.where((raw) {
      final status = (raw as Map<String, dynamic>)['status'];
      return status == 'assigned' || status == 'picked_up';
    }).toList();
    if (active.isEmpty) return;
    try {
      final point = await location.invokeMapMethod<String, dynamic>(
        'getCurrentLocation',
      );
      if (point == null || !mounted) return;
      for (final raw in active) {
        final item = raw as Map<String, dynamic>;
        await ref
            .read(apiClientProvider)
            .put(
              '/agent/location',
              body: {
                'delivery_id': item['id'],
                'latitude': point['lat'],
                'longitude': point['lon'],
                'accuracy_meters': point['accuracy_meters'],
                'recorded_at': DateTime.now().toUtc().toIso8601String(),
              },
            );
      }
    } on PlatformException catch (e) {
      if (mounted) {
        setState(
          () => error =
              e.message ??
              _label(
                'Location unavailable',
                'स्थान उपलब्ध नहीं',
                'ಸ್ಥಳ ಲಭ್ಯವಿಲ್ಲ',
              ),
        );
      }
    } catch (_) {
      /* Retry on the next foreground tick. */
    }
  }

  Future<void> _act(String id, String action) async {
    String reason = '';
    if (action == 'failed') {
      final controller = TextEditingController();
      final value = await showDialog<String>(
        context: context,
        builder: (context) => AlertDialog(
          title: Text(
            _label(
              'Why did delivery fail?',
              'डिलीवरी क्यों विफल हुई?',
              'ವಿತರಣೆ ಏಕೆ ವಿಫಲವಾಯಿತು?',
            ),
          ),
          content: TextField(
            controller: controller,
            maxLength: 500,
            decoration: InputDecoration(
              labelText: _label('Reason', 'कारण', 'ಕಾರಣ'),
            ),
          ),
          actions: [
            TextButton(
              onPressed: () => Navigator.pop(context),
              child: Text(_label('Cancel', 'रद्द करें', 'ರದ್ದುಮಾಡಿ')),
            ),
            FilledButton(
              onPressed: () => Navigator.pop(context, controller.text.trim()),
              child: Text(
                _label(
                  'Mark failed',
                  'विफल चिह्नित करें',
                  'ವಿಫಲ ಎಂದು ಗುರುತಿಸಿ',
                ),
              ),
            ),
          ],
        ),
      );
      controller.dispose();
      if (value == null || value.length < 3) return;
      reason = value;
    }
    setState(() {
      busyId = id;
      error = null;
    });
    try {
      await ref
          .read(apiClientProvider)
          .post('/agent/deliveries/$id/$action', body: {'reason': reason});
      _refresh();
    } catch (e) {
      if (mounted) setState(() => error = e.toString());
    } finally {
      if (mounted) setState(() => busyId = null);
    }
  }

  @override
  Widget build(BuildContext context) => FutureBuilder<List<dynamic>>(
    future: deliveries,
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
      final rows = snapshot.data!.cast<Map<String, dynamic>>();
      return RefreshIndicator(
        onRefresh: () async {
          _refresh();
          await deliveries;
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
                padding: EdgeInsets.all(24),
                child: Text(
                  _label(
                    'No deliveries yet',
                    'अभी कोई डिलीवरी नहीं',
                    'ಇನ್ನೂ ವಿತರಣೆಗಳಿಲ್ಲ',
                  ),
                ),
              ),
            for (final item in rows)
              Card(
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '${item['order_number']} · ${item['status']}',
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      Text('${item['vendor_name']}'),
                      Text(
                        '${(item['destination'] as Map<String, dynamic>)['street']}, ${(item['destination'] as Map<String, dynamic>)['locality']}',
                      ),
                      Text(
                        '${_label('Earning', 'कमाई', 'ಗಳಿಕೆ')} ₹${((item['earning_paise'] as num) / 100).toStringAsFixed(2)}',
                      ),
                      Wrap(
                        spacing: 8,
                        children: [
                          if (item['status'] == 'assigned') ...[
                            FilledButton(
                              onPressed: busyId == null
                                  ? () {
                                      announceLabel(
                                        ref,
                                        _label(
                                          'Picked up',
                                          'उठा लिया',
                                          'ತೆಗೆದುಕೊಂಡೆ',
                                        ),
                                      );
                                      _act(item['id'] as String, 'picked-up');
                                    }
                                  : null,
                              child: Text(
                                _label('Picked up', 'उठा लिया', 'ತೆಗೆದುಕೊಂಡೆ'),
                              ),
                            ),
                            OutlinedButton(
                              onPressed: busyId == null
                                  ? () {
                                      announceLabel(
                                        ref,
                                        _label(
                                          'Return to pool',
                                          'अन्य एजेंटों को दें',
                                          'ಇತರ ಏಜೆಂಟರಿಗೆ ಹಿಂತಿರುಗಿಸಿ',
                                        ),
                                      );
                                      _act(item['id'] as String, 'cancel');
                                    }
                                  : null,
                              child: Text(
                                _label(
                                  'Return to pool',
                                  'अन्य एजेंटों को दें',
                                  'ಇತರ ಏಜೆಂಟರಿಗೆ ಹಿಂತಿರುಗಿಸಿ',
                                ),
                              ),
                            ),
                          ],
                          if (item['status'] == 'picked_up') ...[
                            FilledButton(
                              onPressed: busyId == null
                                  ? () {
                                      announceLabel(
                                        ref,
                                        _label(
                                          'Delivered',
                                          'पहुंचा दिया',
                                          'ತಲುಪಿಸಲಾಗಿದೆ',
                                        ),
                                      );
                                      _act(item['id'] as String, 'delivered');
                                    }
                                  : null,
                              child: Text(
                                _label(
                                  'Delivered',
                                  'पहुंचा दिया',
                                  'ತಲುಪಿಸಲಾಗಿದೆ',
                                ),
                              ),
                            ),
                            OutlinedButton(
                              onPressed: busyId == null
                                  ? () {
                                      announceLabel(
                                        ref,
                                        _label(
                                          'Returned to vendor · Failed',
                                          'विक्रेता को लौटाया · विफल',
                                          'ಮಾರಾಟಗಾರರಿಗೆ ಹಿಂತಿರುಗಿಸಲಾಗಿದೆ · ವಿಫಲ',
                                        ),
                                      );
                                      _act(item['id'] as String, 'failed');
                                    }
                                  : null,
                              child: Text(
                                _label(
                                  'Returned to vendor · Failed',
                                  'विक्रेता को लौटाया · विफल',
                                  'ಮಾರಾಟಗಾರರಿಗೆ ಹಿಂತಿರುಗಿಸಲಾಗಿದೆ · ವಿಫಲ',
                                ),
                              ),
                            ),
                          ],
                          if (item['status'] == 'delivered' &&
                              item['payment_method'] == 'cash')
                            OutlinedButton(
                              onPressed: busyId == null
                                  ? () {
                                      announceLabel(
                                        ref,
                                        _label(
                                          'Record cash handover',
                                          'नकद सौंपना दर्ज करें',
                                          'ನಗದು ಹಸ್ತಾಂತರ ದಾಖಲಿಸಿ',
                                        ),
                                      );
                                      _act(
                                        item['id'] as String,
                                        'cash-handover',
                                      );
                                    }
                                  : null,
                              child: Text(
                                _label(
                                  'Record cash handover',
                                  'नकद सौंपना दर्ज करें',
                                  'ನಗದು ಹಸ್ತಾಂತರ ದಾಖಲಿಸಿ',
                                ),
                              ),
                            ),
                        ],
                      ),
                    ],
                  ),
                ),
              ),
          ],
        ),
      );
    },
  );
}
