import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/theme/app_theme.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/widgets/app_components.dart';
import 'package:vendor_agent_app/features/assistant/screens/voice_assistant_screen.dart';
import 'package:vendor_agent_app/features/onboarding/vendor_application_screen.dart';
import 'package:vendor_agent_app/features/orders/vendor_cash_handovers_screen.dart';
import 'package:vendor_agent_app/features/reports/vendor_reports_screen.dart';
import 'package:vendor_agent_app/features/reviews/vendor_reviews_screen.dart';
import 'package:vendor_agent_app/features/settings/settings_screen.dart';
import 'package:vendor_agent_app/features/udhaar/udhaar_screen.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_operating_status_screen.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_settings_screen.dart';
import 'package:vendor_agent_app/features/weather/vendor_weather_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class VendorMoreScreen extends ConsumerWidget {
  const VendorMoreScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    return ListView(
      padding: const EdgeInsets.fromLTRB(
        AppSpacing.x4,
        AppSpacing.x4,
        AppSpacing.x4,
        AppSpacing.x8,
      ),
      children: <Widget>[
        AppSectionHeader(title: l10n.businessProfile),
        const SizedBox(height: AppSpacing.x2),
        _MoreGroup(
          items: <_MoreItem>[
            _MoreItem(
              icon: Icons.storefront_outlined,
              title: l10n.businessProfile,
              onTap: () => _open(
                context,
                ref,
                l10n.businessProfile,
                const VendorProfileSettingsScreen(),
                wrap: false,
              ),
            ),
            _MoreItem(
              icon: Icons.power_settings_new_outlined,
              title: l10n.businessAvailability,
              onTap: () => _open(
                context,
                ref,
                l10n.businessAvailability,
                const VendorOperatingStatusScreen(),
              ),
            ),
            _MoreItem(
              icon: Icons.delivery_dining_outlined,
              title: l10n.deliveryPickupSettings,
              onTap: () => _open(
                context,
                ref,
                l10n.businessAvailability,
                const VendorOperatingStatusScreen(),
              ),
            ),
            _MoreItem(
              icon: Icons.assignment_outlined,
              title: l10n.applicationTab,
              onTap: () => _open(
                context,
                ref,
                l10n.applicationTab,
                const VendorApplicationScreen(),
              ),
            ),
          ],
        ),
        const SizedBox(height: AppSpacing.x5),
        AppSectionHeader(title: l10n.reportsTab),
        const SizedBox(height: AppSpacing.x2),
        _MoreGroup(
          items: <_MoreItem>[
            _MoreItem(
              icon: Icons.bar_chart_outlined,
              title: l10n.vendorReportsTitle,
              onTap: () => _open(
                context,
                ref,
                l10n.vendorReportsTitle,
                const VendorReportsScreen(),
              ),
            ),
            _MoreItem(
              icon: Icons.payments_outlined,
              title: l10n.vendorCashHandoversTitle,
              onTap: () => _open(
                context,
                ref,
                l10n.vendorCashHandoversTitle,
                const VendorCashHandoversScreen(),
              ),
            ),
            _MoreItem(
              icon: Icons.people_outline,
              title: l10n.customersTab,
              onTap: () =>
                  _open(context, ref, l10n.customersTab, const UdhaarScreen()),
            ),
            _MoreItem(
              icon: Icons.star_outline,
              title: l10n.vendorReviewsTitle,
              onTap: () => _open(
                context,
                ref,
                l10n.vendorReviewsTitle,
                const VendorReviewsScreen(),
              ),
            ),
          ],
        ),
        const SizedBox(height: AppSpacing.x5),
        AppSectionHeader(title: l10n.helpSupport),
        const SizedBox(height: AppSpacing.x2),
        _MoreGroup(
          items: <_MoreItem>[
            _MoreItem(
              icon: Icons.cloud_outlined,
              title: l10n.vendorWeatherTitle,
              onTap: () => _open(
                context,
                ref,
                l10n.vendorWeatherTitle,
                const VendorWeatherScreen(),
              ),
            ),
            _MoreItem(
              icon: Icons.mic_outlined,
              title: l10n.vendorVoiceAssistantTitle,
              onTap: () => _open(
                context,
                ref,
                l10n.vendorVoiceAssistantTitle,
                const VoiceAssistantScreen(),
                wrap: false,
              ),
            ),
            _MoreItem(
              icon: Icons.settings_outlined,
              title: l10n.profileSettingsTab,
              onTap: () => _open(
                context,
                ref,
                l10n.profileSettingsTab,
                const SettingsScreen(),
              ),
            ),
          ],
        ),
      ],
    );
  }

  void _open(
    BuildContext context,
    WidgetRef ref,
    String label,
    Widget screen, {
    bool wrap = true,
  }) {
    announceLabel(ref, label);
    final route = wrap
        ? Scaffold(
            appBar: AppBar(title: Text(label)),
            body: SafeArea(child: screen),
          )
        : screen;
    Navigator.of(context).push(MaterialPageRoute<void>(builder: (_) => route));
  }
}

class _MoreItem {
  const _MoreItem({
    required this.icon,
    required this.title,
    required this.onTap,
  });

  final IconData icon;
  final String title;
  final VoidCallback onTap;
}

class _MoreGroup extends StatelessWidget {
  const _MoreGroup({required this.items});

  final List<_MoreItem> items;

  @override
  Widget build(BuildContext context) {
    return AppSurfaceCard(
      padding: EdgeInsets.zero,
      child: Column(
        children: <Widget>[
          for (var i = 0; i < items.length; i++) ...<Widget>[
            ListTile(
              leading: Icon(
                items[i].icon,
                color: VendorColors.primaryActionDeep,
              ),
              title: Text(items[i].title),
              trailing: const Icon(Icons.chevron_right),
              onTap: items[i].onTap,
            ),
            if (i != items.length - 1) const Divider(height: 1),
          ],
        ],
      ),
    );
  }
}
