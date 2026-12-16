import 'package:flutter/material.dart';

/// Provisional Vendor/Agent green identity required by the UI directive §1.2.
///
/// The owner selected a green direction but no exact approved hex values are
/// present in the repository's design documents or assets. All values live
/// here so the identity can be updated in one place after owner confirmation.
/// Action shades are AA-safe with white text and tinted surfaces.
class VendorColors {
  static const primary = Color(0xFF1E7A4C);
  static const primaryDeep = Color(0xFF146C43);
  static const primaryActionDeep = Color(0xFF0F5C36);
  static const soft = Color(0xFFE7F4EB);
  static const cream = Color(0xFFF6FBF7);
  static const white = Color(0xFFFFFFFF);
  static const charcoal = Color(0xFF14251B);
  static const brown = Color(0xFF52645A);
  static const success = Color(0xFF2F7D4F);
  static const error = Color(0xFFC62828);
  static const errorStrong = Color(0xFF9B1C1C);

  static const primarySoft = Color(0xFFE7F4EB);
  static const surfaceSubtle = Color(0xFFF0F8F2);
  static const outline = Color(0xFFD8E6DC);
  static const outlineStrong = Color(0xFFB9CFBF);
  static const warning = Color(0xFF8A5A00);
  static const info = Color(0xFF1F5F8B);
}

/// Semantic aliases used by the authentication surface. They map onto the
/// approved brand palette so no new colours are introduced.
class SemanticTokens {
  static const background = VendorColors.cream;
  static const surface = VendorColors.white;
  static const border = VendorColors.outline;
  static const textPrimary = VendorColors.charcoal;
  static const textSecondary = VendorColors.brown;
  static const primaryAction = VendorColors.primaryDeep;
  static const primaryActionDeep = VendorColors.primaryActionDeep;
  static const highlight = VendorColors.primary;
  static const negative = VendorColors.error;
  static const errorStrong = VendorColors.errorStrong;
}

abstract final class AppSpacing {
  static const double x1 = 4;
  static const double x2 = 8;
  static const double x3 = 12;
  static const double x4 = 16;
  static const double x5 = 20;
  static const double x6 = 24;
  static const double x8 = 32;
  static const double x10 = 40;
  static const double x12 = 48;
  static const double x16 = 64;
}

abstract final class AppRadius {
  static const double input = 12;
  static const double button = 12;
  static const double card = 16;
  static const double dialog = 20;
  static const double thumbnail = 10;
  static const double chip = 999;
}

