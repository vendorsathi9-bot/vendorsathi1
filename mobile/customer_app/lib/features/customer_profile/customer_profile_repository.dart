import 'package:customer_app/core/network/api_client.dart';
import 'package:customer_app/core/network/api_exception.dart';
import 'package:customer_app/features/customer_profile/customer_profile_models.dart';

abstract class CustomerProfileRepository {
  Future<CustomerAddress?> getAddress();
  Future<CustomerAddress> upsertAddress(CustomerAddress address);
  Future<void> deleteAddress();
  Future<ServiceabilityResponse> checkServiceability(String pincode);
  Future<List<ServicePincode>> listServicePincodes();
  Future<ServicePincode> createServicePincode(String pincode);
  Future<ServicePincode> updateServicePincode(String pincode, bool active);
  Future<void> deleteServicePincode(String pincode);
}

class CustomerProfileRepositoryImpl implements CustomerProfileRepository {
  final ApiClient _api;

  CustomerProfileRepositoryImpl(this._api);

  @override
  Future<CustomerAddress?> getAddress() async {
    try {
      final response = await _api.get('/customer/address');
      final data = response as Map<String, dynamic>;
      return CustomerAddress.fromJson(data['address'] as Map<String, dynamic>);
    } on ApiException catch (error) {
      if (error.statusCode == 404) return null;
      rethrow;
    }
  }

  @override
  Future<CustomerAddress> upsertAddress(CustomerAddress address) async {
    final response = await _api.put(
      '/customer/address',
      body: address.toJson(),
    );
    final data = response as Map<String, dynamic>;
    return CustomerAddress.fromJson(data['address'] as Map<String, dynamic>);
  }

  @override
  Future<void> deleteAddress() async {
    await _api.delete('/customer/address');
  }

  @override
  Future<ServiceabilityResponse> checkServiceability(String pincode) async {
    final response = await _api.get('/serviceability/pincodes/$pincode');
    final data = response as Map<String, dynamic>;
    return ServiceabilityResponse.fromJson(
      data['serviceability'] as Map<String, dynamic>,
    );
  }

  @override
  Future<List<ServicePincode>> listServicePincodes() async {
    final response = await _api.get('/admin/service-pincodes');
    final data = response as Map<String, dynamic>;
    final list = data['pincodes'] as List<dynamic>;
    return list
        .map((e) => ServicePincode.fromJson(e as Map<String, dynamic>))
        .toList();
  }

  @override
  Future<ServicePincode> createServicePincode(String pincode) async {
    final response = await _api.post(
      '/admin/service-pincodes',
      body: {'pincode': pincode},
    );
    final data = response as Map<String, dynamic>;
    return ServicePincode.fromJson(data['pincode'] as Map<String, dynamic>);
  }

  @override
  Future<ServicePincode> updateServicePincode(
    String pincode,
    bool active,
  ) async {
    final response = await _api.patch(
      '/admin/service-pincodes/$pincode',
      body: {'active': active},
    );
    final data = response as Map<String, dynamic>;
    return ServicePincode.fromJson(data['pincode'] as Map<String, dynamic>);
  }

  @override
  Future<void> deleteServicePincode(String pincode) async {
    await _api.delete('/admin/service-pincodes/$pincode');
  }
}
