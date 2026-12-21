import 'dart:async';

import 'package:flutter/foundation.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_localizations/flutter_localizations.dart';
import 'package:intl/intl.dart' as intl;

import 'app_localizations_en.dart';
import 'app_localizations_hi.dart';
import 'app_localizations_kn.dart';

// ignore_for_file: type=lint

/// Callers can lookup localized strings with an instance of AppLocalizations
/// returned by `AppLocalizations.of(context)`.
///
/// Applications need to include `AppLocalizations.delegate()` in their app's
/// `localizationDelegates` list, and the locales they support in the app's
/// `supportedLocales` list. For example:
///
/// ```dart
/// import 'l10n/app_localizations.dart';
///
/// return MaterialApp(
///   localizationsDelegates: AppLocalizations.localizationsDelegates,
///   supportedLocales: AppLocalizations.supportedLocales,
///   home: MyApplicationHome(),
/// );
/// ```
///
/// ## Update pubspec.yaml
///
/// Please make sure to update your pubspec.yaml to include the following
/// packages:
///
/// ```yaml
/// dependencies:
///   # Internationalization support.
///   flutter_localizations:
///     sdk: flutter
///   intl: any # Use the pinned version from flutter_localizations
///
///   # Rest of dependencies
/// ```
///
/// ## iOS Applications
///
/// iOS applications define key application metadata, including supported
/// locales, in an Info.plist file that is built into the application bundle.
/// To configure the locales supported by your app, you’ll need to edit this
/// file.
///
/// First, open your project’s ios/Runner.xcworkspace Xcode workspace file.
/// Then, in the Project Navigator, open the Info.plist file under the Runner
/// project’s Runner folder.
///
/// Next, select the Information Property List item, select Add Item from the
/// Editor menu, then select Localizations from the pop-up menu.
///
/// Select and expand the newly-created Localizations item then, for each
/// locale your application supports, add a new item and select the locale
/// you wish to add from the pop-up menu in the Value field. This list should
/// be consistent with the languages listed in the AppLocalizations.supportedLocales
/// property.
abstract class AppLocalizations {
  AppLocalizations(String locale)
    : localeName = intl.Intl.canonicalizedLocale(locale.toString());

  final String localeName;

  static AppLocalizations? of(BuildContext context) {
    return Localizations.of<AppLocalizations>(context, AppLocalizations);
  }

  static const LocalizationsDelegate<AppLocalizations> delegate =
      _AppLocalizationsDelegate();

  /// A list of this localizations delegate along with the default localizations
  /// delegates.
  ///
  /// Returns a list of localizations delegates containing this delegate along with
  /// GlobalMaterialLocalizations.delegate, GlobalCupertinoLocalizations.delegate,
  /// and GlobalWidgetsLocalizations.delegate.
  ///
  /// Additional delegates can be added by appending to this list in
  /// MaterialApp. This list does not have to be used at all if a custom list
  /// of delegates is preferred or required.
  static const List<LocalizationsDelegate<dynamic>> localizationsDelegates =
      <LocalizationsDelegate<dynamic>>[
        delegate,
        GlobalMaterialLocalizations.delegate,
        GlobalCupertinoLocalizations.delegate,
        GlobalWidgetsLocalizations.delegate,
      ];

  /// A list of this localizations delegate's supported locales.
  static const List<Locale> supportedLocales = <Locale>[
    Locale('en'),
    Locale('hi'),
    Locale('kn'),
  ];

  /// No description provided for @appName.
  ///
  /// In en, this message translates to:
  /// **'VendorSaathi'**
  String get appName;

  /// No description provided for @tagline.
  ///
  /// In en, this message translates to:
  /// **'Local Vendors • Fresh Daily'**
  String get tagline;

  /// No description provided for @chooseLanguage.
  ///
  /// In en, this message translates to:
  /// **'Choose your language'**
  String get chooseLanguage;

  /// No description provided for @chooseLanguageBody.
  ///
  /// In en, this message translates to:
  /// **'Select the language you want to use in this app.'**
  String get chooseLanguageBody;

  /// No description provided for @languageEnglish.
  ///
  /// In en, this message translates to:
  /// **'English'**
  String get languageEnglish;

  /// No description provided for @languageKannada.
  ///
  /// In en, this message translates to:
  /// **'ಕನ್ನಡ'**
  String get languageKannada;

  /// No description provided for @languageHindi.
  ///
  /// In en, this message translates to:
  /// **'हिन्दी'**
  String get languageHindi;

  /// No description provided for @continueLabel.
  ///
  /// In en, this message translates to:
  /// **'Continue'**
  String get continueLabel;

  /// No description provided for @signInTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign in'**
  String get signInTitle;

  /// No description provided for @signInBody.
  ///
  /// In en, this message translates to:
  /// **'Sign in to continue to VendorSaathi.'**
  String get signInBody;

  /// No description provided for @emailLabel.
  ///
  /// In en, this message translates to:
  /// **'Email address'**
  String get emailLabel;

  /// No description provided for @passwordLabel.
  ///
  /// In en, this message translates to:
  /// **'Password'**
  String get passwordLabel;

  /// No description provided for @showPassword.
  ///
  /// In en, this message translates to:
  /// **'Show password'**
  String get showPassword;

  /// No description provided for @hidePassword.
  ///
  /// In en, this message translates to:
  /// **'Hide password'**
  String get hidePassword;

  /// No description provided for @signInButton.
  ///
  /// In en, this message translates to:
  /// **'Sign in'**
  String get signInButton;

  /// No description provided for @signingIn.
  ///
  /// In en, this message translates to:
  /// **'Signing in…'**
  String get signingIn;

