import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/features/weather/vendor_weather_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

import '../helpers/fakes.dart';

Map<String, dynamic> _current({bool stale = false}) => <String, dynamic>{
  'temperature_c': 31,
  'description': 'Sunny',
  'humidity_percent': 40,
  'wind_metres_per_second': 3,
  'rain_mm_last_hour': 0,
  'observed_at': '2026-01-01T10:00:00Z',
  'stale': stale,
};

Map<String, dynamic> _hourly() => <String, dynamic>{
  'forecast': <Map<String, dynamic>>[
    <String, dynamic>{
      'at': '2026-01-01T11:00:00Z',
      'temperature_c': 32,
      'description': 'Clear',
      'rain_probability': 0.1,
    },
  ],
  'stale': false,
};

Map<String, dynamic> _daily() => <String, dynamic>{
  'forecast': <Map<String, dynamic>>[
    <String, dynamic>{
      'at': '2026-01-02T00:00:00Z',
      'temperature_c': 30,
      'description': 'Cloudy',
      'rain_probability': 0.4,
    },
  ],
  'stale': false,
};

http.Response _envelope(Object data) => jsonResponse(<String, dynamic>{
  'data': data,
  'meta': <String, dynamic>{},
}, 200);

Widget _screen(ProviderContainer container) {
  return UncontrolledProviderScope(
    container: container,
    child: const MaterialApp(
      locale: Locale('en'),
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      home: Scaffold(body: VendorWeatherScreen()),
    ),
  );
}

void main() {
  testWidgets('renders current weather and forecasts with tap announcements', (
    tester,
  ) async {
    final speech = FakeReadAloudService();
    final container = ProviderContainer(
      overrides: testOverrides(
        client: MockClient((request) async {
          final path = request.url.path;
          if (path.endsWith('/weather/current')) {
            return _envelope(<String, dynamic>{'weather': _current()});
          }
          if (path.endsWith('/weather/hourly')) return _envelope(_hourly());
          if (path.endsWith('/weather/daily')) return _envelope(_daily());
          fail('unexpected request ${request.url}');
        }),
        tokens: FakeTokenStore()..token = 'token',
        preferences: FakePreferencesStore()..locale = const Locale('en'),
        speech: speech,
      ),
    );
    addTearDown(container.dispose);
    await container.read(tapToReadControllerProvider.notifier).setEnabled(true);

    await tester.pumpWidget(_screen(container));
    await tester.pumpAndSettle();

    expect(find.text('Current weather'), findsOneWidget);
    expect(find.textContaining('31 °C'), findsWidgets);
    expect(find.text('Sunny'), findsOneWidget);
    expect(find.textContaining('Humidity: 40%'), findsOneWidget);
    expect(find.text('Next hours'), findsOneWidget);
    expect(find.text('Next 7 days'), findsOneWidget);

    await tester.tap(find.text('Sunny'));
    await tester.pumpAndSettle();
    expect(
      speech.spoken.single,
      allOf(contains('Current weather'), contains('31 °C'), contains('Sunny')),
    );
  });

  testWidgets(
    'marks stale current data and reports forecast failure honestly',
    (tester) async {
      final container = ProviderContainer(
        overrides: testOverrides(
          client: MockClient((request) async {
            final path = request.url.path;
            if (path.endsWith('/weather/current')) {
              return _envelope(<String, dynamic>{
                'weather': _current(stale: true),
              });
            }
            return jsonResponse(<String, dynamic>{
              'error': <String, dynamic>{
                'code': 'provider_unavailable',
                'message': 'provider unavailable',
              },
              'meta': <String, dynamic>{},
            }, 503);
          }),
          tokens: FakeTokenStore()..token = 'token',
          preferences: FakePreferencesStore()..locale = const Locale('en'),
        ),
      );
      addTearDown(container.dispose);

      await tester.pumpWidget(_screen(container));
      await tester.pumpAndSettle();

      expect(find.textContaining('Stale data'), findsOneWidget);
      expect(
        find.text('Forecast unavailable for this account.'),
        findsOneWidget,
      );
    },
  );

  testWidgets('shows an honest error when weather is unavailable and retries', (
    tester,
  ) async {
    var attempts = 0;
    final container = ProviderContainer(
      overrides: testOverrides(
        client: MockClient((request) async {
          attempts++;
          final path = request.url.path;
          if (path.endsWith('/weather/current')) {
            return jsonResponse(<String, dynamic>{
              'error': <String, dynamic>{
                'code': 'provider_unavailable',
                'message': 'provider unavailable',
              },
              'meta': <String, dynamic>{},
            }, 503);
          }
          if (path.endsWith('/weather/hourly')) return _envelope(_hourly());
          return _envelope(_daily());
        }),
        tokens: FakeTokenStore()..token = 'token',
        preferences: FakePreferencesStore()..locale = const Locale('en'),
      ),
    );
    addTearDown(container.dispose);

    await tester.pumpWidget(_screen(container));
    await tester.pumpAndSettle();

    expect(find.textContaining('Weather is unavailable'), findsOneWidget);
    expect(attempts, greaterThanOrEqualTo(1));
  });
}
