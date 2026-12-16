import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/features/orders/vendor_order_repository.dart';

final vendorOrderRepositoryProvider = Provider<VendorOrderRepository>((ref) {
  return VendorOrderRepositoryImpl(ref.watch(apiClientProvider));
});
