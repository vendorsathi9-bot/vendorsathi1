import 'dart:io';

import 'package:vendor_agent_app/core/auth/auth_repository.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

void main() {
  group('AuthRepository', () {
    test(
      'login stores the access token and parses the data envelope',
      () async {
        final tokens = FakeTokenStore();
        final client = MockClient((request) async {
          expect(request.method, 'POST');
          expect(request.url.path, '/api/v1/auth/login');
          expect(request.headers['Authorization'], isNull);
          return jsonResponse(<String, dynamic>{
            'data': <String, dynamic>{
              'access_token': 'access-123',
              'token_type': 'Bearer',
              'expires_in': 3600,
              'user': customerUserPayload(),
            },
            'meta': <String, dynamic>{'request_id': 'r1'},
          }, 200);
        });

        final repository = AuthRepository(ApiClient(client, tokens), tokens);
        final user = await repository.login('customer@example.com', 'secret');

        expect(tokens.token, 'access-123');
        expect(user.email, 'customer@example.com');
        expect(user.roles, <String>['customer']);
        expect(user.emailVerified, isTrue);
      },
    );

    test('login failure exposes stable error code and field errors', () async {
      final tokens = FakeTokenStore();
      final client = MockClient((request) async {
        return jsonResponse(<String, dynamic>{
          'error': <String, dynamic>{
            'code': 'VALIDATION_FAILED',
            'message': 'Invalid email',
            'field_errors': <String, dynamic>{
              'email': <String>['invalid email'],
            },
            'retryable': false,
          },
          'meta': <String, dynamic>{},
        }, 422);
      });

      final repository = AuthRepository(ApiClient(client, tokens), tokens);
      expect(
        () => repository.login('bad', 'secret'),
        throwsA(
          isA<ApiException>()
              .having((e) => e.kind, 'kind', ApiFailureKind.validation)
              .having(
                (e) => e.fieldErrors['email'],
                'email error',
                'invalid email',
              )
              .having((e) => e.retryable, 'retryable', isFalse),
        ),
      );
      expect(tokens.token, isNull);
    });

    test(
      '401 is reported as unauthorized without inventing a refresh flow',
      () async {
        final tokens = FakeTokenStore();
        final client = MockClient(
          (request) async => jsonResponse(<String, dynamic>{
            'error': <String, dynamic>{
              'code': 'UNAUTHORIZED',
              'message': 'Invalid credentials',
              'retryable': false,
            },
            'meta': <String, dynamic>{},
          }, 401),
        );

        final repository = AuthRepository(ApiClient(client, tokens), tokens);
        expect(
          () => repository.login('customer@example.com', 'wrong'),
          throwsA(
            isA<ApiException>().having(
              (e) => e.kind,
              'kind',
              ApiFailureKind.unauthorized,
            ),
          ),
        );
      },
    );

    test(
      '/auth/me uses the bearer token and returns authoritative roles',
      () async {
        final tokens = FakeTokenStore()..token = 'stored-token';
        final client = MockClient((request) async {
          expect(request.url.path, '/api/v1/auth/me');
          expect(request.headers['Authorization'], 'Bearer stored-token');
          return jsonResponse(<String, dynamic>{
            'data': <String, dynamic>{
              'user': customerUserPayload(
                roles: <String>['vendor', 'delivery_agent'],
              ),
            },
            'meta': <String, dynamic>{},
          }, 200);
        });

        final repository = AuthRepository(ApiClient(client, tokens), tokens);
        final user = await repository.currentUser();

        expect(user.roles, <String>['vendor', 'delivery_agent']);
      },
    );

    test(
      'network failures are classified distinctly from server errors',
      () async {
        final tokens = FakeTokenStore();
        final repository = AuthRepository(
          ApiClient(FailingClient(), tokens),
          tokens,
        );
        expect(
          () => repository.login('customer@example.com', 'secret'),
          throwsA(
            isA<ApiException>().having(
              (e) => e.kind,
              'kind',
              ApiFailureKind.network,
            ),
          ),
        );

        final socketClient = MockClient((request) async {
          throw const SocketException('offline');
        });
        final socketRepository = AuthRepository(
          ApiClient(socketClient, tokens),
          tokens,
        );
        expect(
          () => socketRepository.currentUser(),
          throwsA(
            isA<ApiException>().having(
              (e) => e.kind,
              'kind',
              ApiFailureKind.network,
            ),
          ),
        );
      },
    );
  });
}
