/// Server-issued application records. Nothing here is cached or fabricated:
/// every instance comes from a successful API response.
enum ApprovalStatus { pending, approved, rejected, suspended, unknown }

ApprovalStatus parseApprovalStatus(Object? value) {
  switch (value?.toString().toLowerCase()) {
    case 'pending':
    case 'pending_review':
    case 'under_review':
      return ApprovalStatus.pending;
    case 'approved':
      return ApprovalStatus.approved;
    case 'rejected':
      return ApprovalStatus.rejected;
    case 'suspended':
      return ApprovalStatus.suspended;
    default:
      return ApprovalStatus.unknown;
  }
}

class VendorApplication {
  const VendorApplication({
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
    required this.createdAt,
    required this.updatedAt,
  });

  factory VendorApplication.fromJson(Map<String, dynamic> json) {
    return VendorApplication(
      id: json['id']?.toString() ?? '',
      ownerUserId: json['owner_user_id']?.toString() ?? '',
      businessName: json['business_name']?.toString() ?? '',
      ownerName: json['owner_name']?.toString() ?? '',
      phone: json['phone']?.toString() ?? '',
      email: json['email']?.toString() ?? '',
      businessAddress: json['business_address']?.toString() ?? '',
      latitude: json['latitude']?.toString() ?? '',
      longitude: json['longitude']?.toString() ?? '',
      approvalStatus: json['approval_status']?.toString() ?? '',
      createdAt: json['created_at']?.toString() ?? '',
      updatedAt: json['updated_at']?.toString() ?? '',
    );
  }

  final String id;
  final String ownerUserId;
  final String businessName;
  final String ownerName;
  final String phone;
  final String email;
  final String businessAddress;
  final String latitude;
  final String longitude;
  final String approvalStatus;
  final String createdAt;
  final String updatedAt;

  ApprovalStatus get status => parseApprovalStatus(approvalStatus);
}

class AgentApplication {
  const AgentApplication({
    required this.id,
    required this.userId,
    required this.name,
    required this.phone,
    required this.address,
    required this.licenceNumber,
    required this.licenceDocumentKey,
    required this.approvalStatus,
    required this.createdAt,
    required this.updatedAt,
  });

  factory AgentApplication.fromJson(Map<String, dynamic> json) {
    return AgentApplication(
      id: json['id']?.toString() ?? '',
      userId: json['user_id']?.toString() ?? '',
      name: json['name']?.toString() ?? '',
      phone: json['phone']?.toString() ?? '',
      address: json['address']?.toString() ?? '',
      licenceNumber: json['licence_number']?.toString() ?? '',
      licenceDocumentKey: json['licence_document_key']?.toString() ?? '',
      approvalStatus: json['approval_status']?.toString() ?? '',
      createdAt: json['created_at']?.toString() ?? '',
      updatedAt: json['updated_at']?.toString() ?? '',
    );
  }

  final String id;
  final String userId;
  final String name;
  final String phone;
  final String address;
  final String licenceNumber;
  final String licenceDocumentKey;
  final String approvalStatus;
  final String createdAt;
  final String updatedAt;

  ApprovalStatus get status => parseApprovalStatus(approvalStatus);
}
