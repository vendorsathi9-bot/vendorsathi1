import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/auth/providers.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';

class CustomerWeatherScreen extends ConsumerStatefulWidget {
  const CustomerWeatherScreen({super.key});
  @override
  ConsumerState<CustomerWeatherScreen> createState() =>
      _CustomerWeatherScreenState();
}

class _CustomerWeatherScreenState extends ConsumerState<CustomerWeatherScreen> {
  late Future<Map<String, dynamic>> current;
  late Future<List<Map<String, dynamic>>> forecasts;
  @override
  void initState() {
    super.initState();
    _refreshInitial();
  }

  void _refreshInitial() {
    current = _get('/customer/weather/current');
    forecasts = Future.wait([
      _get('/customer/weather/hourly'),
      _get('/customer/weather/daily'),
    ]);
    // The current-weather error path does not build the forecast FutureBuilder,
    // so pre-empt an unhandled-error report for a forecast that fails first.
    forecasts.ignore();
  }

  Future<Map<String, dynamic>> _get(String path) async =>
      await ref.read(apiClientProvider).get(path) as Map<String, dynamic>;
  void _refresh() => setState(_refreshInitial);
  String _label(String en, String hi, String kn) =>
      switch (Localizations.localeOf(context).languageCode) {
        'hi' => hi,
        'kn' => kn,
        _ => en,
      };

  /// Safely format a date/time string from the API response.
  String _formatTime(String? apiValue) {
    if (apiValue == null || apiValue.isEmpty) return ':00';
    try {
      final dt = DateTime.tryParse(apiValue);
      if (dt == null) return ':00';
      return '${dt.hour}:00';
    } catch (_) {
      return ':00';
    }
  }

  /// Safely format a date string (YYYY-MM-DD) from the API response.
  String _formatDate(String? apiValue) {
    if (apiValue == null || apiValue.isEmpty) return '';
    try {
      final dt = DateTime.tryParse(apiValue);
      if (dt == null) return '';
      return '${dt.year}-${dt.month.toString().padLeft(2, '0')}-${dt.day}';
    } catch (_) {
      return '';
    }
  }

  @override
  Widget build(BuildContext context) => Scaffold(
    appBar: AppBar(title: Text(_label('Weather', 'मौसम', 'ಹವಾಮಾನ'))),
    body: FutureBuilder<Map<String, dynamic>>(
      future: current,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const AppLoadingView();
        }
        if (snapshot.hasError) {
          return AppErrorView(
            message: _label(
              'Weather is unavailable. Save a serviceable address or try again.',
              'मौसम उपलब्ध नहीं है। सेवा योग्य पता सहेजें या फिर प्रयास करें।',
              'ಹವಾಮಾನ ಲಭ್ಯವಿಲ್ಲ. ಸೇವೆ ಲಭ್ಯವಿರುವ ವಿಳಾಸ ಉಳಿಸಿ ಅಥವಾ ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ.',
            ),
            onRetry: _refresh,
          );
        }
        final data = snapshot.data!;
        final weather = data['weather'] as Map<String, dynamic>;
        return RefreshIndicator(
          onRefresh: () async {
            _refresh();
            await current;
          },
          child: ListView(
            padding: const EdgeInsets.all(16),
            children: [
              Text(
                '${_label('Weather for pincode', 'पिनकोड का मौसम', 'ಪಿನ್‌ಕೋಡ್ ಹವಾಮಾನ')} ${data['location_pincode']}',
                style: Theme.of(context).textTheme.titleLarge,
              ),
              if (weather['stale'] == true)
                Text(
                  _label(
                    'Last known conditions',
                    'पिछली उपलब्ध स्थिति',
                    'ಕೊನೆಯ ಲಭ್ಯ ಸ್ಥಿತಿ',
                  ),
                ),
              Card(
                child: InkWell(
                  onTap: () => announceLabel(
                    ref,
                    '${weather['temperature_c']} °C, ${weather['description']}, '
                    '${_label('Humidity', 'नमी', 'ಆರ್ದ್ರತೆ')} ${weather['humidity_percent']}%, '
                    '${_label('Wind', 'हवा', 'ಗಾಳಿ')} ${weather['wind_metres_per_second']} m/s',
                  ),
                  child: Padding(
                    padding: const EdgeInsets.all(16),
                    child: Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        Text(
                          '${weather['temperature_c']} °C',
                          style: Theme.of(context).textTheme.headlineMedium,
                        ),
                        Text('${weather['description']}'),
                        Text(
                          '${_label('Humidity', 'नमी', 'ಆರ್ದ್ರತೆ')}: ${weather['humidity_percent']}%',
                        ),
                        Text(
                          '${_label('Wind', 'हवा', 'ಗಾಳಿ')}: ${weather['wind_metres_per_second']} m/s',
                        ),
                        if (weather['rain_mm_last_hour'] != null)
                          Text(
                            '${_label('Rain', 'बारिश', 'ಮಳೆ')}: ${weather['rain_mm_last_hour']} mm',
                          ),
                      ],
                    ),
                  ),
                ),
              ),
              FutureBuilder<List<Map<String, dynamic>>>(
                future: forecasts,
                builder: (context, forecast) {
                  if (forecast.connectionState != ConnectionState.done) {
                    return const LinearProgressIndicator();
                  }
                  if (forecast.hasError) {
                    return Text(
                      _label(
                        'Forecast unavailable for this account.',
                        'इस खाते के लिए पूर्वानुमान उपलब्ध नहीं है।',
                        'ಈ ಖಾತೆಗೆ ಮುನ್ಸೂಚನೆ ಲಭ್ಯವಿಲ್ಲ.',
                      ),
                    );
                  }
                  final hourly =
                      (forecast.data![0]['forecast'] as List<dynamic>)
                          .cast<Map<String, dynamic>>();
                  final daily = (forecast.data![1]['forecast'] as List<dynamic>)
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
                          title: Text(
                            '${_formatTime(point['at'])} · ${point['temperature_c']} °C',
                          ),
                          subtitle: Text('${point['description']}'),
                          onTap: () => announceLabel(
                            ref,
                            '${_formatTime(point['at'])} '
                            '${point['temperature_c']} °C, ${point['description']}',
                          ),
                        ),
                      Text(
                        _label('Next 7 days', 'अगले 7 दिन', 'ಮುಂದಿನ 7 ದಿನಗಳು'),
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      for (final point in daily)
                        ListTile(
                          title: Text(
                            '${_formatDate(point['at'])} · ${point['temperature_c']} °C',
                          ),
                          subtitle: Text('${point['description']}'),
                          onTap: () => announceLabel(
                            ref,
                            '${_formatDate(point['at'])} '
                            '${point['temperature_c']} °C, ${point['description']}',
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
    ),
  );
}
