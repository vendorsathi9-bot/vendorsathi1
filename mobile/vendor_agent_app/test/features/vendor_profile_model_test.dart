import 'package:flutter_test/flutter_test.dart';
import 'package:vendor_agent_app/features/onboarding/application_models.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_model.dart';

Map<String, dynamic> _json({
  String approvalStatus = 'approved',
  String onlineStatus = 'offline',
  bool deliveryEnabled = true,
  bool pickupEnabled = true,
  bool canAcceptNewOrders = false,
  Object? latitude = 12.97,
  Object? longitude = 77.59,
}) {
  return <String, dynamic>{
    'id': 'v-1',
    'owner_user_id': 'u-1',
    'business_name': 'Test Shop',
    'owner_name': 'Test Owner',
    'phone': '9876543210',
    'email': 'owner@example.com',
    'business_address': '12 Main Street',
    'latitude': latitude,
    'longitude': longitude,
    'approval_status': approvalStatus,
    'online_status': onlineStatus,
    'delivery_enabled': deliveryEnabled,
    'pickup_enabled': pickupEnabled,
    'can_accept_new_orders': canAcceptNewOrders,
    'created_at': '2026-01-01T00:00:00Z',
    'updated_at': '2026-01-02T00:00:00Z',
  };
}

void main() {
  test('parses the full server profile including derived order state', () {
    final profile = VendorProfile.fromJson(
      _json(onlineStatus: 'online', canAcceptNewOrders: true),
    );

    expect(profile.id, 'v-1');
    expect(profile.ownerUserId, 'u-1');
    expect(profile.businessName, 'Test Shop');
    expect(profile.ownerName, 'Test Owner');
    expect(profile.phone, '9876543210');
    expect(profile.email, 'owner@example.com');
    expect(profile.businessAddress, '12 Main Street');
    expect(profile.latitude, 12.97);
    expect(profile.longitude, 77.59);
    expect(profile.approvalStatus, 'approved');
    expect(profile.status, ApprovalStatus.approved);
    expect(profile.onlineStatus, 'online');
    expect(profile.isOnline, isTrue);
    expect(profile.deliveryEnabled, isTrue);
    expect(profile.pickupEnabled, isTrue);
    expect(profile.canAcceptNewOrders, isTrue);
    expect(profile.isApproved, isTrue);
    expect(profile.createdAt, '2026-01-01T00:00:00Z');
    expect(profile.updatedAt, '2026-01-02T00:00:00Z');
  });

  test('null coordinates and false flags are preserved', () {
    final profile = VendorProfile.fromJson(
      _json(
        latitude: null,
        longitude: null,
        deliveryEnabled: false,
        pickupEnabled: false,
        canAcceptNewOrders: false,
      ),
    );

    expect(profile.latitude, isNull);
    expect(profile.longitude, isNull);
    expect(profile.deliveryEnabled, isFalse);
    expect(profile.pickupEnabled, isFalse);
    expect(profile.canAcceptNewOrders, isFalse);
    expect(profile.isOnline, isFalse);
  });

  test('string coordinates are parsed without fabrication', () {
    final profile = VendorProfile.fromJson(
      _json(latitude: '12.5', longitude: '77.5'),
    );
    expect(profile.latitude, 12.5);
    expect(profile.longitude, 77.5);
  });

  test('suspended is a real approval status', () {
    final profile = VendorProfile.fromJson(_json(approvalStatus: 'suspended'));
    expect(profile.status, ApprovalStatus.suspended);
    expect(profile.isApproved, isFalse);

    expect(parseApprovalStatus('SUSPENDED'), ApprovalStatus.suspended);
    expect(parseApprovalStatus('pending_review'), ApprovalStatus.pending);
    expect(parseApprovalStatus('something-else'), ApprovalStatus.unknown);
  });
}
