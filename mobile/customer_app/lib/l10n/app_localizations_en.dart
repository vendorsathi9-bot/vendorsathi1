// ignore: unused_import
import 'package:intl/intl.dart' as intl;

import 'app_localizations.dart';

// ignore_for_file: type=lint

/// The translations for English (`en`).
class AppLocalizationsEn extends AppLocalizations {
  AppLocalizationsEn([String locale = 'en']) : super(locale);

  @override
  String get appName => 'VendorSaathi';

  @override
  String get tagline => 'Local Vendors • Fresh Daily';

  @override
  String get chooseLanguage => 'Choose your language';

  @override
  String get chooseLanguageBody =>
      'Select the language you want to use in this app.';

  @override
  String get languageEnglish => 'English';

  @override
  String get languageKannada => 'ಕನ್ನಡ';

  @override
  String get languageHindi => 'हिन्दी';

  @override
  String get continueLabel => 'Continue';

  @override
  String get signInTitle => 'Sign in';

  @override
  String get signInBody => 'Sign in to continue to VendorSaathi.';

  @override
  String get emailLabel => 'Email address';

  @override
  String get passwordLabel => 'Password';

  @override
  String get showPassword => 'Show password';

  @override
  String get hidePassword => 'Hide password';

  @override
  String get signInButton => 'Sign in';

  @override
  String get signingIn => 'Signing in…';

  @override
  String get emailRequired => 'Enter your email address.';

  @override
  String get emailInvalid => 'Enter a valid email address.';

  @override
  String get passwordRequired => 'Enter your password.';

  @override
  String get loginFailed =>
      'Unable to sign in. Check your details and try again.';

  @override
  String get networkError =>
      'No internet connection. Check your connection and try again.';

  @override
  String get serverError => 'Something went wrong. Please try again.';

  @override
  String get retry => 'Retry';

  @override
  String get sessionExpired =>
      'Your session has expired. Please sign in again.';

  @override
  String get signOut => 'Sign out';

  @override
  String get homeTab => 'Home';

  @override
  String get exploreTab => 'Explore';

  @override
  String get cartTab => 'Cart';

  @override
  String get ordersTab => 'Orders';

  @override
  String get profileTab => 'Profile';

  @override
  String get notImplementedTitle => 'Not implemented yet';

  @override
  String get notImplementedBody =>
      'This section is not available in this slice. No data is shown.';

  @override
  String get loading => 'Loading…';

  @override
  String get emptyTitle => 'Nothing here yet';

  @override
  String get emptyBody => 'There is no data to display yet.';

  @override
  String get errorTitle => 'Could not load this section';

  @override
  String get forbiddenTitle => 'No access';

  @override
  String get forbiddenBody =>
      'This account does not have access to this app. Admin tools are available on the web.';

  @override
  String get vendorMode => 'Vendor mode';

  @override
  String get agentMode => 'Delivery agent mode';

  @override
  String get roleModeTitle => 'Role mode';

  @override
  String get switchMode => 'Switch mode';

  @override
  String get dashboardTab => 'Dashboard';

  @override
  String get productsTab => 'Products';

  @override
  String get customersTab => 'Customers / Udhaar';

  @override
  String get reportsTab => 'Reports';

  @override
  String get weatherTab => 'Weather';

  @override
  String get deliveryRequestsTab => 'Delivery requests';

  @override
  String get activeDeliveriesTab => 'Active deliveries';

  @override
  String get earningsTab => 'Earnings';

  @override
  String get availabilityTab => 'Availability';

  @override
  String get settingsTitle => 'Settings';

  @override
  String get languageSection => 'Language';

  @override
  String get accessibilitySection => 'Accessibility';

  @override
  String get tapToReadLabel => 'Tap-to-Read';

  @override
  String get tapToReadSubtitle =>
      'Speak the label of a supported item when you tap it. Off by default.';

  @override
  String get tapToReadUnavailable =>
      'Tap-to-Read is on, but no speech adapter is installed in this build. Labels are not spoken.';

  @override
  String get stopReading => 'Stop reading';

  @override
  String get speechRate => 'Speech rate';

  @override
  String get slow => 'Slow';

  @override
  String get normal => 'Normal';

  @override
  String get fast => 'Fast';

  @override
  String get profileSettingsTab => 'Profile & settings';

  @override
  String get roleMismatch =>
      'Your account does not have the role needed for this section.';

  @override
  String get reLogin => 'Sign in again';

  @override
  String get sessionRestoreFailed =>
      'We could not verify your session. Please sign in again.';

  @override
  String get loginGenericTitle => 'Sign-in problem';

