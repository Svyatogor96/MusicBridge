class TrackDTO {
  final String title;
  final String artist;
  final String album;
  final int durationMs;
  final String? isrc;
  final String externalId;
  final String? uri;
  final String? imageUrl;
  final String provider;

  const TrackDTO({
    required this.title,
    required this.artist,
    required this.album,
    required this.durationMs,
    this.isrc,
    required this.externalId,
    this.uri,
    this.imageUrl,
    required this.provider,
  });

  factory TrackDTO.fromJson(Map<String, dynamic> json) {
    return TrackDTO(
      title: json['title'] as String? ?? '',
      artist: json['artist'] as String? ?? '',
      album: json['album'] as String? ?? '',
      durationMs: json['duration_ms'] as int? ?? 0,
      isrc: json['isrc'] as String?,
      externalId: json['external_id'] as String? ?? '',
      uri: json['uri'] as String?,
      imageUrl: json['image_url'] as String?,
      provider: json['provider'] as String? ?? '',
    );
  }

  String get durationFormatted {
    final minutes = (durationMs ~/ 60000);
    final seconds = ((durationMs % 60000) ~/ 1000);
    return '$minutes:${seconds.toString().padLeft(2, '0')}';
  }
}

class MatchedTrackDTO {
  final TrackDTO source;
  final TrackDTO? target;
  final String status;
  final double confidence;
  final bool selected;

  const MatchedTrackDTO({
    required this.source,
    this.target,
    required this.status,
    required this.confidence,
    this.selected = true,
  });

  MatchedTrackDTO copyWith({bool? selected}) {
    return MatchedTrackDTO(
      source: source,
      target: target,
      status: status,
      confidence: confidence,
      selected: selected ?? this.selected,
    );
  }

  factory MatchedTrackDTO.fromJson(Map<String, dynamic> json) {
    final s = json['status'] as String? ?? 'pending';
    return MatchedTrackDTO(
      source: TrackDTO.fromJson(json['source'] as Map<String, dynamic>),
      target: json['target'] != null
          ? TrackDTO.fromJson(json['target'] as Map<String, dynamic>)
          : null,
      status: s,
      confidence: (json['confidence'] as num?)?.toDouble() ?? 0.0,
      selected: s == 'matched',
    );
  }

  bool get isMatched => status == 'matched';
  bool get isNotFound => status == 'not_found';
  bool get isAmbiguous => status == 'ambiguous';
}
