import 'package:vendor_agent_app/features/onboarding/application_models.dart';

/// Server-issued shop profile for the vendor operating-status screen.
///
/// Every field comes from `GET /vendor/profile` (or a successful PATCH
/// response). In particular, [canAcceptNewOrders] is never recomputed here:
/// it is the authoritative value derived by the server.
class VendorProfile {
  const VendorProfile({
    required this.id,
    required this.ownerUserId,
    required this.businessName,
    required this.ownerName,
    required this.phone,
    required this.email,
    required this.businessAddress,
    required this.latitude,
    required this.longitude,
    required this.approvalStatus,
    required this.onlineStatus,
    required this.deliveryEnabled,
    required this.pickupEnabled,
    required this.canAcceptNewOrders,
    required this.createdAt,
    required this.updatedAt,
  });

  factory VendorProfile.fromJson(Map<String, dynamic> json) {
    return VendorProfile(
      id: json['id']?.toString() ?? '',
      ownerUserId: json['owner_user_id']?.toString() ?? '',
      businessName: json['business_name']?.toString() ?? '',
      ownerName: json['owner_name']?.toString() ?? '',
      phone: json['phone']?.toString() ?? '',
      email: json['email']?.toString() ?? '',
      businessAddress: json['business_address']?.toString() ?? '',
      latitude: _coordinate(json['latitude']),
      longitude: _coordinate(json['longitude']),
      approvalStatus: json['approval_status']?.toString() ?? '',
      onlineStatus: json['online_status']?.toString() ?? '',
      deliveryEnabled: json['delivery_enabled'] == true,
      pickupEnabled: json['pickup_enabled'] == true,
      canAcceptNewOrders: json['can_accept_new_orders'] == true,
      createdAt: json['created_at']?.toString() ?? '',
      updatedAt: json['updated_at']?.toString() ?? '',
    );
  }

  static double? _coordinate(Object? value) {
    if (value == null) return null;
    if (value is num) return value.toDouble();
    return double.tryParse(value.toString());
  }

  final String id;
  final String ownerUserId;
  final String businessName;
  final String ownerName;
  final String phone;
  final String email;
  final String businessAddress;
  final double? latitude;
  final double? longitude;
  final String approvalStatus;
  final String onlineStatus;
  final bool deliveryEnabled;
  final bool pickupEnabled;
  final bool canAcceptNewOrders;
  final String createdAt;
  final String updatedAt;

  ApprovalStatus get status => parseApprovalStatus(approvalStatus);

  bool get isOnline => onlineStatus == 'online';

  bool get isApproved => status == ApprovalStatus.approved;
}
