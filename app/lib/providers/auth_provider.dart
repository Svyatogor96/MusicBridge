import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../services/api_client.dart';

final authStateProvider =
    StateNotifierProvider<AuthNotifier, AuthState>((ref) {
  return AuthNotifier(ref.watch(apiClientProvider));
});

class AuthState {
  final bool isAuthenticated;
  final bool yandexConnected;
  final bool spotifyConnected;
  final bool isLoading;
  final String? error;

  const AuthState({
    this.isAuthenticated = false,
    this.yandexConnected = false,
    this.spotifyConnected = false,
    this.isLoading = false,
    this.error,
  });

  AuthState copyWith({
    bool? isAuthenticated,
    bool? yandexConnected,
    bool? spotifyConnected,
    bool? isLoading,
    String? error,
  }) {
    return AuthState(
      isAuthenticated: isAuthenticated ?? this.isAuthenticated,
      yandexConnected: yandexConnected ?? this.yandexConnected,
      spotifyConnected: spotifyConnected ?? this.spotifyConnected,
      isLoading: isLoading ?? this.isLoading,
      error: error,
    );
  }

  bool get bothConnected => yandexConnected && spotifyConnected;
}

class AuthNotifier extends StateNotifier<AuthState> {
  final ApiClient _api;

  AuthNotifier(this._api) : super(const AuthState()) {
    _init();
  }

  Future<void> _init() async {
    final isAuth = await _api.isAuthenticated;
    if (isAuth) {
      state = state.copyWith(isAuthenticated: true);
      await refreshStatus();
    }
  }

  Future<void> register() async {
    state = state.copyWith(isLoading: true, error: null);
    try {
      await _api.register();
      state = state.copyWith(isAuthenticated: true, isLoading: false);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: e.toString());
    }
  }

  Future<String> getAuthUrl(String provider) async {
    return _api.getAuthUrl(provider);
  }

  Future<void> connectProvider(String provider, String code) async {
    await handleCallback(provider, code);
  }

  Future<void> handleCallback(String provider, String code) async {
    state = state.copyWith(isLoading: true, error: null);
    try {
      await _api.handleAuthCallback(provider, code);
      await refreshStatus();
      state = state.copyWith(isLoading: false);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: e.toString());
    }
  }

  Future<void> refreshStatus() async {
    try {
      final status = await _api.getAuthStatus();
      state = state.copyWith(
        yandexConnected: status['yandex'] ?? false,
        spotifyConnected: status['spotify'] ?? false,
      );
    } catch (e) {
      state = state.copyWith(error: e.toString());
    }
  }

  Future<void> logout() async {
    await _api.logout();
    state = const AuthState();
  }
}