  /// No description provided for @emailRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter your email address.'**
  String get emailRequired;

  /// No description provided for @emailInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid email address.'**
  String get emailInvalid;

  /// No description provided for @passwordRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter your password.'**
  String get passwordRequired;

  /// No description provided for @loginFailed.
  ///
  /// In en, this message translates to:
  /// **'Unable to sign in. Check your details and try again.'**
  String get loginFailed;

  /// No description provided for @networkError.
  ///
  /// In en, this message translates to:
  /// **'No internet connection. Check your connection and try again.'**
  String get networkError;

  /// No description provided for @serverError.
  ///
  /// In en, this message translates to:
  /// **'Something went wrong. Please try again.'**
  String get serverError;

  /// No description provided for @retry.
  ///
  /// In en, this message translates to:
  /// **'Retry'**
  String get retry;

  /// No description provided for @sessionExpired.
  ///
  /// In en, this message translates to:
  /// **'Your session has expired. Please sign in again.'**
  String get sessionExpired;

  /// No description provided for @signOut.
  ///
  /// In en, this message translates to:
  /// **'Sign out'**
  String get signOut;

  /// No description provided for @homeTab.
  ///
  /// In en, this message translates to:
  /// **'Home'**
  String get homeTab;

  /// No description provided for @exploreTab.
  ///
  /// In en, this message translates to:
  /// **'Explore'**
  String get exploreTab;

  /// No description provided for @cartTab.
  ///
  /// In en, this message translates to:
  /// **'Cart'**
  String get cartTab;

  /// No description provided for @ordersTab.
  ///
  /// In en, this message translates to:
  /// **'Orders'**
  String get ordersTab;

  /// No description provided for @profileTab.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get profileTab;

  /// No description provided for @notImplementedTitle.
  ///
  /// In en, this message translates to:
  /// **'Not implemented yet'**
  String get notImplementedTitle;

  /// No description provided for @notImplementedBody.
  ///
  /// In en, this message translates to:
  /// **'This section is not available in this slice. No data is shown.'**
  String get notImplementedBody;

  /// No description provided for @loading.
  ///
  /// In en, this message translates to:
  /// **'Loading…'**
  String get loading;

  /// No description provided for @emptyTitle.
  ///
  /// In en, this message translates to:
  /// **'Nothing here yet'**
  String get emptyTitle;

  /// No description provided for @emptyBody.
  ///
  /// In en, this message translates to:
  /// **'There is no data to display yet.'**
  String get emptyBody;

  /// No description provided for @errorTitle.
  ///
  /// In en, this message translates to:
  /// **'Could not load this section'**
  String get errorTitle;

  /// No description provided for @forbiddenTitle.
  ///
  /// In en, this message translates to:
  /// **'No access'**
  String get forbiddenTitle;

  /// No description provided for @forbiddenBody.
  ///
  /// In en, this message translates to:
  /// **'This account does not have access to this app. Admin tools are available on the web.'**
  String get forbiddenBody;

  /// No description provided for @vendorMode.
  ///
  /// In en, this message translates to:
  /// **'Vendor mode'**
  String get vendorMode;

  /// No description provided for @agentMode.
  ///
  /// In en, this message translates to:
  /// **'Delivery agent mode'**
  String get agentMode;

  /// No description provided for @roleModeTitle.
  ///
  /// In en, this message translates to:
  /// **'Role mode'**
  String get roleModeTitle;

  /// No description provided for @switchMode.
  ///
  /// In en, this message translates to:
  /// **'Switch mode'**
  String get switchMode;

  /// No description provided for @dashboardTab.
  ///
  /// In en, this message translates to:
  /// **'Dashboard'**
  String get dashboardTab;

  /// No description provided for @productsTab.
  ///
  /// In en, this message translates to:
  /// **'Products'**
  String get productsTab;

  /// No description provided for @customersTab.
  ///
  /// In en, this message translates to:
  /// **'Customers / Udhaar'**
  String get customersTab;

  /// No description provided for @reportsTab.
  ///
  /// In en, this message translates to:
  /// **'Reports'**
  String get reportsTab;

  /// No description provided for @weatherTab.
  ///
  /// In en, this message translates to:
  /// **'Weather'**
  String get weatherTab;

  /// No description provided for @deliveryRequestsTab.
  ///
  /// In en, this message translates to:
  /// **'Delivery requests'**
  String get deliveryRequestsTab;

  /// No description provided for @activeDeliveriesTab.
  ///
  /// In en, this message translates to:
  /// **'Active deliveries'**
  String get activeDeliveriesTab;

  /// No description provided for @earningsTab.
  ///
  /// In en, this message translates to:
  /// **'Earnings'**
  String get earningsTab;

  /// No description provided for @availabilityTab.
  ///
  /// In en, this message translates to:
  /// **'Availability'**
  String get availabilityTab;

  /// No description provided for @settingsTitle.
  ///
  /// In en, this message translates to:
  /// **'Settings'**
  String get settingsTitle;

  /// No description provided for @languageSection.
  ///
  /// In en, this message translates to:
  /// **'Language'**
  String get languageSection;

  /// No description provided for @accessibilitySection.
  ///
  /// In en, this message translates to:
  /// **'Accessibility'**
  String get accessibilitySection;

  /// No description provided for @tapToReadLabel.
  ///
  /// In en, this message translates to:
  /// **'Tap-to-Read'**
  String get tapToReadLabel;

  /// No description provided for @tapToReadSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Speak the label of a supported item when you tap it. Off by default.'**
  String get tapToReadSubtitle;

