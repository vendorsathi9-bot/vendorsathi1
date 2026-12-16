import 'dart:async';

import 'package:vendor_agent_app/core/accessibility/read_aloud_service.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/localization/locale_controller.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class SettingsScreen extends ConsumerWidget {
  const SettingsScreen({super.key, this.includeSignOut = true, this.header});

  final bool includeSignOut;
  final Widget? header;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final locale = ref.watch(appLocaleProvider);
    final tapToRead = ref.watch(tapToReadControllerProvider);
    final hasSpeechAdapter = ref.watch(readAloudServiceProvider).isAvailable;

    return ListView(
      padding: const EdgeInsets.all(16),
      children: <Widget>[
        if (header != null) ...<Widget>[header!, const SizedBox(height: 16)],
        ListTile(
          title: Text(l10n.languageSection),
          subtitle: Text(_languageName(locale, l10n)),
        ),
        RadioGroup<Locale>(
          groupValue: locale,
          onChanged: (value) {
            if (value == null) return;
            announceLabel(ref, _languageName(value, l10n));
            unawaited(
              ref.read(localeControllerProvider.notifier).select(value).then((
                _,
              ) {
                ref
                    .read(tapToReadControllerProvider.notifier)
                    .onLocaleChanged(value);
              }),
            );
          },
          child: Column(
            children: <Widget>[
              for (final option in supportedAppLocales)
                RadioListTile<Locale>(
                  key: Key('settings-language-${option.languageCode}'),
                  value: option,
                  title: Text(_languageName(option, l10n)),
                ),
            ],
          ),
        ),
        const Divider(),
        SwitchListTile(
          key: const Key('tap-to-read-switch'),
          title: Text(l10n.tapToReadLabel),
          subtitle: Text(l10n.tapToReadSubtitle),
          value: tapToRead.enabled,
          onChanged: (value) async {
            await ref
                .read(tapToReadControllerProvider.notifier)
                .setEnabled(value);
            if (value) announceLabel(ref, l10n.tapToReadLabel);
          },
        ),
        if (tapToRead.enabled) ...<Widget>[
          if (!hasSpeechAdapter)
            Padding(
              padding: const EdgeInsets.symmetric(horizontal: 16),
              child: Text(
                l10n.tapToReadUnavailable,
                key: const Key('tap-to-read-unavailable'),
                style: TextStyle(color: Theme.of(context).colorScheme.error),
              ),
            ),
          ListTile(
            title: Text(l10n.stopReading),
            trailing: OutlinedButton(
              key: const Key('tap-to-read-stop'),
              onPressed: () =>
                  ref.read(tapToReadControllerProvider.notifier).stop(),
              child: Text(l10n.stopReading),
            ),
          ),
          Padding(
            padding: const EdgeInsets.symmetric(horizontal: 16),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(l10n.speechRate),
                Slider(
                  key: const Key('tap-to-read-rate'),
                  min: 0.5,
                  max: 2.0,
                  divisions: 3,
                  value: tapToRead.rate,
                  onChanged: (value) {
                    ref
                        .read(tapToReadControllerProvider.notifier)
                        .setRate(value);
                  },
                  onChangeEnd: (value) => announceLabel(
                    ref,
                    '${l10n.speechRate} ${value.toStringAsFixed(1)}',
                  ),
                ),
                Row(
                  mainAxisAlignment: MainAxisAlignment.spaceBetween,
                  children: <Widget>[
                    Text(l10n.slow),
                    Text(l10n.normal),
                    Text(l10n.fast),
                  ],
                ),
              ],
            ),
          ),
        ],
        if (includeSignOut) ...<Widget>[
          const Divider(),
          FilledButton.tonal(
            key: const Key('sign-out-button'),
            onPressed: () {
              announceLabel(ref, l10n.signOut);
              ref.read(authControllerProvider.notifier).signOut();
            },
            child: Text(l10n.signOut),
          ),
        ],
      ],
    );
  }

  String _languageName(Locale locale, AppLocalizations l10n) {
    return switch (locale.languageCode) {
      'kn' => l10n.languageKannada,
      'hi' => l10n.languageHindi,
      _ => l10n.languageEnglish,
    };
  }
}
