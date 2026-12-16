import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';

class VendorWeatherScreen extends ConsumerStatefulWidget {
  const VendorWeatherScreen({super.key});
  @override
  ConsumerState<VendorWeatherScreen> createState() =>
      _VendorWeatherScreenState();
}

class _VendorWeatherScreenState extends ConsumerState<VendorWeatherScreen> {
  late Future<Map<String, dynamic>> weather;
  late Future<List<Map<String, dynamic>>> forecasts;
  @override
  void initState() {
    super.initState();
    weather = _load();
    forecasts = _loadForecasts();
    // The current-weather error path does not build the forecast FutureBuilder,
    // so pre-empt an unhandled-error report for a forecast that fails first.
    forecasts.ignore();
  }

  Future<Map<String, dynamic>> _load() async =>
      (await ref.read(apiClientProvider).get('/weather/current')
              as Map<String, dynamic>)['weather']
          as Map<String, dynamic>;
  Future<List<Map<String, dynamic>>> _loadForecasts() async {
    final api = ref.read(apiClientProvider);
    final values = await Future.wait([
      api.get('/weather/hourly'),
      api.get('/weather/daily'),
    ]);
    return values.cast<Map<String, dynamic>>();
  }

  void _refresh() => setState(() {
    weather = _load();
    forecasts = _loadForecasts();
    // The current-weather error path does not build the forecast FutureBuilder,
    // so pre-empt an unhandled-error report for a forecast that fails first.
    forecasts.ignore();
  });
  String _label(String en, String hi, String kn) =>
      switch (Localizations.localeOf(context).languageCode) {
        'hi' => hi,
        'kn' => kn,
        _ => en,
      };
  @override
  Widget build(BuildContext context) => FutureBuilder<Map<String, dynamic>>(
    future: weather,
    builder: (context, snapshot) {
      if (snapshot.connectionState != ConnectionState.done) {
        return const AppLoadingView();
      }
      if (snapshot.hasError) {
        return AppErrorView(
          message: _label(
            'Weather is unavailable. Check your shop location or try again.',
            'मौसम उपलब्ध नहीं है। दुकान का स्थान जाँचें या पुनः प्रयास करें।',
            'ಹವಾಮಾನ ಲಭ್ಯವಿಲ್ಲ. ಅಂಗಡಿಯ ಸ್ಥಳವನ್ನು ಪರಿಶೀಲಿಸಿ ಅಥವಾ ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ.',
          ),
          onRetry: _refresh,
        );
      }
      final data = snapshot.data!;
      final observed = DateTime.tryParse('${data['observed_at']}')?.toLocal();
      final stale = data['stale'] == true;
      return RefreshIndicator(
        onRefresh: () async {
          _refresh();
          await weather;
        },
        child: ListView(
          padding: const EdgeInsets.all(16),
          children: [
            Text(
              _label('Current weather', 'वर्तमान मौसम', 'ಪ್ರಸ್ತುತ ಹವಾಮಾನ'),
              style: Theme.of(context).textTheme.titleLarge,
            ),
            const SizedBox(height: 12),
            if (stale)
              Chip(
                label: Text(
                  _label(
                    'Stale data — provider unavailable',
                    'पुराना डेटा — प्रदाता उपलब्ध नहीं',
                    'ಹಳೆಯ ಮಾಹಿತಿ — ಸೇವೆ ಲಭ್ಯವಿಲ್ಲ',
                  ),
                ),
              ),
            Card(
              child: InkWell(
                onTap: () => announceLabel(
                  ref,
                  '${_label('Current weather', 'वर्तमान मौसम', 'ಪ್ರಸ್ತುತ ಹವಾಮಾನ')}, '
                  '${data['temperature_c']} °C, ${data['description']}, '
                  '${_label('Humidity', 'नमी', 'ಆರ್ದ್ರತೆ')} ${data['humidity_percent']}%, '
                  '${_label('Wind', 'हवा', 'ಗಾಳಿ')} ${data['wind_metres_per_second']} m/s',
                ),
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: [
                      Text(
                        '${data['temperature_c']} °C',
                        style: Theme.of(context).textTheme.headlineMedium,
                      ),
                      Text('${data['description']}'),
                      const SizedBox(height: 12),
                      Text(
                        '${_label('Humidity', 'नमी', 'ಆರ್ದ್ರತೆ')}: ${data['humidity_percent']}%',
                      ),
                      Text(
                        '${_label('Wind', 'हवा', 'ಗಾಳಿ')}: ${data['wind_metres_per_second']} m/s',
                      ),
                      if (data['rain_mm_last_hour'] != null)
                        Text(
                          '${_label('Rain, last hour', 'बारिश, पिछला घंटा', 'ಮಳೆ, ಕಳೆದ ಗಂಟೆ')}: ${data['rain_mm_last_hour']} mm',
                        ),
                    ],
                  ),
                ),
              ),
            ),
            const SizedBox(height: 8),
            Text(
              '${_label('Observed', 'अवलोकित', 'ಗಮನಿಸಿದ ಸಮಯ')}: ${observed?.toString() ?? ''} · OpenWeather',
              style: Theme.of(context).textTheme.bodySmall,
            ),
            const SizedBox(height: 8),
            FutureBuilder<List<Map<String, dynamic>>>(
              future: forecasts,
              builder: (context, forecastSnapshot) {
                if (forecastSnapshot.connectionState != ConnectionState.done) {
                  return const LinearProgressIndicator();
                }
                if (forecastSnapshot.hasError) {
                  return Text(
                    _label(
                      'Forecast unavailable for this account.',
                      'इस खाते के लिए पूर्वानुमान उपलब्ध नहीं है।',
                      'ಈ ಖಾತೆಗೆ ಮುನ್ಸೂಚನೆ ಲಭ್ಯವಿಲ್ಲ.',
                    ),
                  );
                }
                final hourly =
                    (forecastSnapshot.data![0]['forecast'] as List<dynamic>)
                        .cast<Map<String, dynamic>>();
                final daily =
                    (forecastSnapshot.data![1]['forecast'] as List<dynamic>)
                        .cast<Map<String, dynamic>>();
                return Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      _label('Next hours', 'अगले घंटे', 'ಮುಂದಿನ ಗಂಟೆಗಳು'),
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                    for (final point in hourly.take(6))
                      ListTile(
                        dense: true,
                        title: Text(
                          '${DateTime.tryParse('${point['at']}')?.toLocal().hour ?? ''}:00 · ${point['temperature_c']} °C',
                        ),
                        subtitle: Text(
                          '${point['description']} · ${((point['rain_probability'] as num) * 100).round()}% ${_label('rain', 'बारिश', 'ಮಳೆ')}',
                        ),
                        onTap: () => announceLabel(
                          ref,
                          '${DateTime.tryParse('${point['at']}')?.toLocal().hour ?? ''}:00, '
                          '${point['temperature_c']} °C, ${point['description']}, '
                          '${((point['rain_probability'] as num) * 100).round()}% ${_label('rain', 'बारिश', 'ಮಳೆ')}',
                        ),
                      ),
                    Text(
                      _label('Next 7 days', 'अगले 7 दिन', 'ಮುಂದಿನ 7 ದಿನಗಳು'),
                      style: Theme.of(context).textTheme.titleMedium,
                    ),
                    for (final point in daily)
                      ListTile(
                        dense: true,
                        title: Text(
                          '${DateTime.tryParse('${point['at']}')?.toLocal().toString().split(' ').first ?? ''} · ${point['temperature_c']} °C',
                        ),
                        subtitle: Text(
                          '${point['description']} · ${((point['rain_probability'] as num) * 100).round()}% ${_label('rain', 'बारिश', 'ಮಳೆ')}',
                        ),
                        onTap: () => announceLabel(
                          ref,
                          '${DateTime.tryParse('${point['at']}')?.toLocal().toString().split(' ').first ?? ''}, '
                          '${point['temperature_c']} °C, ${point['description']}, '
                          '${((point['rain_probability'] as num) * 100).round()}% ${_label('rain', 'बारिश', 'ಮಳೆ')}',
                        ),
                      ),
                    if (forecastSnapshot.data!.any((v) => v['stale'] == true))
                      Text(
                        _label(
                          'Forecast is from the last successful update.',
                          'पूर्वानुमान पिछली सफल जानकारी से है।',
                          'ಮುನ್ಸೂಚನೆ ಹಿಂದಿನ ಯಶಸ್ವಿ ನವೀಕರಣದಿಂದ ಬಂದಿದೆ.',
                        ),
                      ),
                  ],
                );
              },
            ),
          ],
        ),
      );
    },
  );
}
