import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';

import '../models/track.dart';
import '../providers/transfer_provider.dart';

class PreviewScreen extends ConsumerWidget {
  const PreviewScreen({super.key});

  @override
  Widget build(BuildContext context, WidgetRef ref) {
    final state = ref.watch(transferProvider);
    final theme = Theme.of(context);

    return Scaffold(
      appBar: AppBar(
        leading: IconButton(
          icon: const Icon(Icons.arrow_back),
          onPressed: () => context.go('/'),
        ),
        title: const Text('Предпросмотр'),
        actions: [
          if (state.previewTracks.isNotEmpty) ...[
            TextButton(
              onPressed: () =>
                  ref.read(transferProvider.notifier).selectAll(),
              child: const Text('Все'),
            ),
            TextButton(
              onPressed: () =>
                  ref.read(transferProvider.notifier).deselectAll(),
              child: const Text('Ничего'),
            ),
          ],
        ],
      ),
      body: state.isLoading
          ? const Center(
              child: Column(
                mainAxisAlignment: MainAxisAlignment.center,
                children: [
                  CircularProgressIndicator(),
                  SizedBox(height: 16),
                  Text('Сопоставление треков...'),
                ],
              ),
            )
          : state.error != null
              ? Center(
                  child: Column(
                    mainAxisAlignment: MainAxisAlignment.center,
                    children: [
                      Icon(Icons.error_outline,
                          size: 64, color: theme.colorScheme.error),
                      const SizedBox(height: 16),
                      Text('Ошибка', style: theme.textTheme.titleLarge),
                      const SizedBox(height: 8),
                      Padding(
                        padding: const EdgeInsets.symmetric(horizontal: 32),
                        child: Text(state.error!,
                            textAlign: TextAlign.center),
                      ),
                      const SizedBox(height: 24),
                      ElevatedButton(
                        onPressed: () => context.go('/'),
                        child: const Text('Назад'),
                      ),
                    ],
                  ),
                )
              : Column(
                  children: [
                    _buildSummaryBar(state, theme),
                    Expanded(
                      child: state.previewTracks.isEmpty
                          ? const Center(child: Text('Нет треков'))
                          : ListView.builder(
                              itemCount: state.previewTracks.length,
                              itemBuilder: (context, index) {
                                return _TrackMatchTile(
                                  match: state.previewTracks[index],
                                  onToggle: () => ref
                                      .read(transferProvider.notifier)
                                      .toggleTrack(index),
                                );
                              },
                            ),
                    ),
                    _buildBottomBar(context, ref, state, theme),
                  ],
                ),
    );
  }

  Widget _buildSummaryBar(TransferState state, ThemeData theme) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 16, vertical: 12),
      color: theme.colorScheme.surfaceContainerHighest,
      child: Row(
        mainAxisAlignment: MainAxisAlignment.spaceAround,
        children: [
          _statChip('Всего', state.previewTracks.length, theme),
          _statChip('Найдено', state.matchedCount, theme,
              color: Colors.green),
          _statChip('Не найдено', state.notFoundCount, theme,
              color: Colors.red),
          _statChip('Неточно', state.ambiguousCount, theme,
              color: Colors.orange),
        ],
      ),
    );
  }

  Widget _statChip(String label, int count, ThemeData theme, {Color? color}) {
    return Column(
      children: [
        Text(
          count.toString(),
          style: theme.textTheme.titleLarge?.copyWith(
            color: color,
            fontWeight: FontWeight.bold,
          ),
        ),
        Text(label, style: theme.textTheme.bodySmall),
      ],
    );
  }

  Widget _buildBottomBar(
    BuildContext context,
    WidgetRef ref,
    TransferState state,
    ThemeData theme,
  ) {
    return Container(
      padding: const EdgeInsets.all(16),
      decoration: BoxDecoration(
        color: theme.colorScheme.surface,
        boxShadow: [
          BoxShadow(
            color: Colors.black.withAlpha(25),
            blurRadius: 8,
            offset: const Offset(0, -2),
          ),
        ],
      ),
      child: SafeArea(
        child: SizedBox(
          width: double.infinity,
          child: FilledButton.icon(
            onPressed: state.matchedCount > 0
                ? () {
                    ref.read(transferProvider.notifier).executeTransfer();
                    context.go('/transfer');
                  }
                : null,
            icon: const Icon(Icons.send),
            label: Text('Перенести ${state.matchedCount} треков'),
          ),
        ),
      ),
    );
  }
}

class _TrackMatchTile extends StatelessWidget {
  final MatchedTrackDTO match;
  final VoidCallback onToggle;

  const _TrackMatchTile({required this.match, required this.onToggle});

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final statusColor = switch (match.status) {
      'matched' => Colors.green,
      'not_found' => Colors.red,
      'ambiguous' => Colors.orange,
      _ => Colors.grey,
    };

    return ListTile(
      leading: match.source.imageUrl != null
          ? ClipRRect(
              borderRadius: BorderRadius.circular(4),
              child: Image.network(
                match.source.imageUrl!,
                width: 48,
                height: 48,
                fit: BoxFit.cover,
                errorBuilder: (_, __, ___) => const _PlaceholderArt(),
              ),
            )
          : const _PlaceholderArt(),
      title: Text(
        match.source.title,
        maxLines: 1,
        overflow: TextOverflow.ellipsis,
      ),
      subtitle: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            match.source.artist,
            maxLines: 1,
            overflow: TextOverflow.ellipsis,
            style: theme.textTheme.bodySmall,
          ),
          const SizedBox(height: 2),
          Row(
            children: [
              Container(
                padding: const EdgeInsets.symmetric(horizontal: 6, vertical: 2),
                decoration: BoxDecoration(
                  color: statusColor.withAlpha(30),
                  borderRadius: BorderRadius.circular(4),
                ),
                child: Text(
                  _statusLabel(match.status),
                  style: theme.textTheme.labelSmall?.copyWith(
                    color: statusColor,
                    fontWeight: FontWeight.w600,
                  ),
                ),
              ),
              if (match.confidence > 0) ...[
                const SizedBox(width: 8),
                Text(
                  '${(match.confidence * 100).toInt()}%',
                  style: theme.textTheme.labelSmall?.copyWith(
                    color: theme.colorScheme.onSurfaceVariant,
                  ),
                ),
              ],
            ],
          ),
        ],
      ),
      trailing: match.isNotFound
          ? Icon(Icons.cancel, color: Colors.red.withAlpha(128))
          : Checkbox(
              value: match.selected,
              onChanged: (_) => onToggle(),
            ),
      isThreeLine: true,
    );
  }

  String _statusLabel(String status) {
    return switch (status) {
      'matched' => 'Найден',
      'not_found' => 'Не найден',
      'ambiguous' => 'Неточно',
      _ => status,
    };
  }
}

class _PlaceholderArt extends StatelessWidget {
  const _PlaceholderArt();

  @override
  Widget build(BuildContext context) {
    return Container(
      width: 48,
      height: 48,
      decoration: BoxDecoration(
        color: Theme.of(context).colorScheme.surfaceContainerHighest,
        borderRadius: BorderRadius.circular(4),
      ),
      child: const Icon(Icons.music_note, size: 24),
    );
  }
}
