import 'package:flutter/material.dart';

/// PRD §5.2 customer palette. These source values are confirmed; do not
/// replace them with a generated seed palette.
class CustomerColors {
  static const primary = Color(0xFFF97316);
  static const soft = Color(0xFFFDBA74);
  static const cream = Color(0xFFFFF7ED);
  static const white = Color(0xFFFFFFFF);
  static const charcoal = Color(0xFF1F2937);
  static const muted = Color(0xFF6B7280);
  static const success = Color(0xFF16A34A);
  static const error = Color(0xFFEF4444);

  /// Derived shades. The PRD source tokens above remain unchanged.
  /// [primaryDeep] carries white text at AA contrast for primary actions.
  static const primaryDeep = Color(0xFFC2410C);

  /// [errorStrong] is used for compact error copy on tinted surfaces.
  static const errorStrong = Color(0xFFB91C1C);

  /// Soft brand tint for selected navigation and informational surfaces.
  static const primarySoft = Color(0xFFFFE7D1);

  /// Warm neutral used for secondary surfaces; placed on a dark surface
  /// for readable contrast — never on cream without a dark backing.
  static const surfaceSubtle = Color(0xFFFDF2E7);

  /// Warm border derived from [cream] and [charcoal].
  static const outline = Color(0xFFE7E1D8);

  /// Dark surface colour for text on cream backgrounds.
  /// Used whenever a widget's background intersects with thecream scaffold.
  static const creamTextOnBackground = Color(0xFF1F2937);

  /// Semantic status colours used beside text, never instead of it.
  static const warning = Color(0xFFA96812);
  static const info = Color(0xFF2563A6);
}

/// Four-point spacing scale shared by every customer screen.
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

/// Shape tokens. Prefer borders and surface contrast over heavy shadows.
abstract final class AppRadius {
  static const double input = 12;
  static const double button = 12;
  static const double card = 16;
  static const double dialog = 20;
  static const double thumbnail = 10;
  static const double chip = 999;
}

