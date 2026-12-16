import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/core/storage/token_store.dart';

class AuthUser {
  const AuthUser({
    required this.id,
    required this.name,
    required this.email,
    required this.emailVerified,
    required this.roles,
  });

  final String id;
  final String name;
  final String email;
  final bool emailVerified;
  final List<String> roles;

  factory AuthUser.fromJson(Map<String, dynamic> json) {
    final rawRoles = json['roles'];
    final roles = rawRoles is List
        ? rawRoles.map((role) => role.toString()).toList(growable: false)
        : const <String>[];
    return AuthUser(
      id: json['id']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      email: json['email']?.toString() ?? '',
      emailVerified: json['email_verified'] is bool
          ? json['email_verified'] as bool
          : false,
      roles: roles,
    );
  }

  Map<String, dynamic> toJson() => <String, dynamic>{
    'id': id,
    'name': name,
    'email': email,
    'email_verified': emailVerified,
    'roles': roles,
  };
}

class AuthRepository {
  AuthRepository(this._api, this._tokens);

  final ApiClient _api;
  final TokenStore _tokens;

  Future<bool> hasStoredToken() async {
    final token = await _tokens.readToken();
    return token != null && token.isNotEmpty;
  }

  /// Signs in and stores the access token. The refresh cookie is HttpOnly and
  /// is deliberately not handled by this client.
  Future<AuthUser> login(String email, String password) async {
    final data = await _api.post(
      '/auth/login',
      body: <String, dynamic>{'email': email, 'password': password},
      authenticated: false,
    );
    if (data is! Map) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'malformed login response',
      );
    }
    final token = data['access_token']?.toString() ?? '';
    if (token.isEmpty) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'missing access token',
      );
    }
    await _tokens.saveToken(token);
    return AuthUser.fromJson(_asMap(data['user']));
  }

  /// Roles returned here are authoritative for client-side navigation.
  Future<AuthUser> currentUser() async {
    final data = await _api.get('/auth/me');
    if (data is! Map) {
      throw const ApiException(
        kind: ApiFailureKind.server,
        message: 'malformed profile response',
      );
    }
    return AuthUser.fromJson(_asMap(data['user']));
  }

  Future<void> logout() => _tokens.clearToken();

  Map<String, dynamic> _asMap(Object? value) =>
      value is Map ? Map<String, dynamic>.from(value) : <String, dynamic>{};
}
