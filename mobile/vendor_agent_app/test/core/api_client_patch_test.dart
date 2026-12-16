import 'dart:convert';
import 'dart:io';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';

import '../helpers/fakes.dart';

void main() {
  test(
    'patch sends a JSON body with the bearer token and unwraps data',
    () async {
      final tokens = FakeTokenStore()..token = 'token';
      late Map<String, dynamic> sentBody;
      final client = MockClient((request) async {
        expect(request.method, 'PATCH');
        expect(request.url.path, '/api/v1/vendor/availability');
        expect(request.headers['Content-Type'], 'application/json');
        expect(request.headers['Authorization'], 'Bearer token');
        sentBody = jsonDecode(request.body) as Map<String, dynamic>;
        return jsonResponse(<String, dynamic>{
          'data': <String, dynamic>{
            'profile': <String, dynamic>{'id': 'v-1'},
          },
          'meta': <String, dynamic>{},
        }, 200);
      });

      final data = await ApiClient(client, tokens).patch(
        '/vendor/availability',
        body: <String, dynamic>{'status': 'online'},
      );

      expect(sentBody, <String, dynamic>{'status': 'online'});
      expect(data, isA<Map>());
      expect((data as Map)['profile']?['id'], 'v-1');
    },
  );

  test('patch keeps validation envelope handling', () async {
    final client = MockClient((request) async {
      return jsonResponse(<String, dynamic>{
        'error': <String, dynamic>{
          'code': 'VALIDATION_ERROR',
          'message': 'invalid status',
          'field_errors': <String, dynamic>{
            'status': <String>['bad value'],
          },
          'retryable': false,
        },
        'meta': <String, dynamic>{},
      }, 400);
    });

    expect(
      () => ApiClient(client, FakeTokenStore()).patch(
        '/vendor/availability',
        body: <String, dynamic>{'status': 'sometimes'},
      ),
      throwsA(
        isA<ApiException>()
            .having((e) => e.kind, 'kind', ApiFailureKind.validation)
            .having((e) => e.code, 'code', 'VALIDATION_ERROR')
            .having((e) => e.fieldErrors['status'], 'field', 'bad value')
            .having((e) => e.retryable, 'retryable', isFalse),
      ),
    );
  });

  test('parses documented field-error list and request id', () async {
    final client = MockClient((request) async {
      return jsonResponse(<String, dynamic>{
        'error': <String, dynamic>{
          'code': 'VALIDATION_ERROR',
          'message': 'invalid application',
          'field_errors': <dynamic>[
            <String, dynamic>{
              'field': 'latitude',
              'code': 'OUT_OF_RANGE',
              'message': 'Latitude must be between -90 and 90.',
            },
          ],
          'retryable': false,
        },
        'meta': <String, dynamic>{'request_id': 'req-plan27'},
      }, 422);
    });

    expect(
      () => ApiClient(
        client,
        FakeTokenStore(),
      ).patch('/vendor/applications', body: <String, dynamic>{'latitude': 999}),
      throwsA(
        isA<ApiException>()
            .having((e) => e.kind, 'kind', ApiFailureKind.validation)
            .having(
              (e) => e.fieldErrors['latitude'],
              'field',
              'Latitude must be between -90 and 90.',
            )
            .having((e) => e.requestId, 'request id', 'req-plan27'),
      ),
    );
  });

  test('patch reports network failures as network errors', () async {
    final client = MockClient((request) async {
      throw const SocketException('offline');
    });
    expect(
      () => ApiClient(client, FakeTokenStore()).patch(
        '/vendor/profile',
        body: <String, dynamic>{'business_name': 'Test'},
      ),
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
