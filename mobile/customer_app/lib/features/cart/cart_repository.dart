import 'package:customer_app/core/network/api_client.dart';
import 'package:customer_app/features/cart/cart_models.dart';

abstract class CartRepository {
  Future<CartValidateResponse> validateCart(List<CartItem> items);
  Future<CartQuoteResponse> getQuote(
    List<CartItem> items,
    String fulfilmentType,
  );
}

class CartRepositoryImpl implements CartRepository {
  final ApiClient _api;

  CartRepositoryImpl(this._api);

  @override
  Future<CartValidateResponse> validateCart(List<CartItem> items) async {
    final response = await _api.post(
      '/cart/validate',
      body: {'items': items.map((i) => i.toJson()).toList()},
    );
    final data = response as Map<String, dynamic>;
    return CartValidateResponse.fromJson(
      data['response'] as Map<String, dynamic>,
    );
  }

  @override
  Future<CartQuoteResponse> getQuote(
    List<CartItem> items,
    String fulfilmentType,
  ) async {
    final body = <String, dynamic>{
      'items': items.map((i) => i.toJson()).toList(),
      'fulfilment_type': fulfilmentType,
    };
    final response = await _api.post('/cart/quote', body: body);
    final data = response as Map<String, dynamic>;
    return CartQuoteResponse.fromJson(data['response'] as Map<String, dynamic>);
  }
}
