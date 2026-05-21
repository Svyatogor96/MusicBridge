import 'dart:io';

import 'package:dio/dio.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:flutter_secure_storage/flutter_secure_storage.dart';
import 'package:path_provider/path_provider.dart';

import '../models/track.dart';
import '../models/playlist.dart';
import '../models/transfer.dart';

final apiClientProvider = Provider<ApiClient>((ref) {
  return ApiClient();
});

class ApiClient {
  static const _baseUrl = 'http://localhost:8080/api/v1';
  static const _tokenKey = 'jwt_token';
  static const _userIdKey = 'user_id';

  final Dio _dio;
  final FlutterSecureStorage _storage;

  ApiClient()
      : _dio = Dio(BaseOptions(
          baseUrl: _baseUrl,
          connectTimeout: const Duration(seconds: 15),
          receiveTimeout: const Duration(seconds: 60),
          headers: {'Accept': 'application/json'},
        )),
        _storage = const FlutterSecureStorage() {
    _dio.interceptors.add(InterceptorsWrapper(
      onRequest: (options, handler) async {
        final token = await _storage.read(key: _tokenKey);
        if (token != null) {
          options.headers['Authorization'] = 'Bearer $token';
        }
        handler.next(options);
      },
      onError: (error, handler) {
        handler.next(error);
      },
    ));
  }

  Future<String?> get token => _storage.read(key: _tokenKey);
  Future<String?> get userId => _storage.read(key: _userIdKey);

  Future<bool> get isAuthenticated async {
    final t = await token;
    return t != null && t.isNotEmpty;
  }

  // --- Auth ---

  Future<void> register() async {
    final response = await _dio.post('/auth/register');
    final data = response.data as Map<String, dynamic>;
    await _storage.write(key: _tokenKey, value: data['token'] as String);
    await _storage.write(
        key: _userIdKey, value: (data['user_id'] as int).toString());
  }

  String? _lastOAuthState;

  Future<String> getAuthUrl(String provider) async {
    final response = await _dio.get('/auth/$provider/url');
    final data = response.data as Map<String, dynamic>;
    _lastOAuthState = data['state'] as String?;
    return data['url'] as String;
  }

  Future<void> handleAuthCallback(String provider, String code) async {
    await _dio.post('/auth/$provider/callback', data: {
      'code': code,
      if (_lastOAuthState != null) 'state': _lastOAuthState,
    });
    _lastOAuthState = null;
  }

  Future<Map<String, bool>> getAuthStatus() async {
    final response = await _dio.get('/auth/status');
    final data = response.data as Map<String, dynamic>;
    return {
      'yandex': data['yandex_connected'] as bool? ?? false,
      'spotify': data['spotify_connected'] as bool? ?? false,
    };
  }

  // --- Tracks ---

  Future<List<TrackDTO>> getLikedTracks(String source) async {
    final response = await _dio.get(
      '/transfer/tracks/liked',
      queryParameters: {'source': source},
    );
    final data = response.data as Map<String, dynamic>;
    final tracks = (data['tracks'] as List)
        .map((t) => TrackDTO.fromJson(t as Map<String, dynamic>))
        .toList();
    return tracks;
  }

  Future<List<PlaylistDTO>> getPlaylists(String source) async {
    final response = await _dio.get(
      '/transfer/playlists',
      queryParameters: {'source': source},
    );
    final data = response.data as Map<String, dynamic>;
    return (data['playlists'] as List)
        .map((p) => PlaylistDTO.fromJson(p as Map<String, dynamic>))
        .toList();
  }

  Future<List<TrackDTO>> getPlaylistTracks(
      String source, String playlistId) async {
    final response = await _dio.get(
      '/transfer/playlists/$playlistId/tracks',
      queryParameters: {'source': source},
    );
    final data = response.data as Map<String, dynamic>;
    return (data['tracks'] as List)
        .map((t) => TrackDTO.fromJson(t as Map<String, dynamic>))
        .toList();
  }

  // --- Transfer ---

  Future<List<MatchedTrackDTO>> preview({
    required String sourceProvider,
    required String targetProvider,
    required String type,
    String? playlistId,
  }) async {
    final response = await _dio.post('/transfer/preview', data: {
      'source_provider': sourceProvider,
      'target_provider': targetProvider,
      'type': type,
      if (playlistId != null) 'playlist_id': playlistId,
    });
    final data = response.data as List;
    return data
        .map((m) => MatchedTrackDTO.fromJson(m as Map<String, dynamic>))
        .toList();
  }

  Future<Transfer> executeTransfer({
    required String sourceProvider,
    required String targetProvider,
    required String type,
    String? playlistId,
    List<String>? trackIds,
  }) async {
    final response = await _dio.post('/transfer/execute', data: {
      'source_provider': sourceProvider,
      'target_provider': targetProvider,
      'type': type,
      if (playlistId != null) 'playlist_id': playlistId,
      if (trackIds != null) 'track_ids': trackIds,
    });
    return Transfer.fromJson(response.data as Map<String, dynamic>);
  }

  Future<Transfer> getTransferStatus(int transferId) async {
    final response = await _dio.get('/transfer/status/$transferId');
    return Transfer.fromJson(response.data as Map<String, dynamic>);
  }

  Future<List<Transfer>> getTransferHistory() async {
    final response = await _dio.get('/transfer/history');
    final data = response.data as Map<String, dynamic>;
    return (data['transfers'] as List)
        .map((t) => Transfer.fromJson(t as Map<String, dynamic>))
        .toList();
  }

  // --- Export ---

  Future<String> exportTracks({
    required String source,
    required String format,
    String? playlistId,
  }) async {
    final String path;
    if (playlistId != null) {
      path = '/export/playlist/$playlistId';
    } else {
      path = '/export/liked';
    }

    final response = await _dio.get(
      path,
      queryParameters: {'source': source, 'format': format},
      options: Options(responseType: ResponseType.bytes),
    );

    final dir = await getApplicationDocumentsDirectory();
    final ext = _extensionForFormat(format);
    final filename = 'musicbridge_export_${DateTime.now().millisecondsSinceEpoch}$ext';
    final file = File('${dir.path}/$filename');
    await file.writeAsBytes(response.data as List<int>);

    return file.path;
  }

  String _extensionForFormat(String format) {
    switch (format) {
      case 'json':
        return '.json';
      case 'csv':
        return '.csv';
      case 'txt':
        return '.txt';
      case 'm3u':
        return '.m3u';
      default:
        return '.txt';
    }
  }

  // --- Cleanup ---

  Future<void> logout() async {
    await _storage.delete(key: _tokenKey);
    await _storage.delete(key: _userIdKey);
  }
}
