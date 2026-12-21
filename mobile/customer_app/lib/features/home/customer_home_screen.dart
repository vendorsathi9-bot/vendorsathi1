import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/auth/providers.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/features/customer_profile/address_screen.dart';
import 'package:customer_app/features/customer_profile/customer_profile_controller.dart';
import 'package:customer_app/features/discovery/discovery_controller.dart';
import 'package:customer_app/features/discovery/discovery_models.dart';
import 'package:customer_app/features/discovery/explore_screen.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class _Category {
  const _Category(this.id, this.name);

  final String id;
  final String name;
}

final _categoriesProvider = FutureProvider.autoDispose<List<_Category>>((
  ref,
) async {
  final data =
      await ref.watch(apiClientProvider).get('/categories')
          as Map<String, dynamic>;
  final rows = (data['categories'] as List<dynamic>? ?? const []);
  return rows
      .cast<Map<String, dynamic>>()
      .map((json) => _Category(json['id'] as String, json['name'] as String))
      .toList(growable: false);
});

class CustomerHomeScreen extends ConsumerStatefulWidget {
  const CustomerHomeScreen({super.key, this.onOpenSearch});

  /// Switches the app shell to the Search tab.
  final VoidCallback? onOpenSearch;

  @override
  ConsumerState<CustomerHomeScreen> createState() => _CustomerHomeScreenState();
}

