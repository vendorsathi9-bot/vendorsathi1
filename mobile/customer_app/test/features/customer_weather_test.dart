import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/features/weather/customer_weather_screen.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

Map<String, dynamic> _weather({bool stale = false}) => <String, dynamic>{
  'temperature_c': 28,
  'description': 'Breezy',
  'humidity_percent': 55,
  'wind_metres_per_second': 4,
  'rain_mm_last_hour': 0,
  'stale': stale,
};

Map<String, dynamic> _hourly() => <String, dynamic>{
  'forecast': <Map<String, dynamic>>[
    <String, dynamic>{
      'at': '2026-01-01T11:00:00Z',
      'temperature_c': 29,
      'description': 'Clear',
      'rain_probability': 0.2,
    },
  ],
  'stale': false,
};

Map<String, dynamic> _daily() => <String, dynamic>{
  'forecast': <Map<String, dynamic>>[
    <String, dynamic>{
      'at': '2026-01-02T00:00:00Z',
      'temperature_c': 27,
      'description': 'Cloudy',
      'rain_probability': 0.5,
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
      home: CustomerWeatherScreen(),
    ),
  );
}

void main() {
  testWidgets('renders pincode weather and forecasts with tap announcements', (
    tester,
  ) async {
    final speech = FakeReadAloudService();
    final container = ProviderContainer(
      overrides: testOverrides(
        client: MockClient((request) async {
          final path = request.url.path;
          if (path.endsWith('/customer/weather/current')) {
            return _envelope(<String, dynamic>{
              'location_pincode': '560001',
              'weather': _weather(),
            });
          }
          if (path.endsWith('/customer/weather/hourly')) {
            return _envelope(_hourly());
          }
          if (path.endsWith('/customer/weather/daily')) {
            return _envelope(_daily());
          }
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

    expect(find.text('Weather for pincode 560001'), findsOneWidget);
    expect(find.text('Breezy'), findsOneWidget);
    expect(find.textContaining('28 °C'), findsWidgets);
    expect(find.text('Next hours'), findsOneWidget);
    expect(find.text('Next 7 days'), findsOneWidget);

    await tester.tap(find.text('Breezy'));
    await tester.pumpAndSettle();
    expect(
      speech.spoken.single,
      allOf(contains('28 °C'), contains('Breezy'), contains('Humidity')),
    );
  });

  testWidgets('marks last-known conditions and reports forecast failure', (
    tester,
  ) async {
    final container = ProviderContainer(
      overrides: testOverrides(
        client: MockClient((request) async {
          final path = request.url.path;
          if (path.endsWith('/customer/weather/current')) {
            return _envelope(<String, dynamic>{
              'location_pincode': '560001',
              'weather': _weather(stale: true),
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

    expect(find.text('Last known conditions'), findsOneWidget);
    expect(find.text('Forecast unavailable for this account.'), findsOneWidget);
  });

  testWidgets('shows an honest error when weather is unavailable', (
    tester,
  ) async {
    final container = ProviderContainer(
      overrides: testOverrides(
        client: MockClient((request) async {
          final path = request.url.path;
          if (path.endsWith('/customer/weather/current')) {
            return jsonResponse(<String, dynamic>{
              'error': <String, dynamic>{
                'code': 'provider_unavailable',
                'message': 'provider unavailable',
              },
              'meta': <String, dynamic>{},
            }, 503);
          }
          if (path.endsWith('/customer/weather/hourly')) {
            return _envelope(_hourly());
          }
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
  });
}
