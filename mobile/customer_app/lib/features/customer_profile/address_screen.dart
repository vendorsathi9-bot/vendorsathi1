import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/widgets/app_components.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';
import 'package:customer_app/features/customer_profile/customer_profile_controller.dart';
import 'package:customer_app/features/customer_profile/customer_profile_models.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class AddressScreen extends ConsumerStatefulWidget {
  const AddressScreen({super.key});

  @override
  ConsumerState<AddressScreen> createState() => _AddressScreenState();
}

class _AddressScreenState extends ConsumerState<AddressScreen> {
  final _formKey = GlobalKey<FormState>();
  final _houseBuildingController = TextEditingController();
  final _streetController = TextEditingController();
  final _localityController = TextEditingController();
  final _cityController = TextEditingController();
  final _stateController = TextEditingController();
  final _pincodeController = TextEditingController();

  String? _hydratedAddressId;
  bool _saving = false;
  bool _deleting = false;

  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(customerProfileControllerProvider.notifier).loadAddress();
    });
  }

  @override
  void dispose() {
    _houseBuildingController.dispose();
    _streetController.dispose();
    _localityController.dispose();
    _cityController.dispose();
    _stateController.dispose();
    _pincodeController.dispose();
    super.dispose();
  }

  /// Hydrates the form once per saved address so user edits are never
  /// overwritten by a rebuild.
  void _hydrate(CustomerAddress address) {
    if (_hydratedAddressId == address.id) return;
    _hydratedAddressId = address.id;
    _houseBuildingController.text = address.houseBuilding;
    _streetController.text = address.street;
    _localityController.text = address.locality;
    _cityController.text = address.city;
    _stateController.text = address.state;
    _pincodeController.text = address.pincode;
  }

  void _clearForm() {
    _hydratedAddressId = null;
    _houseBuildingController.clear();
    _streetController.clear();
    _localityController.clear();
    _cityController.clear();
    _stateController.clear();
    _pincodeController.clear();
  }

  Future<void> _saveAddress() async {
    if (!_formKey.currentState!.validate()) return;
    setState(() => _saving = true);

    final address = CustomerAddress(
      id: '',
      customerUserId: '',
      houseBuilding: _houseBuildingController.text.trim(),
      street: _streetController.text.trim(),
      locality: _localityController.text.trim(),
      city: _cityController.text.trim(),
      state: _stateController.text.trim(),
      pincode: _pincodeController.text.trim(),
      createdAt: DateTime.now(),
      updatedAt: DateTime.now(),
    );

    try {
      await ref
          .read(customerProfileControllerProvider.notifier)
          .saveAddress(address);
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(AppLocalizations.of(context)!.addressSaved)),
      );
      Navigator.of(context).maybePop();
    } catch (_) {
      if (!mounted) return;
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(AppLocalizations.of(context)!.serverError)),
      );
    } finally {
      if (mounted) setState(() => _saving = false);
    }
  }

  Future<void> _deleteAddress() async {
    final l10n = AppLocalizations.of(context)!;
    final confirmed = await showDialog<bool>(
      context: context,
      builder: (dialogContext) => AlertDialog(
        title: Text(l10n.addressDeleteButton),
        content: Text(l10n.addressDeleteConfirm),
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
            child: Text(l10n.addressDeleteButton),
          ),
        ],
      ),
    );

    if (confirmed != true || !mounted) return;
    setState(() => _deleting = true);

    try {
      await ref
          .read(customerProfileControllerProvider.notifier)
          .deleteAddress();
      _clearForm();
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(l10n.addressDeleted)));
    } catch (_) {
      if (!mounted) return;
      ScaffoldMessenger.of(context)
          .showSnackBar(SnackBar(content: Text(l10n.serverError)));
    } finally {
      if (mounted) setState(() => _deleting = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(customerProfileControllerProvider);

    return Scaffold(
      appBar: AppBar(title: Text(l10n.addressTitle)),
      body: SafeArea(
        child: switch (state.status) {
          CustomerProfileStatus.initial || CustomerProfileStatus.loading
              when state.address == null =>
            const AppLoadingView(),
          CustomerProfileStatus.error when state.address == null =>
            AppErrorView(
              message: state.errorMessage ?? l10n.serverError,
              onRetry: () => ref
                  .read(customerProfileControllerProvider.notifier)
                  .loadAddress(),
            ),
          _ => _buildForm(l10n, state.address),
        },
      ),
    );
  }

  Widget _buildForm(AppLocalizations l10n, CustomerAddress? address) {
    if (address != null) _hydrate(address);
    final busy = _saving || _deleting;

    return Form(
      key: _formKey,
      child: ListView(
        padding: const EdgeInsets.fromLTRB(
          AppSpacing.x4,
          AppSpacing.x4,
          AppSpacing.x4,
          AppSpacing.x8,
        ),
        children: <Widget>[
          AppSurfaceCard(
            child: Row(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: <Widget>[
                Container(
                  width: 44,
                  height: 44,
                  decoration: BoxDecoration(
                    color: CustomerColors.primarySoft,
                    borderRadius: BorderRadius.circular(AppRadius.card),
                  ),
                  child: const Icon(
                    Icons.location_on_outlined,
                    color: CustomerColors.primaryDeep,
                  ),
                ),
                const SizedBox(width: AppSpacing.x3),
                Expanded(
                  child: Column(
                    crossAxisAlignment: CrossAxisAlignment.start,
                    children: <Widget>[
                      Text(
                        address == null
                            ? l10n.addressTitle
                            : l10n.addressEditTitle,
                        style: Theme.of(context).textTheme.titleMedium,
                      ),
                      const SizedBox(height: AppSpacing.x1),
                      Text(
                        l10n.addressSubtitle,
                        style: Theme.of(context).textTheme.bodySmall
                            ?.copyWith(color: CustomerColors.muted),
                      ),
                    ],
                  ),
                ),
              ],
            ),
          ),
          const SizedBox(height: AppSpacing.x5),
          _field(
            controller: _houseBuildingController,
            label: l10n.addressHouseBuildingLabel,
            hint: l10n.addressHouseBuildingHint,
            l10n: l10n,
            textInputAction: TextInputAction.next,
          ),
          const SizedBox(height: AppSpacing.x3),
          _field(
            controller: _streetController,
            label: l10n.addressStreetLabel,
            hint: l10n.addressStreetHint,
            l10n: l10n,
            textInputAction: TextInputAction.next,
          ),
          const SizedBox(height: AppSpacing.x3),
          _field(
            controller: _localityController,
            label: l10n.addressLocalityLabel,
            hint: l10n.addressLocalityHint,
            l10n: l10n,
            textInputAction: TextInputAction.next,
          ),
          const SizedBox(height: AppSpacing.x3),
          _field(
            controller: _cityController,
            label: l10n.addressCityLabel,
            hint: l10n.addressCityHint,
            l10n: l10n,
            textInputAction: TextInputAction.next,
          ),
          const SizedBox(height: AppSpacing.x3),
          _field(
            controller: _stateController,
            label: l10n.addressStateLabel,
            hint: l10n.addressStateHint,
            l10n: l10n,
            textInputAction: TextInputAction.next,
          ),
          const SizedBox(height: AppSpacing.x3),
          _field(
            controller: _pincodeController,
            label: l10n.addressPincodeLabel,
            hint: l10n.addressPincodeHint,
            l10n: l10n,
            keyboardType: TextInputType.number,
            textInputAction: TextInputAction.done,
            validator: (value) {
              if (value == null || value.trim().isEmpty) {
                return l10n.addressFieldRequired;
              }
              if (value.trim().length != 6 ||
                  int.tryParse(value.trim()) == null) {
                return l10n.addressPincodeInvalid;
              }
              return null;
            },
            onSubmitted: (_) {
              if (!busy) _saveAddress();
            },
          ),
          const SizedBox(height: AppSpacing.x5),
          FilledButton(
            onPressed: busy
                ? null
                : () {
                    announceLabel(ref, l10n.addressSaveButton);
                    _saveAddress();
                  },
            child: _saving
                ? Row(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: <Widget>[
                      const SizedBox(
                        width: 18,
                        height: 18,
                        child: CircularProgressIndicator(strokeWidth: 2),
                      ),
                      const SizedBox(width: AppSpacing.x2),
                      Text(l10n.addressSaving),
                    ],
                  )
                : Text(l10n.addressSaveButton),
          ),
          if (address != null) ...<Widget>[
            const SizedBox(height: AppSpacing.x3),
            OutlinedButton.icon(
              onPressed: busy
                  ? null
                  : () {
                      announceLabel(ref, l10n.addressDeleteButton);
                      _deleteAddress();
                    },
              icon: const Icon(Icons.delete_outline),
              label: Text(l10n.addressDeleteButton),
              style: OutlinedButton.styleFrom(
                foregroundColor: CustomerColors.errorStrong,
                side: const BorderSide(color: CustomerColors.errorStrong),
              ),
            ),
          ],
        ],
      ),
    );
  }

  Widget _field({
    required TextEditingController controller,
    required String label,
    required String hint,
    required AppLocalizations l10n,
    TextInputType? keyboardType,
    TextInputAction? textInputAction,
    String? Function(String?)? validator,
    ValueChanged<String>? onSubmitted,
  }) {
    return TextFormField(
      controller: controller,
      keyboardType: keyboardType,
      textInputAction: textInputAction,
      textCapitalization: TextCapitalization.words,
      validator:
          validator ??
          (value) => value == null || value.trim().isEmpty
              ? l10n.addressFieldRequired
              : null,
      onFieldSubmitted: onSubmitted,
      decoration: InputDecoration(labelText: label, hintText: hint),
    );
  }
}