  /// No description provided for @tapToReadUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Tap-to-Read is on, but no speech adapter is installed in this build. Labels are not spoken.'**
  String get tapToReadUnavailable;

  /// No description provided for @stopReading.
  ///
  /// In en, this message translates to:
  /// **'Stop reading'**
  String get stopReading;

  /// No description provided for @speechRate.
  ///
  /// In en, this message translates to:
  /// **'Speech rate'**
  String get speechRate;

  /// No description provided for @slow.
  ///
  /// In en, this message translates to:
  /// **'Slow'**
  String get slow;

  /// No description provided for @normal.
  ///
  /// In en, this message translates to:
  /// **'Normal'**
  String get normal;

  /// No description provided for @fast.
  ///
  /// In en, this message translates to:
  /// **'Fast'**
  String get fast;

  /// No description provided for @profileSettingsTab.
  ///
  /// In en, this message translates to:
  /// **'Profile & settings'**
  String get profileSettingsTab;

  /// No description provided for @roleMismatch.
  ///
  /// In en, this message translates to:
  /// **'Your account does not have the role needed for this section.'**
  String get roleMismatch;

  /// No description provided for @reLogin.
  ///
  /// In en, this message translates to:
  /// **'Sign in again'**
  String get reLogin;

  /// No description provided for @sessionRestoreFailed.
  ///
  /// In en, this message translates to:
  /// **'We could not verify your session. Please sign in again.'**
  String get sessionRestoreFailed;

  /// No description provided for @loginGenericTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign-in problem'**
  String get loginGenericTitle;

  /// No description provided for @addressTitle.
  ///
  /// In en, this message translates to:
  /// **'Delivery Address'**
  String get addressTitle;

  /// No description provided for @addressSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Manage your delivery address for faster checkout'**
  String get addressSubtitle;

  /// No description provided for @addressHouseBuildingLabel.
  ///
  /// In en, this message translates to:
  /// **'House/Building *'**
  String get addressHouseBuildingLabel;

  /// No description provided for @addressHouseBuildingHint.
  ///
  /// In en, this message translates to:
  /// **'e.g., 12, Example Building'**
  String get addressHouseBuildingHint;

  /// No description provided for @addressStreetLabel.
  ///
  /// In en, this message translates to:
  /// **'Street *'**
  String get addressStreetLabel;

  /// No description provided for @addressStreetHint.
  ///
  /// In en, this message translates to:
  /// **'e.g., Main Road'**
  String get addressStreetHint;

  /// No description provided for @addressLocalityLabel.
  ///
  /// In en, this message translates to:
  /// **'Locality *'**
  String get addressLocalityLabel;

  /// No description provided for @addressLocalityHint.
  ///
  /// In en, this message translates to:
  /// **'e.g., Example Locality'**
  String get addressLocalityHint;

  /// No description provided for @addressCityLabel.
  ///
  /// In en, this message translates to:
  /// **'City *'**
  String get addressCityLabel;

  /// No description provided for @addressCityHint.
  ///
  /// In en, this message translates to:
  /// **'e.g., Mysuru'**
  String get addressCityHint;

  /// No description provided for @addressStateLabel.
  ///
  /// In en, this message translates to:
  /// **'State *'**
  String get addressStateLabel;

  /// No description provided for @addressStateHint.
  ///
  /// In en, this message translates to:
  /// **'e.g., Karnataka'**
  String get addressStateHint;

  /// No description provided for @addressPincodeLabel.
  ///
  /// In en, this message translates to:
  /// **'PIN Code *'**
  String get addressPincodeLabel;

  /// No description provided for @addressPincodeHint.
  ///
  /// In en, this message translates to:
  /// **'e.g., 570001'**
  String get addressPincodeHint;

  /// No description provided for @addressSaveButton.
  ///
  /// In en, this message translates to:
  /// **'Save Address'**
  String get addressSaveButton;

  /// No description provided for @addressSaving.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get addressSaving;

  /// No description provided for @addressSaved.
  ///
  /// In en, this message translates to:
  /// **'Address saved successfully'**
  String get addressSaved;

  /// No description provided for @addressDeleteButton.
  ///
  /// In en, this message translates to:
  /// **'Delete Address'**
  String get addressDeleteButton;

  /// No description provided for @addressDeleteConfirm.
  ///
  /// In en, this message translates to:
  /// **'Are you sure you want to delete your saved address?'**
  String get addressDeleteConfirm;

  /// No description provided for @addressDeleted.
  ///
  /// In en, this message translates to:
  /// **'Address deleted'**
  String get addressDeleted;

  /// No description provided for @addressNotFound.
  ///
  /// In en, this message translates to:
  /// **'No address saved yet'**
  String get addressNotFound;

  /// No description provided for @addressPincodeInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid 6-digit PIN code'**
  String get addressPincodeInvalid;

  /// No description provided for @addressFieldRequired.
  ///
  /// In en, this message translates to:
  /// **'This field is required'**
  String get addressFieldRequired;

  /// No description provided for @exploreSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search vendors or products…'**
  String get exploreSearchHint;

  /// No description provided for @exploreCategoryFilter.
  ///
  /// In en, this message translates to:
  /// **'Filter by category'**
  String get exploreCategoryFilter;

  /// No description provided for @exploreFulfilmentFilter.
  ///
  /// In en, this message translates to:
  /// **'Delivery / Pickup'**
  String get exploreFulfilmentFilter;

  /// No description provided for @exploreDelivery.
  ///
  /// In en, this message translates to:
  /// **'Delivery'**
  String get exploreDelivery;

