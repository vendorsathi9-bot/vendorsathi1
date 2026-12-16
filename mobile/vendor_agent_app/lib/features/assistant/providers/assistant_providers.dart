import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_tts/flutter_tts.dart';
import 'package:permission_handler/permission_handler.dart';
import 'package:speech_to_text/speech_recognition_error.dart';
import 'package:speech_to_text/speech_recognition_result.dart';
import 'package:speech_to_text/speech_to_text.dart';
import 'package:vendor_agent_app/features/assistant/models/assistant_models.dart';
import 'package:vendor_agent_app/features/assistant/repository/assistant_repository.dart';

final speechToTextProvider = Provider<SpeechToText>((ref) => SpeechToText());
final flutterTtsProvider = Provider<FlutterTts>((ref) => FlutterTts());

class AssistantState {
  const AssistantState({
    this.status = AssistantControllerStatus.idle,
    this.session,
    this.interactions = const <VoiceInteraction>[],
    this.pendingConfirmation,
    this.errorMessage,
    this.serviceStatus,
    this.isInitialized = false,
  });

  final AssistantControllerStatus status;
  final AssistantSession? session;
  final List<VoiceInteraction> interactions;
  final VoiceInteraction? pendingConfirmation;
  final String? errorMessage;
  final AssistantStatus? serviceStatus;
  final bool isInitialized;

  AssistantState copyWith({
    AssistantControllerStatus? status,
    AssistantSession? session,
    List<VoiceInteraction>? interactions,
    VoiceInteraction? pendingConfirmation,
    bool clearPendingConfirmation = false,
    String? errorMessage,
    bool clearError = false,
    AssistantStatus? serviceStatus,
    bool? isInitialized,
  }) {
    return AssistantState(
      status: status ?? this.status,
      session: session ?? this.session,
      interactions: interactions ?? this.interactions,
      pendingConfirmation: clearPendingConfirmation
          ? null
          : (pendingConfirmation ?? this.pendingConfirmation),
      errorMessage: clearError ? null : (errorMessage ?? this.errorMessage),
      serviceStatus: serviceStatus ?? this.serviceStatus,
      isInitialized: isInitialized ?? this.isInitialized,
    );
  }
}

/// Owns speech recognition, text-to-speech, and the assistant HTTP flow.
///
/// Raw audio is never retained: the platform recognizer returns text, and only
/// that text is sent to the backend. A monotonically increasing request epoch
/// makes a user cancellation discard any in-flight response instead of
/// surfacing a late answer or confirmation prompt.
class AssistantController extends Notifier<AssistantState> {
  Timer? _speechTimeoutTimer;
  bool _disposed = false;
  bool _sttInitialized = false;
  bool _speechActive = false;
  int _requestEpoch = 0;

  @override
  AssistantState build() {
    // Resolve platform adapters while the provider is building. Riverpod
    // forbids ref.read inside lifecycle callbacks such as onDispose, so the
    // instances used for cleanup must be captured up front.
    final stt = ref.read(speechToTextProvider);
    final tts = ref.read(flutterTtsProvider);
    ref.onDispose(() {
      _disposed = true;
      _speechTimeoutTimer?.cancel();
      if (_speechActive) {
        unawaited(stt.cancel());
      }
      unawaited(tts.stop());
    });
    unawaited(_configureTts(tts));
    return const AssistantState();
  }

  AssistantRepository get _repo => ref.read(assistantRepositoryProvider);
  SpeechToText get _stt => ref.read(speechToTextProvider);
  FlutterTts get _tts => ref.read(flutterTtsProvider);

  Future<void> _configureTts(FlutterTts tts) async {
    try {
      await tts.setLanguage('en-IN');
      await tts.setSpeechRate(0.5);
      await tts.setVolume(1.0);
      await tts.setPitch(1.0);
      tts.setCompletionHandler(() {
        if (!_disposed && state.status == AssistantControllerStatus.speaking) {
          state = state.copyWith(status: AssistantControllerStatus.idle);
        }
      });
      tts.setErrorHandler((message) {
        if (!_disposed) {
          state = state.copyWith(
            status: AssistantControllerStatus.idle,
            errorMessage: 'Text-to-speech error: $message',
          );
        }
      });
    } catch (error) {
      // A missing platform adapter must not crash the app. Text output still
      // works and the screen can honestly report the unavailable state.
      if (!_disposed) {
        state = state.copyWith(
          errorMessage: 'Text-to-speech is unavailable on this device: $error',
        );
      }
    }
  }

  Future<void> initialize() async {
    try {
      final status = await _repo.getStatus();
      if (!status.assistantAvailable) {
        state = state.copyWith(
          status: AssistantControllerStatus.disabled,
          serviceStatus: status,
          isInitialized: true,
          errorMessage: status.message ?? 'Voice assistant is not available',
        );
        return;
      }

      final session = await _repo.createSession(
        languageHint: 'kn-en',
        appVersion: '1.0.0',
      );

      state = state.copyWith(
        status: AssistantControllerStatus.idle,
        session: session,
        serviceStatus: status,
        isInitialized: true,
        clearError: true,
      );
    } catch (error) {
      state = state.copyWith(
        status: AssistantControllerStatus.error,
        errorMessage: 'Failed to initialize the assistant: $error',
        isInitialized: true,
      );
    }
  }

