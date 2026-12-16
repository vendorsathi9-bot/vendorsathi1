class CustomerAddress {
  final String id;
  final String customerUserId;
  final String houseBuilding;
  final String street;
  final String locality;
  final String city;
  final String state;
  final String pincode;
  final double? latitude;
  final double? longitude;
  final DateTime createdAt;
  final DateTime updatedAt;

  CustomerAddress({
    required this.id,
    required this.customerUserId,
    required this.houseBuilding,
    required this.street,
    required this.locality,
    required this.city,
    required this.state,
    required this.pincode,
    this.latitude,
    this.longitude,
    required this.createdAt,
    required this.updatedAt,
  });

  factory CustomerAddress.fromJson(Map<String, dynamic> json) {
    return CustomerAddress(
      id: json['id'] as String,
      customerUserId: json['customer_user_id'] as String,
      houseBuilding: json['house_building'] as String,
      street: json['street'] as String,
      locality: json['locality'] as String,
      city: json['city'] as String,
      state: json['state'] as String,
      pincode: json['pincode'] as String,
      latitude: (json['latitude'] as num?)?.toDouble(),
      longitude: (json['longitude'] as num?)?.toDouble(),
      createdAt: DateTime.parse(json['created_at'] as String),
      updatedAt: DateTime.parse(json['updated_at'] as String),
    );
  }

  Map<String, dynamic> toJson() {
    return {
      'house_building': houseBuilding,
      'street': street,
      'locality': locality,
      'city': city,
      'state': state,
      'pincode': pincode,
    };
  }

  String get fullAddress {
    return '$houseBuilding, $street, $locality, $city, $state - $pincode';
  }

  String get shortAddress {
    return '$locality, $city';
  }
}

class ServicePincode {
  final String id;
  final String pincode;
  final bool active;
  final String createdBy;
  final String? updatedBy;
  final DateTime createdAt;
  final DateTime updatedAt;

  ServicePincode({
    required this.id,
    required this.pincode,
    required this.active,
    required this.createdBy,
    this.updatedBy,
    required this.createdAt,
    required this.updatedAt,
  });

  factory ServicePincode.fromJson(Map<String, dynamic> json) {
    return ServicePincode(
      id: json['id'] as String,
      pincode: json['pincode'] as String,
      active: json['active'] as bool,
      createdBy: json['created_by'] as String,
      updatedBy: json['updated_by'] as String?,
      createdAt: DateTime.parse(json['created_at'] as String),
      updatedAt: DateTime.parse(json['updated_at'] as String),
    );
  }
}

class ServiceabilityResponse {
  final String pincode;
  final bool serviceable;
  final int? deliveryRatePaisePerKm;

  ServiceabilityResponse({
    required this.pincode,
    required this.serviceable,
    this.deliveryRatePaisePerKm,
  });

  factory ServiceabilityResponse.fromJson(Map<String, dynamic> json) {
    return ServiceabilityResponse(
      pincode: json['pincode'] as String,
      serviceable: json['serviceable'] as bool,
      deliveryRatePaisePerKm: (json['delivery_rate_paise_per_km'] as num?)
          ?.toInt(),
    );
  }
}
