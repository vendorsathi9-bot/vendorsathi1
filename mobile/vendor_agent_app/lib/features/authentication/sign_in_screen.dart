import 'package:vendor_agent_app/app/theme/app_theme.dart';
import 'package:vendor_agent_app/core/auth/auth_controller.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/l10n/app_localizations.dart';
import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_svg/flutter_svg.dart';

final _emailPattern = RegExp(r'^[^\s@]+@[^\s@]+\.[^\s@]+$');

class SignInScreen extends ConsumerStatefulWidget {
  const SignInScreen({super.key});

  @override
  ConsumerState<SignInScreen> createState() => _SignInScreenState();
}

class _SignInScreenState extends ConsumerState<SignInScreen> {
  final _formKey = GlobalKey<FormState>();
  final _emailController = TextEditingController();
  final _passwordController = TextEditingController();
  final _passwordFocus = FocusNode();
  bool _obscurePassword = true;

  @override
  void dispose() {
    _emailController.dispose();
    _passwordController.dispose();
    _passwordFocus.dispose();
    super.dispose();
  }

  void _submit() {
    if (!_formKey.currentState!.validate()) return;
    FocusScope.of(context).unfocus();
    ref
        .read(authControllerProvider.notifier)
        .signIn(_emailController.text.trim(), _passwordController.text);
  }

