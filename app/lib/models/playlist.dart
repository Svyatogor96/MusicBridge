class PlaylistDTO {
  final String externalId;
  final String provider;
  final String name;
  final String description;
  final int trackCount;
  final String? imageUrl;

  const PlaylistDTO({
    required this.externalId,
    required this.provider,
    required this.name,
    required this.description,
    required this.trackCount,
    this.imageUrl,
  });

  factory PlaylistDTO.fromJson(Map<String, dynamic> json) {
    return PlaylistDTO(
      externalId: json['external_id'] as String? ?? '',
      provider: json['provider'] as String? ?? '',
      name: json['name'] as String? ?? '',
      description: json['description'] as String? ?? '',
      trackCount: json['track_count'] as int? ?? 0,
      imageUrl: json['image_url'] as String?,
    );
  }
}
