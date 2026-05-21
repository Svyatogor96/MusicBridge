import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:share_plus/share_plus.dart';

import '../services/api_client.dart';
import '../providers/transfer_provider.dart';

class ExportScreen extends ConsumerStatefulWidget {
  const ExportScreen({super.key});

  @override
  ConsumerState<ExportScreen> createState() => _ExportScreenState();
}

class _ExportScreenState extends ConsumerState<ExportScreen> {
  String _selectedFormat = 'json';
  bool _isExporting = false;
  String? _exportedPath;
  String? _error;

  final _formats = const [
    _ExportFormat(
      id: 'json',
      name: 'JSON',
      description: 'Полные метаданные треков',
      icon: Icons.data_object,
    ),
    _ExportFormat(
      id: 'csv',
      name: 'CSV',
      description: 'Таблица для Excel / Google Sheets',
      icon: Icons.table_chart,
    ),
    _ExportFormat(
      id: 'txt',
      name: 'Текст',
      description: 'Простой список "Артист - Название"',
      icon: Icons.text_snippet,
    ),
    _ExportFormat(
      id: 'm3u',
      name: 'M3U',
      description: 'Формат плейлиста',
      icon: Icons.queue_music,
    ),
  ];

  @override
  Widget build(BuildContext context) {
    final state = ref.watch(transferProvider);
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(
        leading: IconButton(
          icon: const Icon(Icons.arrow_back),
          onPressed: () => context.go('/'),
        ),
        title: const Text('Экспорт'),
      ),
      body: SingleChildScrollView(
        padding: const EdgeInsets.all(24),
        child: Center(
          child: ConstrainedBox(
            constraints: const BoxConstraints(maxWidth: 600),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.stretch,
              children: [
                Text(
                  'Выберите формат экспорта',
                  style: theme.textTheme.titleLarge,
                ),
                const SizedBox(height: 8),
                Text(
                  'Треки из ${_providerName(state.sourceProvider)} будут экспортированы в выбранном формате',
                  style: theme.textTheme.bodyMedium?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
                const SizedBox(height: 24),
                ..._formats.map((format) => Padding(
                      padding: const EdgeInsets.only(bottom: 8),
                      child: _FormatCard(
                        format: format,
                        selected: _selectedFormat == format.id,
                        onTap: () =>
                            setState(() => _selectedFormat = format.id),
                      ),
                    )),
                const SizedBox(height: 24),
                FilledButton.icon(
                  onPressed: _isExporting ? null : _export,
                  icon: _isExporting
                      ? const SizedBox(
                          width: 20,
                          height: 20,
                          child: CircularProgressIndicator(strokeWidth: 2),
                        )
                      : const Icon(Icons.download),
                  label: Text(_isExporting ? 'Экспорт...' : 'Экспортировать'),
                ),
                if (_exportedPath != null) ...[
                  const SizedBox(height: 24),
                  Card(
                    color: Colors.green.withAlpha(20),
                    child: Padding(
                      padding: const EdgeInsets.all(16),
                      child: Column(
                        children: [
                          const Icon(Icons.check_circle,
                              color: Colors.green, size: 48),
                          const SizedBox(height: 8),
                          Text('Файл сохранён',
                              style: theme.textTheme.titleMedium),
                          const SizedBox(height: 4),
                          Text(
                            _exportedPath!,
                            style: theme.textTheme.bodySmall,
                            textAlign: TextAlign.center,
                          ),
                          const SizedBox(height: 12),
                          OutlinedButton.icon(
                            onPressed: () => Share.shareXFiles(
                              [XFile(_exportedPath!)],
                            ),
                            icon: const Icon(Icons.share),
                            label: const Text('Поделиться'),
                          ),
                        ],
                      ),
                    ),
                  ),
                ],
                if (_error != null) ...[
                  const SizedBox(height: 16),
                  Card(
                    color: theme.colorScheme.errorContainer,
                    child: Padding(
                      padding: const EdgeInsets.all(12),
                      child: Text(
                        _error!,
                        style: TextStyle(
                            color: theme.colorScheme.onErrorContainer),
                      ),
                    ),
                  ),
                ],
              ],
            ),
          ),
        ),
      ),
    );
  }

  Future<void> _export() async {
    setState(() {
      _isExporting = true;
      _exportedPath = null;
      _error = null;
    });

    try {
      final state = ref.read(transferProvider);
      final api = ref.read(apiClientProvider);
      final path = await api.exportTracks(
        source: state.sourceProvider,
        format: _selectedFormat,
        playlistId:
            state.transferType == 'playlist' ? state.playlistId : null,
      );
      setState(() {
        _exportedPath = path;
        _isExporting = false;
      });
    } catch (e) {
      setState(() {
        _error = e.toString();
        _isExporting = false;
      });
    }
  }

  String _providerName(String provider) {
    return switch (provider) {
      'yandex' => 'Яндекс Музыки',
      'spotify' => 'Spotify',
      _ => provider,
    };
  }
}

class _ExportFormat {
  final String id;
  final String name;
  final String description;
  final IconData icon;

  const _ExportFormat({
    required this.id,
    required this.name,
    required this.description,
    required this.icon,
  });
}

class _FormatCard extends StatelessWidget {
  final _ExportFormat format;
  final bool selected;
  final VoidCallback onTap;

  const _FormatCard({
    required this.format,
    required this.selected,
    required this.onTap,
  });

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);

    return Card(
      elevation: selected ? 4 : 1,
      shape: RoundedRectangleBorder(
        borderRadius: BorderRadius.circular(12),
        side: selected
            ? BorderSide(color: theme.colorScheme.primary, width: 2)
            : BorderSide.none,
      ),
      child: InkWell(
        onTap: onTap,
        borderRadius: BorderRadius.circular(12),
        child: Padding(
          padding: const EdgeInsets.all(16),
          child: Row(
            children: [
              Icon(format.icon,
                  color: selected
                      ? theme.colorScheme.primary
                      : theme.colorScheme.onSurfaceVariant),
              const SizedBox(width: 16),
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(format.name,
                        style: theme.textTheme.titleSmall?.copyWith(
                          fontWeight:
                              selected ? FontWeight.bold : FontWeight.normal,
                        )),
                    Text(format.description,
                        style: theme.textTheme.bodySmall),
                  ],
                ),
              ),
              if (selected)
                Icon(Icons.check_circle, color: theme.colorScheme.primary),
            ],
          ),
        ),
      ),
    );
  }
}
