/// Aggregated provider barrel.
///
/// The canonical provider instances are declared next to the service they
/// wire. This file only re-exports them so every consumer shares the same
/// Riverpod instance. Defining them here as well (as before) created a second
/// `apiClientProvider`/`authControllerProvider` that never observed updates
/// made through the canonical providers.
library;

export 'package:customer_app/core/accessibility/tap_to_read_controller.dart';
export 'package:customer_app/core/auth/providers.dart';
export 'package:customer_app/core/localization/locale_controller.dart';