class _CustomerHomeScreenState extends ConsumerState<CustomerHomeScreen> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) async {
      await ref.read(customerProfileControllerProvider.notifier).loadAddress();
      if (mounted) _loadVendors();
    });
  }

  void _loadVendors() {
    ref
        .read(discoveryVendorControllerProvider.notifier)
        .loadVendors(
          DiscoveryVendorParams(
            customerPincode: ref
                .read(customerProfileControllerProvider)
                .address
                ?.pincode,
          ),
          refresh: true,
        );
  }

  String _nearbyViewMode = 'list';

  void _setNearbyViewMode(String mode) {
    setState(() {
      _nearbyViewMode = mode;
    });
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final profile = ref.watch(customerProfileControllerProvider);
    final state = ref.watch(discoveryVendorControllerProvider);

    return RefreshIndicator(
      onRefresh: () async {
        await ref
            .read(customerProfileControllerProvider.notifier)
            .loadAddress();
        _loadVendors();
        ref.invalidate(_categoriesProvider);
      },
      child: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x4,
          AppSpacing.x3,
          AppSpacing.x4,
          AppSpacing.x8,
        ),
        children: <Widget>[
          _LocationRow(
            label: l10n.homeDeliveryTo,
            value: profile.address?.shortAddress ?? l10n.homeSetLocation,
            onTap: () async {
              announceLabel(ref, l10n.addressTitle);
              await Navigator.of(context).push(
                MaterialPageRoute<void>(builder: (_) => const AddressScreen()),
              );
              if (mounted) {
                await ref
                    .read(customerProfileControllerProvider.notifier)
                    .loadAddress();
                _loadVendors();
              }
            },
          ),
          const SizedBox(height: AppSpacing.x2),
          // Greeting and location header
          Padding(
            padding: const EdgeInsets.fromLTRB(
              AppSpacing.x4,
              AppSpacing.x2,
              AppSpacing.x4,
              AppSpacing.x3,
            ),
            child: Row(
              children: <Widget>[
                const Text(
                  'Welcome',
                  style: TextStyle(
                    color: CustomerColors.charcoal,
                    fontWeight: FontWeight.w600,
                    fontSize: 18,
                  ),
                ),
                const Spacer(),
                if (profile.address != null) ...<Widget>[
                  Text(
                    profile.address!.locality,
                    style: Theme.of(context).textTheme.bodySmall
                        ?.copyWith(color: CustomerColors.muted),
                  ),
                ],
              ],
            ),
          ),
          _SearchBar(
            hint: l10n.homeSearchPlaceholder,
            onTap: widget.onOpenSearch,
          ),
          ..._buildCategories(l10n),
          const SizedBox(height: AppSpacing.x5),
          ..._buildNearby(l10n, state),
        ],
      ),
    );
  }

  List<Widget> _buildCategories(AppLocalizations l10n) {
    final categories = ref.watch(_categoriesProvider);
    return <Widget>[
      const SizedBox(height: AppSpacing.x5),
      AppSectionHeader(
        title: l10n.homeCategoriesTitle,
        actionLabel: l10n.homeSeeAll,
        onAction: widget.onOpenSearch,
      ),
      const SizedBox(height: AppSpacing.x2),
      switch (categories) {
        AsyncData(:final value) when value.isEmpty => const SizedBox.shrink(),
        AsyncData(:final value) => ConstrainedBox(
          constraints: const BoxConstraints(maxHeight: 128),
          child: ListView.separated(
            scrollDirection: Axis.horizontal,
            itemCount: value.length,
            separatorBuilder: (_, _) => const SizedBox(width: AppSpacing.x3),
            itemBuilder: (context, index) =>
                _CategoryTile(category: value[index]),
          ),
        ),
        AsyncError() => const SizedBox.shrink(),
        _ => const SizedBox(
          height: 92,
          child: Row(
            children: <Widget>[
              AppSkeletonBox(width: 76, height: 92, radius: AppRadius.card),
              SizedBox(width: AppSpacing.x3),
              AppSkeletonBox(width: 76, height: 92, radius: AppRadius.card),
              SizedBox(width: AppSpacing.x3),
              AppSkeletonBox(width: 76, height: 92, radius: AppRadius.card),
            ],
          ),
        ),
      },
    ];
  }

  List<Widget> _buildNearby(AppLocalizations l10n, DiscoveryVendorState state) {
    if (state.status == DiscoveryStatus.loading && state.vendors.isEmpty) {
      return <Widget>[
        AppSectionHeader(title: l10n.homeNearbyVendorsTitle),
        const SizedBox(height: AppSpacing.x2),
        for (var i = 0; i < 3; i++) ...<Widget>[
          const AppSurfaceCard(
            child: Row(
              children: <Widget>[
                AppSkeletonBox(width: 52, height: 52, radius: 26),
                SizedBox(width: AppSpacing.x3),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      AppSkeletonBox(width: 150),
                      SizedBox(height: AppSpacing.x2),
                      AppSkeletonBox(width: 90, height: 12),
                    ],
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.x3),
        ],
      ];
    }
    if (state.status == DiscoveryStatus.error) {
      return <Widget>[
        AppSectionHeader(title: l10n.homeNearbyVendorsTitle),
        const SizedBox(height: AppSpacing.x2),
        AppSurfaceCard(
          child: Column(
            children: <Widget>[
              Text(
                state.errorMessage ?? l10n.serverError,
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: AppSpacing.x3),
              OutlinedButton.icon(
                onPressed: _loadVendors,
                icon: const Icon(Icons.refresh),
                label: Text(l10n.retry),
              ),
            ],
          ),
        ),
      ];
    }
    if (state.vendors.isEmpty) {
      return <Widget>[
        AppSectionHeader(title: l10n.homeNearbyVendorsTitle),
        const SizedBox(height: AppSpacing.x2),
        AppSurfaceCard(
          child: Column(
            children: <Widget>[
              const Icon(
                Icons.storefront_outlined,
                size: 40,
                color: CustomerColors.muted,
              ),
              const SizedBox(height: AppSpacing.x2),
              Text(
                l10n.exploreNoVendors,
                style: Theme.of(context).textTheme.titleSmall,
                textAlign: TextAlign.center,
              ),
              const SizedBox(height: AppSpacing.x1),
              Text(
                l10n.homeNoVendorsBody,
                textAlign: TextAlign.center,
                style: Theme.of(context).textTheme.bodySmall
                    ?.copyWith(color: CustomerColors.muted),
              ),
              const SizedBox(height: AppSpacing.x3),
              OutlinedButton.icon(
                onPressed: () async {
                  await Navigator.of(context).push(
                    MaterialPageRoute<void>(
                      builder: (_) => const AddressScreen(),
                    ),
                  );
                  if (mounted) _loadVendors();
                },
                icon: const Icon(Icons.location_on_outlined),
                label: Text(l10n.homeSetLocation),
              ),
            ],
          ),
        ),
      ];
    }

    final visible = state.vendors.take(6).toList(growable: false);
    return <Widget>[
      AppSectionHeader(
        title: l10n.homeNearbyVendorsTitle,
        actionLabel: l10n.homeSeeAll,
        onAction: widget.onOpenSearch,
      ),
      const SizedBox(height: AppSpacing.x2),
    // View mode toggle
    Row(
      children: <Widget>[
        FilterChip(
          label: Text(l10n.listView),
          selected: _nearbyViewMode == 'list',
          onSelected: (selected) {
            _setNearbyViewMode(selected ? 'list' : 'map');
          },
          labelPadding: const EdgeInsets.symmetric(horizontal: AppSpacing.x2),
        ),
        FilterChip(
          label: Text(l10n.mapView),
          selected: _nearbyViewMode == 'map',
          onSelected: (selected) {
            _setNearbyViewMode(selected ? 'map' : 'list');
          },
          labelPadding: const EdgeInsets.symmetric(horizontal: AppSpacing.x2),
        ),
      ],
    ),
    const SizedBox(height: AppSpacing.x3),
    // Content: list view
      for (final vendor in visible) ...<Widget>[
        _VendorTile(vendor: vendor),
        const SizedBox(height: AppSpacing.x3),
      ],
    ];
  }
}

class _LocationRow extends StatelessWidget {
  const _LocationRow({
    required this.label,
    required this.value,
    required this.onTap,
  });

