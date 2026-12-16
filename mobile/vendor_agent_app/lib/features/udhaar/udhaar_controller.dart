import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/network/api_exception.dart';
import 'package:vendor_agent_app/features/udhaar/udhaar_models.dart';
import 'package:vendor_agent_app/features/udhaar/udhaar_repository.dart';

final udhaarRepositoryProvider = Provider<UdhaarRepository>((ref) {
  return UdhaarRepositoryImpl(ref.watch(apiClientProvider));
});

class UdhaarState {
  final bool loading;
  final CreditSummary? summary;
  final List<CreditAccount> accounts;
  final String? errorMessage;
  final bool busy;

  const UdhaarState({
    this.loading = false,
    this.summary,
    this.accounts = const [],
    this.errorMessage,
    this.busy = false,
  });

  UdhaarState copyWith({
    bool? loading,
    CreditSummary? summary,
    List<CreditAccount>? accounts,
    String? errorMessage,
    bool? busy,
  }) {
    return UdhaarState(
      loading: loading ?? this.loading,
      summary: summary ?? this.summary,
      accounts: accounts ?? this.accounts,
      errorMessage: errorMessage,
      busy: busy ?? this.busy,
    );
  }
}

class UdhaarController extends Notifier<UdhaarState> {
  late final UdhaarRepository _repository;

  @override
  UdhaarState build() {
    _repository = ref.read(udhaarRepositoryProvider);
    return const UdhaarState();
  }

  Future<void> load() async {
    state = state.copyWith(loading: true, errorMessage: null);
    try {
      final results = await Future.wait<Object>([
        _repository.summary(),
        _repository.listAccounts(),
      ]);
      state = UdhaarState(
        summary: results[0] as CreditSummary,
        accounts: (results[1] as CreditAccountList).accounts,
      );
    } on ApiException catch (error) {
      state = state.copyWith(loading: false, errorMessage: error.message);
    } catch (error) {
      state = state.copyWith(loading: false, errorMessage: error.toString());
    }
  }

  Future<bool> approve(String customerId, String limit) =>
      _mutate(() => _repository.approve(customerId, limit));

  Future<bool> updateLimit(String customerId, String limit) =>
      _mutate(() => _repository.updateLimit(customerId, limit));

  Future<bool> repay(String customerId, String amount) => _mutate(
    () => _repository.repay(customerId, amount, udhaarIdempotencyKey()),
  );

  Future<bool> _mutate(Future<Object?> Function() action) async {
    state = state.copyWith(busy: true, errorMessage: null);
    try {
      await action();
      state = state.copyWith(busy: false);
      await load();
      return true;
    } on ApiException catch (error) {
      state = state.copyWith(busy: false, errorMessage: error.message);
      return false;
    } catch (error) {
      state = state.copyWith(busy: false, errorMessage: error.toString());
      return false;
    }
  }
}

final udhaarControllerProvider =
    NotifierProvider<UdhaarController, UdhaarState>(UdhaarController.new);
