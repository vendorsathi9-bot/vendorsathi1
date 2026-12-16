import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/providers.dart';
import 'package:customer_app/features/cart/cart_repository.dart';

final cartRepositoryProvider = Provider<CartRepository>((ref) {
  final apiClient = ref.watch(apiClientProvider);
  return CartRepositoryImpl(apiClient);
});
