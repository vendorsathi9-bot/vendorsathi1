import 'dart:convert';
import 'dart:io';

import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:image/image.dart' as img;
import 'package:vendor_agent_app/features/catalogue/vendor_products_screen.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

import '../helpers/fakes.dart';

Widget _screen(http.Client client) {
  return ProviderScope(
    overrides: testOverrides(
      client: client,
      tokens: FakeTokenStore()..token = 'token',
      preferences: FakePreferencesStore()..locale = const Locale('en'),
    ),
    child: const MaterialApp(
      locale: Locale('en'),
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      home: Scaffold(body: VendorProductsScreen()),
    ),
  );
}

List<int> _validImageBytes() => img.encodePng(img.Image(width: 2, height: 2));

Map<String, dynamic> _profile({String status = 'approved'}) {
  return <String, dynamic>{
    'id': 'v-1',
    'owner_user_id': 'u-1',
    'business_name': 'Test Shop',
    'owner_name': 'Test Owner',
    'phone': '9876543210',
    'email': 'owner@example.com',
    'business_address': '12 Main Street',
    'latitude': 12.97,
    'longitude': 77.59,
    'approval_status': status,
    'online_status': 'online',
    'delivery_enabled': true,
    'pickup_enabled': true,
    'can_accept_new_orders': true,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
  };
}

Map<String, dynamic> _category() {
  return <String, dynamic>{
    'id': 'c-1',
    'name': 'Fruits',
    'slug': 'fruits',
    'description': null,
    'active': true,
    'sort_order': 1,
  };
}

Map<String, dynamic> _variant({
  String id = 'v-1',
  String label = 'Small',
  String price = '75.00',
  bool active = true,
}) {
  return <String, dynamic>{
    'id': id,
    'product_id': 'p-1',
    'label': label,
    'price': price,
    'active': active,
    'sort_order': 1,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-01T00:00:00Z',
  };
}

