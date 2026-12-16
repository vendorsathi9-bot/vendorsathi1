import 'package:cached_network_image/cached_network_image.dart';
import 'package:customer_app/features/cart/cart_controller.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:customer_app/features/cart/cart_providers.dart';
import 'package:customer_app/features/cart/cart_repository.dart';
import 'package:customer_app/features/cart/cart_screen.dart';
import 'package:customer_app/features/customer_profile/customer_profile_models.dart';
import 'package:customer_app/features/customer_profile/customer_profile_providers.dart';
import 'package:customer_app/features/customer_profile/customer_profile_repository.dart';
import 'package:customer_app/features/discovery/discovery_models.dart';
import 'package:customer_app/features/discovery/discovery_providers.dart';
import 'package:customer_app/features/discovery/discovery_repository.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/testing.dart';

import '../helpers/fakes.dart';

const _imageUrl = 'https://images.example.test/products/apple.webp';

class _FakeLocalCart extends LocalCartController {
  @override
  LocalCartState build() => LocalCartState(
    vendorId: 'v-1',
    items: [CartItem(productId: 'p-1', quantity: 1)],
  );
}

CartItemSnapshot get _item => CartItemSnapshot(
  productId: 'p-1',
  productName: 'Apple',
  quantity: 1,
  unitPrice: '50.00',
  subtotal: '50.00',
  available: true,
);

class _FakeCartRepository implements CartRepository {
  @override
  Future<CartValidateResponse> validateCart(List<CartItem> items) async =>
      CartValidateResponse(valid: true, vendorId: 'v-1', items: [_item]);

  @override
  Future<CartQuoteResponse> getQuote(
    List<CartItem> items,
    String fulfilmentType,
  ) async => CartQuoteResponse(
    valid: true,
    vendorId: 'v-1',
    items: [_item],
    subtotal: '50.00',
    deliveryFee: '0.00',
    pickupFee: '0.00',
    total: '50.00',
    currency: 'INR',
    quoteExpiry: '2030-01-01T00:00:00Z',
  );
}

DiscoveryProduct get _product => DiscoveryProduct.fromJson(<String, dynamic>{
  'id': 'p-1',
  'vendor_id': 'v-1',
  'vendor_name': 'Daily Mart',
  'category_id': 'c-1',
  'category_name': 'Fruits',
  'name': 'Apple',
  'base_price': '50.00',
  'stock_quantity': 10,
  'available_quantity': 10,
  'manual_availability': true,
  'image_url': _imageUrl,
  'orderable': true,
  'variants': <dynamic>[],
  'created_at': '2026-01-01T00:00:00Z',
  'updated_at': '2026-01-01T00:00:00Z',
});

class _FakeDiscoveryRepository implements DiscoveryRepository {
  int vendorProductCalls = 0;

  @override
  Future<DiscoveryPage<DiscoveryVendor>> discoverVendors(
    DiscoveryVendorParams params,
  ) async => DiscoveryPage(const [], null);

  @override
  Future<DiscoveryPage<DiscoveryProduct>> discoverProducts(
    DiscoveryProductParams params,
  ) async => DiscoveryPage(const [], null);

  @override
  Future<DiscoveryPage<DiscoveryProduct>> getVendorProducts(
    String vendorId, {
    String? categoryId,
    int limit = 20,
    String? cursor,
  }) async {
    vendorProductCalls++;
    expect(vendorId, 'v-1');
    return DiscoveryPage([_product], null);
  }
}

class _FakeProfileRepository implements CustomerProfileRepository {
  @override
  Future<CustomerAddress?> getAddress() async => null;

  @override
  Future<CustomerAddress> upsertAddress(CustomerAddress address) =>
      throw UnimplementedError();

  @override
  Future<void> deleteAddress() => throw UnimplementedError();

  @override
  Future<ServiceabilityResponse> checkServiceability(String pincode) =>
      throw UnimplementedError();

  @override
  Future<List<ServicePincode>> listServicePincodes() =>
      throw UnimplementedError();

  @override
  Future<ServicePincode> createServicePincode(String pincode) =>
      throw UnimplementedError();

  @override
  Future<ServicePincode> updateServicePincode(String pincode, bool active) =>
      throw UnimplementedError();

  @override
  Future<void> deleteServicePincode(String pincode) =>
      throw UnimplementedError();
}

Widget _screen() {
  return ProviderScope(
    overrides: [
      ...testOverrides(
        client: MockClient((_) async => jsonResponse(<String, dynamic>{}, 404)),
        tokens: FakeTokenStore()..token = 'token',
        preferences: FakePreferencesStore()..locale = const Locale('en'),
      ),
      localCartControllerProvider.overrideWith(_FakeLocalCart.new),
      cartRepositoryProvider.overrideWithValue(_FakeCartRepository()),
      discoveryRepositoryProvider.overrideWithValue(_FakeDiscoveryRepository()),
      customerProfileRepositoryProvider.overrideWithValue(
        _FakeProfileRepository(),
      ),
    ],
    child: const MaterialApp(
      locale: Locale('en'),
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      home: Scaffold(body: CartScreen()),
    ),
  );
}

void main() {
  testWidgets('cart shows the server product image for its line item', (
    tester,
  ) async {
    await tester.pumpWidget(_screen());
    await tester.pumpAndSettle();

    expect(
      find.byWidgetPredicate(
        (widget) =>
            widget is CachedNetworkImage && widget.imageUrl == _imageUrl,
      ),
      findsOneWidget,
    );
    expect(find.text('Apple'), findsWidgets);
  });
}