  final String label;
  final String value;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: '$label, $value',
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.button),
        child: Padding(
          padding: const EdgeInsets.symmetric(vertical: AppSpacing.x1),
          child: Row(
            children: <Widget>[
              const Icon(
                Icons.location_on_outlined,
                color: CustomerColors.primaryDeep,
              ),
              const SizedBox(width: AppSpacing.x2),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: <Widget>[
                    Text(
                      label,
                      style: Theme.of(context).textTheme.labelSmall
                          ?.copyWith(color: CustomerColors.muted),
                    ),
                    Text(
                      value,
                      maxLines: 1,
                      overflow: TextOverflow.ellipsis,
                      style: Theme.of(context).textTheme.titleSmall,
                    ),
                  ],
                ),
              ),
              const Icon(Icons.expand_more, color: CustomerColors.muted),
            ],
          ),
        ),
      ),
    );
  }
}

class _SearchBar extends StatelessWidget {
  const _SearchBar({required this.hint, required this.onTap});

  final String hint;
  final VoidCallback? onTap;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      button: true,
      label: hint,
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(AppRadius.input),
        child: Container(
          padding: const EdgeInsets.symmetric(
            horizontal: AppSpacing.x4,
            vertical: AppSpacing.x3,
          ),
          decoration: BoxDecoration(
            color: CustomerColors.white,
            borderRadius: BorderRadius.circular(AppRadius.input),
            border: Border.all(color: CustomerColors.outline),
          ),
          child: Row(
            children: <Widget>[
              const Icon(Icons.search, color: CustomerColors.muted),
              const SizedBox(width: AppSpacing.x2),
              Expanded(
                child: Text(
                  hint,
                  style: Theme.of(context).textTheme.bodyMedium
                      ?.copyWith(color: CustomerColors.muted),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _CategoryTile extends ConsumerWidget {
  const _CategoryTile({required this.category});

  final _Category category;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    return Semantics(
      button: true,
      label: category.name,
      child: InkWell(
        borderRadius: BorderRadius.circular(AppRadius.card),
        onTap: () {
          announceLabel(ref, category.name);
        },
        child: SizedBox(
          width: 76,
          child: Column(
            children: <Widget>[
              Container(
                width: 64,
                height: 64,
                decoration: BoxDecoration(
                  color: CustomerColors.primarySoft,
                  borderRadius: BorderRadius.circular(AppRadius.card),
                ),
                child: const Icon(
                  Icons.local_grocery_store_outlined,
                  color: CustomerColors.primaryDeep,
                ),
              ),
              const SizedBox(height: AppSpacing.x1),
              Text(
                category.name,
                maxLines: 2,
                textAlign: TextAlign.center,
                overflow: TextOverflow.ellipsis,
                style: Theme.of(context).textTheme.labelSmall,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _VendorTile extends ConsumerWidget {
  const _VendorTile({required this.vendor});

  final DiscoveryVendor vendor;

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
    return AppSurfaceCard(
      onTap: () {
        announceLabel(ref, vendor.businessName);
        Navigator.of(context).push(
          MaterialPageRoute<void>(
            builder: (_) => VendorProductsScreen(
              vendorId: vendor.id,
              vendorName: vendor.businessName,
              vendor: vendor,
            ),
          ),
        );
      },
      semanticLabel: vendor.businessName,
      child: Row(
        children: <Widget>[
          Container(
            width: AppSpacing.x12,
            height: AppSpacing.x12,
            decoration: BoxDecoration(
              color: CustomerColors.primarySoft,
              borderRadius: BorderRadius.circular(AppRadius.thumbnail),
            ),
            child: const Icon(
              Icons.storefront_outlined,
              color: CustomerColors.primaryDeep,
            ),
          ),
          const SizedBox(width: AppSpacing.x3),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Text(
                  vendor.businessName,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.titleSmall,
                ),
                const SizedBox(height: AppSpacing.x1),
                Text(
                  vendor.businessAddress,
                  maxLines: 1,
                  overflow: TextOverflow.ellipsis,
                  style: Theme.of(context).textTheme.bodySmall
                      ?.copyWith(color: CustomerColors.muted),
                ),
                const SizedBox(height: AppSpacing.x2),
                Wrap(
                  spacing: AppSpacing.x1,
                  runSpacing: AppSpacing.x1,
                  children: <Widget>[
                    AppStatusPill(
                      label: vendor.canAcceptNewOrders
                          ? l10n.exploreOpenNow
                          : l10n.exploreClosedNow,
                      tone: vendor.canAcceptNewOrders
                          ? AppStatusTone.success
                          : AppStatusTone.neutral,
                    ),
                    if (vendor.deliveryEnabled)
                      AppStatusPill(
                        label: l10n.exploreDelivery,
                        icon: Icons.delivery_dining,
                      ),
                    if (vendor.pickupEnabled)
                      AppStatusPill(
                        label: l10n.explorePickup,
                        icon: Icons.store,
                      ),
                    if (vendor.distanceKm != null)
                      AppStatusPill(
                        label: '${vendor.distanceKm!.toStringAsFixed(1)} km',
                        icon: Icons.near_me_outlined,
                      ),
                  ],
                ),
              ],
            ),
          ),
          const Icon(Icons.chevron_right, color: CustomerColors.muted),
        ],
      ),
    );
  }
}