  /// No description provided for @explorePickup.
  ///
  /// In en, this message translates to:
  /// **'Pickup'**
  String get explorePickup;

  /// No description provided for @exploreNoVendors.
  ///
  /// In en, this message translates to:
  /// **'No vendors found'**
  String get exploreNoVendors;

  /// No description provided for @exploreNoProducts.
  ///
  /// In en, this message translates to:
  /// **'No products found'**
  String get exploreNoProducts;

  /// No description provided for @exploreLoadMore.
  ///
  /// In en, this message translates to:
  /// **'Load more'**
  String get exploreLoadMore;

  /// No description provided for @exploreVendorDistance.
  ///
  /// In en, this message translates to:
  /// **'{distance} km away'**
  String exploreVendorDistance(Object distance);

  /// No description provided for @exploreVendorOnline.
  ///
  /// In en, this message translates to:
  /// **'Online'**
  String get exploreVendorOnline;

  /// No description provided for @exploreVendorOffline.
  ///
  /// In en, this message translates to:
  /// **'Offline'**
  String get exploreVendorOffline;

  /// No description provided for @exploreVendorClosed.
  ///
  /// In en, this message translates to:
  /// **'Closed for orders'**
  String get exploreVendorClosed;

  /// No description provided for @exploreOpenNow.
  ///
  /// In en, this message translates to:
  /// **'Open now'**
  String get exploreOpenNow;

  /// No description provided for @exploreClosedNow.
  ///
  /// In en, this message translates to:
  /// **'Closed now'**
  String get exploreClosedNow;

  /// No description provided for @productAddToCart.
  ///
  /// In en, this message translates to:
  /// **'Add to Cart'**
  String get productAddToCart;

  /// No description provided for @productInCart.
  ///
  /// In en, this message translates to:
  /// **'In Cart'**
  String get productInCart;

  /// No description provided for @productOutOfStock.
  ///
  /// In en, this message translates to:
  /// **'Out of Stock'**
  String get productOutOfStock;

  /// No description provided for @productUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Unavailable'**
  String get productUnavailable;

  /// No description provided for @productSelectVariant.
  ///
  /// In en, this message translates to:
  /// **'Select variant'**
  String get productSelectVariant;

  /// No description provided for @productQuantity.
  ///
  /// In en, this message translates to:
  /// **'Quantity'**
  String get productQuantity;

  /// No description provided for @productDescription.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get productDescription;

  /// No description provided for @productCategory.
  ///
  /// In en, this message translates to:
  /// **'Category'**
  String get productCategory;

  /// No description provided for @productPrice.
  ///
  /// In en, this message translates to:
  /// **'Price'**
  String get productPrice;

  /// No description provided for @cartTitle.
  ///
  /// In en, this message translates to:
  /// **'Your Cart'**
  String get cartTitle;

  /// No description provided for @cartEmpty.
  ///
  /// In en, this message translates to:
  /// **'Your cart is empty'**
  String get cartEmpty;

  /// No description provided for @cartEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Add items from a vendor to get started'**
  String get cartEmptyBody;

  /// No description provided for @cartItemSubtotal.
  ///
  /// In en, this message translates to:
  /// **'Subtotal'**
  String get cartItemSubtotal;

  /// No description provided for @cartDeliveryFee.
  ///
  /// In en, this message translates to:
  /// **'Delivery Fee'**
  String get cartDeliveryFee;

  /// No description provided for @cartPickupFee.
  ///
  /// In en, this message translates to:
  /// **'Pickup Fee'**
  String get cartPickupFee;

  /// No description provided for @cartTotal.
  ///
  /// In en, this message translates to:
  /// **'Total'**
  String get cartTotal;

  /// No description provided for @cartCheckoutButton.
  ///
  /// In en, this message translates to:
  /// **'Proceed to Checkout'**
  String get cartCheckoutButton;

  /// No description provided for @cartCheckingOut.
  ///
  /// In en, this message translates to:
  /// **'Checking out…'**
  String get cartCheckingOut;

  /// No description provided for @cartFulfilmentDelivery.
  ///
  /// In en, this message translates to:
  /// **'Delivery'**
  String get cartFulfilmentDelivery;

  /// No description provided for @cartFulfilmentPickup.
  ///
  /// In en, this message translates to:
  /// **'Pickup'**
  String get cartFulfilmentPickup;

  /// No description provided for @cartFulfilmentLabel.
  ///
  /// In en, this message translates to:
  /// **'Fulfilment Type'**
  String get cartFulfilmentLabel;

  /// No description provided for @cartValidateError.
  ///
  /// In en, this message translates to:
  /// **'Cart validation failed'**
  String get cartValidateError;

  /// No description provided for @cartMixedVendorError.
  ///
  /// In en, this message translates to:
  /// **'Cart contains items from multiple vendors. Please clear cart first.'**
  String get cartMixedVendorError;

  /// No description provided for @cartKeepCurrent.
  ///
  /// In en, this message translates to:
  /// **'Keep current cart'**
  String get cartKeepCurrent;

  /// No description provided for @cartReplace.
  ///
  /// In en, this message translates to:
  /// **'Replace cart'**
  String get cartReplace;

  /// No description provided for @cartQuantityError.
  ///
  /// In en, this message translates to:
  /// **'Quantity must be at least 1'**
  String get cartQuantityError;

  /// No description provided for @cartStockError.
  ///
  /// In en, this message translates to:
  /// **'Not enough stock available'**
  String get cartStockError;

  /// No description provided for @cartServiceabilityError.
  ///
  /// In en, this message translates to:
  /// **'Delivery not available to your address'**
  String get cartServiceabilityError;

