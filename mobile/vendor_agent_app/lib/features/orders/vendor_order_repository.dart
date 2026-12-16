import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_models.dart';

abstract class VendorOrderRepository {
  Future<VendorOrderList> listOrders({String? status, String? cursor});
  Future<VendorOrderDetail> getOrder(String id);
  Future<void> accept(String id);
  Future<void> reject(String id, String reason);
  Future<void> startPreparation(String id);
  Future<void> markReady(String id);
  Future<void> markPickedUp(String id);
  Future<void> recordCash(String id);
}

class VendorOrderRepositoryImpl implements VendorOrderRepository {
  final ApiClient _api;

  VendorOrderRepositoryImpl(this._api);

  @override
  Future<VendorOrderList> listOrders({String? status, String? cursor}) async {
    final params = <String, String>{
      if (status != null && status.isNotEmpty) 'status': status,
      if (cursor != null && cursor.isNotEmpty) 'cursor': cursor,
    };
    final query = params.isEmpty
        ? ''
        : '?${params.entries.map((e) => '${e.key}=${Uri.encodeQueryComponent(e.value)}').join('&')}';
    final response = await _api.get('/vendor/orders$query');
    return VendorOrderList.fromJson(response as Map<String, dynamic>);
  }

  @override
  Future<VendorOrderDetail> getOrder(String id) async {
    final response = await _api.get('/vendor/orders/$id');
    return VendorOrderDetail.fromJson(response as Map<String, dynamic>);
  }

  @override
  Future<void> accept(String id) =>
      _api.post('/vendor/orders/$id/accept', body: const <String, dynamic>{});

  @override
  Future<void> reject(String id, String reason) => _api.post(
    '/vendor/orders/$id/reject',
    body: <String, dynamic>{'reason': reason},
  );

  @override
  Future<void> startPreparation(String id) => _api.post(
    '/vendor/orders/$id/start-preparation',
    body: const <String, dynamic>{},
  );

  @override
  Future<void> markReady(String id) =>
      _api.post('/vendor/orders/$id/ready', body: const <String, dynamic>{});

  @override
  Future<void> markPickedUp(String id) => _api.post(
    '/vendor/orders/$id/picked-up',
    body: const <String, dynamic>{},
  );

  @override
  Future<void> recordCash(String id) =>
      _api.post('/vendor/orders/$id/cash', body: const <String, dynamic>{});
}