Map<String, dynamic> _product({
  String name = 'Apple',
  String price = '120.00',
  int stock = 25,
  int available = 25,
  bool manualAvailability = true,
  bool orderable = true,
  String? softDeletedAt,
  String? imageUrl,
  List<Map<String, dynamic>> variants = const <Map<String, dynamic>>[],
}) {
  return <String, dynamic>{
    'id': 'p-1',
    'vendor_id': 'v-1',
    'category_id': 'c-1',
    'name': name,
    'description': 'Fresh fruit',
    'base_price': price,
    'stock_quantity': stock,
    'reserved_quantity': 0,
    'available_quantity': available,
    'manual_availability': manualAvailability,
    'image_key': imageUrl == null ? null : 'supplied/product/test.webp',
    'image_url': imageUrl,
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

http.Response _error(int status, String code) {
  return jsonResponse(<String, dynamic>{
    'error': <String, dynamic>{
      'code': code,
      'message': 'failed',
      'retryable': status != 403,
    },
    'meta': <String, dynamic>{},
  }, status);
}

Future<void> _tap(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pump();
  await tester.tap(finder);
  await tester.pumpAndSettle();
}

/// Invokes a button callback directly so tests do not depend on pointer hit
/// testing while form validation overlays rebuild.
Future<void> _pressButton(
  WidgetTester tester,
  Key key, {
  bool settle = true,
}) async {
  final button = tester.widget<ButtonStyleButton>(find.byKey(key));
  final onPressed = button.onPressed;
  expect(onPressed, isNotNull, reason: key.toString());
  onPressed!();
  if (settle) {
    await tester.pumpAndSettle();
  } else {
    await tester.pump();
  }
}

/// File reads are real I/O: let the real event loop complete them before
/// pumping the widget tree again. The operation spinner animates forever, so
/// [WidgetTester.pumpAndSettle] must not be used while a request is in flight.
Future<void> _tapWithRealIo(WidgetTester tester, Finder finder) async {
  await tester.ensureVisible(finder);
  await tester.pump();
  await tester.tap(finder);
  // File.readAsBytes and the controller's async chain each need a real-event
  // loop turn plus a fake-async pump to propagate into the widget tree.
  for (var i = 0; i < 12; i++) {
    await tester.runAsync(
      () => Future<void>.delayed(const Duration(milliseconds: 10)),
    );
    await tester.pump();
  }
}

void main() {
  testWidgets('approved vendor sees real product details', (tester) async {
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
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

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.text('Products'), findsWidgets);
    expect(find.text('Apple'), findsOneWidget);
    expect(find.textContaining('Category: Fruits'), findsOneWidget);
    expect(find.textContaining('Base price (INR): 120.00'), findsOneWidget);
    expect(find.textContaining('Stock: 25'), findsOneWidget);
    expect(find.text('Manual availability: on'), findsOneWidget);
    expect(find.text('Orderable: yes'), findsOneWidget);
    expect(find.textContaining('Small — 75.00'), findsOneWidget);
    expect(
      find.textContaining("All variants share this product's stock: 25"),
      findsWidgets,
    );
    expect(find.byKey(const Key('vendor-products-add-button')), findsOneWidget);
  });

  testWidgets('catalogue rows show the server image as a 72dp thumbnail', (
    tester,
  ) async {
    const imageUrl = 'https://images.example.test/products/apple.webp';
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      return _data(<String, dynamic>{
        'products': <dynamic>[_product(imageUrl: imageUrl)],
      });
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(
      find.byWidgetPredicate(
        (widget) =>
            widget is Image &&
            widget.width == 72 &&
            widget.height == 72 &&
            widget.image is NetworkImage &&
            (widget.image as NetworkImage).url == imageUrl,
      ),
      findsOneWidget,
    );
  });

  testWidgets('empty catalogue shows an honest empty state', (tester) async {
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      return _data(<String, dynamic>{'products': <dynamic>[]});
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.text('No products yet'), findsOneWidget);
    expect(
      find.text('Add your first product to make it available to customers.'),
      findsOneWidget,
    );
    expect(find.byKey(const Key('vendor-products-add-button')), findsOneWidget);
  });

  testWidgets('load error shows retry and retry loads the catalogue', (
    tester,
  ) async {
    var attempts = 0;
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      attempts++;
      if (attempts == 1) return _error(500, 'INTERNAL');
      return _data(<String, dynamic>{
        'products': <dynamic>[_product()],
      });
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(find.byKey(const Key('retry-button')), findsOneWidget);
    expect(
      find.text('Something went wrong. Please try again.'),
      findsOneWidget,
    );
    expect(attempts, 1);

    await _tap(tester, find.byKey(const Key('retry-button')));

    expect(attempts, 2);
    expect(find.text('Apple'), findsOneWidget);
  });

  testWidgets('pending vendor sees a disabled catalogue and no writes', (
    tester,
  ) async {
    var writes = 0;
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile(status: 'pending')});
      }
      if (request.method != 'GET') writes++;
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      return _data(<String, dynamic>{
        'products': <dynamic>[_product()],
      });
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(
      find.text(
        'Your shop is not approved. Product management is disabled until an '
        'administrator approves it.',
      ),
      findsOneWidget,
    );
    expect(find.byKey(const Key('vendor-products-add-button')), findsNothing);
    expect(writes, 0);
  });

  testWidgets('403 product load shows an honest non-approved message', (
    tester,
  ) async {
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      return _error(403, 'FORBIDDEN');
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    expect(
      find.text('Your shop must be approved before you can manage products.'),
      findsOneWidget,
    );
    expect(find.byKey(const Key('vendor-products-add-button')), findsNothing);
  });

  testWidgets('create form validates then posts allowed fields', (
    tester,
  ) async {
    Map<String, dynamic>? posted;
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      if (request.url.path == '/api/v1/vendor/products' &&
          request.method == 'POST') {
        posted = jsonDecode(request.body) as Map<String, dynamic>;
        return _data(<String, dynamic>{
          'product': _product(name: posted!['name'] as String),
        }, 201);
      }
      return _data(<String, dynamic>{'products': <dynamic>[]});
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    await _tap(tester, find.byKey(const Key('vendor-products-add-button')));

    await _pressButton(tester, const Key('product-editor-save'));
    expect(find.text('Select a category.'), findsOneWidget);
    expect(find.text('Enter the product name.'), findsOneWidget);
    expect(find.text('Enter the price.'), findsOneWidget);
    expect(posted, isNull);

    final dropdown = tester.widget<DropdownButtonFormField<String>>(
      find.byKey(const Key('product-category-field')),
    );
    dropdown.onChanged!('c-1');
    await tester.pumpAndSettle();
    await tester.enterText(
      find.byKey(const Key('product-name-field')),
      'Banana',
    );
    await tester.enterText(
      find.byKey(const Key('product-description-field')),
      'Ripe',
    );
    await tester.enterText(
      find.byKey(const Key('product-price-field')),
      '60.50',
    );
    await tester.enterText(find.byKey(const Key('product-stock-field')), '30');
    await _pressButton(tester, const Key('product-editor-save'));

    expect(posted, <String, dynamic>{
      'category_id': 'c-1',
      'name': 'Banana',
      'description': 'Ripe',
      'base_price': '60.50',
      'stock_quantity': 30,
      'manual_availability': true,
    });
    expect(find.text('Product created.'), findsOneWidget);
    expect(find.text('Banana'), findsOneWidget);
  });

  testWidgets('availability, stock and confirmed soft delete work', (
    tester,
  ) async {
    var product = _product();
    final calls = <String>[];
    final bodies = <Map<String, dynamic>>[];
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      if (request.method == 'GET') {
        return _data(<String, dynamic>{
          'products': <dynamic>[product],
        });
      }
      calls.add('${request.method} ${request.url.path}');
      if (request.method == 'DELETE') {
        product = _product(softDeletedAt: '2026-01-01T00:00:00Z');
        return _data(<String, dynamic>{'product': product});
      }
      final body = jsonDecode(request.body) as Map<String, dynamic>;
      bodies.add(body);
      if (request.url.path.endsWith('/availability')) {
        final available = body['available'] as bool;
        product = _product(
          manualAvailability: available,
          orderable: available,
          available: available ? 25 : 0,
        );
      } else {
        final stock = body['stock_quantity'] as int;
        product = _product(stock: stock, available: stock);
      }
      return _data(<String, dynamic>{'product': product});
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    await _tap(
      tester,
      find.byKey(const Key('product-manual-availability-switch-p-1')),
    );
    expect(bodies.first, <String, dynamic>{'available': false});
    expect(find.text('Manual availability: off'), findsOneWidget);
    expect(find.text('Orderable: no'), findsOneWidget);
    expect(find.text('Product availability updated.'), findsOneWidget);

    await tester.enterText(
      find.byKey(const Key('product-stock-update-field-p-1')),
      '40',
    );
    await _tap(tester, find.byKey(const Key('product-stock-save-p-1')));
    expect(bodies.last, <String, dynamic>{'stock_quantity': 40});
    expect(find.textContaining('Stock: 40'), findsOneWidget);

    await _tap(tester, find.byKey(const Key('product-delete-p-1')));
    expect(find.text('Delete this product?'), findsOneWidget);
    await _tap(tester, find.byKey(const Key('product-delete-cancel')));
    expect(calls.where((call) => call.startsWith('DELETE')), isEmpty);

    await _tap(tester, find.byKey(const Key('product-delete-p-1')));
    await _tap(tester, find.byKey(const Key('product-delete-confirm')));

    expect(calls, contains('DELETE /api/v1/vendor/products/p-1'));
    expect(find.text('Deleted (hidden from customers)'), findsOneWidget);
    expect(find.text('Product deleted.'), findsOneWidget);
    expect(
      find.byKey(const Key('product-manual-availability-switch-p-1')),
      findsNothing,
    );
  });

  testWidgets('variant controls add, edit and disable without stock input', (
    tester,
  ) async {
    final variants = <Map<String, dynamic>>[_variant()];
    final calls = <String>[];
    final bodies = <Map<String, dynamic>>[];
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      if (request.method == 'GET') {
        return _data(<String, dynamic>{
          'products': <dynamic>[
            _product(variants: List<Map<String, dynamic>>.from(variants)),
          ],
        });
      }
      calls.add('${request.method} ${request.url.path}');
      var variant = variants.first;
      if (request.method == 'DELETE') {
        variant = _variant(label: 'Small', price: '75.00', active: false);
        variants[0] = variant;
      } else {
        final body = jsonDecode(request.body) as Map<String, dynamic>;
        bodies.add(body);
        variant = _variant(
          label: body['label'] as String,
          price: body['price'] as String,
        );
        if (request.method == 'POST') {
          variants.add(variant);
        } else {
          variants[0] = variant;
        }
      }
      return _data(<String, dynamic>{
        'variant': variant,
        'product': _product(
          variants: List<Map<String, dynamic>>.from(variants),
        ),
      }, request.method == 'POST' ? 201 : 200);
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();

    await _tap(tester, find.byKey(const Key('product-variant-edit-v-1')));
    await tester.enterText(
      find.byKey(const Key('variant-label-field')),
      'Large',
    );
    await tester.enterText(
      find.byKey(const Key('variant-price-field')),
      '90.50',
    );
    await _tap(tester, find.byKey(const Key('variant-editor-save')));

    expect(calls, contains('PATCH /api/v1/vendor/products/p-1/variants/v-1'));
    expect(bodies.first, <String, dynamic>{
      'label': 'Large',
      'price': '90.50',
      'active': true,
    });
    expect(find.textContaining('Large — 90.50'), findsOneWidget);
    expect(find.text('Variant updated.'), findsOneWidget);

    await _tap(tester, find.byKey(const Key('product-variant-disable-v-1')));
    expect(calls, contains('DELETE /api/v1/vendor/products/p-1/variants/v-1'));
    expect(find.text('Variant disabled.'), findsOneWidget);

    await _tap(tester, find.byKey(const Key('product-add-variant-p-1')));
    await tester.enterText(
      find.byKey(const Key('variant-label-field')),
      'Medium',
    );
    await tester.enterText(
      find.byKey(const Key('variant-price-field')),
      '80.00',
    );
    await _tap(tester, find.byKey(const Key('variant-editor-save')));

    expect(bodies.last, <String, dynamic>{
      'label': 'Medium',
      'price': '80.00',
      'active': true,
    });
    expect(find.textContaining('Medium — 80.00'), findsOneWidget);
    expect(find.text('Variant added.'), findsOneWidget);
  });

  testWidgets('503 upload shows an honest failure and no image key', (
    tester,
  ) async {
    final file = File(
      '${Directory.systemTemp.path}/vendor_agent_upload_test.jpg',
    )..writeAsBytesSync(_validImageBytes());
    addTearDown(() {
      if (file.existsSync()) file.deleteSync();
    });
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      if (request.url.path == '/api/v1/vendor/products/image-upload') {
        // MockClient normalises multipart requests into a plain Request, so the
        // boundary header is the reliable assertion here.
        expect(
          request.headers['content-type'],
          contains('multipart/form-data'),
        );
        return _error(503, 'SERVICE_UNAVAILABLE');
      }
      return _data(<String, dynamic>{'products': <dynamic>[]});
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    await _tap(tester, find.byKey(const Key('vendor-products-add-button')));
    await tester.enterText(
      find.byKey(const Key('product-image-path-field')),
      file.path,
    );
    await _tapWithRealIo(
      tester,
      find.byKey(const Key('product-image-upload-button')),
    );

    expect(
      find.text(
        'Image upload is unavailable because server storage is not configured. '
        'No image was added.',
      ),
      findsOneWidget,
    );
    expect(
      tester
          .widget<TextFormField>(
            find.byKey(const Key('product-image-key-field')),
          )
          .controller!
          .text,
      '',
    );
  });

  testWidgets('successful upload fills exactly one server-issued image key', (
    tester,
  ) async {
    final file = File('${Directory.systemTemp.path}/vendor_agent_upload_ok.jpg')
      ..writeAsBytesSync(_validImageBytes());
    addTearDown(() {
      if (file.existsSync()) file.deleteSync();
    });
    final client = MockClient((request) async {
      if (request.url.path == '/api/v1/vendor/profile') {
        return _data(<String, dynamic>{'profile': _profile()});
      }
      if (request.url.path == '/api/v1/categories') {
        return _data(<String, dynamic>{
          'categories': <dynamic>[_category()],
        });
      }
      if (request.url.path == '/api/v1/vendor/products/image-upload') {
        return _data(<String, dynamic>{
          'image': <String, dynamic>{
            'object_key': 'products/server-key.jpg',
            'content_type': 'image/jpeg',
            'byte_size': 3,
          },
        }, 201);
      }
      return _data(<String, dynamic>{'products': <dynamic>[]});
    });

    await tester.pumpWidget(_screen(client));
    await tester.pumpAndSettle();
    await _tap(tester, find.byKey(const Key('vendor-products-add-button')));
    await tester.enterText(
      find.byKey(const Key('product-image-path-field')),
      file.path,
    );
    await _tapWithRealIo(
      tester,
      find.byKey(const Key('product-image-upload-button')),
    );

    expect(
      tester
          .widget<TextFormField>(
            find.byKey(const Key('product-image-key-field')),
          )
          .controller!
          .text,
      'products/server-key.jpg',
    );
    expect(find.text('Image uploaded.'), findsOneWidget);
  });
}
