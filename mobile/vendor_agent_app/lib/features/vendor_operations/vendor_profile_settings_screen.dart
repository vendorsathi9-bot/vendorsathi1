import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/settings/settings_screen.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_controller.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_shop_profile_form.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Dedicated shop profile and app settings destination for the vendor shell.
class VendorProfileSettingsScreen extends ConsumerStatefulWidget {
  const VendorProfileSettingsScreen({super.key});

  @override
  ConsumerState<VendorProfileSettingsScreen> createState() =>
      _VendorProfileSettingsScreenState();
}

class _VendorProfileSettingsScreenState
    extends ConsumerState<VendorProfileSettingsScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(vendorProfileControllerProvider.notifier).load();
    });
  }

  Widget _feedback(AppLocalizations l10n, VendorProfileState state) {
    switch (state.operationPhase) {
      case VendorOperationPhase.updating:
        return const SizedBox(
          width: 18,
          height: 18,
          child: CircularProgressIndicator(strokeWidth: 2),
        );
      case VendorOperationPhase.failed:
        final error = state.operationError;
        final message = error?.kind == ApiFailureKind.forbidden
            ? l10n.vendorOperationForbidden
            : error?.localizedMessageWithRequestId(l10n) ?? l10n.serverError;
        return Semantics(
          liveRegion: true,
          child: Text(
            message,
            key: const Key('vendor-profile-settings-error'),
            style: TextStyle(color: Theme.of(context).colorScheme.error),
          ),
        );
      case VendorOperationPhase.success:
        return Semantics(
          liveRegion: true,
          child: Text(
            l10n.shopProfileSaved,
            key: const Key('vendor-profile-settings-success'),
          ),
        );
      case VendorOperationPhase.idle:
        return const SizedBox.shrink();
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(vendorProfileControllerProvider);
    final notifier = ref.read(vendorProfileControllerProvider.notifier);

    if (state.isLoading) {
      return AppLoadingView(message: l10n.loadingVendorProfile);
    }
    if (state.phase == VendorProfilePhase.loadFailed || state.profile == null) {
      return AppErrorView(
        message:
            state.loadError?.localizedMessageWithRequestId(l10n) ??
            l10n.serverError,
        onRetry: notifier.load,
      );
    }

    return SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.stretch,
        children: <Widget>[
          Semantics(
            header: true,
            child: Text(
              l10n.settingsTitle,
              style: Theme.of(context).textTheme.headlineSmall,
            ),
          ),
          const SizedBox(height: 16),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(16),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.stretch,
                children: <Widget>[
                  const VendorShopProfileForm(),
                  const SizedBox(height: 8),
                  _feedback(l10n, state),
                ],
              ),
            ),
          ),
          const SizedBox(height: 12),
          Card(
            child: ListTile(
              key: const Key('vendor-app-settings-link'),
              leading: const Icon(Icons.language_outlined),
              title: Text(l10n.languageSection),
              subtitle: Text(l10n.accessibilitySection),
              trailing: const Icon(Icons.chevron_right),
              onTap: () {
                announceLabel(ref, l10n.languageSection);
                Navigator.of(context).push<void>(
                  MaterialPageRoute<void>(
                    builder: (_) => const Scaffold(body: SettingsScreen()),
                  ),
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}