  @override
  Widget build(BuildContext context) {
    final l10n = AppLocalizations.of(context)!;
    final auth = ref.watch(authControllerProvider);
    final busy = auth.isBusy;

    String? errorMessage;
    if (auth.status == AuthStatus.signedOut && auth.failure != null) {
      // Generic message: never disclose which account detail was wrong.
      errorMessage = l10n.loginFailed;
    } else if (auth.status == AuthStatus.error) {
      errorMessage = auth.failure?.localizedMessage(l10n) ?? l10n.serverError;
    }

    return AnnotatedRegion<SystemUiOverlayStyle>(
      value: SystemUiOverlayStyle.light,
      child: Scaffold(
        backgroundColor: SemanticTokens.background,
        body: SafeArea(
          top: false,
          child: SingleChildScrollView(
            padding: const EdgeInsets.only(bottom: 24),
            child: Column(
              children: <Widget>[
                _AuthHero(l10n: l10n),
                Transform.translate(
                  offset: const Offset(0, -32),
                  child: Center(
                    child: ConstrainedBox(
                      constraints: const BoxConstraints(maxWidth: 460),
                      child: Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 20),
                        child: _SignInCard(
                          formKey: _formKey,
                          l10n: l10n,
                          emailController: _emailController,
                          passwordController: _passwordController,
                          passwordFocus: _passwordFocus,
                          obscurePassword: _obscurePassword,
                          busy: busy,
                          errorMessage: errorMessage,
                          onSubmit: _submit,
                          onTogglePassword: () {
                            setState(
                              () => _obscurePassword = !_obscurePassword,
                            );
                          },
                        ),
                      ),
                    ),
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}

class _AuthHero extends StatelessWidget {
  const _AuthHero({required this.l10n});

  final AppLocalizations l10n;

  @override
  Widget build(BuildContext context) {
    final textTheme = Theme.of(context).textTheme;
    return DecoratedBox(
      decoration: const BoxDecoration(
        gradient: LinearGradient(
          begin: Alignment.topLeft,
          end: Alignment.bottomRight,
          colors: <Color>[Color(0xFF0F172A), SemanticTokens.textPrimary],
        ),
        borderRadius: BorderRadius.vertical(bottom: Radius.circular(36)),
      ),
      child: Stack(
        children: <Widget>[
          Positioned(
            top: -70,
            right: -50,
            child: _Glow(
              size: 220,
              color: SemanticTokens.primaryAction.withValues(alpha: 0.24),
            ),
          ),
          Positioned(
            bottom: -80,
            left: -54,
            child: _Glow(
              size: 200,
              color: SemanticTokens.highlight.withValues(alpha: 0.10),
            ),
          ),
          SafeArea(
            bottom: false,
            child: Padding(
              padding: const EdgeInsets.fromLTRB(24, 22, 24, 56),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: <Widget>[
                  Row(
                    children: <Widget>[
                      _BrandMark(),
                      const SizedBox(width: 14),
                      Expanded(
                        child: Text(
                          l10n.appName,
                          style: textTheme.titleLarge?.copyWith(
                            color: Colors.white,
                            fontWeight: FontWeight.w700,
                            letterSpacing: -0.4,
                          ),
                        ),
                      ),
                    ],
                  ),
                  const SizedBox(height: 26),
                  Text(
                    l10n.partnerTagline,
                    style: textTheme.headlineSmall?.copyWith(
                      color: Colors.white,
                      fontWeight: FontWeight.w700,
                      height: 1.15,
                      letterSpacing: -0.4,
                    ),
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _BrandMark extends StatelessWidget {
  const _BrandMark();

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 52,
      height: 52,
      decoration: BoxDecoration(
        color: SemanticTokens.primaryAction,
        borderRadius: BorderRadius.circular(16),
        boxShadow: <BoxShadow>[
          BoxShadow(
            color: Colors.black.withValues(alpha: 0.28),
            blurRadius: 14,
            offset: const Offset(0, 5),
          ),
        ],
      ),
      child: ClipRRect(
        borderRadius: BorderRadius.circular(12),
        child: SvgPicture.asset(
          'assets/images/vendor_saathi_logo.svg',
          width: 28,
          height: 28,
          colorFilter: const ColorFilter.mode(
            VendorColors.charcoal,
            BlendMode.srcIn,
          ),
        ),
      ),
    );
  }
}

class _Glow extends StatelessWidget {
  const _Glow({required this.size, required this.color});

  final double size;
  final Color color;

  @override
  Widget build(BuildContext context) {
    return Container(
      width: size,
      height: size,
      decoration: BoxDecoration(shape: BoxShape.circle, color: color),
    );
  }
}

class _SignInCard extends StatelessWidget {
  const _SignInCard({
    required this.formKey,
    required this.l10n,
    required this.emailController,
    required this.passwordController,
    required this.passwordFocus,
    required this.obscurePassword,
    required this.busy,
    required this.errorMessage,
    required this.onSubmit,
    required this.onTogglePassword,
  });

  final GlobalKey<FormState> formKey;
  final AppLocalizations l10n;
  final TextEditingController emailController;
  final TextEditingController passwordController;
  final FocusNode passwordFocus;
  final bool obscurePassword;
  final bool busy;
  final String? errorMessage;
  final VoidCallback onSubmit;
  final VoidCallback onTogglePassword;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Container(
      padding: const EdgeInsets.fromLTRB(22, 24, 22, 24),
      decoration: BoxDecoration(
        color: SemanticTokens.surface,
        borderRadius: BorderRadius.circular(26),
        border: Border.all(color: SemanticTokens.border),
        boxShadow: <BoxShadow>[
          BoxShadow(
            color: SemanticTokens.textPrimary.withValues(alpha: 0.12),
            blurRadius: 36,
            offset: const Offset(0, 18),
          ),
        ],
      ),
      child: Form(
        key: formKey,
        autovalidateMode: AutovalidateMode.onUserInteraction,
        child: AutofillGroup(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.stretch,
            children: <Widget>[
              Text(
                l10n.signInTitle,
                style: theme.textTheme.headlineSmall?.copyWith(
                  fontWeight: FontWeight.w700,
                  letterSpacing: -0.3,
                ),
              ),
              const SizedBox(height: 6),
              Text(
                l10n.signInBody,
                style: theme.textTheme.bodyMedium?.copyWith(
                  color: SemanticTokens.textSecondary,
                  height: 1.45,
                ),
              ),
              const SizedBox(height: 22),
              TextFormField(
                key: const Key('email-field'),
                controller: emailController,
                enabled: !busy,
                keyboardType: TextInputType.emailAddress,
                textInputAction: TextInputAction.next,
                autofillHints: const <String>[
                  AutofillHints.email,
                  AutofillHints.username,
                ],
                onFieldSubmitted: (_) => passwordFocus.requestFocus(),
                style: TextStyle(
                  fontWeight: FontWeight.w500,
                  color: SemanticTokens.textPrimary,
                ),
                decoration: _fieldDecoration(
                  label: l10n.emailLabel,
                  icon: Icons.alternate_email_rounded,
                ),
                validator: (value) {
                  final text = value?.trim() ?? '';
                  if (text.isEmpty) {
                    return l10n.emailRequired;
                  }
                  if (!_emailPattern.hasMatch(text)) {
                    return l10n.emailInvalid;
                  }
                  return null;
                },
              ),
              const SizedBox(height: 14),
              TextFormField(
                key: const Key('password-field'),
                controller: passwordController,
                focusNode: passwordFocus,
                enabled: !busy,
                obscureText: obscurePassword,
                enableSuggestions: false,
                autocorrect: false,
                textInputAction: TextInputAction.done,
                autofillHints: const <String>[AutofillHints.password],
                onFieldSubmitted: (_) => onSubmit(),
                style: TextStyle(
                  fontWeight: FontWeight.w500,
                  color: SemanticTokens.textPrimary,
                ),
                decoration: _fieldDecoration(
                  label: l10n.passwordLabel,
                  icon: Icons.lock_outline_rounded,
                  suffixIcon: Tooltip(
                    message: obscurePassword
                        ? l10n.showPassword
                        : l10n.hidePassword,
                    child: IconButton(
                      key: const Key('toggle-password'),
                      icon: Icon(
                        obscurePassword
                            ? Icons.visibility_outlined
                            : Icons.visibility_off_outlined,
                        size: 21,
                      ),
                      color: SemanticTokens.textSecondary,
                      tooltip: obscurePassword
                          ? l10n.showPassword
                          : l10n.hidePassword,
                      onPressed: onTogglePassword,
                    ),
                  ),
                ),
                validator: (value) {
                  if (value == null || value.isEmpty) {
                    return l10n.passwordRequired;
                  }
                  return null;
                },
              ),
              if (errorMessage != null) ...<Widget>[
                const SizedBox(height: 16),
                _ErrorBanner(message: errorMessage!),
              ],
              const SizedBox(height: 22),
              _SubmitButton(l10n: l10n, busy: busy, onSubmit: onSubmit),
            ],
          ),
        ),
      ),
    );
  }
}

class _ErrorBanner extends StatelessWidget {
  const _ErrorBanner({required this.message});

  final String message;

  @override
  Widget build(BuildContext context) {
    return Semantics(
      liveRegion: true,
      child: Container(
        padding: const EdgeInsets.fromLTRB(12, 10, 12, 10),
        decoration: BoxDecoration(
          color: SemanticTokens.negative.withValues(alpha: 0.07),
          borderRadius: BorderRadius.circular(12),
          border: Border.all(
            color: SemanticTokens.negative.withValues(alpha: 0.22),
          ),
        ),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: <Widget>[
            const Icon(
              Icons.error_outline_rounded,
              size: 18,
              color: SemanticTokens.negative,
            ),
            const SizedBox(width: 8),
            Expanded(
              child: Text(
                message,
                key: const Key('sign-in-error'),
                style: const TextStyle(
                  color: SemanticTokens.errorStrong,
                  fontSize: 13.5,
                  height: 1.35,
                  fontWeight: FontWeight.w500,
                ),
              ),
            ),
          ],
        ),
      ),
    );
  }
}

class _SubmitButton extends StatelessWidget {
  const _SubmitButton({
    required this.l10n,
    required this.busy,
    required this.onSubmit,
  });

  final AppLocalizations l10n;
  final bool busy;
  final VoidCallback onSubmit;

  @override
  Widget build(BuildContext context) {
    return FilledButton(
      key: const Key('sign-in-button'),
      style: FilledButton.styleFrom(
        backgroundColor: SemanticTokens.primaryActionDeep,
        foregroundColor: SemanticTokens.surface,
        disabledBackgroundColor: SemanticTokens.primaryActionDeep.withValues(
          alpha: 0.45,
        ),
        disabledForegroundColor: SemanticTokens.surface.withValues(alpha: 0.85),
        minimumSize: const Size.fromHeight(54),
        shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(14)),
        textStyle: const TextStyle(
          fontSize: 16,
          fontWeight: FontWeight.w600,
          letterSpacing: 0.1,
        ),
      ),
      onPressed: busy ? null : onSubmit,
      child: busy
          ? Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: <Widget>[
                const SizedBox(
                  width: 18,
                  height: 18,
                  child: CircularProgressIndicator(
                    strokeWidth: 2,
                    color: SemanticTokens.surface,
                  ),
                ),
                const SizedBox(width: 12),
                Text(l10n.signingIn),
              ],
            )
          : Row(
              mainAxisAlignment: MainAxisAlignment.center,
              children: <Widget>[
                Text(l10n.signInButton),
                const SizedBox(width: 8),
                const Icon(Icons.arrow_forward_rounded, size: 19),
              ],
            ),
    );
  }
}

InputDecoration _fieldDecoration({
  required String label,
  required IconData icon,
  Widget? suffixIcon,
}) {
  return InputDecoration(
    labelText: label,
    prefixIcon: Icon(icon, size: 20, color: SemanticTokens.textSecondary),
    suffixIcon: suffixIcon,
    filled: true,
    fillColor: SemanticTokens.background,
    contentPadding: const EdgeInsets.symmetric(horizontal: 16, vertical: 18),
    labelStyle: const TextStyle(
      color: SemanticTokens.textSecondary,
      fontWeight: FontWeight.w500,
    ),
    floatingLabelStyle: const TextStyle(
      color: SemanticTokens.primaryActionDeep,
      fontWeight: FontWeight.w600,
    ),
    enabledBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(14),
      borderSide: const BorderSide(color: SemanticTokens.border),
    ),
    focusedBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(14),
      borderSide: const BorderSide(
        color: SemanticTokens.primaryAction,
        width: 1.6,
      ),
    ),
    errorBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(14),
      borderSide: const BorderSide(color: SemanticTokens.negative),
    ),
    focusedErrorBorder: OutlineInputBorder(
      borderRadius: BorderRadius.circular(14),
      borderSide: const BorderSide(color: SemanticTokens.negative, width: 1.6),
    ),
    errorStyle: const TextStyle(fontSize: 12.5),
  );
}
