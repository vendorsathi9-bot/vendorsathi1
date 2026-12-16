import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/localization/locale_controller.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class LanguageSelectionScreen extends ConsumerStatefulWidget {
  const LanguageSelectionScreen({super.key});

  @override
  ConsumerState<LanguageSelectionScreen> createState() =>
      _LanguageSelectionScreenState();
}

class _LanguageSelectionScreenState
    extends ConsumerState<LanguageSelectionScreen> {
  late Locale _selected;

  @override
  void initState() {
    super.initState();
    _selected = ref.read(appLocaleProvider);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    return Scaffold(
      body: SafeArea(
        child: Center(
          child: SingleChildScrollView(
            padding: const EdgeInsets.all(24),
            child: Column(
              mainAxisSize: MainAxisSize.min,
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: <Widget>[
                Icon(
                  Icons.language,
                  size: 56,
                  color: Theme.of(context).colorScheme.primary,
                ),
                const SizedBox(height: 20),
                Text(
                  l10n.chooseLanguage,
                  style: Theme.of(context).textTheme.headlineSmall,
                  textAlign: TextAlign.center,
                ),
                const SizedBox(height: 8),
                Text(l10n.chooseLanguageBody, textAlign: TextAlign.center),
                const SizedBox(height: 24),
                RadioGroup<Locale>(
                  groupValue: _selected,
                  onChanged: (value) {
                    if (value == null) return;
                    setState(() => _selected = value);
                    ref
                        .read(tapToReadControllerProvider.notifier)
                        .speakSupportedLabel(_languageName(value, l10n));
                  },
                  child: Column(
                    children: <Widget>[
                      for (final locale in supportedAppLocales)
                        RadioListTile<Locale>(
                          key: Key('language-option-${locale.languageCode}'),
                          value: locale,
                          title: Text(_languageName(locale, l10n)),
                        ),
                    ],
                  ),
                ),
                const SizedBox(height: 16),
                FilledButton(
                  key: const Key('language-continue'),
                  onPressed: () async {
                    await ref
                        .read(localeControllerProvider.notifier)
                        .select(_selected);
                    if (!mounted) return;
                    ref
                        .read(tapToReadControllerProvider.notifier)
                        .onLocaleChanged(_selected);
                  },
                  child: Text(l10n.continueLabel),
                ),
              ],
            ),
          ),
        ),
      ),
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