  Future<bool> requestMicrophonePermission() async {
    try {
      final status = await Permission.microphone.request();
      if (!status.isGranted) {
        state = state.copyWith(
          status: AssistantControllerStatus.error,
          errorMessage: 'Microphone permission is required for voice input',
        );
        return false;
      }
      return true;
    } catch (error) {
      state = state.copyWith(
        status: AssistantControllerStatus.error,
        errorMessage: 'Could not request microphone permission: $error',
      );
      return false;
    }
  }

  Future<void> startListening({String? languageHint}) async {
    if (state.session == null ||
        state.status == AssistantControllerStatus.disabled ||
        state.status == AssistantControllerStatus.listening ||
        state.status == AssistantControllerStatus.processing ||
        state.status == AssistantControllerStatus.awaitingConfirmation) {
      return;
    }

    if (state.status == AssistantControllerStatus.speaking) {
      await _tts.stop();
    }

    if (!await requestMicrophonePermission()) return;

    try {
      if (!_sttInitialized) {
        _sttInitialized = await _stt.initialize(
          onError: _onSpeechError,
          onStatus: _onSpeechStatus,
          debugLogging: false,
        );
      }
      if (!_sttInitialized) {
        state = state.copyWith(
          status: AssistantControllerStatus.error,
          errorMessage: 'Speech recognition is not available on this device',
        );
        return;
      }

      state = state.copyWith(
        status: AssistantControllerStatus.listening,
        clearError: true,
      );

      _speechActive = true;
      await _stt.listen(
        onResult: _onSpeechResult,
        listenOptions: SpeechListenOptions(
          partialResults: true,
          cancelOnError: true,
          listenFor: const Duration(seconds: 30),
          pauseFor: const Duration(seconds: 3),
          localeId: languageHint ?? 'kn-IN',
        ),
      );

      _speechTimeoutTimer?.cancel();
      _speechTimeoutTimer = Timer(const Duration(seconds: 35), () {
        if (!_disposed && state.status == AssistantControllerStatus.listening) {
          unawaited(stopListening());
        }
      });
    } catch (error) {
      _speechActive = false;
      state = state.copyWith(
        status: AssistantControllerStatus.error,
        errorMessage: 'Could not start listening: $error',
      );
    }
  }

  void _onSpeechResult(SpeechRecognitionResult result) {
    if (_disposed ||
        !result.finalResult ||
        state.status != AssistantControllerStatus.listening) {
      return;
    }
    final words = result.recognizedWords.trim();
    if (words.isEmpty) return;

    _speechTimeoutTimer?.cancel();
    _speechActive = false;
    unawaited(_sendMessage(words, InputType.speech));
  }

  void _onSpeechError(SpeechRecognitionError error) {
    if (_disposed) return;
    _speechActive = false;
    _speechTimeoutTimer?.cancel();
    if (state.status == AssistantControllerStatus.listening) {
      state = state.copyWith(
        status: AssistantControllerStatus.error,
        errorMessage: 'Speech recognition failed: ${error.errorMsg}',
      );
    }
  }

  void _onSpeechStatus(String status) {
    if (_disposed) return;
    if (status == 'done' || status == 'notListening') {
      _speechActive = false;
      _speechTimeoutTimer?.cancel();
      if (state.status == AssistantControllerStatus.listening) {
        state = state.copyWith(status: AssistantControllerStatus.idle);
      }
    }
  }

  /// Stops capture and allows the last final result to be processed.
  Future<void> stopListening() async {
    _speechTimeoutTimer?.cancel();
    try {
      await _stt.stop();
    } catch (_) {
      // The recognizer may already have stopped after a final result.
    }
    _speechActive = false;
    if (state.status == AssistantControllerStatus.listening) {
      state = state.copyWith(status: AssistantControllerStatus.idle);
    }
  }

  /// Cancels listening, speaking, or an in-flight request without executing it.
  Future<void> cancelInteraction() async {
    _requestEpoch++;
    _speechTimeoutTimer?.cancel();
    _speechActive = false;
    try {
      await _stt.cancel();
    } catch (_) {
      // Not listening or no platform adapter.
    }
    try {
      await _tts.stop();
    } catch (_) {
      // No platform adapter.
    }
    if (!_disposed) {
      state = state.copyWith(
        status: state.session == null
            ? AssistantControllerStatus.idle
            : AssistantControllerStatus.idle,
        clearPendingConfirmation: true,
      );
    }
  }

  Future<void> sendTextMessage(String text) {
    final trimmed = text.trim();
    if (trimmed.isEmpty) return Future<void>.value();
    return _sendMessage(trimmed, InputType.text);
  }

