import 'dart:convert';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/catalogue/catalogue_controller.dart';

import '../helpers/fakes.dart';

ProviderContainer _container(http.Client client) {
  return ProviderContainer(
    overrides: testOverrides(
      client: client,
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore(),
    ),
  );
}

Map<String, dynamic> _category({String id = 'c-1', String name = 'Fruits'}) {
  return <String, dynamic>{
    'id': id,
    'name': name,
    'slug': 'fruits',
    'description': null,
    'active': true,
    'sort_order': 1,
  };
}

Map<String, dynamic> _variant({
  String id = 'v-1',
  String productId = 'p-1',
  String label = 'Small',
  String price = '75.00',
  bool active = true,
}) {
  return <String, dynamic>{
    'id': id,
    'product_id': productId,
    'label': label,
    'price': price,
    'active': active,
    'sort_order': 1,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
  };
}

Map<String, dynamic> _product({
  String id = 'p-1',
  String name = 'Apple',
  String basePrice = '120.00',
  int stock = 25,
  int available = 25,
  int reserved = 0,
  bool manualAvailability = true,
  bool orderable = true,
  String? imageKey,
  String? softDeletedAt,
  List<Map<String, dynamic>> variants = const <Map<String, dynamic>>[],
}) {
  return <String, dynamic>{
    'id': id,
    'vendor_id': 'v-1',
    'category_id': 'c-1',
    'name': name,
    'description': 'Fresh fruit',
    'base_price': basePrice,
    'stock_quantity': stock,
    'reserved_quantity': reserved,
    'available_quantity': available,
    'manual_availability': manualAvailability,
    'image_key': imageKey,
    'soft_deleted_at': softDeletedAt,
    'orderable': orderable,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
    'variants': variants,
  };
}

http.Response _data(Object data, [int status = 200]) {
  return jsonResponse(<String, dynamic>{
    'data': data,
    'meta': <String, dynamic>{},
  }, status);
}

http.Response _error({
  String code = 'INTERNAL',
  String message = 'boom',
  int status = 500,
  Map<String, dynamic>? fieldErrors,
  bool retryable = true,
}) {
  return jsonResponse(<String, dynamic>{
    'error': <String, dynamic>{
      'code': code,
      'message': message,
      'field_errors': ?fieldErrors,
      'retryable': retryable,
    },
    'meta': <String, dynamic>{},
  }, status);
}

Future<void> _load(ProviderContainer container) =>
    container.read(catalogueControllerProvider.notifier).load();

