import 'package:customer_app/core/network/api_client.dart';
import 'package:customer_app/features/discovery/discovery_models.dart';

abstract class DiscoveryRepository {
  Future<DiscoveryPage<DiscoveryVendor>> discoverVendors(
    DiscoveryVendorParams params,
  );
  Future<DiscoveryPage<DiscoveryProduct>> discoverProducts(
    DiscoveryProductParams params,
  );
  Future<DiscoveryPage<DiscoveryProduct>> getVendorProducts(
    String vendorId, {
    String? categoryId,
    int limit = 20,
    String? cursor,
  });
}

class DiscoveryPage<T> {
  const DiscoveryPage(this.items, this.cursor);
  final List<T> items;
  final String? cursor;
}

class DiscoveryRepositoryImpl implements DiscoveryRepository {
  final ApiClient _api;

  DiscoveryRepositoryImpl(this._api);

  @override
  Future<DiscoveryPage<DiscoveryVendor>> discoverVendors(
    DiscoveryVendorParams params,
  ) async {
    final queryParams = params.toQueryParams();
    final uri = Uri.parse('/discovery/vendors')
        .replace(queryParameters: queryParams);
    final response = await _api.get(uri.toString());
    final data = response as Map<String, dynamic>;
    final list = data['vendors'] as List<dynamic>;
    return DiscoveryPage(
      list
          .map((e) => DiscoveryVendor.fromJson(e as Map<String, dynamic>))
          .toList(),
      data['cursor'] as String?,
    );
  }

  @override
  Future<DiscoveryPage<DiscoveryProduct>> discoverProducts(
    DiscoveryProductParams params,
  ) async {
    final queryParams = params.toQueryParams();
    final uri = Uri.parse('/discovery/products')
        .replace(queryParameters: queryParams);
    final response = await _api.get(uri.toString());
    final data = response as Map<String, dynamic>;
    final list = data['products'] as List<dynamic>;
    return DiscoveryPage(
      list
          .map((e) => DiscoveryProduct.fromJson(e as Map<String, dynamic>))
          .toList(),
      data['cursor'] as String?,
    );
  }

  @override
  Future<DiscoveryPage<DiscoveryProduct>> getVendorProducts(
    String vendorId, {
    String? categoryId,
    int limit = 20,
    String? cursor,
  }) async {
    final queryParams = <String, String>{'limit': limit.toString()};
    if (categoryId != null) queryParams['category_id'] = categoryId;
    if (cursor != null) queryParams['cursor'] = cursor;
    final uri = Uri.parse('/discovery/vendors/$vendorId/products')
        .replace(queryParameters: queryParams);
    final response = await _api.get(uri.toString());
    final data = response as Map<String, dynamic>;
    final list = data['products'] as List<dynamic>;
    return DiscoveryPage(
      list
          .map((e) => DiscoveryProduct.fromJson(e as Map<String, dynamic>))
          .toList(),
      data['cursor'] as String?,
    );
  }
}
