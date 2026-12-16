import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/features/onboarding/application_validators.dart';
import 'package:vendor_agent_app/features/onboarding/application_widgets.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_controller.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_model.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

/// Shared shop-profile editor used by Operating status and Profile settings.
/// It never writes locally; every save goes through the real profile controller.
class VendorShopProfileForm extends ConsumerStatefulWidget {
  const VendorShopProfileForm({super.key});

  @override
  ConsumerState<VendorShopProfileForm> createState() =>
      _VendorShopProfileFormState();
}

class _VendorShopProfileFormState extends ConsumerState<VendorShopProfileForm> {
  final _formKey = GlobalKey<FormState>();
  final _businessName = TextEditingController();
  final _ownerName = TextEditingController();
  final _phone = TextEditingController();
  final _email = TextEditingController();
  final _address = TextEditingController();

  @override
  void initState() {
    super.initState();
    final profile = ref.read(vendorProfileControllerProvider).profile;
    if (profile != null) _fillEditor(profile);
  }

  @override
  void dispose() {
    _businessName.dispose();
    _ownerName.dispose();
    _phone.dispose();
    _email.dispose();
    _address.dispose();
    super.dispose();
  }

  void _fillEditor(VendorProfile profile) {
    _businessName.text = profile.businessName;
    _ownerName.text = profile.ownerName;
    _phone.text = profile.phone;
    _email.text = profile.email;
    _address.text = profile.businessAddress;
  }

  String? _fieldError(String field, String? localError) {
    return serverFieldError(
      ref.read(vendorProfileControllerProvider).operationError,
      field,
      localError,
    );
  }

  Future<void> _save() async {
    FocusManager.instance.primaryFocus?.unfocus();
    if (!_formKey.currentState!.validate()) return;
    await ref
        .read(vendorProfileControllerProvider.notifier)
        .updateProfile(
          businessName: _businessName.text.trim(),
          ownerName: _ownerName.text.trim(),
          phone: _phone.text.trim(),
          email: _email.text.trim(),
          businessAddress: _address.text.trim(),
        );
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final state = ref.watch(vendorProfileControllerProvider);
    final profile = state.profile;

    ref.listen<VendorProfileState>(vendorProfileControllerProvider, (
      previous,
      next,
    ) {
      final nextProfile = next.profile;
      if (nextProfile != null && nextProfile != previous?.profile) {
        _fillEditor(nextProfile);
      }
    });

    final canEdit = profile != null && profile.isApproved && !state.isBusy;
    return Semantics(
      container: true,
      label: l10n.vendorShopProfileSection,
      child: Form(
        key: _formKey,
        autovalidateMode: AutovalidateMode.onUserInteraction,
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.stretch,
          children: <Widget>[
            Text(
              l10n.vendorShopProfileSection,
              style: Theme.of(context).textTheme.titleMedium,
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-profile-business-name-field'),
              controller: _businessName,
              enabled: canEdit,
              decoration: InputDecoration(labelText: l10n.businessNameLabel),
              validator: (value) => _fieldError(
                'business_name',
                value == null || value.trim().isEmpty
                    ? l10n.businessNameRequired
                    : null,
              ),
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-profile-owner-name-field'),
              controller: _ownerName,
              enabled: canEdit,
              decoration: InputDecoration(labelText: l10n.ownerNameLabel),
              validator: (value) => _fieldError(
                'owner_name',
                value == null || value.trim().isEmpty
                    ? l10n.ownerNameRequired
                    : null,
              ),
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-profile-phone-field'),
              controller: _phone,
              enabled: canEdit,
              keyboardType: TextInputType.phone,
              decoration: InputDecoration(labelText: l10n.phoneLabel),
              validator: (value) {
                String? local;
                if (value == null || value.trim().isEmpty) {
                  local = l10n.phoneRequired;
                } else if (!ApplicationValidators.isPhone(value)) {
                  local = l10n.phoneInvalid;
                }
                return _fieldError('phone', local);
              },
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-profile-email-field'),
              controller: _email,
              enabled: canEdit,
              keyboardType: TextInputType.emailAddress,
              decoration: InputDecoration(labelText: l10n.emailLabel),
              validator: (value) {
                String? local;
                if (value == null || value.trim().isEmpty) {
                  local = l10n.emailRequired;
                } else if (!ApplicationValidators.isEmail(value)) {
                  local = l10n.emailInvalid;
                }
                return _fieldError('email', local);
              },
            ),
            const SizedBox(height: 16),
            TextFormField(
              key: const Key('vendor-profile-address-field'),
              controller: _address,
              enabled: canEdit,
              maxLines: 3,
              decoration: InputDecoration(labelText: l10n.businessAddressLabel),
              validator: (value) => _fieldError(
                'business_address',
                value == null || value.trim().isEmpty
                    ? l10n.businessAddressRequired
                    : null,
              ),
            ),
            const SizedBox(height: 20),
            Semantics(
              enabled: canEdit,
              button: true,
              child: FilledButton(
                key: const Key('vendor-profile-save-button'),
                onPressed: canEdit ? _save : null,
                child: Text(
                  state.isBusy ? l10n.savingShopProfile : l10n.saveShopProfile,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}
