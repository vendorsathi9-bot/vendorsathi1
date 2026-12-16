import 'dart:math';

import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/features/udhaar/udhaar_models.dart';

abstract class UdhaarRepository {
  Future<CreditSummary> summary();
  Future<CreditAccountList> listAccounts({String? cursor});
  Future<CreditAccount> approve(String customerId, String limit);
  Future<CreditAccount> updateLimit(String customerId, String limit);
  Future<void> repay(String customerId, String amount, String idempotencyKey);
}

class UdhaarRepositoryImpl implements UdhaarRepository {
  UdhaarRepositoryImpl(this._api);

  final ApiClient _api;

  @override
  Future<CreditSummary> summary() async {
    final response = await _api.get('/vendor/udhaar/summary');
    final data = response as Map<String, dynamic>;
    return CreditSummary.fromJson(data['summary'] as Map<String, dynamic>);
  }

  @override
  Future<CreditAccountList> listAccounts({String? cursor}) async {
    final query = cursor == null || cursor.isEmpty
        ? ''
        : '?cursor=${Uri.encodeQueryComponent(cursor)}';
    final response = await _api.get('/vendor/udhaar/customers$query');
    return CreditAccountList.fromJson(response as Map<String, dynamic>);
  }

  @override
  Future<CreditAccount> approve(String customerId, String limit) async {
    final response = await _api.post(
      '/vendor/udhaar/customers/$customerId/approve',
      body: <String, dynamic>{'credit_limit': limit},
    );
    final data = response as Map<String, dynamic>;
    return CreditAccount.fromJson(data['account'] as Map<String, dynamic>);
  }

  @override
  Future<CreditAccount> updateLimit(String customerId, String limit) async {
    final response = await _api.patch(
      '/vendor/udhaar/customers/$customerId/limit',
      body: <String, dynamic>{'credit_limit': limit},
    );
    final data = response as Map<String, dynamic>;
    return CreditAccount.fromJson(data['account'] as Map<String, dynamic>);
  }

  @override
  Future<void> repay(
    String customerId,
    String amount,
    String idempotencyKey,
  ) async {
    await _api.post(
      '/vendor/udhaar/customers/$customerId/repayments',
      body: <String, dynamic>{'amount': amount, 'method': 'cash'},
      headers: <String, String>{'Idempotency-Key': idempotencyKey},
    );
  }
}

String udhaarIdempotencyKey() {
  final now = DateTime.now().microsecondsSinceEpoch;
  final random = Random.secure().nextInt(1 << 32).toRadixString(16);
  return 'repay-$now-$random';
}
