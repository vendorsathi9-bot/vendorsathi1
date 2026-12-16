import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/providers.dart';
import 'package:customer_app/features/orders/order_repository.dart';

final orderRepositoryProvider = Provider<OrderRepository>((ref) {
  final apiClient = ref.watch(apiClientProvider);
  return OrderRepositoryImpl(apiClient);
});
