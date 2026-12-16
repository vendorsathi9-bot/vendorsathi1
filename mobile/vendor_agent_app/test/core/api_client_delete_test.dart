import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';

import '../helpers/fakes.dart';

void main() {
  test('delete sends an authenticated DELETE and unwraps data', () async {
    final tokens = FakeTokenStore()..token = 'token';
    var calls = 0;
    final client = MockClient((request) async {
      calls++;
      expect(request.method, 'DELETE');
      expect(request.url.path, '/api/v1/vendor/products/p-1');
      expect(request.headers['Authorization'], 'Bearer token');
      expect(request.body, isEmpty);
      return jsonResponse(<String, dynamic>{
        'data': <String, dynamic>{
          'product': <String, dynamic>{
            'id': 'p-1',
            'soft_deleted_at': '2026-01-01T00:00:00Z',
          },
        },
        'meta': <String, dynamic>{},
      }, 200);
    });

    final data = await ApiClient(client, tokens).delete('/vendor/products/p-1');

    expect(calls, 1);
    expect((data as Map)['product']?['id'], 'p-1');
  });

  test('delete preserves validation and network error handling', () async {
    final validationClient = MockClient((request) async {
      return jsonResponse(<String, dynamic>{
        'error': <String, dynamic>{
          'code': 'VALIDATION_ERROR',
          'message': 'invalid id',
          'field_errors': <String, dynamic>{
            'id': <String>['bad value'],
          },
          'retryable': false,
        },
        'meta': <String, dynamic>{},
      }, 400);
    });
    expect(
      () => ApiClient(
        validationClient,
        FakeTokenStore(),
      ).delete('/vendor/products/bad'),
      throwsA(
        isA<ApiException>()
            .having((e) => e.kind, 'kind', ApiFailureKind.validation)
            .having((e) => e.code, 'code', 'VALIDATION_ERROR')
            .having((e) => e.fieldErrors['id'], 'field', 'bad value')
            .having((e) => e.retryable, 'retryable', isFalse),
      ),
    );

    final offlineClient = MockClient((request) async {
      throw const SocketException('offline');
    });
    expect(
      () => ApiClient(
        offlineClient,
        FakeTokenStore(),
      ).delete('/vendor/products/p-1'),
      throwsA(
        isA<ApiException>().having(
          (e) => e.kind,
          'kind',
          ApiFailureKind.network,
        ),
      ),
    );
  });
}
