import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_model.dart';

/// Reads and writes the real, server-issued vendor profile.
///
/// All calls use the authenticated [ApiClient]; no profile data is cached or
/// invented here. Widgets never talk to this transport directly.
class VendorProfileRepository {
  VendorProfileRepository(this._api);

  final ApiClient _api;

  Future<VendorProfile> fetchVendorProfile() async {
    final data = await _api.get('/vendor/profile');
    return VendorProfile.fromJson(_profileMap(data));
  }

  Future<VendorProfile> setAvailability({required bool online}) async {
    final data = await _api.patch(
      '/vendor/availability',
      body: <String, dynamic>{'status': online ? 'online' : 'offline'},
    );
    return VendorProfile.fromJson(_profileMap(data));
  }

  /// Both flags are always sent: the server treats them as independent but
  /// requires the complete pair on every update.
  Future<VendorProfile> setFulfilment({
    required bool deliveryEnabled,
    required bool pickupEnabled,
  }) async {
    final data = await _api.patch(
      '/vendor/fulfilment',
      body: <String, dynamic>{
        'delivery_enabled': deliveryEnabled,
        'pickup_enabled': pickupEnabled,
      },
    );
    return VendorProfile.fromJson(_profileMap(data));
  }

  Future<VendorProfile> updateProfile({
    required String businessName,
    required String ownerName,
    required String phone,
    required String email,
    required String businessAddress,
  }) async {
    _validateEditableFields(
      businessName: businessName,
      ownerName: ownerName,
      phone: phone,
      email: email,
      businessAddress: businessAddress,
    );
    final data = await _api.patch(
      '/vendor/profile',
      body: <String, dynamic>{
        'business_name': businessName,
        'owner_name': ownerName,
        'phone': phone,
        'email': email,
        'business_address': businessAddress,
      },
    );
    return VendorProfile.fromJson(_profileMap(data));
  }

  void _validateEditableFields({
    required String businessName,
    required String ownerName,
    required String phone,
    required String email,
    required String businessAddress,
  }) {
    final invalid =
        businessName.trim().isEmpty ||
        ownerName.trim().isEmpty ||
        phone.trim().isEmpty ||
        email.trim().isEmpty ||
        businessAddress.trim().isEmpty;
    if (invalid) {
      throw const ApiException(
        kind: ApiFailureKind.validation,
        message: 'shop profile fields are required',
        retryable: false,
      );
    }
  }

  Map<String, dynamic> _profileMap(Object? data) {
    if (data is! Map) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'malformed vendor profile response',
      );
    }
    final profile = data['profile'];
    if (profile is! Map) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'missing vendor profile in response',
      );
    }
    return Map<String, dynamic>.from(profile);
  }
}

final vendorProfileRepositoryProvider = Provider<VendorProfileRepository>((
  ref,
) {
  return VendorProfileRepository(ref.watch(apiClientProvider));
});