  Future<void> _sendMessage(String text, InputType inputType) async {
    final session = state.session;
    if (session == null) return;

    final epoch = ++_requestEpoch;
    final interaction = VoiceInteraction(
      id: 'local-${DateTime.now().microsecondsSinceEpoch}',
      text: text,
      isUser: true,
      inputType: inputType,
      timestamp: DateTime.now(),
    );

    state = state.copyWith(
      interactions: <VoiceInteraction>[...state.interactions, interaction],
      status: AssistantControllerStatus.processing,
      clearError: true,
      clearPendingConfirmation: true,
    );

    try {
      final response = await _repo.sendMessage(
        sessionId: session.sessionId,
        messageId: 'msg-${DateTime.now().microsecondsSinceEpoch}',
        inputType: inputType,
        text: text,
        languageHint: session.languageHint,
        activeScreen: 'voice_assistant',
      );
      if (epoch != _requestEpoch || _disposed) return;
      await _handleResponse(response);
    } catch (error) {
      if (epoch != _requestEpoch || _disposed) return;
      state = state.copyWith(
        status: AssistantControllerStatus.error,
        errorMessage: 'Failed to process the request: $error',
      );
    }
  }

  Future<void> _handleResponse(AssistantMessage response) async {
    final text = response.response?.text.trim() ?? '';
    final assistantInteraction = VoiceInteraction(
      id: response.messageId,
      text: text,
      isUser: false,
      inputType: InputType.text,
      timestamp: DateTime.now(),
      toolName: response.data is Map ? 'backend_tool' : null,
      toolResult: response.data?.toString(),
      pendingAction: response.pendingAction,
    );

    state = state.copyWith(
      interactions: <VoiceInteraction>[
        ...state.interactions,
        assistantInteraction,
      ],
    );

    switch (response.status) {
      case 'awaiting_confirmation':
        state = state.copyWith(
          status: AssistantControllerStatus.awaitingConfirmation,
          pendingConfirmation: assistantInteraction,
          clearError: true,
        );
        // Speak the prompt without replacing the awaiting-confirmation state;
        // the confirmation controls must stay visible until the user decides.
        await _speak(text, markSpeaking: false);
      case 'completed':
        state = state.copyWith(
          status: AssistantControllerStatus.speaking,
          clearPendingConfirmation: true,
          clearError: true,
        );
        await _speak(text);
      case 'unavailable':
        state = state.copyWith(
          status: AssistantControllerStatus.error,
          errorMessage: text.isEmpty
              ? 'The assistant is temporarily unavailable'
              : text,
          clearPendingConfirmation: true,
        );
      default:
        state = state.copyWith(
          status: AssistantControllerStatus.idle,
          clearPendingConfirmation: true,
        );
    }
  }

  Future<void> _speak(String text, {bool markSpeaking = true}) async {
    if (text.isEmpty) {
      if (markSpeaking) {
        state = state.copyWith(status: AssistantControllerStatus.idle);
      }
      return;
    }
    try {
      await _tts.setLanguage(
        _getTtsLanguage(state.session?.languageHint ?? 'kn-en'),
      );
      if (markSpeaking) {
        state = state.copyWith(status: AssistantControllerStatus.speaking);
      }
      await _tts.speak(text);
    } catch (error) {
      if (!_disposed) {
        state = state.copyWith(
          status: markSpeaking ? AssistantControllerStatus.idle : state.status,
          errorMessage: 'Could not speak the response: $error',
        );
      }
    }
  }

  String _getTtsLanguage(String hint) {
    if (hint.contains('kn')) return 'kn-IN';
    if (hint.contains('hi')) return 'hi-IN';
    return 'en-IN';
  }

  Future<void> confirmPendingAction(String decision) async {
    final pending = state.pendingConfirmation?.pendingAction;
    if (pending == null) return;

    final epoch = ++_requestEpoch;
    state = state.copyWith(
      status: AssistantControllerStatus.processing,
      clearError: true,
    );

    try {
      final response = await _repo.confirmAction(
        actionId: pending.id,
        decision: decision,
      );
      if (epoch != _requestEpoch || _disposed) return;
      await _handleResponse(response);
    } catch (error) {
      if (epoch != _requestEpoch || _disposed) return;
      state = state.copyWith(
        status: AssistantControllerStatus.error,
        errorMessage: 'Failed to confirm the action: $error',
      );
    }
  }

  void clearError() {
    state = state.copyWith(clearError: true);
  }

  void clearInteractions() {
    state = state.copyWith(interactions: const <VoiceInteraction>[]);
  }
}

final assistantControllerProvider =
    NotifierProvider<AssistantController, AssistantState>(
      AssistantController.new,
    );

final assistantEnabledProvider = Provider<bool>((ref) {
  final state = ref.watch(assistantControllerProvider);
  return state.serviceStatus?.assistantAvailable == true &&
      state.status != AssistantControllerStatus.disabled;
});
