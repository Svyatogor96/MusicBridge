import 'dart:async';

import 'package:flutter_riverpod/flutter_riverpod.dart';

import '../models/track.dart';
import '../models/transfer.dart';
import '../services/api_client.dart';

final transferProvider =
    StateNotifierProvider<TransferNotifier, TransferState>((ref) {
  return TransferNotifier(ref.watch(apiClientProvider));
});

class TransferState {
  final String sourceProvider;
  final String targetProvider;
  final String transferType;
  final String? playlistId;
  final List<MatchedTrackDTO> previewTracks;
  final Transfer? currentTransfer;
  final bool isLoading;
  final String? error;

  const TransferState({
    this.sourceProvider = 'yandex',
    this.targetProvider = 'spotify',
    this.transferType = 'liked',
    this.playlistId,
    this.previewTracks = const [],
    this.currentTransfer,
    this.isLoading = false,
    this.error,
  });

  TransferState copyWith({
    String? sourceProvider,
    String? targetProvider,
    String? transferType,
    String? playlistId,
    List<MatchedTrackDTO>? previewTracks,
    Transfer? currentTransfer,
    bool? isLoading,
    String? error,
  }) {
    return TransferState(
      sourceProvider: sourceProvider ?? this.sourceProvider,
      targetProvider: targetProvider ?? this.targetProvider,
      transferType: transferType ?? this.transferType,
      playlistId: playlistId ?? this.playlistId,
      previewTracks: previewTracks ?? this.previewTracks,
      currentTransfer: currentTransfer ?? this.currentTransfer,
      isLoading: isLoading ?? this.isLoading,
      error: error,
    );
  }

  int get matchedCount =>
      previewTracks.where((t) => t.isMatched && t.selected).length;
  int get notFoundCount => previewTracks.where((t) => t.isNotFound).length;
  int get ambiguousCount => previewTracks.where((t) => t.isAmbiguous).length;
}

class TransferNotifier extends StateNotifier<TransferState> {
  final ApiClient _api;
  Timer? _pollTimer;

  TransferNotifier(this._api) : super(const TransferState());

  void setDirection(String source, String target) {
    state = state.copyWith(
      sourceProvider: source,
      targetProvider: target,
      previewTracks: [],
      currentTransfer: null,
      error: null,
    );
  }

  void swapDirection() {
    setDirection(state.targetProvider, state.sourceProvider);
  }

  void setTransferType(String type, {String? playlistId}) {
    state = state.copyWith(
      transferType: type,
      playlistId: playlistId,
    );
  }

  Future<void> loadPreview() async {
    state = state.copyWith(isLoading: true, error: null);
    try {
      final matched = await _api.preview(
        sourceProvider: state.sourceProvider,
        targetProvider: state.targetProvider,
        type: state.transferType,
        playlistId: state.playlistId,
      );
      state = state.copyWith(previewTracks: matched, isLoading: false);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: e.toString());
    }
  }

  void toggleTrack(int index) {
    final tracks = [
      for (int i = 0; i < state.previewTracks.length; i++)
        if (i == index)
          state.previewTracks[i]
              .copyWith(selected: !state.previewTracks[i].selected)
        else
          state.previewTracks[i],
    ];
    state = state.copyWith(previewTracks: tracks);
  }

  void selectAll() {
    final tracks = state.previewTracks
        .map((t) => t.copyWith(selected: t.isMatched || t.isAmbiguous))
        .toList();
    state = state.copyWith(previewTracks: tracks);
  }

  void deselectAll() {
    final tracks =
        state.previewTracks.map((t) => t.copyWith(selected: false)).toList();
    state = state.copyWith(previewTracks: tracks);
  }

  Future<void> executeTransfer() async {
    state = state.copyWith(isLoading: true, error: null);
    try {
      final selectedIds = state.previewTracks
          .where((t) => t.selected && t.source.externalId.isNotEmpty)
          .map((t) => t.source.externalId)
          .toList();

      final transfer = await _api.executeTransfer(
        sourceProvider: state.sourceProvider,
        targetProvider: state.targetProvider,
        type: state.transferType,
        playlistId: state.playlistId,
        trackIds: selectedIds.isNotEmpty ? selectedIds : null,
      );
      state = state.copyWith(currentTransfer: transfer, isLoading: false);
      _startPolling(transfer.id);
    } catch (e) {
      state = state.copyWith(isLoading: false, error: e.toString());
    }
  }

  void _startPolling(int transferId) {
    _pollTimer?.cancel();
    _pollTimer = Timer.periodic(const Duration(seconds: 2), (timer) async {
      try {
        final updated = await _api.getTransferStatus(transferId);
        state = state.copyWith(currentTransfer: updated);
        if (updated.isCompleted || updated.isFailed) {
          timer.cancel();
        }
      } catch (_) {
        timer.cancel();
      }
    });
  }

  @override
  void dispose() {
    _pollTimer?.cancel();
    super.dispose();
  }
}