  @override
  String get addressTitle => 'Delivery Address';

  @override
  String get addressSubtitle =>
      'Manage your delivery address for faster checkout';

  @override
  String get addressHouseBuildingLabel => 'House/Building *';

  @override
  String get addressHouseBuildingHint => 'e.g., 12, Example Building';

  @override
  String get addressStreetLabel => 'Street *';

  @override
  String get addressStreetHint => 'e.g., Main Road';

  @override
  String get addressLocalityLabel => 'Locality *';

  @override
  String get addressLocalityHint => 'e.g., Example Locality';

  @override
  String get addressCityLabel => 'City *';

  @override
  String get addressCityHint => 'e.g., Mysuru';

  @override
  String get addressStateLabel => 'State *';

  @override
  String get addressStateHint => 'e.g., Karnataka';

  @override
  String get addressPincodeLabel => 'PIN Code *';

  @override
  String get addressPincodeHint => 'e.g., 570001';

  @override
  String get addressSaveButton => 'Save Address';

  @override
  String get addressSaving => 'Saving…';

  @override
  String get addressSaved => 'Address saved successfully';

  @override
  String get addressDeleteButton => 'Delete Address';

  @override
  String get addressDeleteConfirm =>
      'Are you sure you want to delete your saved address?';

  @override
  String get addressDeleted => 'Address deleted';

  @override
  String get addressNotFound => 'No address saved yet';

  @override
  String get addressPincodeInvalid => 'Enter a valid 6-digit PIN code';

  @override
  String get addressFieldRequired => 'This field is required';

  @override
  String get exploreSearchHint => 'Search vendors or products…';

  @override
  String get exploreCategoryFilter => 'Filter by category';

  @override
  String get exploreFulfilmentFilter => 'Delivery / Pickup';

  @override
  String get exploreDelivery => 'Delivery';

  @override
  String get explorePickup => 'Pickup';

  @override
  String get exploreNoVendors => 'No vendors found';

  @override
  String get exploreNoProducts => 'No products found';

  @override
  String get exploreLoadMore => 'Load more';

  @override
  String exploreVendorDistance(Object distance) {
    return '$distance km away';
  }

  @override
  String get exploreVendorOnline => 'Online';

  @override
  String get exploreVendorOffline => 'Offline';

  @override
  String get exploreVendorClosed => 'Closed for orders';

  @override
  String get exploreOpenNow => 'Open now';

  @override
  String get exploreClosedNow => 'Closed now';

  @override
  String get productAddToCart => 'Add to Cart';

  @override
  String get productInCart => 'In Cart';

  @override
  String get productOutOfStock => 'Out of Stock';

  @override
  String get productUnavailable => 'Unavailable';

  @override
  String get productSelectVariant => 'Select variant';

  @override
  String get productQuantity => 'Quantity';

  @override
  String get productDescription => 'Description';

  @override
  String get productCategory => 'Category';

  @override
  String get productPrice => 'Price';

  @override
  String get cartTitle => 'Your Cart';

  @override
  String get cartEmpty => 'Your cart is empty';

  @override
  String get cartEmptyBody => 'Add items from a vendor to get started';

  @override
  String get cartItemSubtotal => 'Subtotal';

  @override
  String get cartDeliveryFee => 'Delivery Fee';

  @override
  String get cartPickupFee => 'Pickup Fee';

  @override
  String get cartTotal => 'Total';

  @override
  String get cartCheckoutButton => 'Proceed to Checkout';

  @override
  String get cartCheckingOut => 'Checking out…';

  @override
  String get cartFulfilmentDelivery => 'Delivery';

  @override
  String get cartFulfilmentPickup => 'Pickup';

  @override
  String get cartFulfilmentLabel => 'Fulfilment Type';

  @override
  String get cartValidateError => 'Cart validation failed';

  @override
  String get cartMixedVendorError =>
      'Cart contains items from multiple vendors. Please clear cart first.';

  @override
  String get cartKeepCurrent => 'Keep current cart';

  @override
  String get cartReplace => 'Replace cart';

  @override
  String get cartQuantityError => 'Quantity must be at least 1';

  @override
  String get cartStockError => 'Not enough stock available';

  @override
  String get cartServiceabilityError =>
      'Delivery not available to your address';

  @override
  String get cartRemoveItem => 'Remove';

  @override
  String get cartUpdateQuantity => 'Update quantity';

  @override
  String get checkoutTitle => 'Checkout';

  @override
  String get checkoutAddressSection => 'Delivery Address';

  @override
  String get checkoutPaymentSection => 'Payment Method';

  @override
  String get checkoutPaymentUpi => 'UPI';

