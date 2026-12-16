import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/features/cart/cart_controller.dart';
import 'package:customer_app/features/cart/cart_screen.dart';
import 'package:customer_app/features/discovery/explore_screen.dart';
import 'package:customer_app/features/home/customer_home_screen.dart';
import 'package:customer_app/features/orders/orders_screen.dart';
import 'package:customer_app/features/settings/settings_screen.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class HomeShell extends ConsumerStatefulWidget {
  const HomeShell({super.key});

  @override
  ConsumerState<HomeShell> createState() => _HomeShellState();
}

class _HomeShellState extends ConsumerState<HomeShell> {
  int _index = 0;

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final cartCount = ref
        .watch(localCartControllerProvider)
        .items
        .fold<int>(0, (sum, item) => sum + item.quantity);

    final tabs = <_Tab>[
      _Tab(
        Icons.home_outlined,
        Icons.home,
        l10n.homeTab,
        CustomerHomeScreen(onOpenSearch: () => setState(() => _index = 1)),
      ),
      _Tab(
        Icons.search_outlined,
        Icons.search,
        l10n.exploreTab,
        const ExploreScreen(),
      ),
      _Tab(
        Icons.receipt_long_outlined,
        Icons.receipt_long,
        l10n.ordersTab,
        const OrdersScreen(),
      ),
      _Tab(
        Icons.person_outline,
        Icons.person,
        l10n.profileTab,
        const SettingsScreen(),
      ),
    ];
    final current = tabs[_index];

    return Scaffold(
      appBar: AppBar(
        title: Row(
          children: <Widget>[
            if (_index == 0) ...<Widget>[
              Container(
                width: 32,
                height: 32,
                decoration: BoxDecoration(
                  color: CustomerColors.primaryDeep,
                  borderRadius: BorderRadius.circular(AppRadius.thumbnail),
                ),
                child: const Icon(
                  Icons.storefront,
                  size: 20,
                  color: CustomerColors.white,
                ),
              ),
              const SizedBox(width: AppSpacing.x2),
            ],
            Flexible(child: Text(_index == 0 ? l10n.appName : current.label)),
          ],
        ),
        actions: <Widget>[
          AppIconAction(
            icon: Icons.shopping_cart_outlined,
            label: l10n.cartActionLabel,
            badgeCount: cartCount,
            onPressed: () {
              Navigator.of(context).push(
                MaterialPageRoute<void>(builder: (_) => const CartScreen()),
              );
            },
          ),
          const SizedBox(width: AppSpacing.x1),
        ],
      ),
      body: SafeArea(top: false, child: current.child),
      bottomNavigationBar: NavigationBar(
        selectedIndex: _index,
        onDestinationSelected: (index) {
          setState(() => _index = index);
          ref
              .read(tapToReadControllerProvider.notifier)
              .speakSupportedLabel(tabs[index].label);
        },
        destinations: <NavigationDestination>[
          for (final tab in tabs)
            NavigationDestination(
              icon: Icon(tab.icon),
              selectedIcon: Icon(tab.selectedIcon),
              label: tab.label,
            ),
        ],
      ),
    );
  }
}

final class _Tab {
  const _Tab(this.icon, this.selectedIcon, this.label, this.child);

  final IconData icon;
  final IconData selectedIcon;
  final String label;
  final Widget child;
}
