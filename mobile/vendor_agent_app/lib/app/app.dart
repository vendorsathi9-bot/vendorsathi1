import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/app/role_mode/role_mode_controller.dart';
import 'package:vendor_agent_app/app/theme/app_theme.dart';
import 'package:vendor_agent_app/core/accessibility/tap_to_read_controller.dart';
import 'package:vendor_agent_app/core/auth/auth_controller.dart';
import 'package:vendor_agent_app/core/auth/auth_repository.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/localization/locale_controller.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/core/widgets/state_widgets.dart';
import 'package:vendor_agent_app/features/agent/agent_shell.dart';
import 'package:vendor_agent_app/features/authentication/sign_in_screen.dart';
import 'package:vendor_agent_app/features/onboarding/language_selection_screen.dart';
import 'package:vendor_agent_app/features/shared/forbidden_screen.dart';
import 'package:vendor_agent_app/features/vendor/vendor_shell.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';

class VendorSaathiVendorAgentApp extends ConsumerStatefulWidget {
  const VendorSaathiVendorAgentApp({super.key});

  @override
  ConsumerState<VendorSaathiVendorAgentApp> createState() =>
      _VendorSaathiVendorAgentAppState();
}

class _VendorSaathiVendorAgentAppState
    extends ConsumerState<VendorSaathiVendorAgentApp> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      ref.read(localeControllerProvider.notifier).initialize();
      ref.read(tapToReadControllerProvider.notifier).initialize();
      ref.read(authControllerProvider.notifier).restoreSession();
    });
  }

  @override
  Widget build(BuildContext context) {
    ref.listen<Locale>(appLocaleProvider, (previous, next) {
      if (previous != next) {
        ref.read(tapToReadControllerProvider.notifier).onLocaleChanged(next);
      }
    });

    return MaterialApp(
      debugShowCheckedModeBanner: false,
      onGenerateTitle: (context) => AppLocalizations.of(context)!.appName,
      theme: buildVendorAgentTheme(),
      locale: ref.watch(appLocaleProvider),
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      home: const _AuthGate(),
    );
  }
}

class _AuthGate extends ConsumerStatefulWidget {
  const _AuthGate();

  @override
  ConsumerState<_AuthGate> createState() => _AuthGateState();
}

class _AuthGateState extends ConsumerState<_AuthGate> {
  @override
  void initState() {
    super.initState();
    WidgetsBinding.instance.addPostFrameCallback((_) {
      _syncRoleMode(ref.read(authControllerProvider));
    });
  }

  void _syncRoleMode(AuthState auth) {
    final user = auth.user;
    if (auth.status == AuthStatus.authenticated && user != null) {
      ref.read(roleModeControllerProvider.notifier).syncWith(user);
    }
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    ref.listen<AuthState>(authControllerProvider, (previous, next) {
      if (previous?.user != next.user) _syncRoleMode(next);
    });

    final localeState = ref.watch(localeControllerProvider);
    if (!localeState.initialized) {
      return const Scaffold(body: AppLoadingView());
    }
    if (localeState.locale == null) {
      return const LanguageSelectionScreen();
    }

    final auth = ref.watch(authControllerProvider);
    switch (auth.status) {
      case AuthStatus.initial:
      case AuthStatus.restoring:
      case AuthStatus.signingIn:
        return const Scaffold(body: AppLoadingView());
      case AuthStatus.signedOut:
        return const SignInScreen();
      case AuthStatus.reLoginRequired:
        return Scaffold(
          body: AppErrorView(
            message: l10n.sessionExpired,
            onRetry: () =>
                ref.read(authControllerProvider.notifier).dismissReLogin(),
          ),
        );
      case AuthStatus.error:
        return Scaffold(
          body: AppErrorView(
            message: auth.failure?.localizedMessage(l10n) ?? l10n.serverError,
            onRetry: () =>
                ref.read(authControllerProvider.notifier).refreshProfile(),
          ),
        );
      case AuthStatus.authenticated:
        return _roleHome(auth.user);
    }
  }

  Widget _roleHome(AuthUser? user) {
    if (user == null) return const Scaffold(body: AppLoadingView());

    // Server roles are authoritative. A stale or locally injected mode cannot
    // grant access to the other role's shell.
    final available = user.availableModes;
    if (available.isEmpty) return const ForbiddenScreen();

    final selected = ref.watch(roleModeControllerProvider);
    final mode = selected != null && available.contains(selected)
        ? selected
        : available.first;
    return mode == RoleMode.vendor ? const VendorShell() : const AgentShell();
  }
}