  @override
  String get checkoutPaymentCash => 'Cash on Delivery';

  @override
  String get checkoutOrderSummary => 'Order Summary';

  @override
  String get checkoutPlaceOrder => 'Place Order';

  @override
  String get checkoutPlacingOrder => 'Placing order…';

  @override
  String get checkoutOrderPlaced => 'Order placed successfully';

  @override
  String get checkoutOrderFailed => 'Failed to place order';

  @override
  String get ordersTitle => 'My Orders';

  @override
  String get ordersEmpty => 'No orders yet';

  @override
  String get ordersEmptyBody => 'Your placed orders will appear here';

  @override
  String get orderStatusPlaced => 'Order Placed';

  @override
  String get orderStatusConfirmed => 'Confirmed';

  @override
  String get orderStatusPreparing => 'Preparing';

  @override
  String get orderStatusReady => 'Ready for Pickup';

  @override
  String get orderStatusOutForDelivery => 'Out for Delivery';

  @override
  String get orderStatusDelivered => 'Delivered';

  @override
  String get orderStatusCancelled => 'Cancelled';

  @override
  String get orderStatusRejected => 'Rejected by Vendor';

  @override
  String get orderPaymentPending => 'Payment Pending';

  @override
  String get orderPaymentPaid => 'Paid';

  @override
  String get orderPaymentFailed => 'Payment Failed';

  @override
  String get serviceabilityTitle => 'Check Serviceability';

  @override
  String get serviceabilityPincodeLabel => 'Enter PIN Code';

  @override
  String get serviceabilityCheckButton => 'Check';

  @override
  String get serviceabilityChecking => 'Checking…';

  @override
  String get serviceabilityAvailable => 'Delivery available to this PIN code';

  @override
  String get serviceabilityUnavailable =>
      'Delivery not available to this PIN code';

  @override
  String get serviceabilityError => 'Could not check serviceability';

  @override
  String get pincodeManagementTitle => 'Service PIN Codes';

  @override
  String get pincodeAddLabel => 'Add PIN Code';

  @override
  String get pincodeAddHint => 'Enter 6-digit PIN code';

  @override
  String get pincodeAddButton => 'Add';

  @override
  String get pincodeActive => 'Active';

  @override
  String get pincodeInactive => 'Inactive';

  @override
  String get pincodeDeleteConfirm => 'Deactivate this PIN code?';

  @override
  String get profileTitle => 'Profile';

  @override
  String get profileEditButton => 'Edit Profile';

  @override
  String get profileNameLabel => 'Name';

  @override
  String get profileSave => 'Save name';

  @override
  String get profileCancel => 'Cancel';

  @override
  String get profileSaved => 'Name updated';

  @override
  String get profileNameRequired => 'Enter a name (up to 160 characters)';

  @override
  String get profileEmailLabel => 'Email';

  @override
  String get profilePhoneLabel => 'Phone';

  @override
  String get profileAddressSection => 'Saved Address';

  @override
  String get profileNoAddress => 'No address saved';

  @override
  String get profileAddAddress => 'Add Address';

  @override
  String get profileLanguageSection => 'Language';

  @override
  String get profileAccessibilitySection => 'Accessibility';

  @override
  String get errorValidation => 'Validation Error';

  @override
  String get errorNetwork => 'Network error. Please check your connection.';

  @override
  String get errorServer => 'Server error. Please try again later.';

  @override
  String get errorUnauthorized => 'Session expired. Please sign in again.';

  @override
  String get errorForbidden =>
      'You don\'t have permission to perform this action.';

  @override
  String get errorNotFound => 'Resource not found.';

  @override
  String get orderNumberLabel => 'Order';

  @override
  String get orderItemsTitle => 'Items';

  @override
  String get orderFulfilmentLabel => 'Fulfilment';

  @override
  String get orderPaymentLabel => 'Payment';

  @override
  String get orderTotalLabel => 'Total';

  @override
  String get orderPlacedAt => 'Placed on';

  @override
  String get orderCancelButton => 'Cancel order';

  @override
  String get orderCancelConfirm => 'Cancel this order?';

  @override
  String get orderLoadError => 'Could not load this order';

  @override
  String get orderPayUpi => 'Pay with UPI';

  @override
  String get orderUpiUnavailable =>
      'UPI checkout is not available in this build. Your order remains unpaid.';

  @override
  String get orderUpiPending =>
      'Complete the UPI payment before the window closes.';

  @override
  String get orderDeliveredStatus => 'Delivered';

  @override
  String get orderTimedOutStatus => 'Timed out';

  @override
  String get orderFailedStatus => 'Failed';

