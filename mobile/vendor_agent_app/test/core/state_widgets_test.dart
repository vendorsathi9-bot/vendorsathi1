import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  testWidgets('error view exposes a retry action and empty view is honest', (
    tester,
  ) async {
    var retries = 0;
    await tester.pumpWidget(
      const MaterialApp(
        supportedLocales: AppLocalizations.supportedLocales,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        locale: Locale('en'),
        home: SizedBox.shrink(),
      ),
    );

    await tester.pumpWidget(
      MaterialApp(
        supportedLocales: AppLocalizations.supportedLocales,
        localizationsDelegates: AppLocalizations.localizationsDelegates,
        locale: const Locale('en'),
        home: Scaffold(
          body: Column(
            children: <Widget>[
              AppErrorView(
                message: 'No internet connection. Check your connection and try again.',
                onRetry: () => retries++,
              ),
              const NotImplementedView(),
            ],
          ),
        ),
      ),
    );
    await tester.pumpAndSettle();

    expect(
      find.text('No internet connection. Check your connection and try again.'),
      findsOneWidget,
    );
    expect(find.text('Not implemented yet'), findsOneWidget);
    expect(
      find.text(
        'This section is not available in this slice. No data is shown.',
      ),
      findsOneWidget,
    );

    await tester.tap(find.byKey(const Key('retry-button')));
    expect(retries, 1);
  });
}
