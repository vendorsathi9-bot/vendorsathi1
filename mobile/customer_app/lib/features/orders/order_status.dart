import 'package:customer_app/l10n/app_localizations.dart';

String orderStatusLabel(AppLocalizations l10n, String status) {
  switch (status) {
    case 'placed':
      return l10n.orderStatusPlaced;
    case 'accepted':
      return l10n.orderStatusConfirmed;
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
      return l10n.orderTimedOutStatus;
    case 'failed':
      return l10n.orderFailedStatus;
    default:
      return status;
  }
}

String orderPaymentStatusLabel(AppLocalizations l10n, String status) {
  switch (status) {
    case 'paid':
      return l10n.orderPaymentPaid;
    case 'failed':
      return l10n.orderPaymentFailed;
    case 'expired':
      return l10n.orderPaymentExpired;
    case 'pending':
      return l10n.orderPaymentPending;
    default:
      return l10n.orderPaymentCash;
  }
}

String orderFulfilmentLabel(AppLocalizations l10n, String type) {
  return type == 'delivery'
      ? l10n.cartFulfilmentDelivery
      : l10n.cartFulfilmentPickup;
}