  /// No description provided for @cartRemoveItem.
  ///
  /// In en, this message translates to:
  /// **'Remove'**
  String get cartRemoveItem;

  /// No description provided for @cartUpdateQuantity.
  ///
  /// In en, this message translates to:
  /// **'Update quantity'**
  String get cartUpdateQuantity;

  /// No description provided for @checkoutTitle.
  ///
  /// In en, this message translates to:
  /// **'Checkout'**
  String get checkoutTitle;

  /// No description provided for @checkoutAddressSection.
  ///
  /// In en, this message translates to:
  /// **'Delivery Address'**
  String get checkoutAddressSection;

  /// No description provided for @checkoutPaymentSection.
  ///
  /// In en, this message translates to:
  /// **'Payment Method'**
  String get checkoutPaymentSection;

  /// No description provided for @checkoutPaymentUpi.
  ///
  /// In en, this message translates to:
  /// **'UPI'**
  String get checkoutPaymentUpi;

  /// No description provided for @checkoutPaymentCash.
  ///
  /// In en, this message translates to:
  /// **'Cash on Delivery'**
  String get checkoutPaymentCash;

  /// No description provided for @checkoutOrderSummary.
  ///
  /// In en, this message translates to:
  /// **'Order Summary'**
  String get checkoutOrderSummary;

  /// No description provided for @checkoutPlaceOrder.
  ///
  /// In en, this message translates to:
  /// **'Place Order'**
  String get checkoutPlaceOrder;

  /// No description provided for @checkoutPlacingOrder.
  ///
  /// In en, this message translates to:
  /// **'Placing order…'**
  String get checkoutPlacingOrder;

  /// No description provided for @checkoutOrderPlaced.
  ///
  /// In en, this message translates to:
  /// **'Order placed successfully'**
  String get checkoutOrderPlaced;

  /// No description provided for @checkoutOrderFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed to place order'**
  String get checkoutOrderFailed;

  /// No description provided for @ordersTitle.
  ///
  /// In en, this message translates to:
  /// **'My Orders'**
  String get ordersTitle;

  /// No description provided for @ordersEmpty.
  ///
  /// In en, this message translates to:
  /// **'No orders yet'**
  String get ordersEmpty;

  /// No description provided for @ordersEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Your placed orders will appear here'**
  String get ordersEmptyBody;

  /// No description provided for @orderStatusPlaced.
  ///
  /// In en, this message translates to:
  /// **'Order Placed'**
  String get orderStatusPlaced;

  /// No description provided for @orderStatusConfirmed.
  ///
  /// In en, this message translates to:
  /// **'Confirmed'**
  String get orderStatusConfirmed;

  /// No description provided for @orderStatusPreparing.
  ///
  /// In en, this message translates to:
  /// **'Preparing'**
  String get orderStatusPreparing;

  /// No description provided for @orderStatusReady.
  ///
  /// In en, this message translates to:
  /// **'Ready for Pickup'**
  String get orderStatusReady;

  /// No description provided for @orderStatusOutForDelivery.
  ///
  /// In en, this message translates to:
  /// **'Out for Delivery'**
  String get orderStatusOutForDelivery;

  /// No description provided for @orderStatusDelivered.
  ///
  /// In en, this message translates to:
  /// **'Delivered'**
  String get orderStatusDelivered;

  /// No description provided for @orderStatusCancelled.
  ///
  /// In en, this message translates to:
  /// **'Cancelled'**
  String get orderStatusCancelled;

  /// No description provided for @orderStatusRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected by Vendor'**
  String get orderStatusRejected;

  /// No description provided for @orderPaymentPending.
  ///
  /// In en, this message translates to:
  /// **'Payment Pending'**
  String get orderPaymentPending;

  /// No description provided for @orderPaymentPaid.
  ///
  /// In en, this message translates to:
  /// **'Paid'**
  String get orderPaymentPaid;

  /// No description provided for @orderPaymentFailed.
  ///
  /// In en, this message translates to:
  /// **'Payment Failed'**
  String get orderPaymentFailed;

  /// No description provided for @serviceabilityTitle.
  ///
  /// In en, this message translates to:
  /// **'Check Serviceability'**
  String get serviceabilityTitle;

  /// No description provided for @serviceabilityPincodeLabel.
  ///
  /// In en, this message translates to:
  /// **'Enter PIN Code'**
  String get serviceabilityPincodeLabel;

  /// No description provided for @serviceabilityCheckButton.
  ///
  /// In en, this message translates to:
  /// **'Check'**
  String get serviceabilityCheckButton;

  /// No description provided for @serviceabilityChecking.
  ///
  /// In en, this message translates to:
  /// **'Checking…'**
  String get serviceabilityChecking;

  /// No description provided for @serviceabilityAvailable.
  ///
  /// In en, this message translates to:
  /// **'Delivery available to this PIN code'**
  String get serviceabilityAvailable;

  /// No description provided for @serviceabilityUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Delivery not available to this PIN code'**
  String get serviceabilityUnavailable;

  /// No description provided for @serviceabilityError.
  ///
  /// In en, this message translates to:
  /// **'Could not check serviceability'**
  String get serviceabilityError;

  /// No description provided for @pincodeManagementTitle.
  ///
  /// In en, this message translates to:
  /// **'Service PIN Codes'**
  String get pincodeManagementTitle;

  /// No description provided for @pincodeAddLabel.
  ///
  /// In en, this message translates to:
  /// **'Add PIN Code'**
  String get pincodeAddLabel;

