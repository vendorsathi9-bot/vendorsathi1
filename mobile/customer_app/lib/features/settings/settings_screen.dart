import 'dart:async';

import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/read_aloud_service.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/auth/providers.dart';
import 'package:customer_app/core/localization/locale_controller.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/features/customer_profile/address_screen.dart';
import 'package:customer_app/features/udhaar/customer_udhaar_screen.dart';
import 'package:customer_app/features/weather/customer_weather_screen.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class SettingsScreen extends ConsumerWidget {
  const SettingsScreen({super.key, this.includeSignOut = true});

  final bool includeSignOut;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final locale = ref.watch(appLocaleProvider);
    final tapToRead = ref.watch(tapToReadControllerProvider);
    final hasSpeechAdapter = ref.watch(readAloudServiceProvider).isAvailable;
    final authUser = ref.watch(authControllerProvider).user;

    return ListView(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.x4,
        AppSpacing.x4,
        AppSpacing.x4,
        AppSpacing.x8,
      ),
      children: <Widget>[
        _ProfileCard(
          name: authUser?.name ?? l10n.profileNameLabel,
          email: authUser?.email ?? '',
          onEdit: () => _editName(context, ref, l10n, authUser?.name ?? ''),
        ),
        const SizedBox(height: AppSpacing.x5),
        AppSectionHeader(title: l10n.settingsPreferencesSection),
        const SizedBox(height: AppSpacing.x2),
        AppSurfaceCard(
          padding: EdgeInsets.zero,
          child: Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.x4,
              AppSpacing.x3,
              AppSpacing.x4,
              AppSpacing.x3,
            ),
            child: Wrap(
              spacing: AppSpacing.x2,
              runSpacing: AppSpacing.x2,
              children: <Widget>[
                for (final option in supportedAppLocales)
                  ChoiceChip(
                    key: Key('settings-language-${option.languageCode}'),
                    label: ConstrainedBox(
                      constraints: const BoxConstraints(maxWidth: 120),
                      child: Text(_languageName(option, l10n)),
                    ),
                    selected: locale.languageCode == option.languageCode,
                    onSelected: (selected) {
                      if (!selected) return;
                      announceLabel(ref, _languageName(option, l10n));
                      unawaited(
                        ref
                            .read(localeControllerProvider.notifier)
                            .select(option)
                            .then((_) {
                              ref
                                  .read(tapToReadControllerProvider.notifier)
                                  .onLocaleChanged(option);
                            }),
                      );
                    },
                  ),
              ],
            ),
          ),
        ),
        const SizedBox(height: AppSpacing.x5),
        AppSectionHeader(title: l10n.settingsAccountSection),
        const SizedBox(height: AppSpacing.x2),
        AppSurfaceCard(
          padding: EdgeInsets.zero,
          child: Column(
            children: <Widget>[
              _SettingsTile(
                icon: Icons.location_on_outlined,
                title: l10n.addressTitle,
                onTap: () {
                  announceLabel(ref, l10n.addressTitle);
                  Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => const AddressScreen(),
                    ),
                  );
                },
              ),
              const Divider(height: 1),
              _SettingsTile(
                icon: Icons.account_balance_wallet_outlined,
                title: l10n.udhaarBalance,
                onTap: () {
                  announceLabel(ref, l10n.udhaarBalance);
                  Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => const CustomerUdhaarScreen(),
                    ),
                  );
                },
              ),
              const Divider(height: 1),
              _SettingsTile(
                icon: Icons.cloud_outlined,
                title: l10n.weatherTitle,
                onTap: () {
                  announceLabel(ref, l10n.weatherTitle);
                  Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => const CustomerWeatherScreen(),
                    ),
                  );
                },
              ),
            ],
          ),
        ),
        const SizedBox(height: AppSpacing.x5),
        AppSectionHeader(title: l10n.profileAccessibilitySection),
        const SizedBox(height: AppSpacing.x2),
        AppSurfaceCard(
          padding: EdgeInsets.zero,
          child: Column(
            children: <Widget>[
              SwitchListTile(
                key: const Key('tap-to-read-switch'),
                secondary: const Icon(Icons.volume_up_outlined),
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
                const Divider(height: 1),
                if (!hasSpeechAdapter)
                  Padding(
                    padding: const EdgeInsets.fromLTRB(
                      AppSpacing.x4,
                      AppSpacing.x3,
                      AppSpacing.x4,
                      AppSpacing.x1,
                    ),
                    child: Row(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: <Widget>[
                        const Icon(
                          Icons.info_outline,
                          size: 18,
                          color: CustomerColors.warning,
                        ),
                        const SizedBox(width: AppSpacing.x2),
                        Expanded(
                          child: Text(
                            l10n.tapToReadUnavailable,
                            key: const Key('tap-to-read-unavailable'),
                            style: Theme.of(context).textTheme.bodySmall
                                ?.copyWith(color: CustomerColors.warning),
                          ),
                        ),
                      ],
                    ),
                  ),
                ListTile(
                  leading: const Icon(Icons.stop_circle_outlined),
                  title: Text(l10n.stopReading),
                  trailing: OutlinedButton(
                    key: const Key('tap-to-read-stop'),
                    onPressed: () =>
                        ref.read(tapToReadControllerProvider.notifier).stop(),
                    child: Text(l10n.stopReading),
                  ),
                ),
                Padding(
                  padding: const EdgeInsets.fromLTRB(
                    AppSpacing.x4,
                    AppSpacing.x1,
                    AppSpacing.x4,
                    AppSpacing.x4,
                  ),
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        l10n.speechRate,
                        style: Theme.of(context).textTheme.labelMedium,
                      ),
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
            ],
          ),
        ),
        const SizedBox(height: AppSpacing.x5),
        AppSectionHeader(title: l10n.settingsHelpSupport),
        const SizedBox(height: AppSpacing.x2),
        AppSurfaceCard(
          padding: EdgeInsets.zero,
          child: _SettingsTile(
            icon: Icons.support_agent_outlined,
            title: l10n.settingsHelpSupport,
            subtitle: l10n.settingsHelpSupportBody,
            onTap: () {
              announceLabel(ref, l10n.settingsHelpSupport);
              showDialog<void>(
                context: context,
                builder: (dialogContext) => AlertDialog(
                  title: Text(l10n.settingsHelpSupport),
                  content: Text(l10n.settingsHelpSupportBody),
                  actions: <Widget>[
                    TextButton(
                      onPressed: () => Navigator.of(dialogContext).pop(),
                      child: Text(l10n.profileCancel),
                    ),
                  ],
                ),
              );
            },
          ),
        ),
        if (includeSignOut) ...<Widget>[
          const SizedBox(height: AppSpacing.x6),
          OutlinedButton.icon(
            key: const Key('sign-out-button'),
            onPressed: () {
              announceLabel(ref, l10n.signOut);
              _confirmSignOut(context, ref, l10n);
            },
            icon: const Icon(Icons.logout),
            label: Text(l10n.signOut),
            style: OutlinedButton.styleFrom(
              foregroundColor: CustomerColors.errorStrong,
              side: const BorderSide(color: CustomerColors.errorStrong),
            ),
          ),
        ],
      ],
    );
  }

  Future<void> _confirmSignOut(
    BuildContext context,
    WidgetRef ref,
    AppLocalizations l10n,
  ) async {
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.settingsSignOutConfirmTitle),
        content: Text(l10n.settingsSignOutConfirmBody),
        actions: <Widget>[
          TextButton(
            onPressed: () => Navigator.of(dialogContext).pop(false),
            child: Text(l10n.profileCancel),
          ),
          FilledButton(
            style: FilledButton.styleFrom(
              backgroundColor: CustomerColors.errorStrong,
            ),
            onPressed: () => Navigator.of(dialogContext).pop(true),
            child: Text(l10n.signOut),
          ),
        ],
      ),
    );
    if (confirmed == true) {
      await ref.read(authControllerProvider.notifier).signOut();
    }
  }

  Future<void> _editName(
    BuildContext context,
    WidgetRef ref,
    AppLocalizations l10n,
    String currentName,
  ) async {
    var name = currentName;
    String? validationError;
    await showDialog<void>(
      context: context,
      builder: (dialogContext) => StatefulBuilder(
        builder: (dialogContext, setDialogState) => AlertDialog(
          title: Text(l10n.profileEditButton),
          content: TextFormField(
            initialValue: name,
            onChanged: (value) => name = value,
            autofocus: true,
            maxLength: 160,
            decoration: InputDecoration(
              labelText: l10n.profileNameLabel,
              errorText: validationError,
            ),
          ),
          actions: <Widget>[
            TextButton(
              onPressed: () => Navigator.of(dialogContext).pop(),
              child: Text(l10n.profileCancel),
            ),
            FilledButton(
              onPressed: () async {
                final trimmedName = name.trim();
                if (trimmedName.isEmpty) {
                  setDialogState(
                    () => validationError = l10n.profileNameRequired,
                  );
                  return;
                }
                try {
                  await ref
                      .read(apiClientProvider)
                      .put('/customer/profile', body: {'name': trimmedName});
                  await ref
                      .read(authControllerProvider.notifier)
                      .refreshProfile();
                  if (dialogContext.mounted) {
                    Navigator.of(dialogContext).pop();
                  }
                  if (context.mounted) {
                    ScaffoldMessenger.of(
                      context,
                    ).showSnackBar(SnackBar(content: Text(l10n.profileSaved)));
                  }
                } catch (_) {
                  if (dialogContext.mounted) {
                    setDialogState(() => validationError = l10n.serverError);
                  }
                }
              },
              child: Text(l10n.profileSave),
            ),
          ],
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

class _ProfileCard extends StatelessWidget {
  const _ProfileCard({
    required this.name,
    required this.email,
    required this.onEdit,
  });

  final String name;
  final String email;
  final VoidCallback onEdit;

  @override
  Widget build(BuildContext context) {
    final trimmedName = name.trim();
    final initial = trimmedName.isEmpty ? '?' : trimmedName.substring(0, 1);
    return AppSurfaceCard(
      semanticLabel: name,
      child: Row(
        children: <Widget>[
          Container(
            width: 56,
            height: 56,
            alignment: Alignment.center,
            decoration: const BoxDecoration(
              color: CustomerColors.primarySoft,
              shape: BoxShape.circle,
            ),
            child: Text(
              initial.toUpperCase(),
              style: Theme.of(context).textTheme.titleLarge?.copyWith(
                color: CustomerColors.primaryDeep,
                fontWeight: FontWeight.w700,
              ),
            ),
          ),
          const SizedBox(width: AppSpacing.x3),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                ConstrainedBox(
                  constraints: const BoxConstraints(maxWidth: 140),
                  child: Text(
                    trimmedName,
                    maxLines: 1,
                    overflow: TextOverflow.ellipsis,
                    style: Theme.of(context).textTheme.titleMedium?.copyWith(
                      color: CustomerColors.charcoal,
                      fontWeight: FontWeight.w600,
                    ),
                  ),
                ),
                if (email.isNotEmpty) ...<Widget>[
                  const SizedBox(height: AppSpacing.x1),
                  ConstrainedBox(
                    constraints: const BoxConstraints(maxWidth: 140),
                    child: Text(
                      email,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.bodySmall
                          ?.copyWith(color: CustomerColors.muted),
                    ),
                  ),
                ],
              ],
            ),
          ),
          IconButton(
            onPressed: onEdit,
            tooltip: AppLocalizations.of(context)!.profileEditButton,
            icon: const Icon(Icons.edit_outlined),
          ),
        ],
      ),
    );
  }
}

class _SettingsTile extends StatelessWidget {
  const _SettingsTile({
    required this.icon,
    required this.title,
    this.subtitle,
    required this.onTap,
  });

  final IconData icon;
  final String title;
  final String? subtitle;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return ListTile(
      leading: Icon(icon),
      title: ConstrainedBox(
        constraints: const BoxConstraints(maxWidth: 200),
        child: Text(title),
      ),
      subtitle: subtitle != null
          ? ConstrainedBox(
              constraints: const BoxConstraints(maxWidth: 200),
              child: Text(
                subtitle!,
                maxLines: 2,
                overflow: TextOverflow.ellipsis,
              ),
            )
          : null,
      trailing: const Icon(Icons.chevron_right),
      onTap: onTap,
    );
  }
}
