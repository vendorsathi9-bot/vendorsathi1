import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:customer_app/core/network/api_exception.dart';
import 'package:customer_app/features/customer_profile/customer_profile_models.dart';
import 'package:customer_app/features/customer_profile/customer_profile_repository.dart';
import 'package:customer_app/features/customer_profile/customer_profile_providers.dart';

enum CustomerProfileStatus { initial, loading, loaded, error }

class CustomerProfileState {
  final CustomerProfileStatus status;
  final CustomerAddress? address;
  final String? errorMessage;

  const CustomerProfileState({
    this.status = CustomerProfileStatus.initial,
    this.address,
    this.errorMessage,
  });

  CustomerProfileState copyWith({
    CustomerProfileStatus? status,
    CustomerAddress? address,
    String? errorMessage,
  }) {
    return CustomerProfileState(
      status: status ?? this.status,
      address: address ?? this.address,
      errorMessage: errorMessage ?? this.errorMessage,
    );
  }
}

class CustomerProfileController extends Notifier<CustomerProfileState> {
  late final CustomerProfileRepository _repository;

  @override
  CustomerProfileState build() {
    _repository = ref.read(customerProfileRepositoryProvider);
    return const CustomerProfileState(status: CustomerProfileStatus.initial);
  }

  Future<void> loadAddress() async {
    state = state.copyWith(
      status: CustomerProfileStatus.loading,
      errorMessage: null,
    );
    try {
      final address = await _repository.getAddress();
      state = CustomerProfileState(
        status: CustomerProfileStatus.loaded,
        address: address,
      );
    } on ApiException catch (e) {
      state = state.copyWith(
        status: CustomerProfileStatus.error,
        errorMessage: e.message,
      );
    } catch (e) {
      state = state.copyWith(
        status: CustomerProfileStatus.error,
        errorMessage: e.toString(),
      );
    }
  }

  Future<void> saveAddress(CustomerAddress address) async {
    state = state.copyWith(
      status: CustomerProfileStatus.loading,
      errorMessage: null,
    );
    try {
      final saved = await _repository.upsertAddress(address);
      state = state.copyWith(
        status: CustomerProfileStatus.loaded,
        address: saved,
      );
    } on ApiException catch (e) {
      state = state.copyWith(
        status: CustomerProfileStatus.error,
        errorMessage: e.message,
      );
      rethrow;
    } catch (e) {
      state = state.copyWith(
        status: CustomerProfileStatus.error,
        errorMessage: e.toString(),
      );
      rethrow;
    }
  }

  Future<void> deleteAddress() async {
    state = state.copyWith(
      status: CustomerProfileStatus.loading,
      errorMessage: null,
    );
    try {
      await _repository.deleteAddress();
      state = const CustomerProfileState(status: CustomerProfileStatus.loaded);
    } on ApiException catch (e) {
      state = state.copyWith(
        status: CustomerProfileStatus.error,
        errorMessage: e.message,
      );
      rethrow;
    } catch (e) {
      state = state.copyWith(
        status: CustomerProfileStatus.error,
        errorMessage: e.toString(),
      );
      rethrow;
    }
  }

  Future<ServiceabilityResponse> checkServiceability(String pincode) async {
    return _repository.checkServiceability(pincode);
  }
}

final customerProfileControllerProvider =
    NotifierProvider<CustomerProfileController, CustomerProfileState>(
      CustomerProfileController.new,
    );