  /// No description provided for @pincodeAddHint.
  ///
  /// In en, this message translates to:
  /// **'Enter 6-digit PIN code'**
  String get pincodeAddHint;

  /// No description provided for @pincodeAddButton.
  ///
  /// In en, this message translates to:
  /// **'Add'**
  String get pincodeAddButton;

  /// No description provided for @pincodeActive.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get pincodeActive;

  /// No description provided for @pincodeInactive.
  ///
  /// In en, this message translates to:
  /// **'Inactive'**
  String get pincodeInactive;

  /// No description provided for @pincodeDeleteConfirm.
  ///
  /// In en, this message translates to:
  /// **'Deactivate this PIN code?'**
  String get pincodeDeleteConfirm;

  /// No description provided for @profileTitle.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get profileTitle;

  /// No description provided for @profileEditButton.
  ///
  /// In en, this message translates to:
  /// **'Edit Profile'**
  String get profileEditButton;

  /// No description provided for @profileNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Name'**
  String get profileNameLabel;

  /// No description provided for @profileSave.
  ///
  /// In en, this message translates to:
  /// **'Save name'**
  String get profileSave;

  /// No description provided for @profileCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get profileCancel;

  /// No description provided for @profileSaved.
  ///
  /// In en, this message translates to:
  /// **'Name updated'**
  String get profileSaved;

  /// No description provided for @profileNameRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter a name (up to 160 characters)'**
  String get profileNameRequired;

  /// No description provided for @profileEmailLabel.
  ///
  /// In en, this message translates to:
  /// **'Email'**
  String get profileEmailLabel;

  /// No description provided for @profilePhoneLabel.
  ///
  /// In en, this message translates to:
  /// **'Phone'**
  String get profilePhoneLabel;

  /// No description provided for @profileAddressSection.
  ///
  /// In en, this message translates to:
  /// **'Saved Address'**
  String get profileAddressSection;

  /// No description provided for @profileNoAddress.
  ///
  /// In en, this message translates to:
  /// **'No address saved'**
  String get profileNoAddress;

  /// No description provided for @profileAddAddress.
  ///
  /// In en, this message translates to:
  /// **'Add Address'**
  String get profileAddAddress;

  /// No description provided for @profileLanguageSection.
  ///
  /// In en, this message translates to:
  /// **'Language'**
  String get profileLanguageSection;

  /// No description provided for @profileAccessibilitySection.
  ///
  /// In en, this message translates to:
  /// **'Accessibility'**
  String get profileAccessibilitySection;

  /// No description provided for @errorValidation.
  ///
  /// In en, this message translates to:
  /// **'Validation Error'**
  String get errorValidation;

  /// No description provided for @errorNetwork.
  ///
  /// In en, this message translates to:
  /// **'Network error. Please check your connection.'**
  String get errorNetwork;

  /// No description provided for @errorServer.
  ///
  /// In en, this message translates to:
  /// **'Server error. Please try again later.'**
  String get errorServer;

  /// No description provided for @errorUnauthorized.
  ///
  /// In en, this message translates to:
  /// **'Session expired. Please sign in again.'**
  String get errorUnauthorized;

  /// No description provided for @errorForbidden.
  ///
  /// In en, this message translates to:
  /// **'You don\'t have permission to perform this action.'**
  String get errorForbidden;

  /// No description provided for @errorNotFound.
  ///
  /// In en, this message translates to:
  /// **'Resource not found.'**
  String get errorNotFound;

  /// No description provided for @orderNumberLabel.
  ///
  /// In en, this message translates to:
  /// **'Order'**
  String get orderNumberLabel;

  /// No description provided for @orderItemsTitle.
  ///
  /// In en, this message translates to:
  /// **'Items'**
  String get orderItemsTitle;

  /// No description provided for @orderFulfilmentLabel.
  ///
  /// In en, this message translates to:
  /// **'Fulfilment'**
  String get orderFulfilmentLabel;

  /// No description provided for @orderPaymentLabel.
  ///
  /// In en, this message translates to:
  /// **'Payment'**
  String get orderPaymentLabel;

  /// No description provided for @orderTotalLabel.
  ///
  /// In en, this message translates to:
  /// **'Total'**
  String get orderTotalLabel;

  /// No description provided for @orderPlacedAt.
  ///
  /// In en, this message translates to:
  /// **'Placed on'**
  String get orderPlacedAt;

  /// No description provided for @orderCancelButton.
  ///
  /// In en, this message translates to:
  /// **'Cancel order'**
  String get orderCancelButton;

  /// No description provided for @orderCancelConfirm.
  ///
  /// In en, this message translates to:
  /// **'Cancel this order?'**
  String get orderCancelConfirm;

  /// No description provided for @orderLoadError.
  ///
  /// In en, this message translates to:
  /// **'Could not load this order'**
  String get orderLoadError;

  /// No description provided for @orderPayUpi.
  ///
  /// In en, this message translates to:
  /// **'Pay with UPI'**
  String get orderPayUpi;

  /// No description provided for @orderUpiUnavailable.
  ///
  /// In en, this message translates to:
  /// **'UPI checkout is not available in this build. Your order remains unpaid.'**
  String get orderUpiUnavailable;

  /// No description provided for @orderUpiPending.
  ///
  /// In en, this message translates to:
  /// **'Complete the UPI payment before the window closes.'**
  String get orderUpiPending;

  /// No description provided for @orderDeliveredStatus.
  ///
  /// In en, this message translates to:
  /// **'Delivered'**
  String get orderDeliveredStatus;

  /// No description provided for @orderTimedOutStatus.
  ///
  /// In en, this message translates to:
  /// **'Timed out'**
  String get orderTimedOutStatus;

