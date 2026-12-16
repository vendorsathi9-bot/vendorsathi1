import 'package:customer_app/core/accessibility/read_aloud_service.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/features/settings/settings_screen.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

void main() {
  testWidgets('Tap-to-Read is off by default and speaks only after opt-in', (
    tester,
  ) async {
    final preferences = FakePreferencesStore();
    final speech = FakeReadAloudService();
    final container = ProviderContainer(
      overrides: testOverrides(
        client: MockClient((request) async {
          fail('No API calls expected from the settings screen');
        }),
        tokens: FakeTokenStore(),
        preferences: preferences,
        speech: speech,
      ),
    );
    addTearDown(container.dispose);

    await container.read(tapToReadControllerProvider.notifier).initialize();
    expect(container.read(tapToReadControllerProvider).enabled, isFalse);
    expect(speech.spoken, isEmpty);

    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          locale: Locale('en'),
          home: Scaffold(body: SettingsScreen()),
        ),
      ),
    );
    await tester.pumpAndSettle();

    final switchWidget = tester.widget<SwitchListTile>(
      find.byKey(const Key('tap-to-read-switch')),
    );
    expect(switchWidget.value, isFalse);

    // While disabled, taps must never cause speech.
    container
        .read(tapToReadControllerProvider.notifier)
        .speakSupportedLabel('Home');
    expect(speech.spoken, isEmpty);

    await tester.tap(find.byKey(const Key('tap-to-read-switch')));
    await tester.pumpAndSettle();

    expect(container.read(tapToReadControllerProvider).enabled, isTrue);
    expect(preferences.tapToReadEnabled, isTrue);

    container
        .read(tapToReadControllerProvider.notifier)
        .speakSupportedLabel('Home');
    await tester.pumpAndSettle();
    // Enabling the toggle announces the feature label, then the tap is spoken.
    expect(speech.spoken, <String>['Tap-to-Read', 'Home']);

    // Sensitive values are never passed to speech, even if a caller asks.
    container
        .read(tapToReadControllerProvider.notifier)
        .speakSupportedLabel('password token secret', sensitive: true);
    expect(speech.spoken, <String>['Tap-to-Read', 'Home']);
  });

  testWidgets('stop and speech-rate controls persist without blocking taps', (
    tester,
  ) async {
    final preferences = FakePreferencesStore()..tapToReadEnabled = true;
    final speech = FakeReadAloudService(available: false);
    final container = ProviderContainer(
      overrides: testOverrides(
        client: MockClient((request) async {
          fail('No API calls expected from the settings screen');
        }),
        tokens: FakeTokenStore(),
        preferences: preferences,
        speech: speech,
      ),
    );
    addTearDown(container.dispose);

    await container.read(tapToReadControllerProvider.notifier).initialize();
    expect(container.read(tapToReadControllerProvider).enabled, isTrue);
    expect(container.read(readAloudServiceProvider).isAvailable, isFalse);
    await tester.pumpWidget(
      UncontrolledProviderScope(
        container: container,
        child: const MaterialApp(
          supportedLocales: AppLocalizations.supportedLocales,
          localizationsDelegates: AppLocalizations.localizationsDelegates,
          locale: Locale('en'),
          home: Scaffold(body: SettingsScreen()),
        ),
      ),
    );
    await tester.pumpAndSettle();

    // The settings list builds lazily, so scroll the accessibility section into
    // view before asserting on its controls.
    await tester.scrollUntilVisible(
      find.byKey(const Key('tap-to-read-unavailable')),
      300,
      scrollable: find.byType(Scrollable).first,
    );
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('tap-to-read-unavailable')), findsOneWidget);
    expect(find.byKey(const Key('tap-to-read-stop')), findsOneWidget);
    expect(find.byKey(const Key('tap-to-read-rate')), findsOneWidget);

    await tester.tap(find.byKey(const Key('tap-to-read-stop')));
    await tester.pumpAndSettle();
    expect(speech.stopCalls, 1);

    await container.read(tapToReadControllerProvider.notifier).setRate(1.5);
    await tester.pumpAndSettle();
    expect(preferences.speechRate, 1.5);
    expect(container.read(tapToReadControllerProvider).rate, 1.5);

    await tester.tap(find.byKey(const Key('tap-to-read-switch')));
    await tester.pumpAndSettle();
    expect(container.read(tapToReadControllerProvider).enabled, isFalse);
    expect(preferences.tapToReadEnabled, isFalse);
  });

  test('speech language follows the selected UI language', () async {
    final speech = FakeReadAloudService();
    final container = ProviderContainer(
      overrides: testOverrides(
        client: MockClient((request) async {
          fail('No API calls expected from the controller');
        }),
        tokens: FakeTokenStore(),
        preferences: FakePreferencesStore()..locale = const Locale('en'),
        speech: speech,
      ),
    );
    addTearDown(container.dispose);

    await container.read(tapToReadControllerProvider.notifier).initialize();
    expect(speech.initializedLocale, const Locale('en'));

    container
        .read(tapToReadControllerProvider.notifier)
        .onLocaleChanged(const Locale('kn'));
    await Future<void>.delayed(Duration.zero);
    expect(speech.initializedLocale, const Locale('kn'));
  });
}
