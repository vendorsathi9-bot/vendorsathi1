import 'package:vendor_agent_app/core/auth/auth_controller.dart';
import 'package:vendor_agent_app/core/auth/auth_repository.dart';
import 'package:vendor_agent_app/core/network/api_client.dart';
import 'package:vendor_agent_app/core/storage/preferences_store.dart';
import 'package:vendor_agent_app/core/storage/token_store.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:http/http.dart' as http;

final tokenStoreProvider = Provider<TokenStore>((ref) => SecureTokenStore());

final preferencesStoreProvider = Provider<PreferencesStore>((ref) {
  // The plugin future is created lazily and awaited only by store methods.
  return SharedPreferencesStore();
});

final httpClientProvider = Provider<http.Client>((ref) {
  final client = http.Client();
  ref.onDispose(client.close);
  return client;
});

final apiClientProvider = Provider<ApiClient>((ref) {
  return ApiClient(
    ref.watch(httpClientProvider),
    ref.watch(tokenStoreProvider),
  );
});

final authRepositoryProvider = Provider<AuthRepository>((ref) {
  return AuthRepository(
    ref.watch(apiClientProvider),
    ref.watch(tokenStoreProvider),
  );
});

final authControllerProvider = NotifierProvider<AuthController, AuthState>(
  AuthController.new,
);
