class Transfer {
  final int id;
  final String sourceProvider;
  final String targetProvider;
  final String type;
  final String status;
  final int totalTracks;
  final int matched;
  final int failed;
  final String? errorMessage;
  final DateTime? startedAt;
  final DateTime? completedAt;
  final DateTime createdAt;

  const Transfer({
    required this.id,
    required this.sourceProvider,
    required this.targetProvider,
    required this.type,
    required this.status,
    required this.totalTracks,
    required this.matched,
    required this.failed,
    this.errorMessage,
    this.startedAt,
    this.completedAt,
    required this.createdAt,
  });

  factory Transfer.fromJson(Map<String, dynamic> json) {
    return Transfer(
      id: json['id'] as int? ?? 0,
      sourceProvider: json['source_provider'] as String? ?? '',
      targetProvider: json['target_provider'] as String? ?? '',
      type: json['type'] as String? ?? '',
      status: json['status'] as String? ?? '',
      totalTracks: json['total_tracks'] as int? ?? 0,
      matched: json['matched'] as int? ?? 0,
      failed: json['failed'] as int? ?? 0,
      errorMessage: json['error_message'] as String?,
      startedAt: json['started_at'] != null
          ? DateTime.parse(json['started_at'] as String)
          : null,
      completedAt: json['completed_at'] != null
          ? DateTime.parse(json['completed_at'] as String)
          : null,
      createdAt: DateTime.parse(
          json['created_at'] as String? ?? DateTime.now().toIso8601String()),
    );
  }

  bool get isRunning => status == 'running';
  bool get isCompleted => status == 'completed';
  bool get isFailed => status == 'failed';

  double get successRate =>
      totalTracks > 0 ? matched / totalTracks : 0.0;
}
