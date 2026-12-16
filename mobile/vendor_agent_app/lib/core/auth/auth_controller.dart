import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/role_mode/role_mode_controller.dart';
import 'package:vendor_agent_app/core/auth/auth_repository.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';

enum AuthStatus {
  initial,
  restoring,
  signingIn,
  authenticated,
  signedOut,
  reLoginRequired,
  error,
}

class AuthState {
  const AuthState({required this.status, this.user, this.failure});

  final AuthStatus status;
  final AuthUser? user;
  final ApiFailureKind? failure;

  bool get isBusy =>
      status == AuthStatus.restoring || status == AuthStatus.signingIn;
}

class AuthController extends Notifier<AuthState> {
  @override
  AuthState build() => const AuthState(status: AuthStatus.initial);

  Future<void> restoreSession() async {
    if (state.status != AuthStatus.initial) return;
    if (!await ref.read(authRepositoryProvider).hasStoredToken()) {
      state = const AuthState(status: AuthStatus.signedOut);
      return;
    }
    await refreshProfile();
  }

  Future<void> signIn(String email, String password) async {
    state = const AuthState(status: AuthStatus.signingIn);
    final repository = ref.read(authRepositoryProvider);
    try {
      final loggedInUser = await repository.login(email, password);
      try {
        state = AuthState(
          status: AuthStatus.authenticated,
          user: await repository.currentUser(),
        );
        ref.read(roleModeControllerProvider.notifier).syncWith(state.user!);
      } on ApiException catch (error) {
        if (error.kind == ApiFailureKind.unauthorized) {
          await _clearSession(repository);
          state = const AuthState(status: AuthStatus.reLoginRequired);
          return;
        }
        state = AuthState(
          status: AuthStatus.error,
          user: loggedInUser,
          failure: error.kind,
        );
      }
    } on ApiException catch (error) {
      state = AuthState(status: AuthStatus.signedOut, failure: error.kind);
    }
  }

  Future<void> refreshProfile() async {
    state = const AuthState(status: AuthStatus.restoring);
    final repository = ref.read(authRepositoryProvider);
    try {
      final user = await repository.currentUser();
      state = AuthState(status: AuthStatus.authenticated, user: user);
      ref.read(roleModeControllerProvider.notifier).syncWith(user);
    } on ApiException catch (error) {
      if (error.kind == ApiFailureKind.unauthorized) {
        await _clearSession(repository);
        state = const AuthState(status: AuthStatus.reLoginRequired);
        return;
      }
      state = AuthState(status: AuthStatus.error, failure: error.kind);
    }
  }

  void dismissReLogin() {
    state = const AuthState(status: AuthStatus.signedOut);
  }

  Future<void> signOut() async {
    await _clearSession(ref.read(authRepositoryProvider));
    state = const AuthState(status: AuthStatus.signedOut);
  }

  Future<void> _clearSession(AuthRepository repository) async {
    await repository.logout();
    ref.read(roleModeControllerProvider.notifier).reset();
  }
}