  /// No description provided for @orderFailedStatus.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get orderFailedStatus;

  /// No description provided for @orderPaymentExpired.
  ///
  /// In en, this message translates to:
  /// **'Payment expired'**
  String get orderPaymentExpired;

  /// No description provided for @orderPaymentCash.
  ///
  /// In en, this message translates to:
  /// **'Cash on delivery'**
  String get orderPaymentCash;

  /// No description provided for @orderCancelSuccess.
  ///
  /// In en, this message translates to:
  /// **'Order cancelled'**
  String get orderCancelSuccess;

  /// No description provided for @homeDeliveryTo.
  ///
  /// In en, this message translates to:
  /// **'Delivering to'**
  String get homeDeliveryTo;

  /// No description provided for @homeSetLocation.
  ///
  /// In en, this message translates to:
  /// **'Set your location'**
  String get homeSetLocation;

  /// No description provided for @homeCategoriesTitle.
  ///
  /// In en, this message translates to:
  /// **'Shop by category'**
  String get homeCategoriesTitle;

  /// No description provided for @homeNearbyVendorsTitle.
  ///
  /// In en, this message translates to:
  /// **'Nearby vendors'**
  String get homeNearbyVendorsTitle;

  /// No description provided for @homeSeeAll.
  ///
  /// In en, this message translates to:
  /// **'See all'**
  String get homeSeeAll;

  /// No description provided for @homeNoVendorsBody.
  ///
  /// In en, this message translates to:
  /// **'No vendors are available near your saved location yet.'**
  String get homeNoVendorsBody;

  /// No description provided for @homeSearchPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Search products or vendors'**
  String get homeSearchPlaceholder;

  /// No description provided for @homeBannerTitle.
  ///
  /// In en, this message translates to:
  /// **'Fresh finds near you'**
  String get homeBannerTitle;

  /// No description provided for @homeBannerBody.
  ///
  /// In en, this message translates to:
  /// **'Discover local shops and everyday essentials near your delivery address.'**
  String get homeBannerBody;

  /// No description provided for @homePopularTitle.
  ///
  /// In en, this message translates to:
  /// **'Popular products'**
  String get homePopularTitle;

  /// No description provided for @voiceSearchTitle.
  ///
  /// In en, this message translates to:
  /// **'Voice search'**
  String get voiceSearchTitle;

  /// No description provided for @voiceSearchSubtitle.
  ///
  /// In en, this message translates to:
  /// **'Find shops and products by speaking'**
  String get voiceSearchSubtitle;

  /// No description provided for @voiceSearchMicLabel.
  ///
  /// In en, this message translates to:
  /// **'Start voice search'**
  String get voiceSearchMicLabel;

  /// No description provided for @voiceSearchStopLabel.
  ///
  /// In en, this message translates to:
  /// **'Stop listening'**
  String get voiceSearchStopLabel;

  /// No description provided for @voiceSearchTypeLabel.
  ///
  /// In en, this message translates to:
  /// **'Type instead'**
  String get voiceSearchTypeLabel;

  /// No description provided for @voiceSearchHint.
  ///
  /// In en, this message translates to:
  /// **'Type what you want to find'**
  String get voiceSearchHint;

  /// No description provided for @voiceSearchSearchLabel.
  ///
  /// In en, this message translates to:
  /// **'Search'**
  String get voiceSearchSearchLabel;

  /// No description provided for @voiceSearchReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get voiceSearchReady;

  /// No description provided for @voiceSearchListening.
  ///
  /// In en, this message translates to:
  /// **'Listening'**
  String get voiceSearchListening;

  /// No description provided for @voiceSearchProcessing.
  ///
  /// In en, this message translates to:
  /// **'Processing'**
  String get voiceSearchProcessing;

  /// No description provided for @voiceSearchSpeaking.
  ///
  /// In en, this message translates to:
  /// **'Speaking'**
  String get voiceSearchSpeaking;

  /// No description provided for @voiceSearchError.
  ///
  /// In en, this message translates to:
  /// **'Error'**
  String get voiceSearchError;

  /// No description provided for @voiceSearchUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Unavailable'**
  String get voiceSearchUnavailable;

  /// No description provided for @voiceSearchCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get voiceSearchCancel;

  /// No description provided for @voiceSearchTranscriptLabel.
  ///
  /// In en, this message translates to:
  /// **'Recognised text'**
  String get voiceSearchTranscriptLabel;

  /// No description provided for @voiceSearchPermissionDenied.
  ///
  /// In en, this message translates to:
  /// **'Microphone permission is needed for voice search. You can still type your search.'**
  String get voiceSearchPermissionDenied;

  /// No description provided for @voiceSearchNotSupported.
  ///
  /// In en, this message translates to:
  /// **'Voice search is available in English and Kannada. Type your search instead.'**
  String get voiceSearchNotSupported;

  /// No description provided for @voiceSearchDeviceUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Speech recognition is not available on this device. Type your search instead.'**
  String get voiceSearchDeviceUnavailable;

  /// No description provided for @voiceSearchFailed.
  ///
  /// In en, this message translates to:
  /// **'Voice search could not be completed. Try again or type your search.'**
  String get voiceSearchFailed;

  /// No description provided for @voiceSearchPrompt.
  ///
  /// In en, this message translates to:
  /// **'Say a product or shop name'**
  String get voiceSearchPrompt;

  /// No description provided for @listView.
  ///
  /// In en, this message translates to:
  /// **'List'**
  String get listView;

  /// No description provided for @mapView.
  ///
  /// In en, this message translates to:
  /// **'Map'**
  String get mapView;

