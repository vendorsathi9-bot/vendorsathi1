import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/onboarding/application_models.dart';

/// All application reads and writes go through the real, authenticated
/// [ApiClient]. Widgets never touch this transport directly.
class ApplicationRepository {
  ApplicationRepository(this._api);

  final ApiClient _api;

  /// A 404 means "no application yet", not a failure.
  Future<VendorApplication?> fetchVendorApplication() async {
    try {
      final data = await _api.get('/vendor/application');
      return VendorApplication.fromJson(_applicationMap(data));
    } on ApiException catch (error) {
      if (error.isNotFound) return null;
      rethrow;
    }
  }

  /// A 404 means "no application yet", not a failure.
  Future<AgentApplication?> fetchAgentApplication() async {
    try {
      final data = await _api.get('/agent/application');
      return AgentApplication.fromJson(_applicationMap(data));
    } on ApiException catch (error) {
      if (error.isNotFound) return null;
      rethrow;
    }
  }

  Future<VendorApplication> submitVendorApplication({
    required String businessName,
    required String ownerName,
    required String phone,
    required String email,
    required String businessAddress,
    required String latitude,
    required String longitude,
  }) async {
    final data = await _api.post(
      '/vendor/applications',
      body: <String, dynamic>{
        'business_name': businessName,
        'owner_name': ownerName,
        'phone': phone,
        'email': email,
        'business_address': businessAddress,
        'latitude': _coordinate(latitude, 'latitude'),
        'longitude': _coordinate(longitude, 'longitude'),
      },
    );
    return VendorApplication.fromJson(_applicationMap(data));
  }

  /// The licence document key must come from the server's upload endpoint.
  /// This app intentionally never invents one, so an empty key fails closed.
  Future<AgentApplication> submitAgentApplication({
    required String name,
    required String phone,
    required String address,
    required String licenceNumber,
    required String licenceDocumentKey,
  }) async {
    if (licenceDocumentKey.trim().isEmpty) {
      throw const ApiException(
        kind: ApiFailureKind.validation,
        message: 'licence document key is required',
        retryable: false,
      );
    }
    final data = await _api.post(
      '/agent/applications',
      body: <String, dynamic>{
        'name': name,
        'phone': phone,
        'address': address,
        'licence_number': licenceNumber,
        'licence_document_key': licenceDocumentKey,
      },
    );
    return AgentApplication.fromJson(_applicationMap(data));
  }

  /// The Go decoder requires JSON numbers for coordinates. Fail closed with a
  /// field-scoped validation error rather than sending a numeric-looking string.
  double _coordinate(String raw, String field) {
    final value = double.tryParse(raw.trim());
    if (value == null || !value.isFinite) {
      throw ApiException(
        kind: ApiFailureKind.validation,
        message: 'invalid $field',
        fieldErrors: <String, String>{field: 'invalid'},
        retryable: false,
      );
    }
    return value;
  }

  Map<String, dynamic> _applicationMap(Object? data) {
    if (data is! Map) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'malformed application response',
      );
    }
    final application = data['application'];
    if (application is! Map) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'missing application in response',
      );
    }
    return Map<String, dynamic>.from(application);
  }
}

final applicationRepositoryProvider = Provider<ApplicationRepository>((ref) {
  return ApplicationRepository(ref.watch(apiClientProvider));
});
