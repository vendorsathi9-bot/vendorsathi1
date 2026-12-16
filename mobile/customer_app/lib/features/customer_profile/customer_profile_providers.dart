import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/providers.dart';
import 'package:customer_app/features/customer_profile/customer_profile_repository.dart';

final customerProfileRepositoryProvider = Provider<CustomerProfileRepository>((
  ref,
) {
  final apiClient = ref.watch(apiClientProvider);
  return CustomerProfileRepositoryImpl(apiClient);
});