ThemeData buildVendorAgentTheme() {
  const scheme = ColorScheme.light(
    primary: VendorColors.primaryActionDeep,
    onPrimary: VendorColors.white,
    primaryContainer: VendorColors.primarySoft,
    onPrimaryContainer: VendorColors.charcoal,
    secondary: VendorColors.primary,
    onSecondary: VendorColors.charcoal,
    secondaryContainer: VendorColors.primarySoft,
    onSecondaryContainer: VendorColors.charcoal,
    surface: VendorColors.white,
    onSurface: VendorColors.charcoal,
    surfaceContainerHighest: VendorColors.surfaceSubtle,
    onSurfaceVariant: VendorColors.brown,
    error: VendorColors.errorStrong,
    onError: VendorColors.white,
    errorContainer: Color(0xFFFEE4E2),
    onErrorContainer: VendorColors.errorStrong,
    outline: VendorColors.outline,
    outlineVariant: Color(0xFFE8F1EA),
  );

  final base = ThemeData(useMaterial3: true, colorScheme: scheme);
  final textTheme = base.textTheme.copyWith(
    displayLarge: const TextStyle(
      fontSize: 32,
      fontWeight: FontWeight.w700,
      height: 1.15,
    ),
    headlineLarge: const TextStyle(
      fontSize: 24,
      fontWeight: FontWeight.w700,
      height: 1.2,
    ),
    headlineMedium: const TextStyle(
      fontSize: 20,
      fontWeight: FontWeight.w600,
      height: 1.25,
    ),
    titleLarge: const TextStyle(
      fontSize: 20,
      fontWeight: FontWeight.w600,
      height: 1.25,
    ),
    titleMedium: const TextStyle(
      fontSize: 18,
      fontWeight: FontWeight.w600,
      height: 1.3,
    ),
    titleSmall: const TextStyle(
      fontSize: 16,
      fontWeight: FontWeight.w600,
      height: 1.3,
    ),
    bodyLarge: const TextStyle(fontSize: 16, height: 1.45),
    bodyMedium: const TextStyle(fontSize: 14, height: 1.45),
    bodySmall: const TextStyle(fontSize: 12, height: 1.4),
    labelLarge: const TextStyle(
      fontSize: 14,
      fontWeight: FontWeight.w600,
      height: 1.2,
    ),
    labelMedium: const TextStyle(
      fontSize: 12,
      fontWeight: FontWeight.w500,
      height: 1.2,
    ),
    labelSmall: const TextStyle(
      fontSize: 11,
      fontWeight: FontWeight.w500,
      height: 1.2,
    ),
  );

  return base.copyWith(
    textTheme: textTheme,
    scaffoldBackgroundColor: VendorColors.cream,
    canvasColor: VendorColors.cream,
    appBarTheme: AppBarTheme(
      backgroundColor: VendorColors.white,
      foregroundColor: VendorColors.charcoal,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      scrolledUnderElevation: 0.5,
      centerTitle: false,
      iconTheme: const IconThemeData(color: VendorColors.charcoal, size: 24),
      titleTextStyle: textTheme.titleLarge?.copyWith(
        color: VendorColors.charcoal,
      ),
      actionsIconTheme: const IconThemeData(color: VendorColors.charcoal),
    ),
    cardTheme: CardThemeData(
      color: VendorColors.white,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      margin: const EdgeInsets.only(bottom: AppSpacing.x3),
      clipBehavior: Clip.antiAlias,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.card),
        side: const BorderSide(color: VendorColors.outline),
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: VendorColors.primaryActionDeep,
        foregroundColor: VendorColors.white,
        disabledBackgroundColor: VendorColors.outline,
        disabledForegroundColor: VendorColors.brown,
        minimumSize: const Size.fromHeight(50),
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x5),
        textStyle: textTheme.labelLarge,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.button),
        ),
      ),
    ),
    elevatedButtonTheme: ElevatedButtonThemeData(
      style: ElevatedButton.styleFrom(
        backgroundColor: VendorColors.primaryActionDeep,
        foregroundColor: VendorColors.white,
        minimumSize: const Size.fromHeight(50),
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x5),
        textStyle: textTheme.labelLarge,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.button),
        ),
      ),
    ),
    outlinedButtonTheme: OutlinedButtonThemeData(
      style: OutlinedButton.styleFrom(
        foregroundColor: VendorColors.charcoal,
        minimumSize: const Size.fromHeight(50),
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x5),
        textStyle: textTheme.labelLarge,
        side: const BorderSide(color: VendorColors.outlineStrong),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.button),
        ),
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        foregroundColor: VendorColors.primaryActionDeep,
        textStyle: textTheme.labelLarge,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.button),
        ),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: VendorColors.white,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x4,
        vertical: AppSpacing.x3,
      ),
      labelStyle: const TextStyle(color: VendorColors.brown),
      hintStyle: const TextStyle(color: VendorColors.brown),
      floatingLabelStyle: const TextStyle(
        color: VendorColors.primaryActionDeep,
      ),
      errorStyle: const TextStyle(color: VendorColors.errorStrong),
      border: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(color: VendorColors.outline),
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(color: VendorColors.outline),
      ),
      focusedBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(
          color: VendorColors.primaryActionDeep,
          width: 1.5,
        ),
      ),
      errorBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(color: VendorColors.errorStrong),
      ),
      focusedErrorBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(
          color: VendorColors.errorStrong,
          width: 1.5,
        ),
      ),
    ),
    navigationBarTheme: NavigationBarThemeData(
      backgroundColor: VendorColors.white,
      surfaceTintColor: Colors.transparent,
      indicatorColor: VendorColors.primarySoft,
      elevation: 0,
      height: 68,
      labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
      labelTextStyle: WidgetStateProperty.resolveWith((states) {
        final selected = states.contains(WidgetState.selected);
        return textTheme.labelMedium?.copyWith(
          color: selected ? VendorColors.primaryActionDeep : VendorColors.brown,
          fontWeight: selected ? FontWeight.w600 : FontWeight.w500,
        );
      }),
      iconTheme: WidgetStateProperty.resolveWith((states) {
        final selected = states.contains(WidgetState.selected);
        return IconThemeData(
          size: 24,
          color: selected ? VendorColors.primaryActionDeep : VendorColors.brown,
        );
      }),
    ),
    chipTheme: base.chipTheme.copyWith(
      backgroundColor: VendorColors.surfaceSubtle,
      selectedColor: VendorColors.primarySoft,
      side: const BorderSide(color: VendorColors.outline),
      labelStyle: textTheme.labelMedium?.copyWith(color: VendorColors.charcoal),
      shape: const StadiumBorder(),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x2,
        vertical: AppSpacing.x1,
      ),
    ),
    dividerTheme: const DividerThemeData(
      color: VendorColors.outline,
      thickness: 1,
      space: 1,
    ),
    listTileTheme: ListTileThemeData(
      iconColor: VendorColors.brown,
      textColor: VendorColors.charcoal,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x4,
        vertical: AppSpacing.x1,
      ),
      titleTextStyle: textTheme.titleSmall,
      subtitleTextStyle: textTheme.bodySmall?.copyWith(
        color: VendorColors.brown,
      ),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.button),
      ),
    ),
    snackBarTheme: SnackBarThemeData(
      backgroundColor: VendorColors.charcoal,
      contentTextStyle: textTheme.bodyMedium?.copyWith(
        color: VendorColors.white,
      ),
      behavior: SnackBarBehavior.floating,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.button),
      ),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: VendorColors.white,
      surfaceTintColor: Colors.transparent,
      elevation: 6,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.dialog),
      ),
      titleTextStyle: textTheme.titleLarge,
      contentTextStyle: textTheme.bodyMedium?.copyWith(
        color: VendorColors.brown,
      ),
    ),
    bottomSheetTheme: const BottomSheetThemeData(
      backgroundColor: VendorColors.white,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(
          top: Radius.circular(AppRadius.dialog),
        ),
      ),
    ),
    progressIndicatorTheme: const ProgressIndicatorThemeData(
      color: VendorColors.primaryActionDeep,
    ),
    segmentedButtonTheme: SegmentedButtonThemeData(
      style: ButtonStyle(
        textStyle: WidgetStatePropertyAll(textTheme.labelLarge),
        foregroundColor: WidgetStateProperty.resolveWith((states) {
          return states.contains(WidgetState.selected)
              ? VendorColors.charcoal
              : VendorColors.brown;
        }),
        backgroundColor: WidgetStateProperty.resolveWith((states) {
          return states.contains(WidgetState.selected)
              ? VendorColors.primarySoft
              : VendorColors.white;
        }),
        side: const WidgetStatePropertyAll(
          BorderSide(color: VendorColors.outline),
        ),
      ),
    ),
    switchTheme: SwitchThemeData(
      thumbColor: const WidgetStatePropertyAll(VendorColors.white),
      trackColor: WidgetStateProperty.resolveWith((states) {
        return states.contains(WidgetState.selected)
            ? VendorColors.primaryActionDeep
            : VendorColors.outline;
      }),
      trackOutlineColor: const WidgetStatePropertyAll(VendorColors.outline),
    ),
    sliderTheme: base.sliderTheme.copyWith(
      activeTrackColor: VendorColors.primaryActionDeep,
      thumbColor: VendorColors.primaryActionDeep,
    ),
    textSelectionTheme: const TextSelectionThemeData(
      cursorColor: VendorColors.primaryActionDeep,
      selectionColor: VendorColors.primarySoft,
      selectionHandleColor: VendorColors.primaryActionDeep,
    ),
  );
}
