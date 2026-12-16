import 'package:customer_app/features/cart/cart_controller.dart';
import 'package:customer_app/features/cart/cart_models.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';

void main() {
  test('cart keeps one vendor and replaces only after confirmation', () {
    final container = ProviderContainer();
    addTearDown(container.dispose);
    final cart = container.read(localCartControllerProvider.notifier);

    expect(
      cart.add('vendor-a', CartItem(productId: 'one', quantity: 1)),
      isTrue,
    );
    expect(
      cart.add('vendor-b', CartItem(productId: 'two', quantity: 1)),
      isFalse,
    );
    expect(container.read(localCartControllerProvider).vendorId, 'vendor-a');
    expect(
      container.read(localCartControllerProvider).items.single.productId,
      'one',
    );

    expect(
      cart.add(
        'vendor-b',
        CartItem(productId: 'two', quantity: 1),
        replace: true,
      ),
      isTrue,
    );
    expect(container.read(localCartControllerProvider).vendorId, 'vendor-b');
    expect(
      container.read(localCartControllerProvider).items.single.productId,
      'two',
    );
  });

  test('cart merges identical variants and removes zero quantity', () {
    final container = ProviderContainer();
    addTearDown(container.dispose);
    final cart = container.read(localCartControllerProvider.notifier);

    cart.add(
      'vendor-a',
      CartItem(productId: 'one', variantId: 'small', quantity: 1),
    );
    cart.add(
      'vendor-a',
      CartItem(productId: 'one', variantId: 'small', quantity: 2),
    );
    expect(
      container.read(localCartControllerProvider).items.single.quantity,
      3,
    );

    cart.update(CartItem(productId: 'one', variantId: 'small', quantity: 0));
    expect(container.read(localCartControllerProvider).items, isEmpty);
    expect(container.read(localCartControllerProvider).vendorId, isNull);
  });
}
