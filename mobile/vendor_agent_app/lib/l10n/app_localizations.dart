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

  /// No description provided for @partnerTagline.
  ///
  /// In en, this message translates to:
  /// **'Vendor & Delivery Partner'**
  String get partnerTagline;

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

  /// No description provided for @phoneLabel.
  ///
  /// In en, this message translates to:
  /// **'Phone number'**
  String get phoneLabel;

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

  /// No description provided for @applicationTab.
  ///
  /// In en, this message translates to:
  /// **'Application'**
  String get applicationTab;

  /// No description provided for @vendorApplicationTitle.
  ///
  /// In en, this message translates to:
  /// **'Vendor application'**
  String get vendorApplicationTitle;

  /// No description provided for @vendorApplicationIntro.
  ///
  /// In en, this message translates to:
  /// **'Apply to sell on VendorSaathi. An administrator reviews every application.'**
  String get vendorApplicationIntro;

  /// No description provided for @agentApplicationTitle.
  ///
  /// In en, this message translates to:
  /// **'Delivery agent application'**
  String get agentApplicationTitle;

  /// No description provided for @agentApplicationIntro.
  ///
  /// In en, this message translates to:
  /// **'Apply to receive deliveries. An administrator reviews every application.'**
  String get agentApplicationIntro;

  /// No description provided for @businessDetailsSection.
  ///
  /// In en, this message translates to:
  /// **'Business details'**
  String get businessDetailsSection;

  /// No description provided for @agentDetailsSection.
  ///
  /// In en, this message translates to:
  /// **'Personal and licence details'**
  String get agentDetailsSection;

  /// No description provided for @businessNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Business name'**
  String get businessNameLabel;

  /// No description provided for @ownerNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Owner name'**
  String get ownerNameLabel;

  /// No description provided for @agentNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Full name'**
  String get agentNameLabel;

  /// No description provided for @businessAddressLabel.
  ///
  /// In en, this message translates to:
  /// **'Business address'**
  String get businessAddressLabel;

  /// No description provided for @addressLabel.
  ///
  /// In en, this message translates to:
  /// **'Address'**
  String get addressLabel;

  /// No description provided for @latitudeLabel.
  ///
  /// In en, this message translates to:
  /// **'Latitude'**
  String get latitudeLabel;

  /// No description provided for @longitudeLabel.
  ///
  /// In en, this message translates to:
  /// **'Longitude'**
  String get longitudeLabel;

  /// No description provided for @licenceNumberLabel.
  ///
  /// In en, this message translates to:
  /// **'Licence number'**
  String get licenceNumberLabel;

  /// No description provided for @businessNameRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the business name.'**
  String get businessNameRequired;

  /// No description provided for @ownerNameRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the owner name.'**
  String get ownerNameRequired;

  /// No description provided for @agentNameRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter your full name.'**
  String get agentNameRequired;

  /// No description provided for @phoneRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter your phone number.'**
  String get phoneRequired;

  /// No description provided for @phoneInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid phone number.'**
  String get phoneInvalid;

  /// No description provided for @businessAddressRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the business address.'**
  String get businessAddressRequired;

  /// No description provided for @addressRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter your address.'**
  String get addressRequired;

  /// No description provided for @latitudeRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the latitude.'**
  String get latitudeRequired;

  /// No description provided for @latitudeInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a latitude between -90 and 90.'**
  String get latitudeInvalid;

  /// No description provided for @longitudeRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the longitude.'**
  String get longitudeRequired;

  /// No description provided for @longitudeInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a longitude between -180 and 180.'**
  String get longitudeInvalid;

  /// No description provided for @licenceNumberRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the licence number.'**
  String get licenceNumberRequired;

  /// No description provided for @submitApplication.
  ///
  /// In en, this message translates to:
  /// **'Submit application'**
  String get submitApplication;

  /// No description provided for @submittingApplication.
  ///
  /// In en, this message translates to:
  /// **'Submitting…'**
  String get submittingApplication;

  /// No description provided for @applicationSubmitted.
  ///
  /// In en, this message translates to:
  /// **'Application submitted.'**
  String get applicationSubmitted;

  /// No description provided for @applicationStatusTitle.
  ///
  /// In en, this message translates to:
  /// **'Application status'**
  String get applicationStatusTitle;

  /// No description provided for @applicationIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Application ID'**
  String get applicationIdLabel;

  /// No description provided for @approvalStatusLabel.
  ///
  /// In en, this message translates to:
  /// **'Approval status'**
  String get approvalStatusLabel;

  /// No description provided for @statusPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get statusPending;

  /// No description provided for @statusApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get statusApproved;

  /// No description provided for @statusRejected.
  ///
  /// In en, this message translates to:
  /// **'Rejected'**
  String get statusRejected;

  /// No description provided for @statusUnknown.
  ///
  /// In en, this message translates to:
  /// **'Status unavailable'**
  String get statusUnknown;

  /// No description provided for @applicationStatusUnknownNotice.
  ///
  /// In en, this message translates to:
  /// **'The approval status is not recognized. Contact your administrator.'**
  String get applicationStatusUnknownNotice;

  /// No description provided for @submittedOnLabel.
  ///
  /// In en, this message translates to:
  /// **'Submitted'**
  String get submittedOnLabel;

  /// No description provided for @vendorPendingNotice.
  ///
  /// In en, this message translates to:
  /// **'Pending approval. You cannot operate as a vendor until an administrator approves your application.'**
  String get vendorPendingNotice;

  /// No description provided for @vendorApprovedNotice.
  ///
  /// In en, this message translates to:
  /// **'Approved. You can use the vendor tools.'**
  String get vendorApprovedNotice;

  /// No description provided for @vendorRejectedNotice.
  ///
  /// In en, this message translates to:
  /// **'Application rejected. You cannot operate as a vendor. Contact your administrator.'**
  String get vendorRejectedNotice;

  /// No description provided for @agentPendingNotice.
  ///
  /// In en, this message translates to:
  /// **'Pending approval. You cannot receive deliveries until an administrator approves your application.'**
  String get agentPendingNotice;

  /// No description provided for @agentApprovedNotice.
  ///
  /// In en, this message translates to:
  /// **'Approved. You can receive deliveries.'**
  String get agentApprovedNotice;

  /// No description provided for @agentRejectedNotice.
  ///
  /// In en, this message translates to:
  /// **'Application rejected. You cannot receive deliveries. Contact your administrator.'**
  String get agentRejectedNotice;

  /// No description provided for @conflictTitle.
  ///
  /// In en, this message translates to:
  /// **'Application already exists'**
  String get conflictTitle;

  /// No description provided for @conflictBody.
  ///
  /// In en, this message translates to:
  /// **'You already submitted an application. View its status instead of submitting again.'**
  String get conflictBody;

  /// No description provided for @viewStatus.
  ///
  /// In en, this message translates to:
  /// **'View status'**
  String get viewStatus;

  /// No description provided for @loadingApplication.
  ///
  /// In en, this message translates to:
  /// **'Loading application…'**
  String get loadingApplication;

  /// No description provided for @licenceUploadUnavailableTitle.
  ///
  /// In en, this message translates to:
  /// **'Document upload unavailable'**
  String get licenceUploadUnavailableTitle;

  /// No description provided for @licenceUploadUnavailableBody.
  ///
  /// In en, this message translates to:
  /// **'Document upload is only available when the server storage provider is configured. This build cannot select or upload a file.'**
  String get licenceUploadUnavailableBody;

  /// No description provided for @licenceUploadUnavailableAction.
  ///
  /// In en, this message translates to:
  /// **'Upload is disabled'**
  String get licenceUploadUnavailableAction;

  /// No description provided for @licenceKeyMissing.
  ///
  /// In en, this message translates to:
  /// **'Submit is disabled until the server issues a licence document key. This app does not create a document key.'**
  String get licenceKeyMissing;

  /// No description provided for @statusSuspended.
  ///
  /// In en, this message translates to:
  /// **'Suspended'**
  String get statusSuspended;

  /// No description provided for @vendorSuspendedNotice.
  ///
  /// In en, this message translates to:
  /// **'This shop is suspended. You cannot operate as a vendor. Contact your administrator.'**
  String get vendorSuspendedNotice;

  /// No description provided for @agentSuspendedNotice.
  ///
  /// In en, this message translates to:
  /// **'This delivery account is suspended. You cannot receive deliveries. Contact your administrator.'**
  String get agentSuspendedNotice;

  /// No description provided for @operatingStatusTab.
  ///
  /// In en, this message translates to:
  /// **'Operating status'**
  String get operatingStatusTab;

  /// No description provided for @vendorOperatingStatusTitle.
  ///
  /// In en, this message translates to:
  /// **'Shop operating status'**
  String get vendorOperatingStatusTitle;

  /// No description provided for @loadingVendorProfile.
  ///
  /// In en, this message translates to:
  /// **'Loading shop profile…'**
  String get loadingVendorProfile;

  /// No description provided for @vendorOperatingNotApprovedNotice.
  ///
  /// In en, this message translates to:
  /// **'Your shop profile is not approved. Availability, fulfilment and profile editing are disabled until an administrator approves it.'**
  String get vendorOperatingNotApprovedNotice;

  /// No description provided for @vendorOnlineSwitchLabel.
  ///
  /// In en, this message translates to:
  /// **'Online'**
  String get vendorOnlineSwitchLabel;

  /// No description provided for @vendorOfflineLabel.
  ///
  /// In en, this message translates to:
  /// **'Offline'**
  String get vendorOfflineLabel;

  /// No description provided for @vendorOnlineSwitchHint.
  ///
  /// In en, this message translates to:
  /// **'Go online to accept new orders when a fulfilment mode is on.'**
  String get vendorOnlineSwitchHint;

  /// No description provided for @vendorDeliverySwitchLabel.
  ///
  /// In en, this message translates to:
  /// **'Delivery'**
  String get vendorDeliverySwitchLabel;

  /// No description provided for @vendorPickupSwitchLabel.
  ///
  /// In en, this message translates to:
  /// **'Pickup'**
  String get vendorPickupSwitchLabel;

  /// No description provided for @vendorFulfilmentSwitchHint.
  ///
  /// In en, this message translates to:
  /// **'Delivery and pickup are independent. Both may be off.'**
  String get vendorFulfilmentSwitchHint;

  /// No description provided for @vendorCanAcceptOrdersStatus.
  ///
  /// In en, this message translates to:
  /// **'This shop can accept new orders.'**
  String get vendorCanAcceptOrdersStatus;

  /// No description provided for @vendorCannotAcceptOfflineStatus.
  ///
  /// In en, this message translates to:
  /// **'This shop cannot accept new orders while offline.'**
  String get vendorCannotAcceptOfflineStatus;

  /// No description provided for @vendorCannotAcceptFulfilmentStatus.
  ///
  /// In en, this message translates to:
  /// **'This shop cannot accept new orders because delivery and pickup are both off.'**
  String get vendorCannotAcceptFulfilmentStatus;

  /// No description provided for @vendorCannotAcceptNotApprovedStatus.
  ///
  /// In en, this message translates to:
  /// **'This shop cannot accept new orders until it is approved.'**
  String get vendorCannotAcceptNotApprovedStatus;

  /// No description provided for @vendorCannotAcceptStatus.
  ///
  /// In en, this message translates to:
  /// **'This shop cannot accept new orders right now.'**
  String get vendorCannotAcceptStatus;

  /// No description provided for @vendorOfflineExplanation.
  ///
  /// In en, this message translates to:
  /// **'Offline shops stay discoverable to customers, but cannot accept new orders. Orders already accepted continue as normal.'**
  String get vendorOfflineExplanation;

  /// No description provided for @vendorNoFulfilmentExplanation.
  ///
  /// In en, this message translates to:
  /// **'Turn on delivery or pickup to accept new orders.'**
  String get vendorNoFulfilmentExplanation;

  /// No description provided for @vendorShopProfileSection.
  ///
  /// In en, this message translates to:
  /// **'Shop profile'**
  String get vendorShopProfileSection;

  /// No description provided for @saveShopProfile.
  ///
  /// In en, this message translates to:
  /// **'Save shop profile'**
  String get saveShopProfile;

  /// No description provided for @savingShopProfile.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get savingShopProfile;

  /// No description provided for @shopProfileSaved.
  ///
  /// In en, this message translates to:
  /// **'Shop profile saved.'**
  String get shopProfileSaved;

  /// No description provided for @availabilityUpdated.
  ///
  /// In en, this message translates to:
  /// **'Availability updated.'**
  String get availabilityUpdated;

  /// No description provided for @fulfilmentUpdated.
  ///
  /// In en, this message translates to:
  /// **'Fulfilment settings updated.'**
  String get fulfilmentUpdated;

  /// No description provided for @vendorOperationForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your shop profile must be approved before you can change these settings.'**
  String get vendorOperationForbidden;

  /// No description provided for @vendorProductsTitle.
  ///
  /// In en, this message translates to:
  /// **'Products'**
  String get vendorProductsTitle;

  /// No description provided for @loadingProducts.
  ///
  /// In en, this message translates to:
  /// **'Loading products…'**
  String get loadingProducts;

  /// No description provided for @vendorProductsEmptyTitle.
  ///
  /// In en, this message translates to:
  /// **'No products yet'**
  String get vendorProductsEmptyTitle;

  /// No description provided for @vendorProductsEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Add your first product to make it available to customers.'**
  String get vendorProductsEmptyBody;

  /// No description provided for @vendorProductsNotApprovedNotice.
  ///
  /// In en, this message translates to:
  /// **'Your shop is not approved. Product management is disabled until an administrator approves it.'**
  String get vendorProductsNotApprovedNotice;

  /// No description provided for @vendorProductsForbidden.
  ///
  /// In en, this message translates to:
  /// **'Your shop must be approved before you can manage products.'**
  String get vendorProductsForbidden;

  /// No description provided for @addProduct.
  ///
  /// In en, this message translates to:
  /// **'Add product'**
  String get addProduct;

  /// No description provided for @editProduct.
  ///
  /// In en, this message translates to:
  /// **'Edit product'**
  String get editProduct;

  /// No description provided for @productNameLabel.
  ///
  /// In en, this message translates to:
  /// **'Product name'**
  String get productNameLabel;

  /// No description provided for @productNameRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the product name.'**
  String get productNameRequired;

  /// No description provided for @productNameTooLong.
  ///
  /// In en, this message translates to:
  /// **'Product name must be 180 characters or fewer.'**
  String get productNameTooLong;

  /// No description provided for @productDescriptionLabel.
  ///
  /// In en, this message translates to:
  /// **'Description'**
  String get productDescriptionLabel;

  /// No description provided for @productDescriptionTooLong.
  ///
  /// In en, this message translates to:
  /// **'Description must be 2000 characters or fewer.'**
  String get productDescriptionTooLong;

  /// No description provided for @productCategoryLabel.
  ///
  /// In en, this message translates to:
  /// **'Category'**
  String get productCategoryLabel;

  /// No description provided for @productCategoryRequired.
  ///
  /// In en, this message translates to:
  /// **'Select a category.'**
  String get productCategoryRequired;

  /// No description provided for @productBasePriceLabel.
  ///
  /// In en, this message translates to:
  /// **'Base price (INR)'**
  String get productBasePriceLabel;

  /// No description provided for @productPriceRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the price.'**
  String get productPriceRequired;

  /// No description provided for @productPriceInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a price of 0 or more with at most 2 decimal places.'**
  String get productPriceInvalid;

  /// No description provided for @productStockLabel.
  ///
  /// In en, this message translates to:
  /// **'Stock'**
  String get productStockLabel;

  /// No description provided for @productStockRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the stock quantity.'**
  String get productStockRequired;

  /// No description provided for @productStockInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a whole number of 0 or more.'**
  String get productStockInvalid;

  /// No description provided for @productManualAvailabilityLabel.
  ///
  /// In en, this message translates to:
  /// **'Manually available'**
  String get productManualAvailabilityLabel;

  /// No description provided for @productManualAvailabilityHint.
  ///
  /// In en, this message translates to:
  /// **'Turn off to hide this product from customers.'**
  String get productManualAvailabilityHint;

  /// No description provided for @productManualAvailabilityOn.
  ///
  /// In en, this message translates to:
  /// **'Manual availability: on'**
  String get productManualAvailabilityOn;

  /// No description provided for @productManualAvailabilityOff.
  ///
  /// In en, this message translates to:
  /// **'Manual availability: off'**
  String get productManualAvailabilityOff;

  /// No description provided for @productOrderableYes.
  ///
  /// In en, this message translates to:
  /// **'Orderable: yes'**
  String get productOrderableYes;

  /// No description provided for @productOrderableNo.
  ///
  /// In en, this message translates to:
  /// **'Orderable: no'**
  String get productOrderableNo;

  /// No description provided for @productAvailableQuantityLabel.
  ///
  /// In en, this message translates to:
  /// **'Available quantity'**
  String get productAvailableQuantityLabel;

  /// No description provided for @productReservedQuantityLabel.
  ///
  /// In en, this message translates to:
  /// **'Reserved quantity'**
  String get productReservedQuantityLabel;

  /// No description provided for @productSoftDeletedBadge.
  ///
  /// In en, this message translates to:
  /// **'Deleted (hidden from customers)'**
  String get productSoftDeletedBadge;

  /// No description provided for @productVariantsLabel.
  ///
  /// In en, this message translates to:
  /// **'Variants'**
  String get productVariantsLabel;

  /// No description provided for @productNoVariants.
  ///
  /// In en, this message translates to:
  /// **'No variants'**
  String get productNoVariants;

  /// No description provided for @productVariantLabel.
  ///
  /// In en, this message translates to:
  /// **'Variant name'**
  String get productVariantLabel;

  /// No description provided for @productVariantPriceLabel.
  ///
  /// In en, this message translates to:
  /// **'Variant price (INR)'**
  String get productVariantPriceLabel;

  /// No description provided for @productVariantActiveLabel.
  ///
  /// In en, this message translates to:
  /// **'Variant active'**
  String get productVariantActiveLabel;

  /// No description provided for @productVariantSharedStock.
  ///
  /// In en, this message translates to:
  /// **'All variants share this product\'s stock:'**
  String get productVariantSharedStock;

  /// No description provided for @addVariant.
  ///
  /// In en, this message translates to:
  /// **'Add variant'**
  String get addVariant;

  /// No description provided for @saveVariant.
  ///
  /// In en, this message translates to:
  /// **'Save variant'**
  String get saveVariant;

  /// No description provided for @editVariant.
  ///
  /// In en, this message translates to:
  /// **'Edit variant'**
  String get editVariant;

  /// No description provided for @disableVariant.
  ///
  /// In en, this message translates to:
  /// **'Disable variant'**
  String get disableVariant;

  /// No description provided for @variantLabelRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter the variant name.'**
  String get variantLabelRequired;

  /// No description provided for @variantPriceInvalid.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid variant price with at most 2 decimal places.'**
  String get variantPriceInvalid;

  /// No description provided for @updateStock.
  ///
  /// In en, this message translates to:
  /// **'Update stock'**
  String get updateStock;

  /// No description provided for @saveStock.
  ///
  /// In en, this message translates to:
  /// **'Save stock'**
  String get saveStock;

  /// No description provided for @deleteProduct.
  ///
  /// In en, this message translates to:
  /// **'Delete product'**
  String get deleteProduct;

  /// No description provided for @productDeleteConfirmTitle.
  ///
  /// In en, this message translates to:
  /// **'Delete this product?'**
  String get productDeleteConfirmTitle;

  /// No description provided for @productDeleteConfirmBody.
  ///
  /// In en, this message translates to:
  /// **'This hides the product from customers. It stays in your list marked as deleted.'**
  String get productDeleteConfirmBody;

  /// No description provided for @cancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get cancel;

  /// No description provided for @confirmDelete.
  ///
  /// In en, this message translates to:
  /// **'Delete'**
  String get confirmDelete;

  /// No description provided for @saveProduct.
  ///
  /// In en, this message translates to:
  /// **'Save product'**
  String get saveProduct;

  /// No description provided for @savingProduct.
  ///
  /// In en, this message translates to:
  /// **'Saving…'**
  String get savingProduct;

  /// No description provided for @productCreated.
  ///
  /// In en, this message translates to:
  /// **'Product created.'**
  String get productCreated;

  /// No description provided for @productUpdated.
  ///
  /// In en, this message translates to:
  /// **'Product updated.'**
  String get productUpdated;

  /// No description provided for @productDeleted.
  ///
  /// In en, this message translates to:
  /// **'Product deleted.'**
  String get productDeleted;

  /// No description provided for @productAvailabilityUpdated.
  ///
  /// In en, this message translates to:
  /// **'Product availability updated.'**
  String get productAvailabilityUpdated;

  /// No description provided for @productStockUpdated.
  ///
  /// In en, this message translates to:
  /// **'Stock updated.'**
  String get productStockUpdated;

  /// No description provided for @productVariantAdded.
  ///
  /// In en, this message translates to:
  /// **'Variant added.'**
  String get productVariantAdded;

  /// No description provided for @productVariantUpdated.
  ///
  /// In en, this message translates to:
  /// **'Variant updated.'**
  String get productVariantUpdated;

  /// No description provided for @productVariantDisabled.
  ///
  /// In en, this message translates to:
  /// **'Variant disabled.'**
  String get productVariantDisabled;

  /// No description provided for @productImageSection.
  ///
  /// In en, this message translates to:
  /// **'Product photo'**
  String get productImageSection;

  /// No description provided for @productImageKeyLabel.
  ///
  /// In en, this message translates to:
  /// **'Image key (from server)'**
  String get productImageKeyLabel;

  /// No description provided for @productImageNone.
  ///
  /// In en, this message translates to:
  /// **'No product image'**
  String get productImageNone;

  /// No description provided for @productImagePathLabel.
  ///
  /// In en, this message translates to:
  /// **'Local image file path'**
  String get productImagePathLabel;

  /// No description provided for @productImagePathHint.
  ///
  /// In en, this message translates to:
  /// **'Enter the path of an image on this device, then upload it.'**
  String get productImagePathHint;

  /// No description provided for @uploadImage.
  ///
  /// In en, this message translates to:
  /// **'Upload image'**
  String get uploadImage;

  /// No description provided for @uploadingImage.
  ///
  /// In en, this message translates to:
  /// **'Uploading…'**
  String get uploadingImage;

  /// No description provided for @productImageUploaded.
  ///
  /// In en, this message translates to:
  /// **'Image uploaded.'**
  String get productImageUploaded;

  /// No description provided for @productImageUploadUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Image upload is unavailable because server storage is not configured. No image was added.'**
  String get productImageUploadUnavailable;

  /// No description provided for @productImageUploadFailed.
  ///
  /// In en, this message translates to:
  /// **'Image upload failed. No image was added.'**
  String get productImageUploadFailed;

  /// No description provided for @productImagePathRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter a local image file path.'**
  String get productImagePathRequired;

  /// No description provided for @productValidationFailed.
  ///
  /// In en, this message translates to:
  /// **'Check the highlighted fields.'**
  String get productValidationFailed;

  /// No description provided for @productCategoryUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Category unavailable'**
  String get productCategoryUnavailable;

  /// No description provided for @productOperationInProgress.
  ///
  /// In en, this message translates to:
  /// **'Saving product changes…'**
  String get productOperationInProgress;

  /// No description provided for @productVariantEditHint.
  ///
  /// In en, this message translates to:
  /// **'Variants have their own prices. Stock is shared with the product.'**
  String get productVariantEditHint;

  /// No description provided for @categoryBrowserTitle.
  ///
  /// In en, this message translates to:
  /// **'Browse categories'**
  String get categoryBrowserTitle;

  /// No description provided for @categorySearchHint.
  ///
  /// In en, this message translates to:
  /// **'Search categories'**
  String get categorySearchHint;

  /// No description provided for @categoryBrowserEmpty.
  ///
  /// In en, this message translates to:
  /// **'No active categories match your search.'**
  String get categoryBrowserEmpty;

  /// No description provided for @categoryUseSelected.
  ///
  /// In en, this message translates to:
  /// **'Use selected category'**
  String get categoryUseSelected;

  /// No description provided for @vendorCategoriesBrowseButton.
  ///
  /// In en, this message translates to:
  /// **'Browse categories'**
  String get vendorCategoriesBrowseButton;

  /// No description provided for @productImagePickGallery.
  ///
  /// In en, this message translates to:
  /// **'Choose from gallery'**
  String get productImagePickGallery;

  /// No description provided for @productImagePickCamera.
  ///
  /// In en, this message translates to:
  /// **'Take photo'**
  String get productImagePickCamera;

  /// No description provided for @productImagePermissionDenied.
  ///
  /// In en, this message translates to:
  /// **'Image access was denied. Allow photo or camera access in device settings.'**
  String get productImagePermissionDenied;

  /// No description provided for @productImageInvalidType.
  ///
  /// In en, this message translates to:
  /// **'Choose a JPEG, PNG or WebP image.'**
  String get productImageInvalidType;

  /// No description provided for @productImageTooLarge.
  ///
  /// In en, this message translates to:
  /// **'Image must be 5 MiB or smaller.'**
  String get productImageTooLarge;

  /// No description provided for @productImageInvalidDimensions.
  ///
  /// In en, this message translates to:
  /// **'Image must be readable and no larger than 4096×4096 pixels (16 megapixels).'**
  String get productImageInvalidDimensions;

  /// No description provided for @productImagePickerUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Image picker is unavailable in this build.'**
  String get productImagePickerUnavailable;

  /// No description provided for @requestIdLabel.
  ///
  /// In en, this message translates to:
  /// **'Request ID'**
  String get requestIdLabel;

  /// No description provided for @ordersTitle.
  ///
  /// In en, this message translates to:
  /// **'Orders'**
  String get ordersTitle;

  /// No description provided for @ordersEmpty.
  ///
  /// In en, this message translates to:
  /// **'No orders yet'**
  String get ordersEmpty;

  /// No description provided for @ordersEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'New customer orders will appear here.'**
  String get ordersEmptyBody;

  /// No description provided for @orderFilterAll.
  ///
  /// In en, this message translates to:
  /// **'All'**
  String get orderFilterAll;

  /// No description provided for @orderFilterNew.
  ///
  /// In en, this message translates to:
  /// **'New'**
  String get orderFilterNew;

  /// No description provided for @orderFilterAccepted.
  ///
  /// In en, this message translates to:
  /// **'Accepted'**
  String get orderFilterAccepted;

  /// No description provided for @orderFilterPreparing.
  ///
  /// In en, this message translates to:
  /// **'Preparing'**
  String get orderFilterPreparing;

  /// No description provided for @orderFilterReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get orderFilterReady;

  /// No description provided for @orderStatusPlaced.
  ///
  /// In en, this message translates to:
  /// **'Awaiting response'**
  String get orderStatusPlaced;

  /// No description provided for @orderStatusAccepted.
  ///
  /// In en, this message translates to:
  /// **'Accepted'**
  String get orderStatusAccepted;

  /// No description provided for @orderStatusPreparing.
  ///
  /// In en, this message translates to:
  /// **'Preparing'**
  String get orderStatusPreparing;

  /// No description provided for @orderStatusReady.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get orderStatusReady;

  /// No description provided for @orderStatusOutForDelivery.
  ///
  /// In en, this message translates to:
  /// **'Out for delivery'**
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
  /// **'Rejected'**
  String get orderStatusRejected;

  /// No description provided for @orderStatusTimedOut.
  ///
  /// In en, this message translates to:
  /// **'Timed out'**
  String get orderStatusTimedOut;

  /// No description provided for @orderStatusFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get orderStatusFailed;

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

  /// No description provided for @orderTotalLabel.
  ///
  /// In en, this message translates to:
  /// **'Total'**
  String get orderTotalLabel;

  /// No description provided for @orderPaymentLabel.
  ///
  /// In en, this message translates to:
  /// **'Payment'**
  String get orderPaymentLabel;

  /// No description provided for @orderFulfilmentLabel.
  ///
  /// In en, this message translates to:
  /// **'Fulfilment'**
  String get orderFulfilmentLabel;

  /// No description provided for @orderAccept.
  ///
  /// In en, this message translates to:
  /// **'Accept'**
  String get orderAccept;

  /// No description provided for @orderReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get orderReject;

  /// No description provided for @orderRejectReason.
  ///
  /// In en, this message translates to:
  /// **'Rejection reason'**
  String get orderRejectReason;

  /// No description provided for @orderRejectReasonRequired.
  ///
  /// In en, this message translates to:
  /// **'Enter a reason for rejecting this order.'**
  String get orderRejectReasonRequired;

  /// No description provided for @orderStartPreparation.
  ///
  /// In en, this message translates to:
  /// **'Start preparation'**
  String get orderStartPreparation;

  /// No description provided for @orderMarkReady.
  ///
  /// In en, this message translates to:
  /// **'Mark ready'**
  String get orderMarkReady;

  /// No description provided for @orderHandOver.
  ///
  /// In en, this message translates to:
  /// **'Hand over (picked up)'**
  String get orderHandOver;

  /// No description provided for @orderRecordCash.
  ///
  /// In en, this message translates to:
  /// **'Record cash received'**
  String get orderRecordCash;

  /// No description provided for @orderCashRecorded.
  ///
  /// In en, this message translates to:
  /// **'Cash payment recorded.'**
  String get orderCashRecorded;

  /// No description provided for @orderAccepted.
  ///
  /// In en, this message translates to:
  /// **'Order accepted.'**
  String get orderAccepted;

  /// No description provided for @orderRejected.
  ///
  /// In en, this message translates to:
  /// **'Order rejected.'**
  String get orderRejected;

  /// No description provided for @orderPreparing.
  ///
  /// In en, this message translates to:
  /// **'Preparation started.'**
  String get orderPreparing;

  /// No description provided for @orderReady.
  ///
  /// In en, this message translates to:
  /// **'Order marked ready.'**
  String get orderReady;

  /// No description provided for @orderHandedOver.
  ///
  /// In en, this message translates to:
  /// **'Order handed over.'**
  String get orderHandedOver;

  /// No description provided for @orderLoadError.
  ///
  /// In en, this message translates to:
  /// **'Could not load orders'**
  String get orderLoadError;

  /// No description provided for @orderDetailError.
  ///
  /// In en, this message translates to:
  /// **'Could not load this order'**
  String get orderDetailError;

  /// No description provided for @orderDeliveryWaitingAgent.
  ///
  /// In en, this message translates to:
  /// **'This delivery order is ready and waiting for a delivery agent.'**
  String get orderDeliveryWaitingAgent;

  /// No description provided for @orderPaymentPaid.
  ///
  /// In en, this message translates to:
  /// **'Paid'**
  String get orderPaymentPaid;

  /// No description provided for @orderPaymentPending.
  ///
  /// In en, this message translates to:
  /// **'Pending'**
  String get orderPaymentPending;

  /// No description provided for @orderPaymentCash.
  ///
  /// In en, this message translates to:
  /// **'Cash'**
  String get orderPaymentCash;

  /// No description provided for @orderPaymentFailed.
  ///
  /// In en, this message translates to:
  /// **'Failed'**
  String get orderPaymentFailed;

  /// No description provided for @orderPaymentExpired.
  ///
  /// In en, this message translates to:
  /// **'Expired'**
  String get orderPaymentExpired;

  /// No description provided for @udhaarTitle.
  ///
  /// In en, this message translates to:
  /// **'Customers / Udhaar'**
  String get udhaarTitle;

  /// No description provided for @udhaarSummary.
  ///
  /// In en, this message translates to:
  /// **'Credit summary'**
  String get udhaarSummary;

  /// No description provided for @udhaarTotalLimit.
  ///
  /// In en, this message translates to:
  /// **'Approved credit'**
  String get udhaarTotalLimit;

  /// No description provided for @udhaarTotalOutstanding.
  ///
  /// In en, this message translates to:
  /// **'Outstanding'**
  String get udhaarTotalOutstanding;

  /// No description provided for @udhaarApprovedCustomers.
  ///
  /// In en, this message translates to:
  /// **'Approved customers'**
  String get udhaarApprovedCustomers;

  /// No description provided for @udhaarPendingApprovals.
  ///
  /// In en, this message translates to:
  /// **'Pending approvals'**
  String get udhaarPendingApprovals;

  /// No description provided for @udhaarEmpty.
  ///
  /// In en, this message translates to:
  /// **'No credit accounts yet'**
  String get udhaarEmpty;

  /// No description provided for @udhaarEmptyBody.
  ///
  /// In en, this message translates to:
  /// **'Customers who use Udhaar will appear here.'**
  String get udhaarEmptyBody;

  /// No description provided for @udhaarLoadError.
  ///
  /// In en, this message translates to:
  /// **'Could not load Udhaar accounts'**
  String get udhaarLoadError;

  /// No description provided for @udhaarCreditLimit.
  ///
  /// In en, this message translates to:
  /// **'Credit limit'**
  String get udhaarCreditLimit;

  /// No description provided for @udhaarOutstanding.
  ///
  /// In en, this message translates to:
  /// **'Outstanding'**
  String get udhaarOutstanding;

  /// No description provided for @udhaarApproved.
  ///
  /// In en, this message translates to:
  /// **'Approved'**
  String get udhaarApproved;

  /// No description provided for @udhaarPending.
  ///
  /// In en, this message translates to:
  /// **'Not approved'**
  String get udhaarPending;

  /// No description provided for @udhaarApprove.
  ///
  /// In en, this message translates to:
  /// **'Approve'**
  String get udhaarApprove;

  /// No description provided for @udhaarUpdateLimit.
  ///
  /// In en, this message translates to:
  /// **'Update limit'**
  String get udhaarUpdateLimit;

  /// No description provided for @udhaarLimitHint.
  ///
  /// In en, this message translates to:
  /// **'Enter limit in rupees, e.g. 500.00'**
  String get udhaarLimitHint;

  /// No description provided for @udhaarInvalidAmount.
  ///
  /// In en, this message translates to:
  /// **'Enter a valid non-negative amount with up to two decimals.'**
  String get udhaarInvalidAmount;

  /// No description provided for @udhaarRecordRepayment.
  ///
  /// In en, this message translates to:
  /// **'Record repayment'**
  String get udhaarRecordRepayment;

  /// No description provided for @udhaarRepaymentAmount.
  ///
  /// In en, this message translates to:
  /// **'Repayment amount'**
  String get udhaarRepaymentAmount;

  /// No description provided for @udhaarRepaymentRecorded.
  ///
  /// In en, this message translates to:
  /// **'Repayment recorded.'**
  String get udhaarRepaymentRecorded;

  /// No description provided for @udhaarAccountUpdated.
  ///
  /// In en, this message translates to:
  /// **'Credit account updated.'**
  String get udhaarAccountUpdated;

  /// No description provided for @udhaarCustomer.
  ///
  /// In en, this message translates to:
  /// **'Customer'**
  String get udhaarCustomer;

  /// No description provided for @voiceAssistantTab.
  ///
  /// In en, this message translates to:
  /// **'Voice Assistant'**
  String get voiceAssistantTab;

  /// No description provided for @voiceAssistantTitle.
  ///
  /// In en, this message translates to:
  /// **'Voice Assistant'**
  String get voiceAssistantTitle;

  /// No description provided for @assistantRestart.
  ///
  /// In en, this message translates to:
  /// **'Restart assistant'**
  String get assistantRestart;

  /// No description provided for @assistantSwitchToVoice.
  ///
  /// In en, this message translates to:
  /// **'Switch to voice'**
  String get assistantSwitchToVoice;

  /// No description provided for @assistantSwitchToText.
  ///
  /// In en, this message translates to:
  /// **'Switch to text'**
  String get assistantSwitchToText;

  /// No description provided for @assistantUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Voice assistant is currently unavailable. Please try again later.'**
  String get assistantUnavailable;

  /// No description provided for @assistantConfirmationRequired.
  ///
  /// In en, this message translates to:
  /// **'This action requires your confirmation'**
  String get assistantConfirmationRequired;

  /// No description provided for @assistantConfirm.
  ///
  /// In en, this message translates to:
  /// **'Confirm'**
  String get assistantConfirm;

  /// No description provided for @assistantReject.
  ///
  /// In en, this message translates to:
  /// **'Reject'**
  String get assistantReject;

  /// No description provided for @assistantTypeMessage.
  ///
  /// In en, this message translates to:
  /// **'Type your message…'**
  String get assistantTypeMessage;

  /// No description provided for @assistantIdle.
  ///
  /// In en, this message translates to:
  /// **'Ready'**
  String get assistantIdle;

  /// No description provided for @assistantListening.
  ///
  /// In en, this message translates to:
  /// **'Listening…'**
  String get assistantListening;

  /// No description provided for @assistantProcessing.
  ///
  /// In en, this message translates to:
  /// **'Processing…'**
  String get assistantProcessing;

  /// No description provided for @assistantSpeaking.
  ///
  /// In en, this message translates to:
  /// **'Speaking…'**
  String get assistantSpeaking;

  /// No description provided for @assistantTapToSpeak.
  ///
  /// In en, this message translates to:
  /// **'Tap to speak'**
  String get assistantTapToSpeak;

  /// No description provided for @assistantTapToStop.
  ///
  /// In en, this message translates to:
  /// **'Tap to stop listening'**
  String get assistantTapToStop;

  /// No description provided for @assistantCancel.
  ///
  /// In en, this message translates to:
  /// **'Cancel'**
  String get assistantCancel;

  /// No description provided for @dismiss.
  ///
  /// In en, this message translates to:
  /// **'Dismiss'**
  String get dismiss;

  /// No description provided for @cashHandoversTab.
  ///
  /// In en, this message translates to:
  /// **'Cash handovers'**
  String get cashHandoversTab;

  /// No description provided for @moreTab.
  ///
  /// In en, this message translates to:
  /// **'More'**
  String get moreTab;

  /// No description provided for @storeAvailability.
  ///
  /// In en, this message translates to:
  /// **'Store availability'**
  String get storeAvailability;

  /// No description provided for @storeAvailabilityHelp.
  ///
  /// In en, this message translates to:
  /// **'When offline, your store stays visible but cannot accept new orders.'**
  String get storeAvailabilityHelp;

  /// No description provided for @needsAttention.
  ///
  /// In en, this message translates to:
  /// **'Needs your attention'**
  String get needsAttention;

  /// No description provided for @noPendingOrders.
  ///
  /// In en, this message translates to:
  /// **'No orders need attention right now.'**
  String get noPendingOrders;

  /// No description provided for @todaysOverview.
  ///
  /// In en, this message translates to:
  /// **'Today\'s overview'**
  String get todaysOverview;

  /// No description provided for @todaysSales.
  ///
  /// In en, this message translates to:
  /// **'Today\'s sales'**
  String get todaysSales;

  /// No description provided for @ordersToday.
  ///
  /// In en, this message translates to:
  /// **'Orders today'**
  String get ordersToday;

  /// No description provided for @completedOrders.
  ///
  /// In en, this message translates to:
  /// **'Completed orders'**
  String get completedOrders;

  /// No description provided for @inventoryTitle.
  ///
  /// In en, this message translates to:
  /// **'Inventory'**
  String get inventoryTitle;

  /// No description provided for @lowStock.
  ///
  /// In en, this message translates to:
  /// **'Low stock'**
  String get lowStock;

  /// No description provided for @outOfStock.
  ///
  /// In en, this message translates to:
  /// **'Out of stock'**
  String get outOfStock;

  /// No description provided for @manageProducts.
  ///
  /// In en, this message translates to:
  /// **'Manage products'**
  String get manageProducts;

  /// No description provided for @udhaarSummaryTitle.
  ///
  /// In en, this message translates to:
  /// **'Outstanding Udhaar'**
  String get udhaarSummaryTitle;

  /// No description provided for @viewUdhaar.
  ///
  /// In en, this message translates to:
  /// **'View Udhaar'**
  String get viewUdhaar;

  /// No description provided for @recentActivity.
  ///
  /// In en, this message translates to:
  /// **'Recent activity'**
  String get recentActivity;

  /// No description provided for @viewOrders.
  ///
  /// In en, this message translates to:
  /// **'View orders'**
  String get viewOrders;

  /// No description provided for @noRecentActivity.
  ///
  /// In en, this message translates to:
  /// **'No recent activity yet.'**
  String get noRecentActivity;

  /// No description provided for @orderReview.
  ///
  /// In en, this message translates to:
  /// **'Review order'**
  String get orderReview;

  /// No description provided for @notificationsTitle.
  ///
  /// In en, this message translates to:
  /// **'Notifications'**
  String get notificationsTitle;

  /// No description provided for @businessProfile.
  ///
  /// In en, this message translates to:
  /// **'Business profile'**
  String get businessProfile;

  /// No description provided for @businessAvailability.
  ///
  /// In en, this message translates to:
  /// **'Business availability'**
  String get businessAvailability;

  /// No description provided for @deliveryPickupSettings.
  ///
  /// In en, this message translates to:
  /// **'Delivery and Pickup'**
  String get deliveryPickupSettings;

  /// No description provided for @helpSupport.
  ///
  /// In en, this message translates to:
  /// **'Help and support'**
  String get helpSupport;

  /// No description provided for @accountSection.
  ///
  /// In en, this message translates to:
  /// **'Account'**
  String get accountSection;

  /// No description provided for @vendorReportsTitle.
  ///
  /// In en, this message translates to:
  /// **'Reports'**
  String get vendorReportsTitle;

  /// No description provided for @vendorCommission.
  ///
  /// In en, this message translates to:
  /// **'Commission'**
  String get vendorCommission;

  /// No description provided for @vendorCashHandoversTitle.
  ///
  /// In en, this message translates to:
  /// **'Cash handovers'**
  String get vendorCashHandoversTitle;

  /// No description provided for @vendorWeatherTitle.
  ///
  /// In en, this message translates to:
  /// **'Weather'**
  String get vendorWeatherTitle;

  /// No description provided for @vendorReviewsTitle.
  ///
  /// In en, this message translates to:
  /// **'Reviews'**
  String get vendorReviewsTitle;

  /// No description provided for @vendorVoiceAssistantTitle.
  ///
  /// In en, this message translates to:
  /// **'Voice assistant'**
  String get vendorVoiceAssistantTitle;

  /// No description provided for @agentTasksTab.
  ///
  /// In en, this message translates to:
  /// **'Tasks'**
  String get agentTasksTab;

  /// No description provided for @agentAvailableTasks.
  ///
  /// In en, this message translates to:
  /// **'Available'**
  String get agentAvailableTasks;

  /// No description provided for @agentActiveTasks.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get agentActiveTasks;

  /// No description provided for @agentNoDeliveryRequests.
  ///
  /// In en, this message translates to:
  /// **'No delivery requests available'**
  String get agentNoDeliveryRequests;

  /// No description provided for @agentPickup.
  ///
  /// In en, this message translates to:
  /// **'Pickup'**
  String get agentPickup;

  /// No description provided for @agentDestination.
  ///
  /// In en, this message translates to:
  /// **'Destination'**
  String get agentDestination;

  /// No description provided for @agentRoadDistance.
  ///
  /// In en, this message translates to:
  /// **'Road distance'**
  String get agentRoadDistance;

  /// No description provided for @agentEstimatedEarnings.
  ///
  /// In en, this message translates to:
  /// **'Estimated earnings'**
  String get agentEstimatedEarnings;

  /// No description provided for @agentEarningUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Earning estimate unavailable'**
  String get agentEarningUnavailable;

  /// No description provided for @agentAcceptBy.
  ///
  /// In en, this message translates to:
  /// **'Accept by'**
  String get agentAcceptBy;

  /// No description provided for @agentAccept.
  ///
  /// In en, this message translates to:
  /// **'Accept'**
  String get agentAccept;

  /// No description provided for @agentDecline.
  ///
  /// In en, this message translates to:
  /// **'Decline'**
  String get agentDecline;

  /// No description provided for @agentEarningsTitle.
  ///
  /// In en, this message translates to:
  /// **'Earnings'**
  String get agentEarningsTitle;

  /// No description provided for @agentTotalEarned.
  ///
  /// In en, this message translates to:
  /// **'Total earned'**
  String get agentTotalEarned;

  /// No description provided for @agentPayable.
  ///
  /// In en, this message translates to:
  /// **'Payable'**
  String get agentPayable;

  /// No description provided for @agentEarningsEmpty.
  ///
  /// In en, this message translates to:
  /// **'Earnings appear after a delivery is completed.'**
  String get agentEarningsEmpty;

  /// No description provided for @agentProfileTitle.
  ///
  /// In en, this message translates to:
  /// **'Profile'**
  String get agentProfileTitle;

  /// No description provided for @agentApprovalStatus.
  ///
  /// In en, this message translates to:
  /// **'Approval status'**
  String get agentApprovalStatus;

  /// No description provided for @agentLicenceStatus.
  ///
  /// In en, this message translates to:
  /// **'Driving licence'**
  String get agentLicenceStatus;

  /// No description provided for @agentRegisteredOn.
  ///
  /// In en, this message translates to:
  /// **'Registered on'**
  String get agentRegisteredOn;

  /// No description provided for @productsInCatalogue.
  ///
  /// In en, this message translates to:
  /// **'Products in catalogue'**
  String get productsInCatalogue;

  /// No description provided for @openOrders.
  ///
  /// In en, this message translates to:
  /// **'Open orders'**
  String get openOrders;

  /// No description provided for @lowStockHelp.
  ///
  /// In en, this message translates to:
  /// **'Items with 5 or fewer available units'**
  String get lowStockHelp;

  /// No description provided for @vendorDashboardUnavailable.
  ///
  /// In en, this message translates to:
  /// **'Some dashboard data could not be loaded.'**
  String get vendorDashboardUnavailable;

  /// No description provided for @vendorAvailabilityUpdated.
  ///
  /// In en, this message translates to:
  /// **'Store availability updated'**
  String get vendorAvailabilityUpdated;

  /// No description provided for @udhaarTab.
  ///
  /// In en, this message translates to:
  /// **'Udhaar'**
  String get udhaarTab;

  /// No description provided for @tasksTab.
  ///
  /// In en, this message translates to:
  /// **'Tasks'**
  String get tasksTab;

  /// No description provided for @agentTasksTitle.
  ///
  /// In en, this message translates to:
  /// **'Delivery tasks'**
  String get agentTasksTitle;

  /// No description provided for @availableTasks.
  ///
  /// In en, this message translates to:
  /// **'Available'**
  String get availableTasks;

  /// No description provided for @activeTasks.
  ///
  /// In en, this message translates to:
  /// **'Active'**
  String get activeTasks;

  /// No description provided for @availabilityCapacity.
  ///
  /// In en, this message translates to:
  /// **'Availability and capacity'**
  String get availabilityCapacity;

  /// No description provided for @agentApplicationStatus.
  ///
  /// In en, this message translates to:
  /// **'Delivery partner application'**
  String get agentApplicationStatus;

  /// No description provided for @noAgentApplication.
  ///
  /// In en, this message translates to:
  /// **'You have not applied to be a delivery partner yet.'**
  String get noAgentApplication;

  /// No description provided for @viewApplication.
  ///
  /// In en, this message translates to:
  /// **'View application'**
  String get viewApplication;

  /// No description provided for @fulfilmentDelivery.
  ///
  /// In en, this message translates to:
  /// **'Delivery'**
  String get fulfilmentDelivery;

  /// No description provided for @fulfilmentPickup.
  ///
  /// In en, this message translates to:
  /// **'Pickup'**
  String get fulfilmentPickup;

  /// No description provided for @operationsSection.
  ///
  /// In en, this message translates to:
  /// **'Operations'**
  String get operationsSection;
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
