import 'dart:async';
import 'dart:convert';
import 'dart:io';

import 'package:vendor_agent_app/core/config/api_config.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/core/storage/token_store.dart';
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

  Future<Object?> get(String path) => _request('GET', path);

  Future<Object?> patch(
    String path, {
    required Map<String, dynamic> body,
    Map<String, String>? headers,
  }) {
    return _request('PATCH', path, body: body, extraHeaders: headers);
  }

  Future<Object?> put(String path, {required Map<String, dynamic> body}) =>
      _request('PUT', path, body: body);

  Future<Object?> delete(String path) => _request('DELETE', path);

  /// Sends a single binary upload as multipart form data, reusing the same
  /// bearer token and `{data,error}` envelope handling as JSON requests.
  Future<Object?> uploadBytes(
    String path, {
    required String field,
    required List<int> bytes,
    required String fileName,
  }) async {
    final uri = Uri.parse('$baseUrl$path');
    final token = await _tokens.readToken();
    final request = http.MultipartRequest('POST', uri)
      ..headers['Accept'] = 'application/json'
      ..files.add(
        http.MultipartFile.fromBytes(field, bytes, filename: fileName),
      );
    if (token != null && token.isNotEmpty) {
      request.headers['Authorization'] = 'Bearer $token';
    }

    try {
      final streamed = await _client.send(request).timeout(_timeout);
      return _decode(await http.Response.fromStream(streamed));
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
      return ApiException(
        kind: ApiFailureKind.server,
        message: 'request failed',
        statusCode: statusCode,
      );
    }
    final error = payload['error'];
    if (error is! Map) {
      return ApiException(
        kind: ApiFailureKind.server,
        message: 'request failed',
        statusCode: statusCode,
      );
    }
    final fieldErrors = <String, String>{};
    final rawFields = error['field_errors'];
    if (rawFields is Map) {
      // Older/local envelopes used a field -> messages map.
      for (final entry in rawFields.entries) {
        final value = entry.value;
        if (value is String) {
          fieldErrors[entry.key.toString()] = value;
        } else if (value is List && value.isNotEmpty) {
          fieldErrors[entry.key.toString()] = value.first.toString();
        }
      }
    } else if (rawFields is List) {
      // The documented Go envelope is a list of {field, code, message}.
      for (final entry in rawFields) {
        if (entry is! Map) continue;
        final field = entry['field']?.toString();
        final message = entry['message']?.toString();
        if (field == null || field.isEmpty) continue;
        if (message == null || message.isEmpty) continue;
        fieldErrors[field] = message;
      }
    }
    final message = error['message']?.toString() ?? 'request failed';
    final retryable = error['retryable'] is bool
        ? error['retryable'] as bool
        : true;
    final meta = payload['meta'];
    final requestId = meta is Map ? meta['request_id']?.toString() : null;
    return ApiException(
      kind: fieldErrors.isNotEmpty
          ? ApiFailureKind.validation
          : ApiFailureKind.server,
      message: message,
      fieldErrors: fieldErrors,
      retryable: retryable,
      code: error['code']?.toString(),
      statusCode: statusCode,
      requestId: requestId == null || requestId.isEmpty ? null : requestId,
    );
  }
}