  /// No description provided for @mapViewPlaceholder.
  ///
  /// In en, this message translates to:
  /// **'Map view is available. Tap a vendor card for details.'**
  String get mapViewPlaceholder;

  /// No description provided for @distanceUnknown.
  ///
  /// In en, this message translates to:
  /// **'Distance unknown'**
  String get distanceUnknown;

  /// No description provided for @coordinatesUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Coordinates unavailable'**
  String get coordinatesUnavailable;

  /// No description provided for @cartActionLabel.
  ///
  /// In en, this message translates to:
  /// **'Cart'**
  String get cartActionLabel;

  /// No description provided for @notificationsTitle.
  ///
  /// In en, this message translates to:
  /// **'Notifications'**
  String get notificationsTitle;

  /// No description provided for @accountTitle.
  ///
  /// In en, this message translates to:
  /// **'Account'**
  String get accountTitle;

  /// No description provided for @orderVendorLabel.
  ///
  /// In en, this message translates to:
  /// **'Vendor'**
  String get orderVendorLabel;

  /// No description provided for @orderTimelineTitle.
  ///
  /// In en, this message translates to:
  /// **'Order timeline'**
  String get orderTimelineTitle;

  /// No description provided for @orderPaymentNote.
  ///
  /// In en, this message translates to:
  /// **'Payment is requested only after the vendor accepts your order.'**
  String get orderPaymentNote;

  /// No description provided for @checkoutVendorLabel.
  ///
  /// In en, this message translates to:
  /// **'Vendor'**
  String get checkoutVendorLabel;

  /// No description provided for @checkoutDeliveryAddress.
  ///
  /// In en, this message translates to:
  /// **'Delivery address'**
  String get checkoutDeliveryAddress;

  /// No description provided for @checkoutFeeBreakdown.
  ///
  /// In en, this message translates to:
  /// **'Price details'**
  String get checkoutFeeBreakdown;

  /// No description provided for @checkoutPaymentNote.
  ///
  /// In en, this message translates to:
  /// **'You can pay after the vendor accepts your order.'**
  String get checkoutPaymentNote;

  /// No description provided for @checkoutPickupNote.
  ///
  /// In en, this message translates to:
  /// **'Pickup orders have no delivery fee.'**
  String get checkoutPickupNote;

  /// No description provided for @settingsSignOutConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Sign out?'**
  String get settingsSignOutConfirmTitle;

  /// No description provided for @settingsSignOutConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'You will need to sign in again to continue ordering.'**
  String get settingsSignOutConfirmBody;

  /// No description provided for @settingsAccountSection.
  ///
  /// In en, this message translates to:
  /// **'Account'**
  String get settingsAccountSection;

  /// No description provided for @settingsHelpSupport.
  ///
  /// In en, this message translates to:
  /// **'Help and support'**
  String get settingsHelpSupport;

  /// No description provided for @cartIncreaseQuantity.
  ///
  /// In en, this message translates to:
  /// **'Increase quantity'**
  String get cartIncreaseQuantity;

  /// No description provided for @cartDecreaseQuantity.
  ///
  /// In en, this message translates to:
  /// **'Decrease quantity'**
  String get cartDecreaseQuantity;

  /// No description provided for @orderItemsCount.
  ///
  /// In en, this message translates to:
  /// **'{count} items'**
  String orderItemsCount(Object count);

  /// No description provided for @checkoutItemsCount.
  ///
  /// In en, this message translates to:
  /// **'{count} items'**
  String checkoutItemsCount(Object count);

  /// No description provided for @settingsDeliverySection.
  ///
  /// In en, this message translates to:
  /// **'Delivery'**
  String get settingsDeliverySection;

  /// No description provided for @settingsPreferencesSection.
  ///
  /// In en, this message translates to:
  /// **'Preferences'**
  String get settingsPreferencesSection;

  /// No description provided for @udhaarBalance.
  ///
  /// In en, this message translates to:
  /// **'Udhaar balance'**
  String get udhaarBalance;

  /// No description provided for @weatherTitle.
  ///
  /// In en, this message translates to:
  /// **'Weather'**
  String get weatherTitle;

  /// No description provided for @settingsHelpSupportBody.
  ///
  /// In en, this message translates to:
  /// **'Get help with orders, payments and your account.'**
  String get settingsHelpSupportBody;

  /// No description provided for @addressEditTitle.
  ///
  /// In en, this message translates to:
  /// **'Update address'**
  String get addressEditTitle;
}

class _AppLocalizationsDelegate
    extends LocalizationsDelegate<AppLocalizations> {
  const _AppLocalizationsDelegate();

  @override
  Future<AppLocalizations> load(Locale locale) {
    return SynchronousFuture<AppLocalizations>(lookupAppLocalizations(locale));
  }

  @override
  bool isSupported(Locale locale) =>
      <String>['en', 'hi', 'kn'].contains(locale.languageCode);

  @override
  bool shouldReload(_AppLocalizationsDelegate old) => false;
}

AppLocalizations lookupAppLocalizations(Locale locale) {
  // Lookup logic when only language code is specified.
  switch (locale.languageCode) {
    case 'en':
      return AppLocalizationsEn();
    case 'hi':
      return AppLocalizationsHi();
    case 'kn':
      return AppLocalizationsKn();
  }

  throw FlutterError(
    'AppLocalizations.delegate failed to load unsupported locale "$locale". This is likely '
    'an issue with the localizations generation tool. Please file an issue '
    'on GitHub with a reproducible sample app and the gen-l10n configuration '
    'that was used.',
  );
}