void main() {
  test('load parses categories and products from the real endpoints', () async {
    final paths = <String>[];
    final client = MockClient((request) async {
      paths.add('${request.method} ${request.url.path}');
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      return _data(<String, dynamic>{
        'products': <dynamic>[
          _product(variants: <Map<String, dynamic>>[_variant()]),
        ],
      });
    });
    final container = _container(client);
    addTearDown(container.dispose);

    await _load(container);

    expect(paths, <String>[
      'GET /api/v1/categories',
      'GET /api/v1/vendor/products',
    ]);
    final state = container.read(catalogueControllerProvider);
    expect(state.loadPhase, CatalogueLoadPhase.success);
    expect(state.categories.single.name, 'Fruits');
    expect(state.products.single.name, 'Apple');
    expect(state.products.single.basePrice, '120.00');
    expect(state.products.single.availableQuantity, 25);
    expect(state.products.single.variants.single.price, '75.00');
  });

  test('load succeeds with an empty product list', () async {
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      return _data(<String, dynamic>{'products': <dynamic>[]});
    });
    final container = _container(client);
    addTearDown(container.dispose);

    await _load(container);

    final state = container.read(catalogueControllerProvider);
    expect(state.loadPhase, CatalogueLoadPhase.success);
    expect(state.products, isEmpty);
    expect(state.loadError, isNull);
  });

  test('load failure is retryable and a retry loads the catalogue', () async {
    var attempts = 0;
    final client = MockClient((request) async {
      if (request.method == 'GET' && request.url.path.endsWith('/products')) {
        attempts++;
        if (attempts == 1) return _error();
        return _data(<String, dynamic>{
          'products': <dynamic>[_product()],
        });
      }
      return _data(<String, dynamic>{
        'categories': <dynamic>[_category()],
      });
    });
    final container = _container(client);
    addTearDown(container.dispose);

    await _load(container);
    expect(
      container.read(catalogueControllerProvider).loadPhase,
      CatalogueLoadPhase.failure,
    );
    expect(
      container.read(catalogueControllerProvider).loadError?.kind,
      ApiFailureKind.server,
    );

    await _load(container);
    expect(attempts, 2);
    expect(
      container.read(catalogueControllerProvider).loadPhase,
      CatalogueLoadPhase.success,
    );
    expect(container.read(catalogueControllerProvider).products, hasLength(1));
  });

  test('create sends the allowed fields with a fixed-point price', () async {
    Map<String, dynamic>? body;
    final client = MockClient((request) async {
      expect(request.method, 'POST');
      expect(request.url.path, '/api/v1/vendor/products');
      body = jsonDecode(request.body) as Map<String, dynamic>;
      return _data(<String, dynamic>{
        'product': _product(name: body!['name'] as String),
      }, 201);
    });
    final container = _container(client);
    addTearDown(container.dispose);

    await container
        .read(catalogueControllerProvider.notifier)
        .createProduct(
          categoryId: 'c-1',
          name: 'Banana',
          description: 'Ripe',
          basePrice: '60.50',
          stockQuantity: 10,
          manualAvailability: true,
          imageKey: 'products/one.jpg',
        );

    expect(body, <String, dynamic>{
      'category_id': 'c-1',
      'name': 'Banana',
      'description': 'Ripe',
      'base_price': '60.50',
      'stock_quantity': 10,
      'manual_availability': true,
      'image_key': 'products/one.jpg',
    });
    final state = container.read(catalogueControllerProvider);
    expect(state.operationPhase, CatalogueOperationPhase.success);
    expect(state.products.single.name, 'Banana');
  });

  test('invalid create fails locally without any HTTP request', () async {
    var calls = 0;
    final client = MockClient((request) async {
      calls++;
      return _data(<String, dynamic>{'product': _product()}, 201);
    });
    final container = _container(client);
    addTearDown(container.dispose);

    await container
        .read(catalogueControllerProvider.notifier)
        .createProduct(
          categoryId: 'c-1',
          name: ' ',
          description: 'x' * 2001,
          basePrice: '1.234',
          stockQuantity: -1,
          manualAvailability: true,
        );

    expect(calls, 0);
    final state = container.read(catalogueControllerProvider);
    expect(state.operationPhase, CatalogueOperationPhase.failure);
    expect(state.operationError?.kind, ApiFailureKind.validation);
    expect(state.operationError?.fieldErrors.keys, <String>{
      'name',
      'description',
      'base_price',
      'stock_quantity',
    });
  });

  test(
    'availability toggle sends available and replaces the product',
    () async {
      Map<String, dynamic>? body;
      final client = MockClient((request) async {
        expect(request.method, 'PATCH');
        expect(request.url.path, '/api/v1/vendor/products/p-1/availability');
        body = jsonDecode(request.body) as Map<String, dynamic>;
        return _data(<String, dynamic>{
          'product': _product(
            manualAvailability: false,
            orderable: false,
            available: 0,
          ),
        });
      });
      final container = _container(client);
      addTearDown(container.dispose);

      await _load(container);
      await container
          .read(catalogueControllerProvider.notifier)
          .setAvailability(productId: 'p-1', available: false);

      expect(body, <String, dynamic>{'available': false});
      final product = container
          .read(catalogueControllerProvider)
          .products
          .single;
      expect(product.manualAvailability, isFalse);
      expect(product.orderable, isFalse);
      expect(product.availableQuantity, 0);
    },
  );

  test('stock update sends an integer quantity', () async {
    Map<String, dynamic>? body;
    final client = MockClient((request) async {
      expect(request.method, 'PATCH');
      expect(request.url.path, '/api/v1/vendor/products/p-1/stock');
      body = jsonDecode(request.body) as Map<String, dynamic>;
      return _data(<String, dynamic>{
        'product': _product(stock: 40, available: 40),
      });
    });
    final container = _container(client);
    addTearDown(container.dispose);

    await _load(container);
    await container
        .read(catalogueControllerProvider.notifier)
        .updateStock(productId: 'p-1', stockQuantity: 40);

    expect(body, <String, dynamic>{'stock_quantity': 40});
    expect(
      container.read(catalogueControllerProvider).products.single.stockQuantity,
      40,
    );
  });

  test('soft delete keeps the server-flagged product in the list', () async {
    var deletes = 0;
    final client = MockClient((request) async {
      if (request.method == 'GET') {
        return _data(<String, dynamic>{
          'products': <dynamic>[_product()],
        });
      }
      deletes++;
      expect(request.method, 'DELETE');
      expect(request.url.path, '/api/v1/vendor/products/p-1');
      return _data(<String, dynamic>{
        'product': _product(softDeletedAt: '2026-01-01T00:00:00Z'),
      });
    });
    final container = _container(client);
    addTearDown(container.dispose);

    await _load(container);
    await container
        .read(catalogueControllerProvider.notifier)
        .softDelete(productId: 'p-1');

    expect(deletes, 1);
    final state = container.read(catalogueControllerProvider);
    expect(state.products, hasLength(1));
    expect(state.products.single.isSoftDeleted, isTrue);
    expect(state.operationKind, CatalogueOperationKind.delete);
  });

  test(
    'variant add, update and disable use the documented endpoints',
    () async {
      final calls = <String>[];
      final bodies = <Map<String, dynamic>>[];
      var label = 'Small';
      var price = '75.00';
      var active = true;
      final client = MockClient((request) async {
        if (request.method == 'GET') {
          return _data(<String, dynamic>{
            'products': <dynamic>[_product()],
          });
        }
        calls.add('${request.method} ${request.url.path}');
        if (request.method == 'DELETE') {
          active = false;
        } else {
          final body = jsonDecode(request.body) as Map<String, dynamic>;
          bodies.add(body);
          label = body['label'] as String? ?? label;
          price = body['price'] as String? ?? price;
          active = body['active'] as bool? ?? active;
        }
        return _data(<String, dynamic>{
          'variant': _variant(label: label, price: price, active: active),
          'product': _product(
            variants: <Map<String, dynamic>>[
              _variant(label: label, price: price, active: active),
            ],
          ),
        }, request.method == 'POST' ? 201 : 200);
      });
      final container = _container(client);
      addTearDown(container.dispose);
      final notifier = container.read(catalogueControllerProvider.notifier);

      await _load(container);
      await notifier.addVariant(
        productId: 'p-1',
        label: 'Small',
        price: '75.00',
        active: true,
      );
      await notifier.updateVariant(
        productId: 'p-1',
        variantId: 'v-1',
        label: 'Large',
        price: '90.50',
        active: true,
      );
      await notifier.disableVariant(productId: 'p-1', variantId: 'v-1');

      expect(calls, <String>[
        'POST /api/v1/vendor/products/p-1/variants',
        'PATCH /api/v1/vendor/products/p-1/variants/v-1',
        'DELETE /api/v1/vendor/products/p-1/variants/v-1',
      ]);
      expect(bodies[1], <String, dynamic>{
        'label': 'Large',
        'price': '90.50',
        'active': true,
      });
      final variant = container
          .read(catalogueControllerProvider)
          .products
          .single
          .variants
          .single;
      expect(variant.label, 'Large');
      expect(variant.price, '90.50');
      expect(variant.active, isFalse);
    },
  );

  test(
    '403 for a non-approved vendor is a non-retryable load failure',
    () async {
      final client = MockClient((request) async {
        if (request.url.path == '/api/v1/categories') {
          return _data(<String, dynamic>{
            'categories': <dynamic>[_category()],
          });
        }
        return _error(
          code: 'FORBIDDEN',
          message: 'forbidden',
          status: 403,
          retryable: false,
        );
      });
      final container = _container(client);
      addTearDown(container.dispose);

      await _load(container);

      final state = container.read(catalogueControllerProvider);
      expect(state.loadPhase, CatalogueLoadPhase.failure);
      expect(state.loadError?.kind, ApiFailureKind.forbidden);
      expect(state.loadError?.retryable, isFalse);
    },
  );

  test(
    'image upload uses multipart field image and stores only server key',
    () async {
      final client = MockClient((request) async {
        expect(request.method, 'POST');
        expect(request.url.path, '/api/v1/vendor/products/image-upload');
        expect(request.headers['Authorization'], 'Bearer token');
        expect(
          request.headers['content-type'],
          contains('multipart/form-data'),
        );
        expect(request.body, contains('name="image"'));
        expect(request.body, contains('photo.jpg'));
        return _data(<String, dynamic>{
          'image': <String, dynamic>{
            'object_key': 'products/server-issued.jpg',
            'content_type': 'image/jpeg',
            'byte_size': 3,
          },
        }, 201);
      });
      final container = _container(client);
      addTearDown(container.dispose);

      await container
          .read(catalogueControllerProvider.notifier)
          .uploadImage(bytes: <int>[1, 2, 3], fileName: 'photo.jpg');

      final state = container.read(catalogueControllerProvider);
      expect(state.uploadedImageKey, 'products/server-issued.jpg');
      expect(state.operationPhase, CatalogueOperationPhase.success);
    },
  );

  test(
    '503 image upload fails honestly without inventing an image key',
    () async {
      final client = MockClient((request) async {
        return _error(
          code: 'SERVICE_UNAVAILABLE',
          message: 'storage not configured',
          status: 503,
          retryable: true,
        );
      });
      final container = _container(client);
      addTearDown(container.dispose);

      await container
          .read(catalogueControllerProvider.notifier)
          .uploadImage(bytes: <int>[1, 2, 3], fileName: 'photo.jpg');

      final state = container.read(catalogueControllerProvider);
      expect(state.operationPhase, CatalogueOperationPhase.failure);
      expect(state.uploadedImageKey, isNull);
      expect(state.operationError?.statusCode, 503);
      expect(state.operationError?.code, 'SERVICE_UNAVAILABLE');
    },
  );

  test('failed operation can be retried with the same request', () async {
    var patches = 0;
    final bodies = <Map<String, dynamic>>[];
    final client = MockClient((request) async {
      if (request.method == 'GET') {
        return _data(<String, dynamic>{
          'products': <dynamic>[_product()],
        });
      }
      patches++;
      bodies.add(jsonDecode(request.body) as Map<String, dynamic>);
      if (patches == 1) return _error(status: 500);
      return _data(<String, dynamic>{'product': _product(stock: 12)});
    });
    final container = _container(client);
    addTearDown(container.dispose);
    final notifier = container.read(catalogueControllerProvider.notifier);

    await _load(container);
    await notifier.updateStock(productId: 'p-1', stockQuantity: 12);
    expect(
      container.read(catalogueControllerProvider).operationPhase,
      CatalogueOperationPhase.failure,
    );

    await notifier.retryOperation();

    expect(patches, 2);
    expect(bodies, <Map<String, dynamic>>[
      <String, dynamic>{'stock_quantity': 12},
      <String, dynamic>{'stock_quantity': 12},
    ]);
    expect(
      container.read(catalogueControllerProvider).operationPhase,
      CatalogueOperationPhase.success,
    );
  });
}
