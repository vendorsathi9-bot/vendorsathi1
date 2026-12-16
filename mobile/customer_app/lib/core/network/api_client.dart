import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:customer_app/core/config/api_config.dart';
import 'package:customer_app/core/network/api_exception.dart';
import 'package:customer_app/core/storage/token_store.dart';
import 'package:http/http.dart' as http;

/// Thin HTTP transport for the documented `{data, meta}` / `{error, meta}` API.
/// All calls happen here or in repositories; widgets never call the network.
class ApiClient {
  ApiClient(this._client, this._tokens, {String? baseUrl})
    : baseUrl = normalizeBaseUrl(baseUrl ?? apiBaseUrl);

  final http.Client _client;
  final TokenStore _tokens;
  final String baseUrl;

  static const _timeout = Duration(seconds: 15);

  Future<Object?> post(
    String path, {
    required Map<String, dynamic> body,
    bool authenticated = true,
    Map<String, String>? headers,
  }) {
    return _request(
      'POST',
      path,
      body: body,
      authenticated: authenticated,
      extraHeaders: headers,
    );
  }

  Future<Object?> get(String path, {Map<String, String>? headers}) =>
      _request('GET', path, extraHeaders: headers);

  Future<Object?> patch(
    String path, {
    required Map<String, dynamic> body,
    bool authenticated = true,
    Map<String, String>? headers,
  }) {
    return _request(
      'PATCH',
      path,
      body: body,
      authenticated: authenticated,
      extraHeaders: headers,
    );
  }

  Future<Object?> put(
    String path, {
    required Map<String, dynamic> body,
    bool authenticated = true,
    Map<String, String>? headers,
  }) {
    return _request(
      'PUT',
      path,
      body: body,
      authenticated: authenticated,
      extraHeaders: headers,
    );
  }

  Future<Object?> delete(String path, {bool authenticated = true}) {
    return _request('DELETE', path, authenticated: authenticated);
  }

  Future<Object?> _request(
    String method,
    String path, {
    Map<String, dynamic>? body,
    bool authenticated = true,
    Map<String, String>? extraHeaders,
  }) async {
    final uri = Uri.parse('$baseUrl$path');
    final token = authenticated ? await _tokens.readToken() : null;
    final headers = <String, String>{
      'Accept': 'application/json',
      if (body != null) 'Content-Type': 'application/json',
      if (token != null && token.isNotEmpty) 'Authorization': 'Bearer $token',
      ...?extraHeaders,
    };

    try {
      final http.Response response;
      if (method == 'POST') {
        response = await _client
            .post(uri, headers: headers, body: jsonEncode(body))
            .timeout(_timeout);
      } else if (method == 'PATCH') {
        response = await _client
            .patch(uri, headers: headers, body: jsonEncode(body))
            .timeout(_timeout);
      } else if (method == 'DELETE') {
        response = await _client
            .delete(uri, headers: headers)
            .timeout(_timeout);
      } else {
        response = await _client.get(uri, headers: headers).timeout(_timeout);
      }
      return _decode(response);
    } on ApiException {
      rethrow;
    } on SocketException {
      throw const ApiException(
        kind: ApiFailureKind.network,
        message: 'network unavailable',
      );
    } on TimeoutException {
      throw const ApiException(
        kind: ApiFailureKind.network,
        message: 'request timed out',
      );
    } catch (_) {
      throw const ApiException(
        kind: ApiFailureKind.network,
        message: 'request failed',
      );
    }
  }

  Object? _decode(http.Response response) {
    Object? payload;
    if (response.body.isNotEmpty) {
      try {
        payload = jsonDecode(response.body);
      } catch (_) {
        throw const ApiException(
          kind: ApiFailureKind.server,
          message: 'invalid response body',
        );
      }
    }

    if (response.statusCode == 401) {
      throw const ApiException(
        kind: ApiFailureKind.unauthorized,
        message: 'unauthorized',
        retryable: false,
      );
    }
    if (response.statusCode == 403) {
      throw const ApiException(
        kind: ApiFailureKind.forbidden,
        message: 'forbidden',
        retryable: false,
      );
    }
    if (response.statusCode < 200 || response.statusCode >= 300) {
      throw _errorFromPayload(payload, response.statusCode);
    }
    if (payload is Map && payload['data'] != null) {
      return payload['data'];
    }
    return payload;
  }

  ApiException _errorFromPayload(Object? payload, int statusCode) {
    if (payload is! Map) {
      return const ApiException(
        kind: ApiFailureKind.server,
        message: 'request failed',
      );
    }
    final error = payload['error'];
    if (error is! Map) {
      return const ApiException(
        kind: ApiFailureKind.server,
        message: 'request failed',
      );
    }
    final fieldErrors = <String, String>{};
    final rawFields = error['field_errors'];
    if (rawFields is Map) {
      for (final entry in rawFields.entries) {
        final value = entry.value;
        if (value is String) {
          fieldErrors[entry.key.toString()] = value;
        } else if (value is List && value.isNotEmpty) {
          fieldErrors[entry.key.toString()] = value.first.toString();
        }
      }
    }
    final message = error['message']?.toString() ?? 'request failed';
    final retryable = error['retryable'] is bool
        ? error['retryable'] as bool
        : true;
    return ApiException(
      kind: fieldErrors.isNotEmpty
          ? ApiFailureKind.validation
          : ApiFailureKind.server,
      message: message,
      fieldErrors: fieldErrors,
      retryable: retryable,
      statusCode: statusCode,
    );
  }
}
