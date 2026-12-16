import 'package:customer_app/app/theme/app_theme.dart';
import 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
import 'package:customer_app/core/auth/auth_controller.dart';
import 'package:customer_app/core/auth/providers.dart';
import 'package:customer_app/core/localization/locale_controller.dart';
import 'package:customer_app/core/network/api_exception.dart';
import 'package:customer_app/core/widgets/state_widgets.dart';
import 'package:customer_app/features/authentication/sign_in_screen.dart';
import 'package:customer_app/features/home/home_shell.dart';
import 'package:customer_app/features/onboarding/language_selection_screen.dart';
import 'package:customer_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';

class VendorSaathiCustomerApp extends ConsumerStatefulWidget {
  const VendorSaathiCustomerApp({super.key});

  @override
  ConsumerState<VendorSaathiCustomerApp> createState() =>
      _VendorSaathiCustomerAppState();
}

class _VendorSaathiCustomerAppState
    extends ConsumerState<VendorSaathiCustomerApp> {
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
      theme: buildCustomerTheme(),
      locale: ref.watch(appLocaleProvider),
      supportedLocales: AppLocalizations.supportedLocales,
      localizationsDelegates: AppLocalizations.localizationsDelegates,
      home: const _AuthGate(),
    );
  }
}

class _AuthGate extends ConsumerWidget {
  const _AuthGate();

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final l10n = AppLocalizations.of(context)!;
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
        return const HomeShell();
    }
  }
}
