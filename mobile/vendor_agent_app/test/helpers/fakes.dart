import 'dart:convert';
import 'dart:io';
import 'dart:ui';

import 'package:vendor_agent_app/core/accessibility/read_aloud_service.dart';
import 'package:vendor_agent_app/core/auth/providers.dart';
import 'package:vendor_agent_app/core/storage/preferences_store.dart';
import 'package:vendor_agent_app/core/storage/token_store.dart';
import 'package:http/http.dart' as http;
import 'package:riverpod/misc.dart';

class FakeTokenStore implements TokenStore {
  String? token;
  int clearCalls = 0;

  @override
  Future<String?> readToken() async => token;

  @override
  Future<void> saveToken(String value) async => token = value;

  @override
  Future<void> clearToken() async {
    token = null;
    clearCalls++;
  }
}

class FakePreferencesStore implements PreferencesStore {
  Locale? locale;
  bool tapToReadEnabled = false;
  double speechRate = 1.0;
  int localeWrites = 0;

  @override
  Future<Locale?> readLocale() async => locale;

  @override
  Future<void> writeLocale(Locale value) async {
    locale = value;
    localeWrites++;
  }

  @override
  Future<bool> readTapToReadEnabled() async => tapToReadEnabled;

  @override
  Future<void> writeTapToReadEnabled(bool value) async =>
      tapToReadEnabled = value;

  @override
  Future<double> readSpeechRate() async => speechRate;

  @override
  Future<void> writeSpeechRate(double value) async => speechRate = value;
}

class FakeReadAloudService implements ReadAloudService {
  FakeReadAloudService({this.available = true});

  final bool available;

  @override
  bool get isAvailable => available;

  final List<String> spoken = <String>[];
  int stopCalls = 0;
  Locale? initializedLocale;

  @override
  Future<void> initialize(Locale locale) async => initializedLocale = locale;

  @override
  Future<void> speak(String label, {required double rate}) async {
    spoken.add(label);
  }

  @override
  Future<void> stop() async => stopCalls++;
}

List<Override> testOverrides({
  required http.Client client,
  required FakeTokenStore tokens,
  required FakePreferencesStore preferences,
  FakeReadAloudService? speech,
}) {
  return <Override>[
    httpClientProvider.overrideWithValue(client),
    tokenStoreProvider.overrideWithValue(tokens),
    preferencesStoreProvider.overrideWithValue(preferences),
    readAloudServiceProvider.overrideWithValue(
      speech ?? FakeReadAloudService(),
    ),
  ];
}

http.Response jsonResponse(Object body, int statusCode) {
  return http.Response(
    jsonEncode(body),
    statusCode,
    headers: <String, String>{'content-type': 'application/json'},
  );
}

Map<String, dynamic> customerUserPayload({
  List<String> roles = const ['customer'],
}) {
  return <String, dynamic>{
    'id': 'u-1',
    'name': 'Test Customer',
    'email': 'customer@example.com',
    'email_verified': true,
    'roles': roles,
  };
}

Map<String, dynamic> roleUserPayload(List<String> roles) =>
    customerUserPayload(roles: roles);

class FailingClient extends http.BaseClient {
  @override
  Future<http.StreamedResponse> send(http.BaseRequest request) async {
    throw SocketException('offline');
  }
}
