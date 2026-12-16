import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/providers.dart';
import 'package:customer_app/features/discovery/discovery_repository.dart';

final discoveryRepositoryProvider = Provider<DiscoveryRepository>((ref) {
  final apiClient = ref.watch(apiClientProvider);
  return DiscoveryRepositoryImpl(apiClient);
});