ThemeData buildCustomerTheme() {
  const scheme = ColorScheme.light(
    primary: CustomerColors.primaryDeep,
    onPrimary: CustomerColors.white,
    primaryContainer: CustomerColors.primarySoft,
    onPrimaryContainer: CustomerColors.charcoal,
    secondary: CustomerColors.primary,
    onSecondary: CustomerColors.charcoal,
    secondaryContainer: CustomerColors.primarySoft,
    onSecondaryContainer: CustomerColors.charcoal,

    /// Ensures text on the cream scaffold (#FFFFF7ED) remains readable.
    /// The Material3 `onSurface` maps to charcoal, but we explicitly set it
    /// here so the intent is visible in the theme definition.
    surface: CustomerColors.white,
    onSurface: CustomerColors.creamTextOnBackground,
    surfaceContainerHighest: CustomerColors.surfaceSubtle,
    onSurfaceVariant: CustomerColors.muted,
    error: CustomerColors.errorStrong,
    onError: CustomerColors.white,
    errorContainer: Color(0xFFFEE4E2),
    onErrorContainer: CustomerColors.errorStrong,
    outline: CustomerColors.outline,
    outlineVariant: Color(0xFFF0EAE1),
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
    scaffoldBackgroundColor: CustomerColors.cream,
    canvasColor: CustomerColors.cream,
    appBarTheme: AppBarTheme(
      backgroundColor: CustomerColors.white,
      foregroundColor: CustomerColors.charcoal,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      scrolledUnderElevation: 0.5,
      centerTitle: false,
      iconTheme: const IconThemeData(color: CustomerColors.charcoal, size: 24),
      titleTextStyle: textTheme.titleLarge?.copyWith(
        color: CustomerColors.charcoal,
      ),
      actionsIconTheme: const IconThemeData(color: CustomerColors.charcoal),
    ),
    cardTheme: CardThemeData(
      color: CustomerColors.white,
      surfaceTintColor: Colors.transparent,
      elevation: 0,
      margin: const EdgeInsets.only(bottom: AppSpacing.x3),
      clipBehavior: Clip.antiAlias,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.card),
        side: const BorderSide(color: CustomerColors.outline),
      ),
    ),
    filledButtonTheme: FilledButtonThemeData(
      style: FilledButton.styleFrom(
        backgroundColor: CustomerColors.primaryDeep,
        foregroundColor: CustomerColors.white,
        disabledBackgroundColor: CustomerColors.outline,
        disabledForegroundColor: CustomerColors.muted,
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
        foregroundColor: CustomerColors.charcoal,
        minimumSize: const Size.fromHeight(50),
        padding: const EdgeInsets.symmetric(horizontal: AppSpacing.x5),
        textStyle: textTheme.labelLarge,
        side: const BorderSide(color: CustomerColors.outline),
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.button),
        ),
      ),
    ),
    textButtonTheme: TextButtonThemeData(
      style: TextButton.styleFrom(
        foregroundColor: CustomerColors.primaryDeep,
        textStyle: textTheme.labelLarge,
        shape: RoundedRectangleBorder(
          borderRadius: BorderRadius.circular(AppRadius.button),
        ),
      ),
    ),
    inputDecorationTheme: InputDecorationTheme(
      filled: true,
      fillColor: CustomerColors.white,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x4,
        vertical: AppSpacing.x3,
      ),
      labelStyle: const TextStyle(color: CustomerColors.muted),
      hintStyle: const TextStyle(color: CustomerColors.muted),
      floatingLabelStyle: const TextStyle(color: CustomerColors.primaryDeep),
      errorStyle: const TextStyle(color: CustomerColors.errorStrong),
      border: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(color: CustomerColors.outline),
      ),
      enabledBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(color: CustomerColors.outline),
      ),
      focusedBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(
          color: CustomerColors.primaryDeep,
          width: 1.5,
        ),
      ),
      errorBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(color: CustomerColors.errorStrong),
      ),
      focusedErrorBorder: OutlineInputBorder(
        borderRadius: BorderRadius.circular(AppRadius.input),
        borderSide: const BorderSide(
          color: CustomerColors.errorStrong,
          width: 1.5,
        ),
      ),
    ),
    navigationBarTheme: NavigationBarThemeData(
      backgroundColor: CustomerColors.white,
      surfaceTintColor: Colors.transparent,
      indicatorColor: CustomerColors.primarySoft,
      elevation: 0,
      height: 68,
      labelBehavior: NavigationDestinationLabelBehavior.alwaysShow,
      labelTextStyle: WidgetStateProperty.resolveWith((states) {
        final selected = states.contains(WidgetState.selected);
        return textTheme.labelMedium?.copyWith(
          color: selected ? CustomerColors.primaryDeep : CustomerColors.muted,
          fontWeight: selected ? FontWeight.w600 : FontWeight.w500,
        );
      }),
      iconTheme: WidgetStateProperty.resolveWith((states) {
        final selected = states.contains(WidgetState.selected);
        return IconThemeData(
          size: 24,
          color: selected ? CustomerColors.primaryDeep : CustomerColors.muted,
        );
      }),
    ),
    chipTheme: base.chipTheme.copyWith(
      backgroundColor: CustomerColors.surfaceSubtle,
      selectedColor: CustomerColors.primarySoft,
      side: const BorderSide(color: CustomerColors.outline),
      labelStyle: textTheme.labelMedium?.copyWith(
        color: CustomerColors.charcoal,
      ),
      shape: const StadiumBorder(),
      padding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x2,
        vertical: AppSpacing.x1,
      ),
    ),
    dividerTheme: const DividerThemeData(
      color: CustomerColors.outline,
      thickness: 1,
      space: 1,
    ),
    listTileTheme: ListTileThemeData(
      iconColor: CustomerColors.muted,
      textColor: CustomerColors.charcoal,
      contentPadding: const EdgeInsets.symmetric(
        horizontal: AppSpacing.x4,
        vertical: AppSpacing.x1,
      ),
      titleTextStyle: textTheme.titleSmall,
      subtitleTextStyle: textTheme.bodySmall?.copyWith(
        color: CustomerColors.muted,
      ),
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.button),
      ),
    ),
    snackBarTheme: SnackBarThemeData(
      backgroundColor: CustomerColors.charcoal,
      contentTextStyle: textTheme.bodyMedium?.copyWith(
        color: CustomerColors.white,
      ),
      behavior: SnackBarBehavior.floating,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.button),
      ),
    ),
    dialogTheme: DialogThemeData(
      backgroundColor: CustomerColors.white,
      surfaceTintColor: Colors.transparent,
      elevation: 6,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(AppRadius.dialog),
      ),
      titleTextStyle: textTheme.titleLarge,
      contentTextStyle: textTheme.bodyMedium?.copyWith(
        color: CustomerColors.muted,
      ),
    ),
    bottomSheetTheme: const BottomSheetThemeData(
      backgroundColor: CustomerColors.white,
      surfaceTintColor: Colors.transparent,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.vertical(
          top: Radius.circular(AppRadius.dialog),
        ),
      ),
    ),
    progressIndicatorTheme: const ProgressIndicatorThemeData(
      color: CustomerColors.primaryDeep,
    ),
    segmentedButtonTheme: SegmentedButtonThemeData(
      style: ButtonStyle(
        textStyle: WidgetStatePropertyAll(textTheme.labelLarge),
        foregroundColor: WidgetStateProperty.resolveWith((states) {
          return states.contains(WidgetState.selected)
              ? CustomerColors.charcoal
              : CustomerColors.muted;
        }),
        backgroundColor: WidgetStateProperty.resolveWith((states) {
          return states.contains(WidgetState.selected)
              ? CustomerColors.primarySoft
              : CustomerColors.white;
        }),
        side: const WidgetStatePropertyAll(
          BorderSide(color: CustomerColors.outline),
        ),
      ),
    ),
    switchTheme: SwitchThemeData(
      thumbColor: const WidgetStatePropertyAll(CustomerColors.white),
      trackColor: WidgetStateProperty.resolveWith((states) {
        return states.contains(WidgetState.selected)
            ? CustomerColors.primaryDeep
            : CustomerColors.outline;
      }),
      trackOutlineColor: const WidgetStatePropertyAll(CustomerColors.outline),
    ),
    sliderTheme: base.sliderTheme.copyWith(
      activeTrackColor: CustomerColors.primaryDeep,
      thumbColor: CustomerColors.primaryDeep,
    ),
    textSelectionTheme: const TextSelectionThemeData(
      cursorColor: CustomerColors.primaryDeep,
      selectionColor: CustomerColors.primarySoft,
      selectionHandleColor: CustomerColors.primaryDeep,
    ),
  );
}
