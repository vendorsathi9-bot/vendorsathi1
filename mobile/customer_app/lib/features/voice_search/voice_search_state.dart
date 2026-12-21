/// Customer voice-search state.
///
/// This is deliberately not the vendor conversational assistant. The customer
/// scope is voice search over the existing discovery API: recognised text is
/// handed to the normal Search tab, and no business action is executed here.
enum VoiceSearchStatus {
  ready,
  listening,
  processing,
  speaking,
  error,
  unavailable,
}

enum VoiceSearchError {
  permissionDenied,
  unsupportedLanguage,
  deviceUnavailable,
  failed,
}

class VoiceSearchState {
  const VoiceSearchState({
    this.status = VoiceSearchStatus.ready,
    this.transcript = '',
    this.error,
    this.submittedQuery,
  });

  final VoiceSearchStatus status;
  final String transcript;
  final VoiceSearchError? error;
  final String? submittedQuery;

  VoiceSearchState copyWith({
    VoiceSearchStatus? status,
    String? transcript,
    VoiceSearchError? error,
    bool clearError = false,
    String? submittedQuery,
    bool clearSubmittedQuery = false,
  }) {
    return VoiceSearchState(
      status: status ?? this.status,
      transcript: transcript ?? this.transcript,
      error: clearError ? null : (error ?? this.error),
      submittedQuery: clearSubmittedQuery
          ? null
          : (submittedQuery ?? this.submittedQuery),
    );
  }
}
