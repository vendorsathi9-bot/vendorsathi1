import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_model.dart';
import 'package:vendor_agent_app/features/vendor_operations/vendor_profile_repository.dart';

enum VendorProfilePhase { initial, loading, ready, loadFailed }

enum VendorOperationPhase { idle, updating, success, failed }

enum VendorOperationKind { availability, fulfilment, profile }

class VendorProfileState {
  const VendorProfileState({
    this.phase = VendorProfilePhase.initial,
    this.profile,
    this.loadError,
    this.operationPhase = VendorOperationPhase.idle,
    this.operationKind,
    this.operationError,
  });

  final VendorProfilePhase phase;
  final VendorProfile? profile;
  final ApiException? loadError;
  final VendorOperationPhase operationPhase;
  final VendorOperationKind? operationKind;
  final ApiException? operationError;

  bool get isLoading =>
      phase == VendorProfilePhase.initial ||
      phase == VendorProfilePhase.loading;

  bool get isBusy => operationPhase == VendorOperationPhase.updating;

  VendorProfileState copyWith({
    VendorProfilePhase? phase,
    VendorProfile? profile,
    ApiException? loadError,
    bool clearLoadError = false,
    VendorOperationPhase? operationPhase,
    VendorOperationKind? operationKind,
    bool clearOperationKind = false,
    ApiException? operationError,
    bool clearOperationError = false,
  }) {
    return VendorProfileState(
      phase: phase ?? this.phase,
      profile: profile ?? this.profile,
      loadError: clearLoadError ? null : loadError ?? this.loadError,
      operationPhase: operationPhase ?? this.operationPhase,
      operationKind: clearOperationKind
          ? null
          : operationKind ?? this.operationKind,
      operationError: clearOperationError
          ? null
          : operationError ?? this.operationError,
    );
  }
}

/// Loads and mutates the real profile. API calls only happen inside these
/// controller methods; [build] never performs I/O.
class VendorProfileController extends Notifier<VendorProfileState> {
  @override
  VendorProfileState build() => const VendorProfileState();

  VendorProfileRepository get _repository =>
      ref.read(vendorProfileRepositoryProvider);

  bool get _canOperate => state.profile?.isApproved ?? false;

  // Remembered only so a failed operation can be retried from the UI without
  // re-entering the form or guessing the previous toggle value.
  ({bool online})? _lastAvailability;
  ({bool delivery, bool pickup})? _lastFulfilment;
  ({
    String businessName,
    String ownerName,
    String phone,
    String email,
    String businessAddress,
  })?
  _lastProfileUpdate;

  Future<void> load() async {
    if (state.phase == VendorProfilePhase.loading) return;
    state = state.copyWith(
      phase: VendorProfilePhase.loading,
      clearLoadError: true,
      operationPhase: VendorOperationPhase.idle,
      clearOperationKind: true,
      clearOperationError: true,
    );
    try {
      final profile = await _repository.fetchVendorProfile();
      state = state.copyWith(phase: VendorProfilePhase.ready, profile: profile);
    } on ApiException catch (error) {
      state = state.copyWith(
        phase: VendorProfilePhase.loadFailed,
        loadError: error,
      );
    }
  }

  Future<void> setAvailability({required bool online}) async {
    if (state.isBusy || !_canOperate) return;
    _lastAvailability = (online: online);
    await _runOperation(
      kind: VendorOperationKind.availability,
      action: () => _repository.setAvailability(online: online),
    );
  }

  Future<void> setFulfilment({
    required bool deliveryEnabled,
    required bool pickupEnabled,
  }) async {
    if (state.isBusy || !_canOperate) return;
    _lastFulfilment = (delivery: deliveryEnabled, pickup: pickupEnabled);
    await _runOperation(
      kind: VendorOperationKind.fulfilment,
      action: () => _repository.setFulfilment(
        deliveryEnabled: deliveryEnabled,
        pickupEnabled: pickupEnabled,
      ),
    );
  }

  Future<void> updateProfile({
    required String businessName,
    required String ownerName,
    required String phone,
    required String email,
    required String businessAddress,
  }) async {
    if (state.isBusy || !_canOperate) return;
    _lastProfileUpdate = (
      businessName: businessName,
      ownerName: ownerName,
      phone: phone,
      email: email,
      businessAddress: businessAddress,
    );
    await _runOperation(
      kind: VendorOperationKind.profile,
      action: () => _repository.updateProfile(
        businessName: businessName,
        ownerName: ownerName,
        phone: phone,
        email: email,
        businessAddress: businessAddress,
      ),
    );
  }

  /// Re-issues the last failed write with the exact same request.
  Future<void> retryOperation() async {
    if (state.operationPhase != VendorOperationPhase.failed) return;
    switch (state.operationKind) {
      case VendorOperationKind.availability:
        final request = _lastAvailability;
        if (request != null) {
          await setAvailability(online: request.online);
        }
      case VendorOperationKind.fulfilment:
        final request = _lastFulfilment;
        if (request != null) {
          await setFulfilment(
            deliveryEnabled: request.delivery,
            pickupEnabled: request.pickup,
          );
        }
      case VendorOperationKind.profile:
        final request = _lastProfileUpdate;
        if (request != null) {
          await updateProfile(
            businessName: request.businessName,
            ownerName: request.ownerName,
            phone: request.phone,
            email: request.email,
            businessAddress: request.businessAddress,
          );
        }
      case null:
        return;
    }
  }

  Future<void> _runOperation({
    required VendorOperationKind kind,
    required Future<VendorProfile> Function() action,
  }) async {
    state = state.copyWith(
      operationPhase: VendorOperationPhase.updating,
      operationKind: kind,
      clearOperationError: true,
    );
    try {
      final profile = await action();
      state = state.copyWith(
        profile: profile,
        operationPhase: VendorOperationPhase.success,
      );
    } on ApiException catch (error) {
      // Keep the last known server profile: the UI must not invent a state
      // that the server never confirmed.
      state = state.copyWith(
        operationPhase: VendorOperationPhase.failed,
        operationError: error,
      );
    }
  }
}

final vendorProfileControllerProvider =
    NotifierProvider<VendorProfileController, VendorProfileState>(
      VendorProfileController.new,
    );