  @override
  String get orderPaymentExpired => 'Payment expired';

  @override
  String get orderPaymentCash => 'Cash on delivery';

  @override
  String get orderCancelSuccess => 'Order cancelled';

  @override
  String get homeDeliveryTo => 'Delivering to';

  @override
  String get homeSetLocation => 'Set your location';

  @override
  String get homeCategoriesTitle => 'Shop by category';

  @override
  String get homeNearbyVendorsTitle => 'Nearby vendors';

  @override
  String get homeSeeAll => 'See all';

  @override
  String get homeNoVendorsBody =>
      'No vendors are available near your saved location yet.';

  @override
  String get homeSearchPlaceholder => 'Search products or vendors';

  @override
  String get homeBannerTitle => 'Fresh finds near you';

  @override
  String get homeBannerBody =>
      'Discover local shops and everyday essentials near your delivery address.';

  @override
  String get homePopularTitle => 'Popular products';

  @override
  String get voiceSearchTitle => 'Voice search';

  @override
  String get voiceSearchSubtitle => 'Find shops and products by speaking';

  @override
  String get voiceSearchMicLabel => 'Start voice search';

  @override
  String get voiceSearchStopLabel => 'Stop listening';

  @override
  String get voiceSearchTypeLabel => 'Type instead';

  @override
  String get voiceSearchHint => 'Type what you want to find';

  @override
  String get voiceSearchSearchLabel => 'Search';

  @override
  String get voiceSearchReady => 'Ready';

  @override
  String get voiceSearchListening => 'Listening';

  @override
  String get voiceSearchProcessing => 'Processing';

  @override
  String get voiceSearchSpeaking => 'Speaking';

  @override
  String get voiceSearchError => 'Error';

  @override
  String get voiceSearchUnavailable => 'Unavailable';

  @override
  String get voiceSearchCancel => 'Cancel';

  @override
  String get voiceSearchTranscriptLabel => 'Recognised text';

  @override
  String get voiceSearchPermissionDenied =>
      'Microphone permission is needed for voice search. You can still type your search.';

  @override
  String get voiceSearchNotSupported =>
      'Voice search is available in English and Kannada. Type your search instead.';

  @override
  String get voiceSearchDeviceUnavailable =>
      'Speech recognition is not available on this device. Type your search instead.';

  @override
  String get voiceSearchFailed =>
      'Voice search could not be completed. Try again or type your search.';

  @override
  String get voiceSearchPrompt => 'Say a product or shop name';

  @override
  String get listView => 'List';

  @override
  String get mapView => 'Map';

  @override
  String get mapViewPlaceholder =>
      'Map view is available. Tap a vendor card for details.';

  @override
  String get distanceUnknown => 'Distance unknown';

  @override
  String get coordinatesUnavailable => 'Coordinates unavailable';

  @override
  String get cartActionLabel => 'Cart';

  @override
  String get notificationsTitle => 'Notifications';

  @override
  String get accountTitle => 'Account';

  @override
  String get orderVendorLabel => 'Vendor';

  @override
  String get orderTimelineTitle => 'Order timeline';

  @override
  String get orderPaymentNote =>
      'Payment is requested only after the vendor accepts your order.';

  @override
  String get checkoutVendorLabel => 'Vendor';

  @override
  String get checkoutDeliveryAddress => 'Delivery address';

  @override
  String get checkoutFeeBreakdown => 'Price details';

  @override
  String get checkoutPaymentNote =>
      'You can pay after the vendor accepts your order.';

  @override
  String get checkoutPickupNote => 'Pickup orders have no delivery fee.';

  @override
  String get settingsSignOutConfirmTitle => 'Sign out?';

  @override
  String get settingsSignOutConfirmBody =>
      'You will need to sign in again to continue ordering.';

  @override
  String get settingsAccountSection => 'Account';

  @override
  String get settingsHelpSupport => 'Help and support';

  @override
  String get cartIncreaseQuantity => 'Increase quantity';

  @override
  String get cartDecreaseQuantity => 'Decrease quantity';

  @override
  String orderItemsCount(Object count) {
    return '$count items';
  }

  @override
  String checkoutItemsCount(Object count) {
    return '$count items';
  }

  @override
  String get settingsDeliverySection => 'Delivery';

  @override
  String get settingsPreferencesSection => 'Preferences';

  @override
  String get udhaarBalance => 'Udhaar balance';

  @override
  String get weatherTitle => 'Weather';

  @override
  String get settingsHelpSupportBody =>
      'Get help with orders, payments and your account.';

  @override
  String get addressEditTitle => 'Update address';
}
