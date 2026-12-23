import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/role_mode/role_mode_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/catalogue/vendor_products_screen.dart';
import 'package:vendor_agent_app/features/orders/vendor_orders_screen.dart';
import 'package:vendor_agent_app/features/shared/role_shell.dart';
import 'package:vendor_agent_app/features/udhaar/udhaar_screen.dart';
import 'package:vendor_agent_app/features/vendor/vendor_dashboard_screen.dart';
import 'package:vendor_agent_app/features/vendor/vendor_more_screen.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_settings_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class VendorShell extends ConsumerStatefulWidget {
  const VendorShell({super.key});

  @override
  ConsumerState<VendorShell> createState() => _VendorShellState();
}

class _VendorShellState extends ConsumerState<VendorShell> {
  int _index = 0;

  void _select(int index) {
    setState(() => _index = index);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final user = ref.watch(authControllerProvider).user;
    if (user == null) {
      return const Scaffold(body: AppLoadingView());
    }

    return RoleShell(
      key: const ValueKey(RoleMode.vendor),
      mode: RoleMode.vendor,
      availableModes: user.availableModes,
      selectedIndex: _index,
      onSelected: _select,
      tabs: <RoleTab>[
        RoleTab(
          Icons.dashboard_outlined,
          l10n.dashboardTab,
          VendorDashboardScreen(
            onOpenOrders: () => _select(1),
            onOpenProducts: () => _select(2),
            onOpenUdhaar: () => Navigator.of(context).push(
              MaterialPageRoute<void>(
                builder: (_) => Scaffold(
                  appBar: AppBar(
                    title: Text(AppLocalizations.of(context)!.customersTab),
                  ),
                  body: const SafeArea(child: UdhaarScreen()),
                ),
              ),
            ),
          ),
          selectedIcon: Icons.dashboard,
        ),
        RoleTab(
          Icons.receipt_long_outlined,
          l10n.ordersTab,
          const VendorOrdersScreen(),
          selectedIcon: Icons.receipt_long,
        ),
        RoleTab(
          Icons.inventory_2_outlined,
          l10n.productsTab,
          const VendorProductsScreen(),
          selectedIcon: Icons.inventory_2,
        ),
        RoleTab(
          Icons.more_horiz,
          l10n.moreTab,
          const VendorMoreScreen(),
          selectedIcon: Icons.more_horiz,
        ),
        RoleTab(
          Icons.person_outline,
          l10n.profileTab,
          const VendorProfileSettingsScreen(),
          selectedIcon: Icons.person,
        ),
      ],
    );
  }
}
