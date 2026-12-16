import 'package:customer_app/core/network/api_client.dart';
import 'package:customer_app/features/customer_profile/customer_profile_repository.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

void main() {
  test('new customer can open an empty address form after 404', () async {
    final client = MockClient(
      (request) async => jsonResponse({
        'error': {'code': 'NOT_FOUND', 'message': 'No address saved.'},
        'meta': <String, dynamic>{},
      }, 404),
    );
    final repository = CustomerProfileRepositoryImpl(
      ApiClient(client, FakeTokenStore()),
    );

    expect(await repository.getAddress(), isNull);
  });
}
