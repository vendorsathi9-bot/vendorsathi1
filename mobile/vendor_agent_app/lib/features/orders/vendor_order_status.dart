import 'package:vendor_agent_app/l10n/app_localizations.dart';

String vendorOrderStatusLabel(AppLocalizations l10n, String status) {
  switch (status) {
    case 'placed':
      return l10n.orderStatusPlaced;
    case 'accepted':
      return l10n.orderStatusAccepted;
    case 'preparing':
      return l10n.orderStatusPreparing;
    case 'ready':
      return l10n.orderStatusReady;
    case 'out_for_delivery':
      return l10n.orderStatusOutForDelivery;
    case 'delivered':
      return l10n.orderStatusDelivered;
    case 'cancelled':
      return l10n.orderStatusCancelled;
    case 'rejected':
      return l10n.orderStatusRejected;
    case 'timed_out':
      return l10n.orderStatusTimedOut;
    case 'failed':
      return l10n.orderStatusFailed;
    default:
      return status;
  }
}

String vendorPaymentLabel(AppLocalizations l10n, String status) {
  switch (status) {
    case 'paid':
      return l10n.orderPaymentPaid;
    case 'pending':
      return l10n.orderPaymentPending;
    case 'failed':
      return l10n.orderPaymentFailed;
    case 'expired':
      return l10n.orderPaymentExpired;
    default:
      return l10n.orderPaymentCash;
  }
}
