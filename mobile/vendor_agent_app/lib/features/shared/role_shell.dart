import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/role_mode/role_mode_controller.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class RoleTab {
  const RoleTab(this.icon, this.label, this.child, {this.selectedIcon});

  final IconData icon;
  final IconData? selectedIcon;
  final String label;
  final Widget child;
}

/// One navigation container shared by both role modes. The owning shell keeps
/// the selected index so screens can request a sibling tab (for example the
/// dashboard's "View orders" action).
class RoleShell extends ConsumerWidget {
  const RoleShell({
    super.key,
    required this.mode,
    required this.availableModes,
    required this.tabs,
    required this.selectedIndex,
    required this.onSelected,
  });

  final RoleMode mode;
  final List<RoleMode> availableModes;
  final List<RoleTab> tabs;
  final int selectedIndex;
  final ValueChanged<int> onSelected;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    final current = tabs[selectedIndex];

    return Scaffold(
      appBar: AppBar(
        title: Text(current.label),
        actions: <Widget>[
          if (availableModes.length > 1)
            PopupMenuButton<RoleMode>(
              key: const Key('mode-switcher'),
              tooltip: l10n.switchMode,
              icon: const Icon(Icons.swap_horiz),
              onSelected: (mode) {
                ref.read(roleModeControllerProvider.notifier).choose(mode);
                ref
                    .read(tapToReadControllerProvider.notifier)
                    .speakSupportedLabel(
                      mode == RoleMode.vendor
                          ? l10n.vendorMode
                          : l10n.agentMode,
                    );
              },
              itemBuilder: (context) => <PopupMenuEntry<RoleMode>>[
                PopupMenuItem<RoleMode>(
                  key: const Key('mode-vendor'),
                  value: RoleMode.vendor,
                  child: Text(l10n.vendorMode),
                ),
                PopupMenuItem<RoleMode>(
                  key: const Key('mode-agent'),
                  value: RoleMode.agent,
                  child: Text(l10n.agentMode),
                ),
              ],
            ),
        ],
      ),
      body: SafeArea(top: false, child: current.child),
      bottomNavigationBar: NavigationBar(
        selectedIndex: selectedIndex,
        onDestinationSelected: (index) {
          onSelected(index);
          ref
              .read(tapToReadControllerProvider.notifier)
              .speakSupportedLabel(tabs[index].label);
        },
        destinations: <NavigationDestination>[
          for (final tab in tabs)
            NavigationDestination(
              icon: Icon(tab.icon),
              selectedIcon: tab.selectedIcon == null
                  ? null
                  : Icon(tab.selectedIcon),
              label: tab.label,
            ),
        ],
      ),
    );
  }
}
