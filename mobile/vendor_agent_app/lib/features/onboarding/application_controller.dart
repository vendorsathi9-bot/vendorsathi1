import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/onboarding/application_models.dart';
import 'package:vendor_agent_app/features/onboarding/application_repository.dart';

enum ApplicationScreenPhase { initial, loading, empty, present, loadFailed }

enum ApplicationSubmitPhase { idle, submitting, success, conflict, failed }

class VendorApplicationState {
  const VendorApplicationState({
    this.phase = ApplicationScreenPhase.initial,
    this.application,
    this.loadError,
    this.submitPhase = ApplicationSubmitPhase.idle,
    this.submitError,
  });

  final ApplicationScreenPhase phase;
  final VendorApplication? application;
  final ApiException? loadError;
  final ApplicationSubmitPhase submitPhase;
  final ApiException? submitError;

  bool get isLoading =>
      phase == ApplicationScreenPhase.initial ||
      phase == ApplicationScreenPhase.loading;

  VendorApplicationState withLoad(
    ApplicationScreenPhase phase, {
    VendorApplication? application,
    ApiException? loadError,
  }) {
    return VendorApplicationState(
      phase: phase,
      application: application,
      loadError: loadError,
      submitPhase: submitPhase,
      submitError: submitError,
    );
  }

  VendorApplicationState withSubmission(
    ApplicationSubmitPhase submitPhase, {
    ApiException? submitError,
  }) {
    return VendorApplicationState(
      phase: phase,
      application: application,
      loadError: loadError,
      submitPhase: submitPhase,
      submitError: submitError,
    );
  }
}

class VendorApplicationController extends Notifier<VendorApplicationState> {
  @override
  VendorApplicationState build() => const VendorApplicationState();

  Future<void> load() async {
    if (state.phase == ApplicationScreenPhase.loading) return;
    state = state.withLoad(ApplicationScreenPhase.loading);
    try {
      final application = await ref
          .read(applicationRepositoryProvider)
          .fetchVendorApplication();
      state = state.withLoad(
        application == null
            ? ApplicationScreenPhase.empty
            : ApplicationScreenPhase.present,
        application: application,
      );
    } on ApiException catch (error) {
      state = state.withLoad(
        ApplicationScreenPhase.loadFailed,
        loadError: error,
      );
    }
  }

  Future<void> submit({
    required String businessName,
    required String ownerName,
    required String phone,
    required String email,
    required String businessAddress,
    required String latitude,
    required String longitude,
  }) async {
    if (state.submitPhase == ApplicationSubmitPhase.submitting) return;
    state = state.withSubmission(ApplicationSubmitPhase.submitting);
    try {
      final application = await ref
          .read(applicationRepositoryProvider)
          .submitVendorApplication(
            businessName: businessName,
            ownerName: ownerName,
            phone: phone,
            email: email,
            businessAddress: businessAddress,
            latitude: latitude,
            longitude: longitude,
          );
      state = VendorApplicationState(
        phase: ApplicationScreenPhase.present,
        application: application,
        submitPhase: ApplicationSubmitPhase.success,
      );
    } on ApiException catch (error) {
      state = state.withSubmission(
        error.isConflict
            ? ApplicationSubmitPhase.conflict
            : ApplicationSubmitPhase.failed,
        submitError: error,
      );
    }
  }
}

final vendorApplicationControllerProvider =
    NotifierProvider<VendorApplicationController, VendorApplicationState>(
      VendorApplicationController.new,
    );

class AgentApplicationState {
  const AgentApplicationState({
    this.phase = ApplicationScreenPhase.initial,
    this.application,
    this.loadError,
    this.submitPhase = ApplicationSubmitPhase.idle,
    this.submitError,
  });

  final ApplicationScreenPhase phase;
  final AgentApplication? application;
  final ApiException? loadError;
  final ApplicationSubmitPhase submitPhase;
  final ApiException? submitError;

  bool get isLoading =>
      phase == ApplicationScreenPhase.initial ||
      phase == ApplicationScreenPhase.loading;

  AgentApplicationState withLoad(
    ApplicationScreenPhase phase, {
    AgentApplication? application,
    ApiException? loadError,
  }) {
    return AgentApplicationState(
      phase: phase,
      application: application,
      loadError: loadError,
      submitPhase: submitPhase,
      submitError: submitError,
    );
  }

  AgentApplicationState withSubmission(
    ApplicationSubmitPhase submitPhase, {
    ApiException? submitError,
  }) {
    return AgentApplicationState(
      phase: phase,
      application: application,
      loadError: loadError,
      submitPhase: submitPhase,
      submitError: submitError,
    );
  }
}

class AgentApplicationController extends Notifier<AgentApplicationState> {
  @override
  AgentApplicationState build() => const AgentApplicationState();

  Future<void> load() async {
    if (state.phase == ApplicationScreenPhase.loading) return;
    state = state.withLoad(ApplicationScreenPhase.loading);
    try {
      final application = await ref
          .read(applicationRepositoryProvider)
          .fetchAgentApplication();
      state = state.withLoad(
        application == null
            ? ApplicationScreenPhase.empty
            : ApplicationScreenPhase.present,
        application: application,
      );
    } on ApiException catch (error) {
      state = state.withLoad(
        ApplicationScreenPhase.loadFailed,
        loadError: error,
      );
    }
  }

  /// Fail-closed: the upload step must supply a server-issued document key.
  /// The UI keeps this disabled until storage is available on the server.
  Future<void> submit({
    required String name,
    required String phone,
    required String address,
    required String licenceNumber,
    required String licenceDocumentKey,
  }) async {
    if (state.submitPhase == ApplicationSubmitPhase.submitting) return;
    state = state.withSubmission(ApplicationSubmitPhase.submitting);
    try {
      final application = await ref
          .read(applicationRepositoryProvider)
          .submitAgentApplication(
            name: name,
            phone: phone,
            address: address,
            licenceNumber: licenceNumber,
            licenceDocumentKey: licenceDocumentKey,
          );
      state = AgentApplicationState(
        phase: ApplicationScreenPhase.present,
        application: application,
        submitPhase: ApplicationSubmitPhase.success,
      );
    } on ApiException catch (error) {
      state = state.withSubmission(
        error.isConflict
            ? ApplicationSubmitPhase.conflict
            : ApplicationSubmitPhase.failed,
        submitError: error,
      );
    }
  }
}

final agentApplicationControllerProvider =
    NotifierProvider<AgentApplicationController, AgentApplicationState>(
      AgentApplicationController.new,
    );
